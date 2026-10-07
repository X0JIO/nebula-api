package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type updatesResponse struct {
	OK     bool `json:"ok"`
	Result []struct {
		Message *struct {
			Chat struct {
				ID       int64  `json:"id"`
				Username string `json:"username"`
			} `json:"chat"`
		} `json:"message"`
	} `json:"result"`
}

func main() {
	_ = godotenv.Load()
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		fatal("TELEGRAM_BOT_TOKEN is required")
	}
	base := strings.TrimRight(os.Getenv("TELEGRAM_API_URL"), "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	client := &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp4", address)
	}}}
	ctx := context.Background()
	meReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/bot"+token+"/getMe", nil)
	meResp, err := client.Do(meReq)
	if err != nil {
		fatal(safeNetworkError("getMe", err))
	}
	meResp.Body.Close()
	if meResp.StatusCode == http.StatusUnauthorized {
		fatal("Telegram getMe returned HTTP 401: token is invalid or revoked")
	}
	if meResp.StatusCode/100 != 2 {
		fatal(fmt.Sprintf("Telegram getMe returned HTTP %d", meResp.StatusCode))
	}
	fmt.Println("Telegram token is valid; requesting recent updates...")
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/bot"+token+"/getUpdates", nil)
	resp, err := client.Do(req)
	if err != nil {
		fatal(safeNetworkError("getUpdates", err))
	}
	defer resp.Body.Close()
	var updates updatesResponse
	if json.NewDecoder(resp.Body).Decode(&updates) != nil || !updates.OK {
		fatal(fmt.Sprintf("Telegram HTTP %d: token invalid or API unavailable", resp.StatusCode))
	}
	chatID := strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID"))
	if chatID == "" {
		for i := len(updates.Result) - 1; i >= 0; i-- {
			if updates.Result[i].Message != nil {
				chatID = fmt.Sprint(updates.Result[i].Message.Chat.ID)
				break
			}
		}
	}
	if chatID == "" {
		fatal("send /start to the bot, then run this command again")
	}
	body := strings.NewReader("chat_id=" + chatID + "&text=Nebula+VPN%3A+Telegram+alerts+connected")
	req, _ = http.NewRequestWithContext(ctx, http.MethodPost, base+"/bot"+token+"/sendMessage", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = client.Do(req)
	if err != nil {
		fatal(safeNetworkError("sendMessage", err))
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		fatal(fmt.Sprintf("sendMessage returned HTTP %d", resp.StatusCode))
	}
	fmt.Printf("Telegram configured successfully. TELEGRAM_CHAT_ID=%s\n", chatID)
}
func fatal(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }

func safeNetworkError(method string, err error) string {
	var requestErr *url.Error
	if errors.As(err, &requestErr) && requestErr.Err != nil {
		return fmt.Sprintf("Telegram %s failed: %v", method, requestErr.Err)
	}
	return fmt.Sprintf("Telegram %s failed: network error", method)
}
