package blockvote

import (
	"context"
	"errors"
	"math/rand/v2"
	"strconv"
	"sync"
	"time"

	"github.com/SoWieMarkus/wheelgpt/internal/platform/twitch"
)

// SimulatedTwitch stands in for Twitch polls in local development: viewers
// trickle in with random votes until the poll ends. It implements Twitch.
type SimulatedTwitch struct {
	mu    sync.Mutex
	next  int
	polls map[string]*simPoll
	now   func() time.Time
}

type simPoll struct {
	poll     twitch.Poll
	started  time.Time
	ends     time.Time
	lastTick time.Time
}

func NewSimulatedTwitch() *SimulatedTwitch {
	return &SimulatedTwitch{polls: map[string]*simPoll{}, now: time.Now}
}

func (s *SimulatedTwitch) RefreshToken(context.Context, string) (twitch.UserToken, error) {
	return twitch.UserToken{AccessToken: "simulated", ExpiresIn: 3600}, nil
}

func (s *SimulatedTwitch) RevokeToken(context.Context, string) {}

func (s *SimulatedTwitch) CreatePoll(_ context.Context, _, _, title string, choices []string, durationSeconds int) (twitch.Poll, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.polls {
		if p.poll.Status == twitch.PollActive && s.now().Before(p.ends) {
			return twitch.Poll{}, &twitch.APIError{Endpoint: "polls", Status: 400, Message: "poll already active"}
		}
	}
	s.next++
	p := twitch.Poll{ID: "sim-" + strconv.Itoa(s.next), Title: title, Status: twitch.PollActive}
	for i, c := range choices {
		p.Choices = append(p.Choices, twitch.PollChoice{ID: strconv.Itoa(i), Title: c})
	}
	now := s.now()
	s.polls[p.ID] = &simPoll{poll: p, started: now, ends: now.Add(time.Duration(durationSeconds) * time.Second), lastTick: now}
	return p, nil
}

func (s *SimulatedTwitch) GetPoll(_ context.Context, _, _, pollID string) (twitch.Poll, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.polls[pollID]
	if !ok {
		return twitch.Poll{}, errors.New("simulated poll not found")
	}
	if p.poll.Status == twitch.PollActive {
		now := s.now()
		if now.After(p.ends) {
			now = p.ends
		}
		// About one new vote per second, spread at random.
		for range int(now.Sub(p.lastTick) / time.Second) {
			p.poll.Choices[rand.IntN(len(p.poll.Choices))].Votes++ //nolint:gosec // simulated viewers, not security relevant
		}
		if now.Sub(p.lastTick) >= time.Second {
			p.lastTick = now
		}
		if !s.now().Before(p.ends) {
			p.poll.Status = twitch.PollCompleted
		}
	}
	return p.poll, nil
}

func (s *SimulatedTwitch) EndPoll(_ context.Context, _, _, pollID, status string) (twitch.Poll, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.polls[pollID]
	if !ok {
		return twitch.Poll{}, errors.New("simulated poll not found")
	}
	p.poll.Status = status
	return p.poll, nil
}
