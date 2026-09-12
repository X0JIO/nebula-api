package admin

import (
	"context"
	"errors"
	"time"

	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
	"github.com/X0JIO/nebula-api/internal/platform/xray"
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
}

type vpnReconciler interface {
	Sync(ctx context.Context) error
}

type vpnStatsProvider interface {
	Stats(ctx context.Context, uuid string) (*xray.UserStats, error)
}

func NewService(
	repository *Repository,
	reconciler vpnReconciler,
	stats vpnStatsProvider,
) *Service {

	return &Service{
		repository: repository,
		reconciler: reconciler,
		stats:      stats,
	}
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

	if s.reconciler != nil {
		if err := s.reconciler.Sync(ctx); err != nil {
			return db.VpnEntitlement{}, err
		}
	}

	return entitlement, nil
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
