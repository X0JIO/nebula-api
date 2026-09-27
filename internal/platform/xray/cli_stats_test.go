package xray

import "testing"

func TestParseStatsQuery(t *testing.T) {
	data := []byte(`{
        "stat": [
            {"name":"user>>>user-1>>>traffic>>>uplink","value":"1024"},
            {"name":"user>>>user-1>>>traffic>>>downlink","value":2048},
            {"name":"user>>>another>>>traffic>>>uplink","value":"99"}
        ]
    }`)

	stats, err := parseStatsQuery(data, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if stats.Upload != 1024 || stats.Download != 2048 || stats.Total != 3072 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
