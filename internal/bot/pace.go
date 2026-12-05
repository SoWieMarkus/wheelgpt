package bot

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrChatBusy is returned for a command reply when too many replies are
// already waiting for the channel. The reply is dropped.
var ErrChatBusy = errors.New("chat busy, reply dropped")

// PrioritySender is a Sender that can send a message ahead of queued ones.
type PrioritySender interface {
	Sender
	SendPriority(ctx context.Context, broadcasterID, text string) error
}

// PacedSender spaces out the messages sent to each channel so they do not
// run into Twitch's chat rate limit: messages to one channel go out one
// after another, at least Interval apart; channels do not wait for each
// other.
//
// Send (command replies) waits in a short queue: when MaxQueued replies are
// already waiting, the new one is dropped with ErrChatBusy, so spamming
// commands cannot back chat up. SendPriority (announcements) is never
// dropped and goes before any waiting reply.
type PacedSender struct {
	inner     Sender
	interval  time.Duration
	maxQueued int
	// retry reports whether a failed send is worth one more try after
	// Interval (a rate limit drop).
	retry func(error) bool

	mu    sync.Mutex
	lanes map[string]*lane
}

type lane struct {
	priority chan job
	normal   chan job
	next     time.Time // owned by the lane's worker
}

type job struct {
	ctx  context.Context
	text string
	done chan error
}

// NewPacedSender wraps inner. retry may be nil (no retries).
func NewPacedSender(inner Sender, interval time.Duration, maxQueued int, retry func(error) bool) *PacedSender {
	if retry == nil {
		retry = func(error) bool { return false }
	}
	return &PacedSender{inner: inner, interval: interval, maxQueued: max(maxQueued, 0), retry: retry, lanes: map[string]*lane{}}
}

// lane returns the channel's queue, starting its worker on first use.
func (p *PacedSender) lane(channelID string) *lane {
	p.mu.Lock()
	defer p.mu.Unlock()
	l, ok := p.lanes[channelID]
	if !ok {
		l = &lane{priority: make(chan job), normal: make(chan job, p.maxQueued)}
		p.lanes[channelID] = l
		go p.work(channelID, l)
	}
	return l
}

// Send queues a command reply and waits until it is sent. It returns
// ErrChatBusy right away if the queue is full.
func (p *PacedSender) Send(ctx context.Context, broadcasterID, text string) error {
	l := p.lane(broadcasterID)
	j := job{ctx: ctx, text: text, done: make(chan error, 1)}
	select {
	case l.normal <- j:
	default:
		return ErrChatBusy
	}
	return wait(ctx, j)
}

// SendPriority sends text before any queued reply and waits until it is
// sent.
func (p *PacedSender) SendPriority(ctx context.Context, broadcasterID, text string) error {
	l := p.lane(broadcasterID)
	j := job{ctx: ctx, text: text, done: make(chan error, 1)}
	select {
	case l.priority <- j:
	case <-ctx.Done():
		return ctx.Err()
	}
	return wait(ctx, j)
}

func wait(ctx context.Context, j job) error {
	select {
	case err := <-j.done:
		return err
	case <-ctx.Done():
		return ctx.Err() // the worker skips the job
	}
}

// work sends the channel's messages, one per Interval. It waits for the
// next free slot before picking a job, so an announcement arriving in the
// meantime still goes first.
func (p *PacedSender) work(channelID string, l *lane) {
	for {
		sleepUntil(l.next)
		var j job
		select {
		case j = <-l.priority:
		default:
			select {
			case j = <-l.priority:
			case j = <-l.normal:
			}
		}
		j.done <- p.deliver(channelID, l, j)
	}
}

func (p *PacedSender) deliver(channelID string, l *lane, j job) error {
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			sleepUntil(l.next)
		}
		if err := j.ctx.Err(); err != nil {
			return err // the sender gave up waiting
		}
		err := p.inner.Send(j.ctx, channelID, j.text)
		l.next = time.Now().Add(p.interval)
		if err == nil || attempt > 0 || !p.retry(err) {
			return err
		}
	}
}

func sleepUntil(t time.Time) {
	if d := time.Until(t); d > 0 {
		time.Sleep(d)
	}
}
