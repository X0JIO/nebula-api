package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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
	client := &http.Client{Timeout: 10 * time.Second}
	ctx := context.Background()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/bot"+token+"/getUpdates", nil)
	resp, err := client.Do(req)
	if err != nil {
		fatal("Telegram API is unreachable: check internet access, firewall or proxy settings")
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
		fatal("Telegram API is unreachable while sending the test message")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		fatal(fmt.Sprintf("sendMessage returned HTTP %d", resp.StatusCode))
	}
	fmt.Printf("Telegram configured successfully. TELEGRAM_CHAT_ID=%s\n", chatID)
}
func fatal(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }
