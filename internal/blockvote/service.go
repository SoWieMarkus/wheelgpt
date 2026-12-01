// Package blockvote lets Twitch viewers pick the next block the streamer
// places in the Trackmania editor. The Openplanet plugin rolls the
// candidates, the server runs them as a native Twitch poll and the plugin
// selects the winner.
package blockvote

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/SoWieMarkus/wheelgpt/internal/channel"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/twitch"
)

// PollScope is the scope the streamer grants for block votes.
const PollScope = "channel:manage:polls"

// Limits of a round.
const (
	MinOptions  = 2
	MaxOptions  = twitch.PollMaxChoices
	MinDuration = 15 * time.Second
	MaxDuration = 5 * time.Minute
	// syncEvery is how often a running poll is read from Twitch at most.
	syncEvery = 2 * time.Second
	// endGrace waits for Twitch to close the poll after its end time.
	endGrace = 3 * time.Second
	// giveUpAfter cancels a round whose poll cannot be read anymore.
	giveUpAfter = 2 * time.Minute
)

// Status says whether a channel can start block votes.
type Status string

const (
	StatusReady        Status = "ready"
	StatusMissingScope Status = "missing_scope"
	StatusNotAffiliate Status = "not_affiliate"
	StatusUnavailable  Status = "unavailable"
)

// Round states.
const (
	StateRunning   = "running"
	StateFinished  = "finished"
	StateCancelled = "cancelled"
)

// Option is one block the viewers can pick.
type Option struct {
	// ID identifies the block in the editor (its block model name).
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Round is one block vote.
type Round struct {
	ID        int64
	ChannelID string
	PollID    string
	Options   []Option
	Votes     []int64
	State     string
	// Winner is the index of the picked option once finished.
	Winner    *int
	CreatedAt time.Time
	EndsAt    time.Time
	EndedAt   *time.Time
}

// TotalVotes sums the votes of all options.
func (r Round) TotalVotes() int64 {
	var n int64
	for _, v := range r.Votes {
		n += v
	}
	return n
}

// Twitch is the part of the Twitch client block votes need. The dev mode
// uses a simulation instead.
type Twitch interface {
	RefreshToken(ctx context.Context, refreshToken string) (twitch.UserToken, error)
	RevokeToken(ctx context.Context, token string)
	CreatePoll(ctx context.Context, userToken, broadcasterID, title string, choices []string, durationSeconds int) (twitch.Poll, error)
	GetPoll(ctx context.Context, userToken, broadcasterID, pollID string) (twitch.Poll, error)
	EndPoll(ctx context.Context, userToken, broadcasterID, pollID, status string) (twitch.Poll, error)
}

// Channels loads channels.
type Channels interface {
	Get(ctx context.Context, id string) (channel.Channel, error)
}

// Announcer posts chat messages as the bot.
type Announcer interface {
	Announce(channelID, text string, delay time.Duration)
}

// Recorder counts block votes (metrics).
type Recorder interface {
	BlockVote(outcome string)
}

type Config struct {
	// Simulated skips the grant, the polls are simulated (dev mode without
	// Twitch).
	Simulated bool
}

type accessToken struct {
	token   string
	expires time.Time
}

type Service struct {
	repo      Repository
	tw        Twitch // nil: block votes are unavailable
	channels  Channels
	announcer Announcer
	rec       Recorder
	cfg       Config
	now       func() time.Time
	rand      func(n int) int

	mu       sync.Mutex
	tokens   map[string]accessToken
	lastSync map[int64]time.Time
	// locks serializes the work on the rounds of one channel.
	locks map[string]*sync.Mutex
}

func NewService(repo Repository, tw Twitch, channels Channels, announcer Announcer, rec Recorder, cfg Config) *Service {
	return &Service{
		repo: repo, tw: tw, channels: channels, announcer: announcer, rec: rec, cfg: cfg,
		now: time.Now, rand: rand.IntN,
		tokens: map[string]accessToken{}, lastSync: map[int64]time.Time{}, locks: map[string]*sync.Mutex{},
	}
}

func (s *Service) lock(channelID string) func() {
	s.mu.Lock()
	l, ok := s.locks[channelID]
	if !ok {
		l = &sync.Mutex{}
		s.locks[channelID] = l
	}
	s.mu.Unlock()
	l.Lock()
	return l.Unlock
}

// ------------------------------------------------------------ grant

// GrantInfo describes the block vote grant of a channel.
type GrantInfo struct {
	Status          Status
	Connected       bool
	BroadcasterType string
}

// Status reports whether the channel can start block votes.
func (s *Service) Status(ctx context.Context, channelID string) (Status, error) {
	info, err := s.Grant(ctx, channelID)
	return info.Status, err
}

// Grant describes the block vote grant of a channel.
func (s *Service) Grant(ctx context.Context, channelID string) (GrantInfo, error) {
	if s.tw == nil {
		return GrantInfo{Status: StatusUnavailable}, nil
	}
	if s.cfg.Simulated {
		// Nothing to disconnect: the polls are simulated.
		return GrantInfo{Status: StatusReady, BroadcasterType: "affiliate"}, nil
	}
	g, ok, err := s.repo.Grant(ctx, channelID)
	if err != nil {
		return GrantInfo{}, err
	}
	switch {
	case !ok || !slices.Contains(g.Scopes, PollScope):
		return GrantInfo{Status: StatusMissingScope}, nil
	case g.BroadcasterType == "":
		return GrantInfo{Status: StatusNotAffiliate, Connected: true}, nil
	default:
		return GrantInfo{Status: StatusReady, Connected: true, BroadcasterType: g.BroadcasterType}, nil
	}
}

// SaveGrant stores the token of a streamer who connected block votes.
func (s *Service) SaveGrant(ctx context.Context, channelID string, token twitch.UserToken, broadcasterType string) error {
	if s.tw == nil || s.cfg.Simulated {
		return ErrUnavailable
	}
	if !slices.Contains(token.Scopes, PollScope) || token.RefreshToken == "" {
		return ErrMissingScope
	}
	err := s.repo.SaveGrant(ctx, Grant{
		ChannelID: channelID, RefreshToken: token.RefreshToken, Scopes: token.Scopes,
		BroadcasterType: broadcasterType, CreatedAt: s.now().UTC(),
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.tokens[channelID] = accessToken{token: token.AccessToken, expires: s.expiry(token)}
	s.mu.Unlock()
	slog.InfoContext(ctx, "block vote connected", "channel", channelID, "broadcasterType", broadcasterType)
	return nil
}

// Disconnect removes the grant and revokes the token at Twitch.
func (s *Service) Disconnect(ctx context.Context, channelID string) error {
	if s.tw == nil || s.cfg.Simulated {
		return nil
	}
	g, ok, err := s.repo.Grant(ctx, channelID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteGrant(ctx, channelID); err != nil {
		return err
	}
	s.forget(channelID)
	if ok {
		s.tw.RevokeToken(ctx, g.RefreshToken)
	}
	return nil
}

func (s *Service) expiry(t twitch.UserToken) time.Time {
	d := time.Duration(t.ExpiresIn) * time.Second
	if d <= 0 {
		d = time.Hour
	}
	return s.now().Add(d - time.Minute)
}

func (s *Service) forget(channelID string) {
	s.mu.Lock()
	delete(s.tokens, channelID)
	s.mu.Unlock()
}

// token returns a user access token of the streamer, refreshed if needed.
func (s *Service) token(ctx context.Context, channelID string) (string, error) {
	if s.cfg.Simulated {
		return "simulated", nil
	}
	s.mu.Lock()
	t, ok := s.tokens[channelID]
	s.mu.Unlock()
	if ok && s.now().Before(t.expires) {
		return t.token, nil
	}
	g, ok, err := s.repo.Grant(ctx, channelID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrMissingScope
	}
	fresh, err := s.tw.RefreshToken(ctx, g.RefreshToken)
	if st := twitch.StatusOf(err); st == http.StatusBadRequest || st == http.StatusUnauthorized {
		// The streamer revoked the app or the token is invalid.
		slog.WarnContext(ctx, "block vote grant revoked", "channel", channelID, "error", err)
		if err := s.repo.DeleteGrant(ctx, channelID); err != nil {
			slog.WarnContext(ctx, "delete block vote grant failed", "channel", channelID, "error", err)
		}
		return "", ErrMissingScope
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", twitch.ErrTwitchFailed, err)
	}
	if fresh.RefreshToken != "" && fresh.RefreshToken != g.RefreshToken {
		if err := s.repo.SetRefreshToken(ctx, channelID, fresh.RefreshToken); err != nil {
			return "", err
		}
	}
	s.mu.Lock()
	s.tokens[channelID] = accessToken{token: fresh.AccessToken, expires: s.expiry(fresh)}
	s.mu.Unlock()
	return fresh.AccessToken, nil
}

// withToken runs fn with the token of the streamer and retries once with a
// fresh token if Twitch rejects it.
func (s *Service) withToken(ctx context.Context, channelID string, fn func(token string) error) error {
	for attempt := 0; ; attempt++ {
		token, err := s.token(ctx, channelID)
		if err != nil {
			return err
		}
		err = fn(token)
		if twitch.StatusOf(err) == http.StatusUnauthorized && attempt == 0 && !s.cfg.Simulated {
			s.forget(channelID)
			continue
		}
		return err
	}
}

// ------------------------------------------------------------ rounds

// Start runs a new block vote with the options the plugin rolled.
func (s *Service) Start(ctx context.Context, channelID string, options []Option, duration time.Duration) (Round, error) {
	c, err := s.channels.Get(ctx, channelID)
	if err != nil {
		return Round{}, err
	}
	if !c.Accepting() {
		return Round{}, ErrChannelOffline
	}
	switch st, err := s.Status(ctx, channelID); {
	case err != nil:
		return Round{}, err
	case st == StatusUnavailable:
		return Round{}, ErrUnavailable
	case st == StatusMissingScope:
		return Round{}, ErrMissingScope
	case st == StatusNotAffiliate:
		return Round{}, ErrNotAffiliate
	}

	unlock := s.lock(channelID)
	defer unlock()

	prev, ok, err := s.repo.LatestRound(ctx, channelID)
	if err != nil {
		return Round{}, err
	}
	if ok && prev.State == StateRunning {
		if prev, err = s.sync(ctx, prev, true); err != nil {
			return Round{}, err
		}
		if prev.State == StateRunning {
			return Round{}, ErrRoundRunning
		}
	}

	var poll twitch.Poll
	err = s.withToken(ctx, channelID, func(token string) error {
		var err error
		poll, err = s.tw.CreatePoll(ctx, token, channelID, "Which block comes next?", ChoiceTitles(options), int(duration/time.Second))
		return err
	})
	if err != nil {
		s.rec.BlockVote("create_failed")
		return Round{}, pollError(err)
	}

	now := s.now().UTC().Truncate(time.Millisecond)
	rd := Round{
		ChannelID: channelID, PollID: poll.ID, Options: options, Votes: make([]int64, len(options)),
		State: StateRunning, CreatedAt: now, EndsAt: now.Add(duration),
	}
	if rd.ID, err = s.repo.CreateRound(ctx, rd); err != nil {
		return Round{}, err
	}
	s.rec.BlockVote("started")
	if c.Bot.Enabled {
		s.announcer.Announce(channelID, startMessage(rd, duration), 0)
	}
	return rd, nil
}

// Current returns the latest round of a channel. A running round is synced
// with its Twitch poll first.
func (s *Service) Current(ctx context.Context, channelID string) (Round, bool, error) {
	unlock := s.lock(channelID)
	defer unlock()
	rd, ok, err := s.repo.LatestRound(ctx, channelID)
	if err != nil || !ok {
		return rd, ok, err
	}
	if rd.State == StateRunning {
		rd, err = s.sync(ctx, rd, false)
	}
	return rd, true, err
}

// Cancel ends the running round without a winner and removes the poll.
func (s *Service) Cancel(ctx context.Context, channelID string) error {
	unlock := s.lock(channelID)
	defer unlock()
	rd, ok, err := s.repo.LatestRound(ctx, channelID)
	if err != nil {
		return err
	}
	if !ok || rd.State != StateRunning {
		return ErrNoRound
	}
	err = s.withToken(ctx, channelID, func(token string) error {
		_, err := s.tw.EndPoll(ctx, token, channelID, rd.PollID, twitch.PollArchived)
		return err
	})
	if err != nil {
		// The poll may already be over, the round is cancelled anyway.
		slog.WarnContext(ctx, "end poll failed", "channel", channelID, "poll", rd.PollID, "error", err)
	}
	if _, err := s.repo.EndRound(ctx, rd.ID, StateCancelled, rd.Votes, nil, s.now()); err != nil {
		return err
	}
	s.rec.BlockVote(StateCancelled)
	s.dropSync(rd.ID)
	return nil
}

// Sweep finishes rounds whose time is up, so the winner is announced even
// when the plugin stopped asking.
func (s *Service) Sweep(ctx context.Context) error {
	rounds, err := s.repo.RunningRounds(ctx)
	if err != nil {
		return err
	}
	for _, rd := range rounds {
		if s.now().Before(rd.EndsAt.Add(endGrace)) {
			continue
		}
		if _, _, err := s.Current(ctx, rd.ChannelID); err != nil {
			slog.WarnContext(ctx, "block vote sweep failed", "channel", rd.ChannelID, "round", rd.ID, "error", err)
		}
	}
	return nil
}

func (s *Service) dropSync(id int64) {
	s.mu.Lock()
	delete(s.lastSync, id)
	s.mu.Unlock()
}

// sync reads the poll and ends the round when the poll is over. Callers
// hold the channel lock.
func (s *Service) sync(ctx context.Context, rd Round, force bool) (Round, error) {
	now := s.now()
	s.mu.Lock()
	last := s.lastSync[rd.ID]
	if !force && now.Sub(last) < syncEvery {
		s.mu.Unlock()
		return rd, nil
	}
	s.lastSync[rd.ID] = now
	s.mu.Unlock()

	var poll twitch.Poll
	err := s.withToken(ctx, rd.ChannelID, func(token string) error {
		var err error
		poll, err = s.tw.GetPoll(ctx, token, rd.ChannelID, rd.PollID)
		return err
	})
	if err != nil {
		if now.After(rd.EndsAt.Add(giveUpAfter)) {
			slog.WarnContext(ctx, "block vote poll unreadable, cancelling", "channel", rd.ChannelID, "round", rd.ID, "error", err)
			return s.end(ctx, rd, StateCancelled, rd.Votes, nil)
		}
		// Keep the last known state, the plugin asks again.
		slog.WarnContext(ctx, "read poll failed", "channel", rd.ChannelID, "round", rd.ID, "error", err)
		return rd, nil
	}

	votes := pollVotes(poll, len(rd.Options))
	switch poll.Status {
	case twitch.PollActive:
		if !slices.Equal(votes, rd.Votes) {
			if err := s.repo.SetVotes(ctx, rd.ID, votes); err != nil {
				return rd, err
			}
			rd.Votes = votes
		}
		return rd, nil
	case twitch.PollCompleted, twitch.PollTerminated:
		w := PickWinner(votes, s.rand)
		return s.end(ctx, rd, StateFinished, votes, &w)
	default: // archived, moderated, invalid: the poll is gone
		return s.end(ctx, rd, StateCancelled, votes, nil)
	}
}

func (s *Service) end(ctx context.Context, rd Round, state string, votes []int64, winner *int) (Round, error) {
	ended, err := s.repo.EndRound(ctx, rd.ID, state, votes, winner, s.now())
	if err != nil {
		return rd, err
	}
	s.dropSync(rd.ID)
	at := s.now().UTC()
	rd.State, rd.Votes, rd.Winner, rd.EndedAt = state, votes, winner, &at
	if !ended {
		return rd, nil
	}
	s.rec.BlockVote(state)
	if state == StateFinished {
		if c, err := s.channels.Get(ctx, rd.ChannelID); err == nil && c.Bot.Enabled {
			s.announcer.Announce(rd.ChannelID, resultMessage(rd), 0)
		}
	}
	return rd, nil
}

// pollVotes maps the poll choices (in creation order) to the options.
func pollVotes(p twitch.Poll, n int) []int64 {
	votes := make([]int64, n)
	for i := range min(n, len(p.Choices)) {
		votes[i] = p.Choices[i].Votes
	}
	return votes
}

// PickWinner returns the option with the most votes. Ties, and a poll
// nobody voted in, are decided at random.
func PickWinner(votes []int64, rnd func(n int) int) int {
	best := slices.Max(votes)
	var top []int
	for i, v := range votes {
		if v == best {
			top = append(top, i)
		}
	}
	return top[rnd(len(top))]
}

// ChoiceTitles builds the poll answers: "1 Name", cut to the Twitch limit.
func ChoiceTitles(options []Option) []string {
	out := make([]string, len(options))
	for i, o := range options {
		t := fmt.Sprintf("%d %s", i+1, o.Name)
		if utf8.RuneCountInString(t) > twitch.PollMaxChoiceTitle {
			t = string([]rune(t)[:twitch.PollMaxChoiceTitle-1]) + "…"
		}
		out[i] = t
	}
	return out
}

func startMessage(rd Round, d time.Duration) string {
	parts := make([]string, len(rd.Options))
	for i, o := range rd.Options {
		parts[i] = fmt.Sprintf("%d) %s", i+1, o.Name)
	}
	return fmt.Sprintf("Block vote! Which block comes next? Vote in the poll (%ds): %s", int(d/time.Second), strings.Join(parts, " "))
}

func resultMessage(rd Round) string {
	w := rd.Options[*rd.Winner]
	total := rd.TotalVotes()
	if total == 0 {
		return "Nobody voted, the dice picked the next block: " + w.Name
	}
	return fmt.Sprintf("Chat picked the next block: %s (%d of %d votes)", w.Name, rd.Votes[*rd.Winner], total)
}

// pollError maps Twitch errors of the poll creation to API errors.
func pollError(err error) error {
	var apiErr *twitch.APIError
	if !errors.As(err, &apiErr) {
		return err
	}
	switch apiErr.Status {
	case http.StatusForbidden, http.StatusUnauthorized:
		return fmt.Errorf("%w: %w", ErrPollsForbidden, err)
	case http.StatusBadRequest, http.StatusConflict:
		return fmt.Errorf("%w: %w", ErrTwitchRejected, err)
	default:
		return fmt.Errorf("%w: %w", twitch.ErrTwitchFailed, err)
	}
}
