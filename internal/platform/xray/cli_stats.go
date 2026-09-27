package xray

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type CLIStatsService struct {
	binaryPath string
	server     string
}

func NewCLIStatsService(binaryPath, server string) *CLIStatsService {
	if server == "" {
		server = "127.0.0.1:10085"
	}
	return &CLIStatsService{binaryPath: binaryPath, server: server}
}

func (s *CLIStatsService) Stats(ctx context.Context, uuid string) (*UserStats, error) {
	pattern := "user>>>" + uuid + ">>>traffic>>>"
	cmd := exec.CommandContext(
		ctx,
		s.binaryPath,
		"api",
		"statsquery",
		"--server="+s.server,
		"--pattern="+pattern,
		"--reset=false",
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("query Xray stats: %w", err)
	}

	return parseStatsQuery(output, uuid)
}

func parseStatsQuery(data []byte, uuid string) (*UserStats, error) {
	var response struct {
		Stat []struct {
			Name  string          `json:"name"`
			Value json.RawMessage `json:"value"`
		} `json:"stat"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode Xray stats: %w", err)
	}

	stats := &UserStats{}
	prefix := "user>>>" + uuid + ">>>traffic>>>"
	for _, item := range response.Stat {
		if !strings.HasPrefix(item.Name, prefix) {
			continue
		}
		value, err := parseStatsValue(item.Value)
		if err != nil {
			return nil, fmt.Errorf("decode Xray stat %q: %w", item.Name, err)
		}
		switch strings.TrimPrefix(item.Name, prefix) {
		case "uplink":
			stats.Upload = value
		case "downlink":
			stats.Download = value
		}
	}
	stats.Total = stats.Traffic()
	return stats, nil
}

func parseStatsValue(raw json.RawMessage) (int64, error) {
	var number int64
	if err := json.Unmarshal(raw, &number); err == nil {
		return number, nil
	}

	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return 0, err
	}
	return strconv.ParseInt(text, 10, 64)
}
