package admin

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type TelegramAccess struct {
	botToken string
	adminIDs map[int64]struct{}
	maxAge   time.Duration
	now      func() time.Time
}

type telegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

func NewTelegramAccess(token, adminIDs string, maxAge time.Duration) *TelegramAccess {
	if maxAge <= 0 {
		maxAge = 10 * time.Minute
	}
	a := &TelegramAccess{botToken: strings.TrimSpace(token), adminIDs: map[int64]struct{}{}, maxAge: maxAge, now: time.Now}
	for _, raw := range strings.Split(adminIDs, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); err == nil {
			a.adminIDs[id] = struct{}{}
		}
	}
	return a
}

func (a *TelegramAccess) Validate(raw string) (telegramUser, error) {
	if a == nil || a.botToken == "" || len(a.adminIDs) == 0 {
		return telegramUser{}, errors.New("telegram admin access is not configured")
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return telegramUser{}, errors.New("invalid Telegram init data")
	}
	provided := values.Get("hash")
	if provided == "" {
		return telegramUser{}, errors.New("Telegram hash is missing")
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		if key != "hash" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values.Get(key))
	}
	check := strings.Join(parts, "\n")
	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secretMAC.Write([]byte(a.botToken))
	signatureMAC := hmac.New(sha256.New, secretMAC.Sum(nil))
	_, _ = signatureMAC.Write([]byte(check))
	expected := signatureMAC.Sum(nil)
	actual, err := hex.DecodeString(provided)
	if err != nil || !hmac.Equal(expected, actual) {
		return telegramUser{}, errors.New("invalid Telegram signature")
	}
	authUnix, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return telegramUser{}, errors.New("invalid Telegram auth date")
	}
	authTime := time.Unix(authUnix, 0)
	if authTime.After(a.now().Add(time.Minute)) || a.now().Sub(authTime) > a.maxAge {
		return telegramUser{}, errors.New("Telegram session expired")
	}
	var user telegramUser
	if json.Unmarshal([]byte(values.Get("user")), &user) != nil || user.ID == 0 {
		return telegramUser{}, errors.New("Telegram user is missing")
	}
	if _, ok := a.adminIDs[user.ID]; !ok {
		return telegramUser{}, errors.New("Telegram user is not allowed")
	}
	return user, nil
}

func (a *TelegramAccess) IsAdmin(id int64) bool {
	if a == nil {
		return false
	}
	_, ok := a.adminIDs[id]
	return ok
}

func (h *Handler) TelegramAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("X-Telegram-Init-Data")
		if _, err := h.telegramAccess.Validate(raw); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
