package billing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDecimalToCents(t *testing.T) {
	tests := map[string]int64{
		"0":      0,
		"2.00":   200,
		"299.90": 29990,
		"10.5":   1050,
	}
	for value, want := range tests {
		got, err := decimalToCents(value)
		if err != nil {
			t.Fatalf("decimalToCents(%q): %v", value, err)
		}
		if got != want {
			t.Fatalf("decimalToCents(%q) = %d, want %d", value, got, want)
		}
	}
}

func TestDecimalToCentsRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"", "-1.00", "1.001", "abc"} {
		if _, err := decimalToCents(value); err == nil {
			t.Fatalf("expected %q to be rejected", value)
		}
	}
}

func TestVerifyYooKassaPayment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payments/payment-1" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"payment-1","status":"succeeded","paid":true,"amount":{"value":"599.00","currency":"RUB"},"metadata":{"user_id":"user-1","plan_code":"pro"}}`))
	}))
	defer server.Close()

	client := NewYooKassaClient("shop", "secret", server.URL, time.Second)
	result, err := (&Service{}).VerifyYooKassaPayment(context.Background(), "payment-1", client)
	if err != nil {
		t.Fatalf("VerifyYooKassaPayment: %v", err)
	}
	if !result.Paid || result.Status != "succeeded" || result.Amount != "599.00" || result.Currency != "RUB" {
		t.Fatalf("unexpected verification: %+v", result)
	}
}
