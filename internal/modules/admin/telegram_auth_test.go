package admin

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"
)

func signedInitData(token string, values url.Values) string {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+values.Get(k))
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(token))
	signature := hmac.New(sha256.New, secret.Sum(nil))
	_, _ = signature.Write([]byte(strings.Join(parts, "\n")))
	values.Set("hash", hex.EncodeToString(signature.Sum(nil)))
	return values.Encode()
}

func TestTelegramAccessValidate(t *testing.T) {
	now := time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)
	access := NewTelegramAccess("token", "810974295", 10*time.Minute)
	access.now = func() time.Time { return now }
	raw := signedInitData("token", url.Values{"auth_date": {fmt.Sprint(now.Unix())}, "query_id": {"q"}, "user": {`{"id":810974295,"first_name":"Admin"}`}})
	user, err := access.Validate(raw)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if user.ID != 810974295 {
		t.Fatalf("user id = %d", user.ID)
	}
}
func TestTelegramAccessRejectsForeignUser(t *testing.T) {
	now := time.Now()
	access := NewTelegramAccess("token", "810974295", 10*time.Minute)
	raw := signedInitData("token", url.Values{"auth_date": {fmt.Sprint(now.Unix())}, "user": {`{"id":42}`}})
	if _, err := access.Validate(raw); err == nil {
		t.Fatal("foreign user accepted")
	}
}
func TestTelegramAccessRejectsExpiredData(t *testing.T) {
	now := time.Now()
	access := NewTelegramAccess("token", "810974295", time.Minute)
	access.now = func() time.Time { return now }
	raw := signedInitData("token", url.Values{"auth_date": {fmt.Sprint(now.Add(-2 * time.Minute).Unix())}, "user": {`{"id":810974295}`}})
	if _, err := access.Validate(raw); err == nil {
		t.Fatal("expired init data accepted")
	}
}

func TestTelegramAccessAddsUserAtRuntime(t *testing.T) {
	access := NewTelegramAccess("token", "", 10*time.Minute)
	if access.IsAdmin(42) {
		t.Fatal("unexpected access before enrollment")
	}
	access.AddUser(42)
	if !access.IsAdmin(42) {
		t.Fatal("enrolled user was not granted access")
	}
}
