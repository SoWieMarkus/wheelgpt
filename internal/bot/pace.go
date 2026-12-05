package bot

import (
	"context"
	"sync"
	"time"
)

// PacedSender spaces out the messages sent to each channel so that a
// command reply and an announcement sent right after each other do not run
// into Twitch's chat rate limit. Messages to one channel are sent one after
// another, at least Interval apart; channels do not wait for each other.
type PacedSender struct {
	inner    Sender
	interval time.Duration
	// retry reports whether a failed send is worth one more try after
	// Interval (a rate limit drop).
	retry func(error) bool
	now   func() time.Time

	mu    sync.Mutex
	lanes map[string]*lane
}

type lane struct {
	mu   sync.Mutex
	next time.Time
}

// NewPacedSender wraps inner. retry may be nil (no retries).
func NewPacedSender(inner Sender, interval time.Duration, retry func(error) bool) *PacedSender {
	if retry == nil {
		retry = func(error) bool { return false }
	}
	return &PacedSender{inner: inner, interval: interval, retry: retry, now: time.Now, lanes: map[string]*lane{}}
}

func (p *PacedSender) lane(channelID string) *lane {
	p.mu.Lock()
	defer p.mu.Unlock()
	l, ok := p.lanes[channelID]
	if !ok {
		l = &lane{}
		p.lanes[channelID] = l
	}
	return l
}

// Send waits for the channel's turn and sends text, retrying once if the
// message was rate limited.
func (p *PacedSender) Send(ctx context.Context, broadcasterID, text string) error {
	l := p.lane(broadcasterID)
	l.mu.Lock()
	defer l.mu.Unlock()
	for attempt := 0; ; attempt++ {
		if err := p.wait(ctx, l.next); err != nil {
			return err
		}
		err := p.inner.Send(ctx, broadcasterID, text)
		l.next = p.now().Add(p.interval)
		if err == nil || attempt > 0 || !p.retry(err) {
			return err
		}
	}
}

func (p *PacedSender) wait(ctx context.Context, until time.Time) error {
	d := until.Sub(p.now())
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
