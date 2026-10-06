package admin

import "testing"

func TestNodeValidation(t *testing.T) {
	n := Node{Name: "Moscow-1", Host: "194.33.48.228", Port: 8443, Country: "RU", Status: "active", Capacity: 100, Weight: 100, Visibility: "public"}
	if err := n.validate(); err != nil {
		t.Fatalf("valid node rejected: %v", err)
	}
	n.Host = "localhost"
	if err := n.validate(); err == nil {
		t.Fatal("hostname must not pass IP validation")
	}
}

func TestMetricsValidation(t *testing.T) {
	if err := (NodeMetrics{CPUPercent: 50, MemoryPercent: 60, DiskPercent: 70}).validate(); err != nil {
		t.Fatalf("valid metrics rejected: %v", err)
	}
	if err := (NodeMetrics{CPUPercent: 101}).validate(); err == nil {
		t.Fatal("out-of-range CPU accepted")
	}
}
