package billing

import "testing"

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
