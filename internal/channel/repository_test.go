package channel_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/SoWieMarkus/wheelgpt/internal/channel"
	"github.com/SoWieMarkus/wheelgpt/internal/platform/store/storetest"
)

func TestChatStates(t *testing.T) {
	ctx := context.Background()
	st := storetest.New(t)
	storetest.Channel(t, st, "1", "fresh")
	storetest.Channel(t, st, "2", "working")
	storetest.Channel(t, st, "3", "revoked")
	storetest.Channel(t, st, "4", "off")
	repo := channel.NewRepository(st)

	for id, status := range map[string]string{
		"2": channel.ChatEnabled,
		"3": channel.ChatNeedsAuthorization,
		"4": channel.ChatNeedsAuthorization,
	} {
		if err := repo.SetChatSubscription(ctx, id, status); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.SetBotEnabled(ctx, "4", false); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ChatStates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []channel.ChatState{
		{ID: "1", Login: "fresh", Status: channel.ChatUnknown},
		{ID: "2", Login: "working", Status: channel.ChatEnabled},
		{ID: "3", Login: "revoked", Status: channel.ChatNeedsAuthorization},
		{ID: "4", Login: "off", Status: channel.ChatDisabled},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ChatStates() = %+v, want %+v", got, want)
	}
}
