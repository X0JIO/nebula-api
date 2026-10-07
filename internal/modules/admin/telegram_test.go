package admin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type failingRoundTripper struct{}

func (failingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("request contained a secret URL")
}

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

func TestTelegramClientDoesNotExposeTokenInNetworkErrors(t *testing.T) {
	client := NewTelegramClient("secret-token", "42", "https://example.invalid", time.Second)
	client.client.Transport = failingRoundTripper{}
	err := client.Send(context.Background(), "test")
	if err == nil {
		t.Fatal("network failure was not returned")
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatal("token leaked in error")
	}
}

func TestFormatAlertEscapesUserControlledValues(t *testing.T) {
	text := formatAlert(notificationPayload{Event: "incident", Severity: "critical", NodeName: "<node>", Kind: "offline", Message: "bad & down"})
	if strings.Contains(text, "<node>") || !strings.Contains(text, "&lt;node&gt;") {
		t.Fatalf("unsafe formatted alert: %s", text)
	}
}

func TestTelegramClientSendsAlertToUniqueChats(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	client := NewTelegramClient("token", "42, 43,42", server.URL, time.Second)
	if err := client.SendAlert(context.Background(), notificationPayload{Message: "test"}); err != nil {
		t.Fatalf("SendAlert: %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

func TestTelegramClientAddsChatAtRuntime(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewTelegramClient("token", "", server.URL, time.Second)
	client.AddChat(42)
	client.AddChat(42)
	if err := client.Send(context.Background(), "test"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}
