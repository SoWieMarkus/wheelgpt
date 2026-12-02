package metrics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestChatCollector(t *testing.T) {
	c := newChatCollector(func(context.Context) ([]ChatState, error) {
		return []ChatState{
			{ID: "1", Login: "a", Status: "enabled", Live: true},
			{ID: "2", Login: "b", Status: "enabled"},
			{ID: "3", Login: "c", Status: "needs_authorization"},
			{ID: "4", Login: "d", Status: "disabled"},
		}, nil
	})
	want := `
# HELP wheelgpt_channel_live 1 if the channel is live on Twitch, 0 if it is offline.
# TYPE wheelgpt_channel_live gauge
wheelgpt_channel_live{channel_id="1",login="a"} 1
wheelgpt_channel_live{channel_id="2",login="b"} 0
wheelgpt_channel_live{channel_id="3",login="c"} 0
wheelgpt_channel_live{channel_id="4",login="d"} 0
# HELP wheelgpt_channel_needs_authorization 1 for every channel whose streamer has to authorize the bot again to get chat commands working.
# TYPE wheelgpt_channel_needs_authorization gauge
wheelgpt_channel_needs_authorization{channel_id="3",login="c"} 1
# HELP wheelgpt_channels_chat_subscription Channels by chat subscription status (enabled, needs_authorization, unknown, disabled).
# TYPE wheelgpt_channels_chat_subscription gauge
wheelgpt_channels_chat_subscription{status="disabled"} 1
wheelgpt_channels_chat_subscription{status="enabled"} 2
wheelgpt_channels_chat_subscription{status="needs_authorization"} 1
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want)); err != nil {
		t.Error(err)
	}
}

func TestChatCollectorError(t *testing.T) {
	c := newChatCollector(func(context.Context) ([]ChatState, error) {
		return nil, errors.New("db down")
	})
	if _, err := testutil.CollectAndLint(c); err == nil {
		// CollectAndLint gathers, so an invalid metric must surface as error.
		t.Error("expected collect error")
	}
}

func TestWatchChatStatesExposesMetrics(t *testing.T) {
	m := New("test", nil)
	m.WatchChatStates(func(context.Context) ([]ChatState, error) {
		return []ChatState{{ID: "7", Login: "x", Status: "needs_authorization"}}, nil
	})
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	if want := `wheelgpt_channel_needs_authorization{channel_id="7",login="x"} 1`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("metrics output misses %q", want)
	}
}

func TestTwitchFailureRecordsChannel(t *testing.T) {
	m := New("test", nil)
	m.TwitchFailure("users", "")
	m.TwitchFailure("chat/messages", "42")
	if n := testutil.CollectAndCount(m.channelFailure); n != 1 {
		t.Fatalf("channel failure series = %d, want 1", n)
	}
	if v := testutil.ToFloat64(m.channelFailure.WithLabelValues("42")); v <= 0 {
		t.Errorf("last failure timestamp = %v, want > 0", v)
	}
}
