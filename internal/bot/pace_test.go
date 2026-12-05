package bot_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/SoWieMarkus/wheelgpt/internal/bot"
)

var errLimited = errors.New("rate limited")

type timedSender struct {
	mu    sync.Mutex
	at    map[string][]time.Time
	fails int // fail this many sends with errLimited first
	err   error
}

func (s *timedSender) Send(_ context.Context, ch, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.at == nil {
		s.at = map[string][]time.Time{}
	}
	s.at[ch] = append(s.at[ch], time.Now())
	if s.fails > 0 {
		s.fails--
		return errLimited
	}
	return s.err
}

func isLimited(err error) bool { return errors.Is(err, errLimited) }

const interval = 50 * time.Millisecond

func TestPacedSenderSpacesSameChannel(t *testing.T) {
	inner := &timedSender{}
	p := bot.NewPacedSender(inner, interval, isLimited)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { _ = p.Send(context.Background(), "a", "x") })
	}
	wg.Go(func() { _ = p.Send(context.Background(), "b", "x") })
	wg.Wait()
	a := inner.at["a"]
	if len(a) != 3 {
		t.Fatalf("sent %d to a, want 3", len(a))
	}
	for i := 1; i < len(a); i++ {
		if gap := a[i].Sub(a[i-1]); gap < interval {
			t.Errorf("gap %d = %v, want >= %v", i, gap, interval)
		}
	}
	if b := inner.at["b"]; len(b) != 1 || b[0].Sub(a[0]) > interval/2 {
		t.Errorf("channel b waited for channel a")
	}
}

func TestPacedSenderRetriesRateLimitOnce(t *testing.T) {
	inner := &timedSender{fails: 1}
	p := bot.NewPacedSender(inner, interval, isLimited)
	if err := p.Send(context.Background(), "a", "x"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got := len(inner.at["a"]); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}

	inner = &timedSender{fails: 5}
	p = bot.NewPacedSender(inner, interval, isLimited)
	if err := p.Send(context.Background(), "a", "x"); !errors.Is(err, errLimited) {
		t.Errorf("err = %v, want rate limit", err)
	}
	if got := len(inner.at["a"]); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestPacedSenderNoRetryOnOtherErrors(t *testing.T) {
	boom := errors.New("boom")
	inner := &timedSender{err: boom}
	p := bot.NewPacedSender(inner, interval, isLimited)
	if err := p.Send(context.Background(), "a", "x"); !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
	if got := len(inner.at["a"]); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}

func TestPacedSenderCancelWhileWaiting(t *testing.T) {
	inner := &timedSender{}
	p := bot.NewPacedSender(inner, time.Hour, isLimited)
	_ = p.Send(context.Background(), "a", "x")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := p.Send(ctx, "a", "y"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want deadline exceeded", err)
	}
	if got := len(inner.at["a"]); got != 1 {
		t.Errorf("sent %d, want 1", got)
	}
}
