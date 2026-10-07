package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

var ErrTelegramUnauthorized = errors.New("telegram token is invalid or revoked")

type TelegramClient struct {
	token, baseURL, miniAppURL string
	chatIDs                    []string
	mu                         sync.RWMutex
	client                     *http.Client
}

type telegramUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		From telegramUser `json:"from"`
	} `json:"message"`
}
type telegramResponse[T any] struct {
	OK          bool   `json:"ok"`
	Result      T      `json:"result"`
	Description string `json:"description"`
}

func NewTelegramClient(token, chatID, baseURL string, timeout time.Duration, miniAppURL ...string) *TelegramClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if baseURL == "" {
		baseURL = "https://api.telegram.org"
	}
	appURL := ""
	if len(miniAppURL) > 0 {
		appURL = strings.TrimSpace(miniAppURL[0])
	}
	dialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp4", address)
	}}
	seen := map[string]struct{}{}
	chatIDs := []string{}
	for _, raw := range strings.Split(chatID, ",") {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		chatIDs = append(chatIDs, id)
	}
	return &TelegramClient{token: strings.TrimSpace(token), chatIDs: chatIDs, baseURL: strings.TrimRight(baseURL, "/"), miniAppURL: appURL, client: &http.Client{Timeout: timeout, Transport: transport}}
}
func (c *TelegramClient) Configured() bool {
	if c == nil || c.token == "" {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.chatIDs) > 0
}
func (c *TelegramClient) AddChat(chatID int64) {
	if c == nil || chatID == 0 {
		return
	}
	id := strconv.FormatInt(chatID, 10)
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, existing := range c.chatIDs {
		if existing == id {
			return
		}
	}
	c.chatIDs = append(c.chatIDs, id)
}
func (c *TelegramClient) Send(ctx context.Context, text string) error {
	return c.SendAlert(ctx, notificationPayload{Message: text})
}
func (c *TelegramClient) SendAlert(ctx context.Context, alert notificationPayload) error {
	if !c.Configured() {
		return errors.New("telegram is not configured")
	}
	var failures []error
	c.mu.RLock()
	chatIDs := append([]string(nil), c.chatIDs...)
	c.mu.RUnlock()
	for _, chatID := range chatIDs {
		if err := c.sendTo(ctx, chatID, formatAlert(alert), true); err != nil {
			failures = append(failures, fmt.Errorf("chat %s: %w", chatID, err))
		}
	}
	return errors.Join(failures...)
}
func (c *TelegramClient) sendTo(ctx context.Context, chatID string, text string, withAppButton bool) error {
	bodyData := map[string]any{"chat_id": chatID, "text": text, "parse_mode": "HTML", "disable_web_page_preview": true}
	if withAppButton && strings.HasPrefix(c.miniAppURL, "https://") {
		bodyData["reply_markup"] = map[string]any{"inline_keyboard": [][]any{{map[string]any{"text": "Открыть панель", "web_app": map[string]string{"url": c.miniAppURL}}}}}
	}
	body, _ := json.Marshal(bodyData)
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/bot"+url.PathEscape(c.token)+"/sendMessage", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode/100 != 2 {
				return fmt.Errorf("telegram returned HTTP %d", resp.StatusCode)
			}
			return nil
		}
		lastErr = telegramNetworkError("sendMessage", err)
		if attempt == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
	return lastErr
}

func telegramNetworkError(method string, err error) error {
	var requestErr *url.Error
	if errors.As(err, &requestErr) && requestErr.Err != nil {
		return fmt.Errorf("telegram %s failed: %v", method, requestErr.Err)
	}
	return fmt.Errorf("telegram %s failed: network error", method)
}

func (c *TelegramClient) updates(ctx context.Context, offset int64) ([]telegramUpdate, error) {
	// Short polling is more reliable on Windows hosts where VPN adapters and
	// stateful firewalls frequently terminate Telegram long-poll connections.
	body, _ := json.Marshal(map[string]any{"offset": offset, "timeout": 0, "allowed_updates": []string{"message"}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/bot"+url.PathEscape(c.token)+"/getUpdates", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		c.client.CloseIdleConnections()
		return nil, telegramNetworkError("getUpdates", err)
	}
	defer resp.Body.Close()
	var result telegramResponse[[]telegramUpdate]
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrTelegramUnauthorized
	}
	if json.NewDecoder(resp.Body).Decode(&result) != nil || !result.OK {
		return nil, fmt.Errorf("telegram getUpdates returned HTTP %d", resp.StatusCode)
	}
	return result.Result, nil
}

func (c *TelegramClient) configureMenu(ctx context.Context) error {
	if !strings.HasPrefix(c.miniAppURL, "https://") {
		return nil
	}
	body, _ := json.Marshal(map[string]any{"menu_button": map[string]any{"type": "web_app", "text": "Управление", "web_app": map[string]string{"url": c.miniAppURL}}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/bot"+url.PathEscape(c.token)+"/setChatMenuButton", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return telegramNetworkError("setChatMenuButton", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("telegram setChatMenuButton returned HTTP %d", resp.StatusCode)
	}
	return nil
}

type notificationPayload struct {
	Event          string    `json:"event,omitempty"`
	Severity       string    `json:"severity,omitempty"`
	NodeID         string    `json:"node_id,omitempty"`
	NodeName       string    `json:"node_name,omitempty"`
	Kind           string    `json:"kind,omitempty"`
	Message        string    `json:"message"`
	CPUPercent     float64   `json:"cpu_percent,omitempty"`
	MemoryPercent  float64   `json:"memory_percent,omitempty"`
	DiskPercent    float64   `json:"disk_percent,omitempty"`
	ActiveSessions int       `json:"active_sessions,omitempty"`
	OccurredAt     time.Time `json:"occurred_at,omitempty"`
}

func formatAlert(a notificationPayload) string {
	title := "⚠️ Событие Nebula VPN"
	if a.Event == "recovery" {
		title = "✅ Узел восстановлен"
	} else if a.Severity == "critical" {
		title = "🔴 Критическая ошибка"
	}
	lines := []string{"<b>" + title + "</b>"}
	if a.NodeName != "" {
		lines = append(lines, "<b>Узел:</b> "+html.EscapeString(a.NodeName))
	}
	if a.Kind != "" {
		lines = append(lines, "<b>Тип:</b> "+html.EscapeString(a.Kind))
	}
	if a.Message != "" {
		lines = append(lines, "<b>Описание:</b> "+html.EscapeString(a.Message))
	}
	if a.CPUPercent > 0 || a.MemoryPercent > 0 || a.DiskPercent > 0 {
		lines = append(lines, fmt.Sprintf("<b>Нагрузка:</b> CPU %.1f%% · RAM %.1f%% · Disk %.1f%%", a.CPUPercent, a.MemoryPercent, a.DiskPercent))
	}
	if a.ActiveSessions > 0 {
		lines = append(lines, fmt.Sprintf("<b>Сессии:</b> %d", a.ActiveSessions))
	}
	if !a.OccurredAt.IsZero() {
		lines = append(lines, "<b>Время:</b> "+a.OccurredAt.Format("02.01.2006 15:04:05 MST"))
	}
	return strings.Join(lines, "\n")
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
	rows, err := tx.Query(ctx, `SELECT n.id,n.name,CASE WHEN m.collected_at IS NULL OR m.collected_at < now()-interval '90 seconds' THEN 'offline' WHEN GREATEST(m.cpu_percent,m.memory_percent,m.disk_percent)>=90 THEN 'degraded' ELSE 'online' END health,COALESCE(m.cpu_percent,0),COALESCE(m.memory_percent,0),COALESCE(m.disk_percent,0),COALESCE(m.active_sessions,0) FROM vpn_servers n LEFT JOIN LATERAL(SELECT * FROM vpn_node_metrics WHERE node_id=n.id ORDER BY collected_at DESC LIMIT 1)m ON true WHERE n.status NOT IN('disabled','inactive')`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type state struct {
		id                uuid.UUID
		name, health      string
		cpu, memory, disk float64
		sessions          int
	}
	states := []state{}
	for rows.Next() {
		var s state
		if err = rows.Scan(&s.id, &s.name, &s.health, &s.cpu, &s.memory, &s.disk, &s.sessions); err != nil {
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
				payload, _ := json.Marshal(notificationPayload{Event: "recovery", Severity: "info", NodeID: s.id.String(), NodeName: s.name, Kind: kind, Message: "Узел снова передаёт актуальные метрики", CPUPercent: s.cpu, MemoryPercent: s.memory, DiskPercent: s.disk, ActiveSessions: s.sessions, OccurredAt: time.Now()})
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
		payload, _ := json.Marshal(notificationPayload{Event: "incident", Severity: severity, NodeID: s.id.String(), NodeName: s.name, Kind: s.health, Message: incidentMessage(s.name, s.health), CPUPercent: s.cpu, MemoryPercent: s.memory, DiskPercent: s.disk, ActiveSessions: s.sessions, OccurredAt: time.Now()})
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
	repo       *Repository
	telegram   *TelegramClient
	enabled    bool
	interval   time.Duration
	logger     *zap.Logger
	access     *TelegramAccess
	autoEnroll bool
}

func NewAlertWorker(repo *Repository, t *TelegramClient, enabled bool, interval time.Duration, logger *zap.Logger, access *TelegramAccess, autoEnroll ...bool) *AlertWorker {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	w := &AlertWorker{repo: repo, telegram: t, enabled: enabled, interval: interval, logger: logger, access: access}
	if len(autoEnroll) > 0 {
		w.autoEnroll = autoEnroll[0]
	}
	return w
}
func (w *AlertWorker) Run(ctx context.Context) {
	if !w.enabled {
		return
	}
	if users, err := w.repo.ListTelegramBotUsers(ctx); err != nil {
		w.logger.Warn("failed to load Telegram users", zap.Error(err))
	} else {
		for _, user := range users {
			w.access.AddUser(user.UserID)
			w.telegram.AddChat(user.ChatID)
		}
	}
	if err := w.telegram.configureMenu(ctx); err != nil {
		w.logger.Warn("failed to configure Telegram menu", zap.Error(err))
	}
	go w.pollCommands(ctx)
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

func (w *AlertWorker) pollCommands(ctx context.Context) {
	var offset int64
	for {
		if ctx.Err() != nil {
			return
		}
		updates, err := w.telegram.updates(ctx, offset)
		if err != nil {
			if errors.Is(err, ErrTelegramUnauthorized) {
				w.logger.Error("Telegram bot stopped: token is invalid or revoked")
				return
			}
			w.logger.Warn("Telegram command polling failed", zap.Error(err))
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
				continue
			}
		}
		if len(updates) == 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		for _, update := range updates {
			if update.UpdateID >= offset {
				offset = update.UpdateID + 1
			}
			if update.Message == nil || w.access == nil {
				continue
			}
			chatID := fmt.Sprint(update.Message.Chat.ID)
			fields := strings.Fields(update.Message.Text)
			command := ""
			if len(fields) > 0 {
				command = strings.Split(fields[0], "@")[0]
			}
			if !w.access.IsAdmin(update.Message.From.ID) {
				if command == "/start" && w.autoEnroll {
					user := TelegramBotUser{UserID: update.Message.From.ID, ChatID: update.Message.Chat.ID, Username: update.Message.From.Username, FirstName: update.Message.From.FirstName}
					if err := w.repo.SaveTelegramBotUser(ctx, user); err != nil {
						w.logger.Warn("failed to enroll Telegram user", zap.Error(err))
						_ = w.telegram.sendTo(ctx, chatID, "Не удалось зарегистрировать пользователя. Повторите попытку позже.", false)
						continue
					}
					w.access.AddUser(user.UserID)
					w.telegram.AddChat(user.ChatID)
					w.handleCommand(ctx, chatID, user.UserID, fields)
					continue
				}
				if command == "/start" || command == "/id" {
					text := fmt.Sprintf("Ваш Telegram ID: <code>%d</code>\n\nДоступ к управлению пока не выдан. Передайте этот ID администратору.", update.Message.From.ID)
					if err := w.telegram.sendTo(ctx, chatID, text, false); err != nil {
						w.logger.Warn("failed to answer unregistered Telegram user", zap.Error(err))
					}
				}
				continue
			}
			w.handleCommand(ctx, chatID, update.Message.From.ID, fields)
		}
	}
}

func (w *AlertWorker) handleCommand(ctx context.Context, chatID string, userID int64, fields []string) {
	if len(fields) == 0 {
		return
	}
	command := strings.Split(fields[0], "@")[0]
	var text string
	button := true
	switch command {
	case "/start", "/help":
		text = "<b>Nebula VPN Control</b>\n\n/status — состояние узлов\n/incidents — активные ошибки\n/scan — запустить проверку\n/id — показать ваш Telegram ID"
		if !strings.HasPrefix(w.telegram.miniAppURL, "https://") {
			text += "\n\n⚠️ Mini App URL пока не настроен."
		}
	case "/status":
		text = w.statusMessage(ctx)
	case "/incidents":
		text = w.incidentsMessage(ctx)
	case "/scan":
		count, err := w.repo.ScanIncidents(ctx)
		if err != nil {
			text = "❌ Проверка не выполнена: " + html.EscapeString(err.Error())
		} else {
			text = fmt.Sprintf("✅ Проверка завершена. Изменений: %d", count)
		}
	case "/id":
		text = fmt.Sprintf("Ваш Telegram ID: <code>%d</code>", userID)
		button = false
	default:
		return
	}
	if err := w.telegram.sendTo(ctx, chatID, text, button); err != nil {
		w.logger.Warn("failed to answer Telegram command", zap.Error(err))
	}
}

func (w *AlertWorker) statusMessage(ctx context.Context) string {
	rows, err := w.repo.pool.Query(ctx, `SELECT n.name,CASE WHEN m.collected_at IS NULL OR m.collected_at<now()-interval '90 seconds' THEN 'offline' WHEN GREATEST(m.cpu_percent,m.memory_percent,m.disk_percent)>=90 THEN 'degraded' ELSE 'online' END FROM vpn_servers n LEFT JOIN LATERAL(SELECT * FROM vpn_node_metrics WHERE node_id=n.id ORDER BY collected_at DESC LIMIT 1)m ON true ORDER BY n.name`)
	if err != nil {
		return "❌ Не удалось получить состояние"
	}
	defer rows.Close()
	lines := []string{"<b>Состояние VPN-узлов</b>"}
	for rows.Next() {
		var name, state string
		if rows.Scan(&name, &state) == nil {
			icon := "✅"
			if state == "offline" {
				icon = "🔴"
			} else if state == "degraded" {
				icon = "⚠️"
			}
			lines = append(lines, icon+" "+html.EscapeString(name)+" — "+state)
		}
	}
	return strings.Join(lines, "\n")
}
func (w *AlertWorker) incidentsMessage(ctx context.Context) string {
	rows, err := w.repo.pool.Query(ctx, `SELECT n.name,i.kind,i.opened_at FROM vpn_incidents i JOIN vpn_servers n ON n.id=i.node_id WHERE i.status<>'resolved' ORDER BY i.opened_at DESC LIMIT 10`)
	if err != nil {
		return "❌ Не удалось получить инциденты"
	}
	defer rows.Close()
	lines := []string{"<b>Активные инциденты</b>"}
	for rows.Next() {
		var name, kind string
		var opened time.Time
		if rows.Scan(&name, &kind, &opened) == nil {
			lines = append(lines, "• "+html.EscapeString(name)+" — "+html.EscapeString(kind)+" ("+opened.Format("15:04")+")")
		}
	}
	if len(lines) == 1 {
		lines = append(lines, "✅ Активных ошибок нет")
	}
	return strings.Join(lines, "\n")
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
		if err = w.telegram.SendAlert(ctx, item.Payload); err != nil {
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
