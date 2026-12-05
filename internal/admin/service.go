package admin

import (
	"context"
	"log/slog"

	"github.com/SoWieMarkus/wheelgpt/internal/channel"
)

// Channels is the part of the channel service admins use.
type Channels interface {
	Get(ctx context.Context, id string) (channel.Channel, error)
	Delete(ctx context.Context, id string) error
}

type Service struct {
	repo     Repository
	channels Channels
	stream   channel.Stream
}

func NewService(repo Repository, channels Channels, stream channel.Stream) *Service {
	return &Service{repo: repo, channels: channels, stream: stream}
}

// List returns all channels matching query, live ones first.
func (s *Service) List(ctx context.Context, query string, limit, offset int64) ([]Channel, int64, error) {
	return s.repo.List(ctx, query, limit, offset)
}

// SetLive switches a channel live or offline like the Twitch stream events
// do: going offline clears map, room and open guesses. The next real event
// from Twitch, or the live check at startup, overrides it.
func (s *Service) SetLive(ctx context.Context, adminID, id string, live bool) error {
	if _, err := s.channels.Get(ctx, id); err != nil {
		return err
	}
	var err error
	if live {
		err = s.stream.StreamOnline(ctx, id)
	} else {
		err = s.stream.StreamOffline(ctx, id)
	}
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "admin action", "admin", adminID, "action", "set_live", "channel", id, "live", live)
	return nil
}

// Delete removes the bot from a channel and deletes all its data. Admins
// delete their own channel on the dashboard, which also ends the session.
func (s *Service) Delete(ctx context.Context, adminID, id string) error {
	if id == adminID {
		return ErrOwnChannel
	}
	c, err := s.channels.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.channels.Delete(ctx, id); err != nil {
		return err
	}
	slog.InfoContext(ctx, "admin action", "admin", adminID, "action", "delete", "channel", id, "login", c.Login)
	return nil
}
