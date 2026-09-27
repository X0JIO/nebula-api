package config

import (
	"encoding/json"
	"testing"

	"github.com/X0JIO/nebula-api/internal/platform/xray/reality"
)

func TestGenerateConfig(t *testing.T) {

	credentials, err := reality.Generate()

	if err != nil {
		t.Fatal(err)
	}

	generator := NewGenerator(credentials)

	client := generator.GenerateClient()

	data, err := generator.GenerateConfig(client)

	if err != nil {
		t.Fatal(err)
	}

	var result map[string]any

	dataBytes := data

	if err := json.Unmarshal(
		dataBytes,
		&result,
	); err != nil {
		t.Fatal(err)
	}

	if result["inbounds"] == nil {
		t.Fatal("missing inbounds")
	}

	if result["stats"] == nil {
		t.Fatal("missing stats")
	}
	if result["api"] == nil {
		t.Fatal("missing local Xray API")
	}

	policy, ok := result["policy"].(map[string]any)
	if !ok {
		t.Fatal("missing policy")
	}

	levels, ok := policy["levels"].(map[string]any)
	if !ok {
		t.Fatal("missing policy levels")
	}

	level0, ok := levels["0"].(map[string]any)
	if !ok {
		t.Fatal("missing default policy level")
	}

	if level0["statsUserUplink"] != true || level0["statsUserDownlink"] != true {
		t.Fatal("missing user traffic stats policy")
	}

	inbounds := result["inbounds"].([]any)
	if len(inbounds) != 2 {
		t.Fatalf("expected API and VPN inbounds, got %d", len(inbounds))
	}
	apiInbound := inbounds[0].(map[string]any)
	if apiInbound["listen"] != "127.0.0.1" || apiInbound["protocol"] != "dokodemo-door" {
		t.Fatal("Xray API inbound must be local-only")
	}

	inbound := inbounds[1].(map[string]any)
	settings := inbound["settings"].(map[string]any)
	clients := settings["clients"].([]any)
	xrayClient := clients[0].(map[string]any)

	if xrayClient["flow"] != "xtls-rprx-vision" {
		t.Fatal("missing vless vision flow")
	}

}
