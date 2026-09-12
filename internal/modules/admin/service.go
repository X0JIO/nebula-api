package admin

import (
	"context"
	"errors"
	"time"

	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidRole   = errors.New("invalid role")
	ErrInvalidStatus = errors.New("invalid status")
	ErrInvalidPlan   = errors.New("invalid vpn plan")
)

type Service struct {
	repository *Repository
}

func NewService(
	repository *Repository,
) *Service {

	return &Service{
		repository: repository,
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

	return s.repository.UpsertVPNEntitlement(
		ctx,
		db.UpsertVPNEntitlementParams{
			UserID:     uid,
			Plan:       req.Plan,
			Status:     req.Status,
			MaxDevices: req.MaxDevices,
			ExpiresAt:  expiresAt,
		},
	)
}

type Dashboard struct {
	Users          int64 `json:"users"`
	Admins         int64 `json:"admins"`
	BlockedUsers   int64 `json:"blocked_users"`
	ActiveSessions int64 `json:"active_sessions"`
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
