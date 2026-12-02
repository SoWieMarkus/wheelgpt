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
