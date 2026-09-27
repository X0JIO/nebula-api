package admin

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/X0JIO/nebula-api/internal/modules/usage"
	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
	"github.com/X0JIO/nebula-api/internal/platform/web/middleware"
	"github.com/X0JIO/nebula-api/internal/platform/xray"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidRole   = errors.New("invalid role")
	ErrInvalidStatus = errors.New("invalid status")
	ErrInvalidPlan   = errors.New("invalid vpn plan")
)

type Service struct {
	repository *Repository
	reconciler vpnReconciler
	stats      vpnStatsProvider
	usage      vpnUsageProvider
}

type vpnReconciler interface {
	Sync(ctx context.Context) error
}

type vpnStatsProvider interface {
	Stats(ctx context.Context, uuid string) (*xray.UserStats, error)
}

type vpnUsageProvider interface {
	DailyTotal(context.Context, int) ([]usage.Daily, error)
}

func NewService(
	repository *Repository,
	reconciler vpnReconciler,
	stats vpnStatsProvider,
	usageProvider ...vpnUsageProvider,
) *Service {
	service := &Service{
		repository: repository,
		reconciler: reconciler,
		stats:      stats,
	}
	if len(usageProvider) > 0 {
		service.usage = usageProvider[0]
	}
	return service
}

func (s *Service) VPNUsageHistory(ctx context.Context, days int) ([]usage.Daily, error) {
	if s.usage == nil {
		return []usage.Daily{}, nil
	}
	return s.usage.DailyTotal(ctx, days)
}

func (s *Service) ListUsers(
	ctx context.Context,
) ([]db.User, error) {

	return s.repository.ListUsers(ctx)
}

func (s *Service) GetUser(
	ctx context.Context,
	id string,
) (db.User, error) {

	return s.repository.GetUserByID(
		ctx,
		id,
	)
}

func (s *Service) ChangeRole(
	ctx context.Context,
	id string,
	role string,
) (db.User, error) {

	switch role {

	case "user":
	case "admin":

	default:
		return db.User{}, ErrInvalidRole
	}

	return s.repository.UpdateUserRole(
		ctx,
		id,
		role,
	)
}

func (s *Service) ChangeStatus(
	ctx context.Context,
	id string,
	status string,
) (db.User, error) {

	switch status {

	case "active":
	case "blocked":

	default:
		return db.User{}, ErrInvalidStatus
	}

	return s.repository.UpdateUserStatus(
		ctx,
		id,
		status,
	)
}

func (s *Service) DeleteUser(
	ctx context.Context,
	id string,
) error {

	return s.repository.DeleteUser(
		ctx,
		id,
	)
}

type GrantVPNAccessRequest struct {
	Plan       string     `json:"plan"`
	Status     string     `json:"status"`
	MaxDevices int32      `json:"max_devices"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

func (s *Service) GrantVPNAccess(
	ctx context.Context,
	userID string,
	req GrantVPNAccessRequest,
) (db.VpnEntitlement, error) {

	switch req.Plan {
	case "starter", "pro", "business":
	default:
		return db.VpnEntitlement{}, ErrInvalidPlan
	}

	switch req.Status {
	case "":
		req.Status = "active"
	case "active", "paused", "cancelled":
	default:
		return db.VpnEntitlement{}, ErrInvalidStatus
	}

	if req.MaxDevices <= 0 {
		req.MaxDevices = 1
	}

	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return db.VpnEntitlement{}, err
	}

	var expiresAt pgtype.Timestamptz
	if req.ExpiresAt != nil {
		expiresAt = pgtype.Timestamptz{
			Time:  *req.ExpiresAt,
			Valid: true,
		}
	}

	entitlement, err := s.repository.UpsertVPNEntitlement(
		ctx,
		db.UpsertVPNEntitlementParams{
			UserID:     uid,
			Plan:       req.Plan,
			Status:     req.Status,
			MaxDevices: req.MaxDevices,
			ExpiresAt:  expiresAt,
		},
	)
	if err != nil {
		return db.VpnEntitlement{}, err
	}

	if err := s.audit(
		ctx,
		"vpn_access.grant",
		"user",
		uid,
		map[string]any{
			"plan":        req.Plan,
			"status":      req.Status,
			"max_devices": req.MaxDevices,
			"expires_at":  req.ExpiresAt,
		},
	); err != nil {
		return db.VpnEntitlement{}, err
	}

	if s.reconciler != nil {
		if err := s.reconciler.Sync(ctx); err != nil {
			return db.VpnEntitlement{}, err
		}
	}

	return entitlement, nil
}

func (s *Service) PauseVPNAccess(
	ctx context.Context,
	userID string,
) (db.VpnEntitlement, error) {

	return s.setVPNAccessStatus(
		ctx,
		userID,
		"paused",
	)
}

func (s *Service) ResumeVPNAccess(
	ctx context.Context,
	userID string,
) (db.VpnEntitlement, error) {

	return s.setVPNAccessStatus(
		ctx,
		userID,
		"active",
	)
}

func (s *Service) CancelVPNAccess(
	ctx context.Context,
	userID string,
) (db.VpnEntitlement, error) {

	return s.setVPNAccessStatus(
		ctx,
		userID,
		"cancelled",
	)
}

func (s *Service) setVPNAccessStatus(
	ctx context.Context,
	userID string,
	status string,
) (db.VpnEntitlement, error) {

	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return db.VpnEntitlement{}, err
	}

	entitlement, err := s.repository.UpdateVPNEntitlementStatus(
		ctx,
		db.UpdateVPNEntitlementStatusParams{
			UserID: uid,
			Status: status,
		},
	)
	if err != nil {
		return db.VpnEntitlement{}, err
	}

	if err := s.audit(
		ctx,
		"vpn_access."+status,
		"user",
		uid,
		map[string]any{
			"status": status,
		},
	); err != nil {
		return db.VpnEntitlement{}, err
	}

	if s.reconciler != nil {
		if err := s.reconciler.Sync(ctx); err != nil {
			return db.VpnEntitlement{}, err
		}
	}

	return entitlement, nil
}

func (s *Service) audit(
	ctx context.Context,
	action string,
	targetType string,
	targetID pgtype.UUID,
	metadata map[string]any,
) error {

	var actorID pgtype.UUID
	if userID := middleware.UserID(ctx); userID != "" {
		_ = actorID.Scan(userID)
	}

	raw, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	_, err = s.repository.CreateAuditLog(
		ctx,
		db.CreateAdminAuditLogParams{
			ActorUserID: actorID,
			Action:      action,
			TargetType:  targetType,
			TargetID:    targetID,
			Metadata:    raw,
		},
	)

	return err
}

type Dashboard struct {
	Users          int64 `json:"users"`
	Admins         int64 `json:"admins"`
	BlockedUsers   int64 `json:"blocked_users"`
	ActiveSessions int64 `json:"active_sessions"`
}

type VPNEntitlementResponse struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	Email         string     `json:"email"`
	Plan          string     `json:"plan"`
	Status        string     `json:"status"`
	MaxDevices    int32      `json:"max_devices"`
	ActiveDevices int64      `json:"active_devices"`
	UUID          string     `json:"uuid,omitempty"`
	Upload        int64      `json:"upload"`
	Download      int64      `json:"download"`
	Traffic       int64      `json:"traffic"`
	StatsError    string     `json:"stats_error,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type VPNDashboard struct {
	Entitlements     int64 `json:"entitlements"`
	Active           int64 `json:"active"`
	Paused           int64 `json:"paused"`
	Cancelled        int64 `json:"cancelled"`
	Expired          int64 `json:"expired"`
	ActiveDevices    int64 `json:"active_devices"`
	DeviceLimit      int64 `json:"device_limit"`
	Upload           int64 `json:"upload"`
	Download         int64 `json:"download"`
	Traffic          int64 `json:"traffic"`
	StatsUnavailable int64 `json:"stats_unavailable"`
}

type AuditLogResponse struct {
	ID          string         `json:"id"`
	ActorUserID string         `json:"actor_user_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id,omitempty"`
	Metadata    map[string]any `json:"metadata"`
	CreatedAt   time.Time      `json:"created_at"`
}

type VPNConnectionResponse struct {
	UserID                          string                    `json:"user_id"`
	Entitlement                     *VPNConnectionEntitlement `json:"entitlement,omitempty"`
	Account                         *VPNConnectionAccount     `json:"account,omitempty"`
	Devices                         []VPNConnectionDevice     `json:"devices"`
	Configs                         []VPNConnectionConfig     `json:"configs"`
	Stats                           *VPNConnectionStats       `json:"stats,omitempty"`
	AuthenticatedProvision          string                    `json:"authenticated_provision"`
	AuthenticatedAccount            string                    `json:"authenticated_account"`
	AuthenticatedDevices            string                    `json:"authenticated_devices"`
	AuthenticatedConfigs            string                    `json:"authenticated_configs"`
	AuthenticatedSubscription       string                    `json:"authenticated_subscription"`
	AuthenticatedSubscriptionBase64 string                    `json:"authenticated_subscription_base64"`
	PublicSubscription              string                    `json:"public_subscription,omitempty"`
	PublicSubscriptionBase64        string                    `json:"public_subscription_base64,omitempty"`
}

type VPNConnectionEntitlement struct {
	ID         string     `json:"id"`
	Plan       string     `json:"plan"`
	Status     string     `json:"status"`
	MaxDevices int32      `json:"max_devices"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type VPNConnectionAccount struct {
	ID                string    `json:"id"`
	UUID              string    `json:"uuid"`
	PublicKey         string    `json:"public_key"`
	ShortID           string    `json:"short_id"`
	SubscriptionToken string    `json:"subscription_token"`
	CreatedAt         time.Time `json:"created_at"`
}

type VPNConnectionDevice struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Platform   string     `json:"platform"`
	Revoked    bool       `json:"revoked"`
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type VPNConnectionConfig struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id,omitempty"`
	Protocol  string    `json:"protocol"`
	Config    string    `json:"config"`
	CreatedAt time.Time `json:"created_at"`
}

type VPNConnectionStats struct {
	Upload   int64  `json:"upload"`
	Download int64  `json:"download"`
	Traffic  int64  `json:"traffic"`
	Error    string `json:"error,omitempty"`
}

func (s *Service) ListAuditLogs(
	ctx context.Context,
	limit int32,
) ([]AuditLogResponse, error) {

	if limit <= 0 || limit > 200 {
		limit = 50
	}

	rows, err := s.repository.ListAuditLogs(ctx, limit)
	if err != nil {
		return nil, err
	}

	resp := make([]AuditLogResponse, 0, len(rows))
	for _, row := range rows {
		item := AuditLogResponse{
			ID:         row.ID.String(),
			Action:     row.Action,
			TargetType: row.TargetType,
			CreatedAt:  row.CreatedAt.Time,
			Metadata:   map[string]any{},
		}

		if row.ActorUserID.Valid {
			item.ActorUserID = row.ActorUserID.String()
		}

		if row.TargetID.Valid {
			item.TargetID = row.TargetID.String()
		}

		_ = json.Unmarshal(row.Metadata, &item.Metadata)

		resp = append(resp, item)
	}

	return resp, nil
}

func (s *Service) VPNConnection(
	ctx context.Context,
	userID string,
) (VPNConnectionResponse, error) {

	var uid pgtype.UUID
	if err := uid.Scan(userID); err != nil {
		return VPNConnectionResponse{}, err
	}

	resp := VPNConnectionResponse{
		UserID:                          uid.String(),
		Devices:                         []VPNConnectionDevice{},
		Configs:                         []VPNConnectionConfig{},
		AuthenticatedProvision:          "/api/v1/vpn/provision",
		AuthenticatedAccount:            "/api/v1/vpn/account",
		AuthenticatedDevices:            "/api/v1/vpn/devices",
		AuthenticatedConfigs:            "/api/v1/vpn/configs",
		AuthenticatedSubscription:       "/api/v1/vpn/subscription",
		AuthenticatedSubscriptionBase64: "/api/v1/vpn/subscription/base64",
	}

	entitlement, err := s.repository.GetVPNEntitlementByUserID(ctx, uid)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return VPNConnectionResponse{}, err
	}
	if err == nil {
		resp.Entitlement = &VPNConnectionEntitlement{
			ID:         entitlement.ID.String(),
			Plan:       entitlement.Plan,
			Status:     entitlement.Status,
			MaxDevices: entitlement.MaxDevices,
			CreatedAt:  entitlement.CreatedAt.Time,
			UpdatedAt:  entitlement.UpdatedAt.Time,
		}
		if entitlement.ExpiresAt.Valid {
			resp.Entitlement.ExpiresAt = &entitlement.ExpiresAt.Time
		}
	}

	vpnUser, err := s.repository.GetVPNUserByUserID(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resp, nil
		}
		return VPNConnectionResponse{}, err
	}

	resp.Account = &VPNConnectionAccount{
		ID:                vpnUser.ID.String(),
		UUID:              vpnUser.Uuid,
		PublicKey:         vpnUser.PublicKey,
		ShortID:           vpnUser.ShortID,
		SubscriptionToken: vpnUser.SubscriptionToken,
		CreatedAt:         vpnUser.CreatedAt.Time,
	}
	resp.PublicSubscription = "/api/v1/subscription/" + vpnUser.SubscriptionToken
	resp.PublicSubscriptionBase64 = "/api/v1/subscription/" + vpnUser.SubscriptionToken + "/base64"

	if s.stats != nil {
		stats, err := s.stats.Stats(ctx, vpnUser.Uuid)
		resp.Stats = &VPNConnectionStats{}
		if err != nil {
			resp.Stats.Error = err.Error()
		} else {
			resp.Stats.Upload = stats.Upload
			resp.Stats.Download = stats.Download
			resp.Stats.Traffic = stats.Traffic()
		}
	}

	devices, err := s.repository.ListVPNDevices(ctx, vpnUser.ID)
	if err != nil {
		return VPNConnectionResponse{}, err
	}
	for _, device := range devices {
		item := VPNConnectionDevice{
			ID:        device.ID.String(),
			Name:      device.Name,
			Platform:  device.Platform,
			Revoked:   device.Revoked,
			CreatedAt: device.CreatedAt.Time,
		}
		if device.LastSeenAt.Valid {
			item.LastSeenAt = &device.LastSeenAt.Time
		}
		resp.Devices = append(resp.Devices, item)
	}

	configs, err := s.repository.ListVPNConfigs(ctx, vpnUser.ID)
	if err != nil {
		return VPNConnectionResponse{}, err
	}
	for _, config := range configs {
		item := VPNConnectionConfig{
			ID:        config.ID.String(),
			Protocol:  config.Protocol,
			Config:    config.Config,
			CreatedAt: config.CreatedAt.Time,
		}
		if config.DeviceID.Valid {
			item.DeviceID = config.DeviceID.String()
		}
		resp.Configs = append(resp.Configs, item)
	}

	return resp, nil
}

func (s *Service) ListVPNEntitlements(
	ctx context.Context,
) ([]VPNEntitlementResponse, error) {

	rows, err := s.repository.ListVPNEntitlements(ctx)
	if err != nil {
		return nil, err
	}

	resp := make([]VPNEntitlementResponse, 0, len(rows))
	for _, row := range rows {
		item := vpnEntitlementResponse(row)

		if s.stats != nil && row.Uuid.Valid {
			stats, err := s.stats.Stats(ctx, row.Uuid.String)
			if err != nil {
				item.StatsError = err.Error()
			} else {
				item.Upload = stats.Upload
				item.Download = stats.Download
				item.Traffic = stats.Traffic()
			}
		}

		resp = append(resp, item)
	}

	return resp, nil
}

func (s *Service) VPNDashboard(
	ctx context.Context,
) (VPNDashboard, error) {

	entitlements, err := s.ListVPNEntitlements(ctx)
	if err != nil {
		return VPNDashboard{}, err
	}

	now := time.Now()
	var dashboard VPNDashboard

	for _, item := range entitlements {
		dashboard.Entitlements++
		dashboard.ActiveDevices += item.ActiveDevices
		dashboard.DeviceLimit += int64(item.MaxDevices)
		dashboard.Upload += item.Upload
		dashboard.Download += item.Download
		dashboard.Traffic += item.Traffic

		if item.StatsError != "" {
			dashboard.StatsUnavailable++
		}

		switch item.Status {
		case "active":
			if item.ExpiresAt != nil && item.ExpiresAt.Before(now) {
				dashboard.Expired++
			} else {
				dashboard.Active++
			}
		case "paused":
			dashboard.Paused++
		case "cancelled":
			dashboard.Cancelled++
		case "expired":
			dashboard.Expired++
		}
	}

	return dashboard, nil
}

func vpnEntitlementResponse(row db.ListAdminVPNEntitlementsRow) VPNEntitlementResponse {
	item := VPNEntitlementResponse{
		ID:            row.ID.String(),
		UserID:        row.UserID.String(),
		Email:         row.Email,
		Plan:          row.Plan,
		Status:        row.Status,
		MaxDevices:    row.MaxDevices,
		ActiveDevices: row.ActiveDevices,
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}

	if row.Uuid.Valid {
		item.UUID = row.Uuid.String
	}

	if row.ExpiresAt.Valid {
		item.ExpiresAt = &row.ExpiresAt.Time
	}

	return item
}

func (s *Service) Dashboard(
	ctx context.Context,
) (Dashboard, error) {

	stats, err := s.repository.Dashboard(ctx)

	if err != nil {
		return Dashboard{}, err
	}

	return Dashboard{
		Users:          stats.Users,
		Admins:         stats.Admins,
		BlockedUsers:   stats.BlockedUsers,
		ActiveSessions: stats.ActiveSessions,
	}, nil
}
