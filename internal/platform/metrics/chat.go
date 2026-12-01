package metrics

import (
	"context"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// needsAuthorization is the chat subscription status of a channel whose
// streamer has to authorize the bot again (channel.ChatNeedsAuthorization).
const needsAuthorization = "needs_authorization"

const chatStatesTimeout = 5 * time.Second

// ChatState is the chat subscription status of a channel.
type ChatState struct {
	ID     string
	Login  string
	Status string
}

// ChatStateSource lists the chat subscription status of every channel.
type ChatStateSource func(ctx context.Context) ([]ChatState, error)

// chatCollector reads the chat subscription states from the database on
// every scrape, so the gauges are always current, also right after a restart.
type chatCollector struct {
	source    ChatStateSource
	byStatus  *prometheus.Desc
	needsAuth *prometheus.Desc
}

func newChatCollector(source ChatStateSource) *chatCollector {
	return &chatCollector{
		source: source,
		byStatus: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "channels", "chat_subscription"),
			"Channels by chat subscription status (enabled, needs_authorization, unknown, disabled).",
			[]string{"status"}, nil,
		),
		needsAuth: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "channel", "needs_authorization"),
			"1 for every channel whose streamer has to authorize the bot again to get chat commands working.",
			[]string{"channel_id", "login"}, nil,
		),
	}
}

func (c *chatCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.byStatus
	ch <- c.needsAuth
}

func (c *chatCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), chatStatesTimeout)
	defer cancel()
	states, err := c.source(ctx)
	if err != nil {
		slog.WarnContext(ctx, "metrics: list chat states failed", "error", err)
		ch <- prometheus.NewInvalidMetric(c.byStatus, err)
		return
	}
	counts := map[string]int{}
	for _, s := range states {
		counts[s.Status]++
		if s.Status == needsAuthorization {
			ch <- prometheus.MustNewConstMetric(c.needsAuth, prometheus.GaugeValue, 1, s.ID, s.Login)
		}
	}
	for status, n := range counts {
		ch <- prometheus.MustNewConstMetric(c.byStatus, prometheus.GaugeValue, float64(n), status)
	}
}

// WatchChatStates exports the chat subscription states of all channels.
func (m *Metrics) WatchChatStates(source ChatStateSource) {
	m.MustRegister(newChatCollector(source))
}
