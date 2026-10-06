package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type TelegramClient struct {
	token, chatID, baseURL string
	client                 *http.Client
}

func NewTelegramClient(token, chatID, baseURL string, timeout time.Duration) *TelegramClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if baseURL == "" {
		baseURL = "https://api.telegram.org"
	}
	return &TelegramClient{token: strings.TrimSpace(token), chatID: strings.TrimSpace(chatID), baseURL: strings.TrimRight(baseURL, "/"), client: &http.Client{Timeout: timeout}}
}
func (c *TelegramClient) Configured() bool { return c != nil && c.token != "" && c.chatID != "" }
func (c *TelegramClient) Send(ctx context.Context, text string) error {
	if !c.Configured() {
		return errors.New("telegram is not configured")
	}
	body, _ := json.Marshal(map[string]string{"chat_id": c.chatID, "text": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/bot"+url.PathEscape(c.token)+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return errors.New("telegram request failed: network error")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("telegram returned HTTP %d", resp.StatusCode)
	}
	return nil
}

type notificationPayload struct {
	Message string `json:"message"`
}
type outboxItem struct {
	ID       uuid.UUID
	Payload  notificationPayload
	Attempts int
}

func (r *Repository) ScanIncidents(ctx context.Context) (int64, error) {
	if r.pool == nil {
		return 0, errors.New("database unavailable")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT n.id,n.name,CASE WHEN m.collected_at IS NULL OR m.collected_at < now()-interval '90 seconds' THEN 'offline' WHEN GREATEST(m.cpu_percent,m.memory_percent,m.disk_percent)>=90 THEN 'degraded' ELSE 'online' END health FROM vpn_servers n LEFT JOIN LATERAL(SELECT * FROM vpn_node_metrics WHERE node_id=n.id ORDER BY collected_at DESC LIMIT 1)m ON true WHERE n.status NOT IN('disabled','inactive')`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type state struct {
		id           uuid.UUID
		name, health string
	}
	states := []state{}
	for rows.Next() {
		var s state
		if err = rows.Scan(&s.id, &s.name, &s.health); err != nil {
			return 0, err
		}
		states = append(states, s)
	}
	rows.Close()
	var changes int64
	for _, s := range states {
		if s.health == "online" {
			resolved, err := tx.Query(ctx, `UPDATE vpn_incidents SET status='resolved',resolved_at=now() WHERE node_id=$1 AND status<>'resolved' RETURNING id,kind`, s.id)
			if err != nil {
				return 0, err
			}
			for resolved.Next() {
				var iid uuid.UUID
				var kind string
				if err = resolved.Scan(&iid, &kind); err != nil {
					return 0, err
				}
				payload, _ := json.Marshal(notificationPayload{Message: fmt.Sprintf("Nebula VPN: node %s recovered (%s)", s.name, kind)})
				_, err = tx.Exec(ctx, `INSERT INTO admin_notification_outbox(incident_id,event_type,payload) VALUES($1,'recovery',$2) ON CONFLICT DO NOTHING`, iid, payload)
				if err != nil {
					return 0, err
				}
				changes++
			}
			resolved.Close()
			continue
		}
		severity := "warning"
		if s.health == "offline" {
			severity = "critical"
		}
		var iid uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO vpn_incidents(node_id,kind,severity,message) VALUES($1,$2,$3,$4) ON CONFLICT(node_id,kind) WHERE status<>'resolved' DO NOTHING RETURNING id`, s.id, s.health, severity, incidentMessage(s.name, s.health)).Scan(&iid)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		payload, _ := json.Marshal(notificationPayload{Message: incidentMessage(s.name, s.health)})
		_, err = tx.Exec(ctx, `INSERT INTO admin_notification_outbox(incident_id,event_type,payload) VALUES($1,'incident',$2) ON CONFLICT DO NOTHING`, iid, payload)
		if err != nil {
			return 0, err
		}
		changes++
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return changes, nil
}

type AlertWorker struct {
	repo     *Repository
	telegram *TelegramClient
	enabled  bool
	interval time.Duration
	logger   *zap.Logger
}

func NewAlertWorker(repo *Repository, t *TelegramClient, enabled bool, interval time.Duration, logger *zap.Logger) *AlertWorker {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &AlertWorker{repo: repo, telegram: t, enabled: enabled, interval: interval, logger: logger}
}
func (w *AlertWorker) Run(ctx context.Context) {
	if !w.enabled {
		return
	}
	w.tick(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}
func (w *AlertWorker) tick(ctx context.Context) {
	if _, err := w.repo.ScanIncidents(ctx); err != nil {
		w.logger.Warn("incident scan failed", zap.Error(err))
		return
	}
	for i := 0; i < 20; i++ {
		item, err := w.claim(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		if err != nil {
			w.logger.Warn("notification claim failed", zap.Error(err))
			return
		}
		if err = w.telegram.Send(ctx, item.Payload.Message); err != nil {
			_ = w.retry(ctx, item, err)
			continue
		}
		_, _ = w.repo.pool.Exec(ctx, `UPDATE admin_notification_outbox SET status='sent',sent_at=now(),updated_at=now() WHERE id=$1`, item.ID)
	}
}
func (w *AlertWorker) claim(ctx context.Context) (outboxItem, error) {
	tx, err := w.repo.pool.Begin(ctx)
	if err != nil {
		return outboxItem{}, err
	}
	defer tx.Rollback(ctx)
	var it outboxItem
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT id,payload,attempts FROM admin_notification_outbox WHERE status IN('pending','failed') AND next_attempt_at<=now() ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&it.ID, &raw, &it.Attempts)
	if err != nil {
		return it, err
	}
	if err = json.Unmarshal(raw, &it.Payload); err != nil {
		return it, err
	}
	_, err = tx.Exec(ctx, `UPDATE admin_notification_outbox SET status='processing',attempts=attempts+1,updated_at=now() WHERE id=$1`, it.ID)
	if err != nil {
		return it, err
	}
	return it, tx.Commit(ctx)
}
func (w *AlertWorker) retry(ctx context.Context, it outboxItem, sendErr error) error {
	delay := time.Duration(1<<min(it.Attempts, 6)) * time.Minute
	_, err := w.repo.pool.Exec(ctx, `UPDATE admin_notification_outbox SET status='failed',last_error=$2,next_attempt_at=now()+$3::interval,updated_at=now() WHERE id=$1`, it.ID, sendErr.Error(), fmt.Sprintf("%d seconds", int(delay.Seconds())))
	return err
}
