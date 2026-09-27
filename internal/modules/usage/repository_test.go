package usage

import "testing"

func TestCounterDelta(t *testing.T) {
	tests := []struct {
		name     string
		previous int64
		current  int64
		want     int64
	}{
		{name: "increase", previous: 100, current: 160, want: 60},
		{name: "unchanged", previous: 100, current: 100, want: 0},
		{name: "counter reset", previous: 100, current: 25, want: 25},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := counterDelta(test.previous, test.current); got != test.want {
				t.Fatalf("counterDelta(%d, %d) = %d, want %d", test.previous, test.current, got, test.want)
			}
		})
	}
}
