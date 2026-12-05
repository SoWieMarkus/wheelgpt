package twitch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestBroadcasterOf(t *testing.T) {
	tests := []struct {
		name  string
		query url.Values
		body  any
		want  string
	}{
		{"query", url.Values{"broadcaster_id": {"1"}}, nil, "1"},
		{"string body", nil, map[string]string{"broadcaster_id": "2"}, "2"},
		{"any body", nil, map[string]any{"broadcaster_id": "3"}, "3"},
		{"subscription", nil, map[string]any{"condition": map[string]string{"broadcaster_user_id": "4"}}, "4"},
		{"none", url.Values{"id": {"5"}}, nil, ""},
	}
	for _, tt := range tests {
		if got := broadcasterOf(tt.query, tt.body); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestOnErrorReportsChannel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_, _ = w.Write([]byte(`{"access_token":"t","expires_in":3600}`))
			return
		}
		http.Error(w, `{"message":"missing scope"}`, http.StatusForbidden)
	}))
	defer srv.Close()
	c := New("id", "secret")
	c.HelixURL = srv.URL
	c.AuthURL = srv.URL
	var endpoint, channel string
	c.OnError = func(e, ch string) { endpoint, channel = e, ch }
	if err := c.SendChatMessage(context.Background(), "99", "bot", "hi"); err == nil {
		t.Fatal("expected error")
	}
	if endpoint != "chat/messages" || channel != "99" {
		t.Errorf("OnError(%q, %q), want (chat/messages, 99)", endpoint, channel)
	}
}

func TestDroppedChatMessage(t *testing.T) {
	tests := []struct {
		code        string
		rateLimited bool
	}{
		{"msg_ratelimit", true},
		{"msg_rate_limit", true},
		{"msg_duplicate", false},
		{"automod_held", false},
	}
	for _, tt := range tests {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/token" {
				_, _ = w.Write([]byte(`{"access_token":"t","expires_in":3600}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"is_sent":false,"drop_reason":{"code":"` + tt.code + `","message":"no"}}]}`))
		}))
		c := New("id", "secret")
		c.HelixURL = srv.URL
		c.AuthURL = srv.URL
		err := c.SendChatMessage(context.Background(), "99", "bot", "hi")
		srv.Close()
		if err == nil {
			t.Fatalf("%s: expected error", tt.code)
		}
		if got := IsRateLimited(err); got != tt.rateLimited {
			t.Errorf("%s: IsRateLimited = %v, want %v", tt.code, got, tt.rateLimited)
		}
	}
}

func TestIsRateLimitedStatus(t *testing.T) {
	if !IsRateLimited(&APIError{Status: http.StatusTooManyRequests}) {
		t.Error("429 not rate limited")
	}
	if IsRateLimited(&APIError{Status: http.StatusForbidden}) {
		t.Error("403 rate limited")
	}
}
