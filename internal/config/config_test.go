package config

import (
	"reflect"
	"testing"
)

func TestParseChatIDs(t *testing.T) {
	got, err := parseChatIDs(" 42, 99 ,-1001234 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int64{42, 99, -1001234}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseChatIDsEmpty(t *testing.T) {
	got, err := parseChatIDs("")
	if err != nil || got != nil {
		t.Fatalf("got %v, err %v; want nil, nil", got, err)
	}
}

func TestParseChatIDsInvalid(t *testing.T) {
	if _, err := parseChatIDs("42,abc"); err == nil {
		t.Fatal("expected error for non-numeric chat id")
	}
}

func TestAllowedChat(t *testing.T) {
	c := &Config{TelegramAllowedChats: []int64{1, 2}}
	if !c.AllowedChat(2) {
		t.Error("chat 2 should be allowed")
	}
	if c.AllowedChat(3) {
		t.Error("chat 3 should not be allowed")
	}
}
