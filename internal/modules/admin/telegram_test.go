package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTelegramClientSend(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewTelegramClient("token", "42", server.URL, time.Second)
	if err := client.Send(context.Background(), "test"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if !called {
		t.Fatal("Telegram API was not called")
	}
}

func TestTelegramClientRequiresCredentials(t *testing.T) {
	client := NewTelegramClient("", "", "", time.Second)
	if err := client.Send(context.Background(), "test"); err == nil {
		t.Fatal("missing credentials accepted")
	}
}
