package admin

import (
	"context"

	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewRepository(
	queries *db.Queries,
	pool ...*pgxpool.Pool,
) *Repository {
	r := &Repository{
		queries: queries,
	}
	if len(pool) > 0 {
		r.pool = pool[0]
	}
	return r
}

func (r *Repository) ListUsers(
	ctx context.Context,
) ([]db.User, error) {

	return r.queries.ListUsers(ctx)
}

func (r *Repository) GetUserByID(
	ctx context.Context,
	id string,
) (db.User, error) {

	var uid pgtype.UUID

	if err := uid.Scan(id); err != nil {
		return db.User{}, err
	}

	return r.queries.GetUserByID(
		ctx,
		uid,
	)
}

func (r *Repository) UpdateUserRole(
	ctx context.Context,
	id string,
	role string,
) (db.User, error) {

	var uid pgtype.UUID

	if err := uid.Scan(id); err != nil {
		return db.User{}, err
	}

	return r.queries.UpdateUserRole(
		ctx,
		db.UpdateUserRoleParams{
			ID:   uid,
			Role: role,
		},
	)
}

func (r *Repository) UpdateUserStatus(
	ctx context.Context,
	id string,
	status string,
) (db.User, error) {

	var uid pgtype.UUID

	if err := uid.Scan(id); err != nil {
		return db.User{}, err
	}

	return r.queries.UpdateUserStatus(
		ctx,
		db.UpdateUserStatusParams{
			ID:     uid,
			Status: status,
		},
	)
}

func (r *Repository) DeleteUser(
	ctx context.Context,
	id string,
) error {

	var uid pgtype.UUID

	if err := uid.Scan(id); err != nil {
		return err
	}

	return r.queries.DeleteUser(
		ctx,
		uid,
	)
}

func (r *Repository) Dashboard(
	ctx context.Context,
) (db.DashboardStatsRow, error) {

	return r.queries.DashboardStats(ctx)
}

func (r *Repository) UpsertVPNEntitlement(
	ctx context.Context,
	params db.UpsertVPNEntitlementParams,
) (db.VpnEntitlement, error) {

	return r.queries.UpsertVPNEntitlement(
		ctx,
		params,
	)
}

func (r *Repository) UpdateVPNEntitlementStatus(
	ctx context.Context,
	params db.UpdateVPNEntitlementStatusParams,
) (db.VpnEntitlement, error) {

	return r.queries.UpdateVPNEntitlementStatus(
		ctx,
		params,
	)
}

func (r *Repository) ListVPNEntitlements(
	ctx context.Context,
) ([]db.ListAdminVPNEntitlementsRow, error) {

	return r.queries.ListAdminVPNEntitlements(ctx)
}

func (r *Repository) GetVPNEntitlementByUserID(
	ctx context.Context,
	userID pgtype.UUID,
) (db.VpnEntitlement, error) {

	return r.queries.GetVPNEntitlementByUserID(ctx, userID)
}

func (r *Repository) GetVPNUserByUserID(
	ctx context.Context,
	userID pgtype.UUID,
) (db.VpnUser, error) {

	return r.queries.GetVPNUserByUserID(ctx, userID)
}

func (r *Repository) ListVPNDevices(
	ctx context.Context,
	vpnUserID pgtype.UUID,
) ([]db.VpnDevice, error) {

	return r.queries.ListVPNDevices(ctx, vpnUserID)
}

func (r *Repository) ListVPNConfigs(
	ctx context.Context,
	vpnUserID pgtype.UUID,
) ([]db.VpnConfig, error) {

	return r.queries.ListVPNConfigs(ctx, vpnUserID)
}

func (r *Repository) CreateAuditLog(
	ctx context.Context,
	params db.CreateAdminAuditLogParams,
) (db.AdminAuditLog, error) {

	return r.queries.CreateAdminAuditLog(ctx, params)
}

func (r *Repository) ListAuditLogs(
	ctx context.Context,
	limit int32,
) ([]db.AdminAuditLog, error) {

	return r.queries.ListAdminAuditLogs(ctx, limit)
}
