package blockvote

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SoWieMarkus/wheelgpt/internal/channel"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/secretbox"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/store/storetest"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/twitch"
)

const chID = "100"

// fakeTwitch is a scriptable Twitch poll API.
type fakeTwitch struct {
	mu         sync.Mutex
	poll       twitch.Poll
	created    []string
	ended      []string
	refreshes  int
	refreshErr error
	// unauthorizedOnce makes the next poll call fail with 401.
	unauthorizedOnce bool
	tokensSeen       []string
}

func (f *fakeTwitch) RefreshToken(context.Context, string) (twitch.UserToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refreshes++
	if f.refreshErr != nil {
		return twitch.UserToken{}, f.refreshErr
	}
	return twitch.UserToken{AccessToken: "access-" + string(rune('0'+f.refreshes)), RefreshToken: "refresh-2", ExpiresIn: 3600}, nil
}

func (f *fakeTwitch) RevokeToken(context.Context, string) {}

func (f *fakeTwitch) check(token string) error {
	f.tokensSeen = append(f.tokensSeen, token)
	if f.unauthorizedOnce {
		f.unauthorizedOnce = false
		return &twitch.APIError{Endpoint: "polls", Status: http.StatusUnauthorized}
	}
	return nil
}

func (f *fakeTwitch) CreatePoll(_ context.Context, token, _, title string, choices []string, _ int) (twitch.Poll, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(token); err != nil {
		return twitch.Poll{}, err
	}
	f.created = choices
	f.poll = twitch.Poll{ID: "poll-1", Title: title, Status: twitch.PollActive}
	for _, c := range choices {
		f.poll.Choices = append(f.poll.Choices, twitch.PollChoice{Title: c})
	}
	return f.poll, nil
}

func (f *fakeTwitch) GetPoll(_ context.Context, token, _, _ string) (twitch.Poll, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(token); err != nil {
		return twitch.Poll{}, err
	}
	return f.poll, nil
}

func (f *fakeTwitch) EndPoll(_ context.Context, token, _, id, status string) (twitch.Poll, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(token); err != nil {
		return twitch.Poll{}, err
	}
	f.ended = append(f.ended, id+":"+status)
	f.poll.Status = status
	return f.poll, nil
}

func (f *fakeTwitch) set(status string, votes ...int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.poll.Status = status
	for i, v := range votes {
		f.poll.Choices[i].Votes = v
	}
}

type fakeChannels struct{ live bool }

func (f *fakeChannels) Get(_ context.Context, id string) (channel.Channel, error) {
	return channel.Channel{ID: id, Login: "streamer", IsLive: f.live, Bot: channel.Bot{Enabled: true}}, nil
}

type chat struct {
	mu   sync.Mutex
	sent []string
}

func (c *chat) Announce(_, text string, _ time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent = append(c.sent, text)
}

func (c *chat) messages() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.sent...)
}

type noRecorder struct{}

func (noRecorder) BlockVote(string) {}

type env struct {
	svc   *Service
	tw    *fakeTwitch
	chans *fakeChannels
	chat  *chat
	repo  *SQLRepository
	now   time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st := storetest.New(t)
	storetest.Channel(t, st, chID, "streamer")
	box, err := secretbox.New("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{tw: &fakeTwitch{}, chans: &fakeChannels{live: true}, chat: &chat{}, repo: NewRepository(st, box)}
	e.now = time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
	e.svc = NewService(e.repo, e.tw, e.chans, e.chat, noRecorder{}, Config{})
	e.svc.now = func() time.Time { return e.now }
	e.svc.rand = func(int) int { return 0 }
	return e
}

func (e *env) grant(t *testing.T, broadcasterType string) {
	t.Helper()
	tok := twitch.UserToken{AccessToken: "access-0", RefreshToken: "refresh-1", ExpiresIn: 3600, Scopes: []string{"channel:bot", PollScope}}
	if err := e.svc.SaveGrant(t.Context(), chID, tok, broadcasterType); err != nil {
		t.Fatal(err)
	}
}

func (e *env) advance(d time.Duration) { e.now = e.now.Add(d) }

var opts = []Option{{ID: "RoadTechStraight", Name: "RoadTechStraight"}, {ID: "PlatformTechLoopStart", Name: "PlatformTechLoopStart"}, {ID: "Gate", Name: "Gate"}}

func TestStatus(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	if st, _ := e.svc.Status(ctx, chID); st != StatusMissingScope {
		t.Fatalf("without grant: %s", st)
	}
	if err := e.svc.SaveGrant(ctx, chID, twitch.UserToken{RefreshToken: "x", Scopes: []string{"channel:bot"}}, "affiliate"); !errors.Is(err, ErrMissingScope) {
		t.Fatalf("grant without poll scope: %v", err)
	}
	e.grant(t, "")
	if st, _ := e.svc.Status(ctx, chID); st != StatusNotAffiliate {
		t.Fatalf("no affiliate: %s", st)
	}
	e.grant(t, "affiliate")
	if st, _ := e.svc.Status(ctx, chID); st != StatusReady {
		t.Fatalf("ready: %s", st)
	}
	if err := e.svc.Disconnect(ctx, chID); err != nil {
		t.Fatal(err)
	}
	if st, _ := e.svc.Status(ctx, chID); st != StatusMissingScope {
		t.Fatalf("after disconnect: %s", st)
	}

	off := NewService(e.repo, nil, e.chans, e.chat, noRecorder{}, Config{})
	if st, _ := off.Status(ctx, chID); st != StatusUnavailable {
		t.Fatalf("without twitch: %s", st)
	}
}

func TestStartNeedsLiveAndGrant(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); !errors.Is(err, ErrMissingScope) {
		t.Fatalf("no grant: %v", err)
	}
	e.grant(t, "affiliate")
	e.chans.live = false
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); !errors.Is(err, ErrChannelOffline) {
		t.Fatalf("offline: %v", err)
	}
}

func TestRoundFinishes(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "partner")

	rd, err := e.svc.Start(ctx, chID, opts, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if rd.State != StateRunning || !rd.EndsAt.Equal(e.now.Add(time.Minute)) {
		t.Fatalf("round = %+v", rd)
	}
	if got := strings.Join(e.tw.created, "|"); got != "1 RoadTechStraight|2 PlatformTechLoopStart|3 Gate" {
		t.Fatalf("choices = %s", got)
	}
	if msgs := e.chat.messages(); len(msgs) != 1 || !strings.Contains(msgs[0], "1) RoadTechStraight") {
		t.Fatalf("start message = %v", msgs)
	}
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); !errors.Is(err, ErrRoundRunning) {
		t.Fatalf("second start: %v", err)
	}

	// Votes come in.
	e.tw.set(twitch.PollActive, 1, 4, 2)
	e.advance(5 * time.Second)
	rd, _, err = e.svc.Current(ctx, chID)
	if err != nil || rd.TotalVotes() != 7 || rd.State != StateRunning {
		t.Fatalf("current = %+v, %v", rd, err)
	}

	// The poll ends.
	e.tw.set(twitch.PollCompleted, 1, 5, 2)
	e.advance(time.Minute)
	rd, _, err = e.svc.Current(ctx, chID)
	if err != nil || rd.State != StateFinished || rd.Winner == nil || *rd.Winner != 1 {
		t.Fatalf("finished = %+v, %v", rd, err)
	}
	msgs := e.chat.messages()
	if len(msgs) != 2 || msgs[1] != "Chat picked the next block: PlatformTechLoopStart (5 of 8 votes)" {
		t.Fatalf("messages = %v", msgs)
	}

	// Asking again neither changes nor announces anything.
	e.advance(5 * time.Second)
	rd, _, _ = e.svc.Current(ctx, chID)
	if rd.State != StateFinished || len(e.chat.messages()) != 2 {
		t.Fatalf("after finish: %+v %v", rd, e.chat.messages())
	}

	// A new vote can start now.
	if _, err := e.svc.Start(ctx, chID, opts[:2], time.Minute); err != nil {
		t.Fatalf("next start: %v", err)
	}
}

func TestSyncIsThrottled(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); err != nil {
		t.Fatal(err)
	}
	e.advance(3 * time.Second)
	e.tw.set(twitch.PollActive, 1, 0, 0)
	rd, _, _ := e.svc.Current(ctx, chID)
	e.tw.set(twitch.PollActive, 9, 0, 0)
	e.advance(time.Second)
	rd2, _, _ := e.svc.Current(ctx, chID)
	if rd.TotalVotes() != 1 || rd2.TotalVotes() != 1 {
		t.Fatalf("throttle: %d %d", rd.TotalVotes(), rd2.TotalVotes())
	}
}

func TestCancel(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	if err := e.svc.Cancel(ctx, chID); !errors.Is(err, ErrNoRound) {
		t.Fatalf("cancel without round: %v", err)
	}
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Cancel(ctx, chID); err != nil {
		t.Fatal(err)
	}
	if len(e.tw.ended) != 1 || e.tw.ended[0] != "poll-1:"+twitch.PollArchived {
		t.Fatalf("ended = %v", e.tw.ended)
	}
	rd, _, _ := e.svc.Current(ctx, chID)
	if rd.State != StateCancelled || rd.Winner != nil {
		t.Fatalf("round = %+v", rd)
	}
	if len(e.chat.messages()) != 1 {
		t.Fatalf("a cancelled vote must not announce a winner: %v", e.chat.messages())
	}
}

func TestDeletedPollCancelsRound(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); err != nil {
		t.Fatal(err)
	}
	e.tw.set(twitch.PollArchived)
	e.advance(5 * time.Second)
	rd, _, _ := e.svc.Current(ctx, chID)
	if rd.State != StateCancelled {
		t.Fatalf("state = %s", rd.State)
	}
}

func TestSweepAnnouncesWithoutPlugin(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); err != nil {
		t.Fatal(err)
	}
	e.tw.set(twitch.PollCompleted, 0, 0, 3)
	e.advance(30 * time.Second)
	if err := e.svc.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if len(e.chat.messages()) != 1 {
		t.Fatal("swept before the end")
	}
	e.advance(time.Minute)
	if err := e.svc.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if msgs := e.chat.messages(); len(msgs) != 2 || !strings.Contains(msgs[1], "Gate") {
		t.Fatalf("messages = %v", msgs)
	}
}

func TestExpiredTokenIsRefreshed(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	e.advance(2 * time.Hour) // the access token from the grant expired
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); err != nil {
		t.Fatal(err)
	}
	if e.tw.refreshes != 1 || e.tw.tokensSeen[0] != "access-1" {
		t.Fatalf("refreshes=%d tokens=%v", e.tw.refreshes, e.tw.tokensSeen)
	}
	g, _, _ := e.repo.Grant(ctx, chID)
	if g.RefreshToken != "refresh-2" {
		t.Fatalf("rotated refresh token not stored: %s", g.RefreshToken)
	}
}

func TestRejectedTokenIsRetriedOnce(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	e.tw.unauthorizedOnce = true
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); err != nil {
		t.Fatal(err)
	}
	if strings.Join(e.tw.tokensSeen, ",") != "access-0,access-1" {
		t.Fatalf("tokens = %v", e.tw.tokensSeen)
	}
}

func TestRevokedGrantIsRemoved(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.grant(t, "affiliate")
	e.advance(2 * time.Hour)
	e.tw.refreshErr = &twitch.APIError{Endpoint: "refresh_token", Status: http.StatusBadRequest, Message: "Invalid refresh token"}
	if _, err := e.svc.Start(ctx, chID, opts, time.Minute); !errors.Is(err, ErrMissingScope) {
		t.Fatalf("start: %v", err)
	}
	if st, _ := e.svc.Status(ctx, chID); st != StatusMissingScope {
		t.Fatalf("status = %s", st)
	}
}

func TestPollErrors(t *testing.T) {
	forbidden := pollError(&twitch.APIError{Status: http.StatusForbidden})
	if !errors.Is(forbidden, ErrPollsForbidden) {
		t.Fatalf("403: %v", forbidden)
	}
	if err := pollError(&twitch.APIError{Status: http.StatusBadRequest}); !errors.Is(err, ErrTwitchRejected) {
		t.Fatalf("400: %v", err)
	}
	if err := pollError(&twitch.APIError{Status: http.StatusInternalServerError}); !errors.Is(err, twitch.ErrTwitchFailed) {
		t.Fatalf("500: %v", err)
	}
}

func TestPickWinner(t *testing.T) {
	first := func(int) int { return 0 }
	last := func(n int) int { return n - 1 }
	if w := PickWinner([]int64{1, 5, 2}, first); w != 1 {
		t.Fatalf("clear winner: %d", w)
	}
	if w := PickWinner([]int64{3, 1, 3}, last); w != 2 {
		t.Fatalf("tie: %d", w)
	}
	if w := PickWinner([]int64{0, 0, 0}, last); w != 2 {
		t.Fatalf("no votes: %d", w)
	}
}

func TestChoiceTitles(t *testing.T) {
	got := ChoiceTitles([]Option{{Name: "Short"}, {Name: "AVeryLongBlockNameThatDoesNotFit"}})
	if got[0] != "1 Short" {
		t.Fatalf("short: %q", got[0])
	}
	if n := len([]rune(got[1])); n != twitch.PollMaxChoiceTitle || !strings.HasSuffix(got[1], "…") {
		t.Fatalf("long: %q (%d)", got[1], n)
	}
}
