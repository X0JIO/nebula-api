package config

import (
	"encoding/json"

	"github.com/X0JIO/nebula-api/internal/platform/xray/reality"
)

type Generator struct {
	Reality    *reality.Credentials
	Port       int
	ServerName string
	Dest       string
	AccessLog  string
	ErrorLog   string
}

func (g *Generator) ConfigureLogs(accessLog, errorLog string) {
	g.AccessLog = accessLog
	g.ErrorLog = errorLog
}

func (g *Generator) GenerateConfig(
	client Client,
) ([]byte, error) {

	return g.Generate(
		[]Client{
			client,
		},
	)
}

func NewGenerator(
	credentials *reality.Credentials,
) *Generator {

	return &Generator{
		Reality:    credentials,
		Port:       443,
		ServerName: "www.cloudflare.com",
		Dest:       "www.cloudflare.com:443",
	}
}

func (g *Generator) ConfigureReality(
	privateKey string,
	shortID string,
	port int,
) {
	if privateKey != "" {
		g.Reality.PrivateKey = privateKey
	}

	if shortID != "" {
		g.Reality.ShortID = shortID
	}

	if port > 0 {
		g.Port = port
	}
}

func (g *Generator) GenerateClient() Client {

	return Client{
		ID:    g.Reality.UUID,
		Email: g.Reality.UUID + "@nebula",
	}
}

func (g *Generator) Generate(
	clients []Client,
) ([]byte, error) {

	xrayClients := make([]any, 0, len(clients))

	for _, client := range clients {

		xrayClients = append(
			xrayClients,
			map[string]any{
				"id":    client.ID,
				"email": client.Email,
				"flow":  "xtls-rprx-vision",
			},
		)
	}

	logConfig := map[string]any{"loglevel": "info"}
	if g.AccessLog != "" {
		logConfig["access"] = g.AccessLog
	}
	if g.ErrorLog != "" {
		logConfig["error"] = g.ErrorLog
	}

	cfg := map[string]any{
		"api": map[string]any{
			"tag": "api",
			"services": []string{
				"HandlerService",
				"LoggerService",
				"StatsService",
			},
		},

		"log": logConfig,

		"dns": map[string]any{
			"servers": []string{
				"1.1.1.1",
				"8.8.8.8",
			},
		},

		"stats": map[string]any{},

		"policy": map[string]any{
			"levels": map[string]any{
				"0": map[string]any{
					"statsUserUplink":   true,
					"statsUserDownlink": true,
					"statsUserOnline":   true,
				},
			},
		},

		"inbounds": []any{
			map[string]any{
				"tag":      "api",
				"listen":   "127.0.0.1",
				"port":     10085,
				"protocol": "dokodemo-door",
				"settings": map[string]any{
					"address": "127.0.0.1",
				},
			},

			map[string]any{
				"tag": "vless-reality",

				"port": g.Port,

				"listen": "0.0.0.0",

				"protocol": "vless",

				"settings": map[string]any{

					"clients": xrayClients,

					"decryption": "none",
				},

				"streamSettings": map[string]any{

					"network": "tcp",

					"security": "reality",

					"realitySettings": map[string]any{

						"show": false,

						"dest": g.Dest,

						"serverNames": []string{
							g.ServerName,
						},

						"privateKey": g.Reality.PrivateKey,

						"shortIds": []string{
							g.Reality.ShortID,
						},
					},
				},

				"sniffing": map[string]any{
					"enabled": true,
					"destOverride": []string{
						"http",
						"tls",
						"quic",
					},
					"routeOnly": false,
				},
			},
		},

		"outbounds": []any{

			map[string]any{
				"protocol": "freedom",
			},
		},

		"routing": map[string]any{
			"rules": []any{
				map[string]any{
					"type":        "field",
					"inboundTag":  []string{"api"},
					"outboundTag": "api",
				},
			},
		},
	}

	return json.MarshalIndent(
		cfg,
		"",
		"  ",
	)
}
