package billing

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListPlans(ctx context.Context, activeOnly bool) ([]Plan, error) {
	sql := `
SELECT id::text, code, name, description, price_cents, currency, interval, max_devices, active, created_at, updated_at
FROM billing_plans
WHERE ($1::boolean = false OR active = true)
ORDER BY price_cents ASC`

	rows, err := r.pool.Query(ctx, sql, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	plans := []Plan{}
	for rows.Next() {
		var plan Plan
		if err := rows.Scan(
			&plan.ID,
			&plan.Code,
			&plan.Name,
			&plan.Description,
			&plan.PriceCents,
			&plan.Currency,
			&plan.Interval,
			&plan.MaxDevices,
			&plan.Active,
			&plan.CreatedAt,
			&plan.UpdatedAt,
		); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}

	return plans, rows.Err()
}

func (r *Repository) GetPlanByCode(ctx context.Context, code string) (Plan, error) {
	sql := `
SELECT id::text, code, name, description, price_cents, currency, interval, max_devices, active, created_at, updated_at
FROM billing_plans
WHERE code = $1
LIMIT 1`

	var plan Plan
	err := r.pool.QueryRow(ctx, sql, code).Scan(
		&plan.ID,
		&plan.Code,
		&plan.Name,
		&plan.Description,
		&plan.PriceCents,
		&plan.Currency,
		&plan.Interval,
		&plan.MaxDevices,
		&plan.Active,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)
	return plan, err
}

func (r *Repository) UpsertSubscription(
	ctx context.Context,
	req CreateSubscriptionRequest,
	plan Plan,
) (Subscription, error) {
	start := time.Now().UTC()
	if req.PeriodStart != nil {
		start = req.PeriodStart.UTC()
	}

	var end pgtype.Timestamptz
	if req.PeriodEnd != nil {
		end = pgtype.Timestamptz{Time: req.PeriodEnd.UTC(), Valid: true}
	}

	sql := `
INSERT INTO billing_subscriptions (
    user_id,
    plan_id,
    status,
    provider,
    provider_subscription_id,
    current_period_start,
    current_period_end
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (user_id)
WHERE status IN ('trialing', 'active', 'past_due', 'paused')
DO UPDATE
SET plan_id = EXCLUDED.plan_id,
    status = EXCLUDED.status,
    provider = EXCLUDED.provider,
    provider_subscription_id = EXCLUDED.provider_subscription_id,
    current_period_start = EXCLUDED.current_period_start,
    current_period_end = EXCLUDED.current_period_end,
    updated_at = now()
RETURNING id::text, user_id::text, plan_id::text, status, provider, provider_subscription_id,
          current_period_start, current_period_end, cancel_at_period_end, created_at, updated_at`

	var sub Subscription
	sub.PlanCode = plan.Code
	err := r.pool.QueryRow(
		ctx,
		sql,
		req.UserID,
		plan.ID,
		req.Status,
		req.Provider,
		req.ProviderID,
		start,
		end,
	).Scan(
		&sub.ID,
		&sub.UserID,
		&sub.PlanID,
		&sub.Status,
		&sub.Provider,
		&sub.ProviderSubscriptionID,
		&sub.CurrentPeriodStart,
		&end,
		&sub.CancelAtPeriodEnd,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if end.Valid {
		sub.CurrentPeriodEnd = &end.Time
	}
	return sub, err
}

func (r *Repository) ListSubscriptions(ctx context.Context) ([]Subscription, error) {
	sql := `
SELECT s.id::text, s.user_id::text, s.plan_id::text, p.code, s.status, s.provider,
       s.provider_subscription_id, s.current_period_start, s.current_period_end,
       s.cancel_at_period_end, s.created_at, s.updated_at
FROM billing_subscriptions s
JOIN billing_plans p ON p.id = s.plan_id
ORDER BY s.created_at DESC`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Subscription{}
	for rows.Next() {
		var item Subscription
		var end pgtype.Timestamptz
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.PlanID,
			&item.PlanCode,
			&item.Status,
			&item.Provider,
			&item.ProviderSubscriptionID,
			&item.CurrentPeriodStart,
			&end,
			&item.CancelAtPeriodEnd,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if end.Valid {
			item.CurrentPeriodEnd = &end.Time
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *Repository) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (Invoice, error) {
	metadata := req.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return Invoice{}, err
	}

	var subscriptionID pgtype.UUID
	if req.SubscriptionID != "" {
		if err := subscriptionID.Scan(req.SubscriptionID); err != nil {
			return Invoice{}, err
		}
	}

	var paidAt pgtype.Timestamptz
	if req.PaidAt != nil {
		paidAt = pgtype.Timestamptz{Time: req.PaidAt.UTC(), Valid: true}
	}

	var dueAt pgtype.Timestamptz
	if req.DueAt != nil {
		dueAt = pgtype.Timestamptz{Time: req.DueAt.UTC(), Valid: true}
	}

	sql := `
INSERT INTO billing_invoices (
    subscription_id,
    user_id,
    provider,
    provider_invoice_id,
    status,
    amount_cents,
    currency,
    paid_at,
    due_at,
    metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id::text, subscription_id::text, user_id::text, provider, provider_invoice_id,
          status, amount_cents, currency, paid_at, due_at, metadata, created_at, updated_at`

	return scanInvoice(r.pool.QueryRow(
		ctx,
		sql,
		subscriptionID,
		req.UserID,
		req.Provider,
		req.ProviderID,
		req.Status,
		req.AmountCents,
		req.Currency,
		paidAt,
		dueAt,
		rawMetadata,
	))
}

func (r *Repository) UpsertVPNEntitlementFromSubscription(
	ctx context.Context,
	subscription Subscription,
	plan Plan,
) error {
	status := "active"
	if subscription.Status == "paused" {
		status = "paused"
	}
	if subscription.Status == "cancelled" || subscription.Status == "past_due" {
		status = "cancelled"
	}

	var expiresAt pgtype.Timestamptz
	if subscription.CurrentPeriodEnd != nil {
		expiresAt = pgtype.Timestamptz{
			Time:  subscription.CurrentPeriodEnd.UTC(),
			Valid: true,
		}
	}

	sql := `
INSERT INTO vpn_entitlements (
    user_id,
    plan,
    status,
    max_devices,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5
)
ON CONFLICT (user_id)
DO UPDATE
SET plan = EXCLUDED.plan,
    status = EXCLUDED.status,
    max_devices = EXCLUDED.max_devices,
    expires_at = EXCLUDED.expires_at,
    updated_at = now()`

	_, err := r.pool.Exec(
		ctx,
		sql,
		subscription.UserID,
		plan.Code,
		status,
		plan.MaxDevices,
		expiresAt,
	)

	return err
}

func (r *Repository) ListInvoices(ctx context.Context, userID string, limit int32) ([]Invoice, error) {
	sql := `
SELECT id::text, subscription_id::text, user_id::text, provider, provider_invoice_id,
       status, amount_cents, currency, paid_at, due_at, metadata, created_at, updated_at
FROM billing_invoices
WHERE ($1::uuid IS NULL OR user_id = $1)
ORDER BY created_at DESC
LIMIT $2`

	var uid pgtype.UUID
	if userID != "" {
		if err := uid.Scan(userID); err != nil {
			return nil, err
		}
	}

	rows, err := r.pool.Query(ctx, sql, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Invoice{}
	for rows.Next() {
		item, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *Repository) ClaimWebhookEvent(
	ctx context.Context,
	provider string,
	eventKey string,
	eventType string,
	payload []byte,
) (bool, error) {
	var claimed bool
	err := r.pool.QueryRow(ctx, `
INSERT INTO billing_webhook_events (provider, event_key, event_type, payload)
VALUES ($1, $2, $3, $4)
ON CONFLICT (provider, event_key) DO UPDATE
SET status = 'processing',
    payload = EXCLUDED.payload,
    attempts = billing_webhook_events.attempts + 1,
    last_error = '',
    updated_at = now()
WHERE billing_webhook_events.status IN ('failed', 'ignored')
RETURNING true`, provider, eventKey, eventType, payload).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return claimed, err
}

func (r *Repository) FinishWebhookEvent(
	ctx context.Context,
	provider string,
	eventKey string,
	status string,
	lastError string,
) error {
	_, err := r.pool.Exec(ctx, `
UPDATE billing_webhook_events
SET status = $3,
    last_error = $4,
    processed_at = CASE WHEN $3 = 'processed' THEN now() ELSE processed_at END,
    updated_at = now()
WHERE provider = $1 AND event_key = $2`, provider, eventKey, status, lastError)
	return err
}

func (r *Repository) ListRetryableWebhookPayloads(ctx context.Context, limit int) ([][]byte, error) {
	rows, err := r.pool.Query(ctx, `
SELECT payload
FROM billing_webhook_events
WHERE provider = 'yookassa'
  AND status = 'failed'
  AND updated_at <= now() - interval '1 minute'
ORDER BY updated_at
LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := [][]byte{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		items = append(items, payload)
	}
	return items, rows.Err()
}

func (r *Repository) CancelSubscriptionByPayment(
	ctx context.Context,
	provider string,
	paymentID string,
) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
SELECT user_id::text
FROM billing_invoices
WHERE provider = $1 AND provider_invoice_id = $2
ORDER BY created_at DESC
LIMIT 1`, provider, paymentID).Scan(&userID)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
UPDATE billing_subscriptions
SET status = 'cancelled', updated_at = now()
WHERE user_id = $1 AND status IN ('trialing', 'active', 'past_due', 'paused')`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
UPDATE vpn_entitlements
SET status = 'cancelled', updated_at = now()
WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) MarkPaymentInvoicePaid(
	ctx context.Context,
	provider string,
	paymentID string,
	userID string,
	plan Plan,
	metadata map[string]string,
) error {
	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	result, err := r.pool.Exec(ctx, `
UPDATE billing_invoices
SET status = 'paid', paid_at = now(), metadata = metadata || $4::jsonb, updated_at = now()
WHERE provider = $1 AND provider_invoice_id = $2 AND user_id = $3`, provider, paymentID, userID, rawMetadata)
	if err != nil {
		return err
	}
	if result.RowsAffected() > 0 {
		return nil
	}
	now := time.Now().UTC()
	_, err = r.CreateInvoice(ctx, CreateInvoiceRequest{
		UserID: userID, Status: "paid", AmountCents: plan.PriceCents,
		Currency: plan.Currency, Provider: provider, ProviderID: paymentID,
		PaidAt: &now, Metadata: map[string]any{"plan_code": plan.Code, "source": "webhook"},
	})
	return err
}

func scanInvoice(row pgx.Row) (Invoice, error) {
	var item Invoice
	var subscriptionID pgtype.Text
	var paidAt pgtype.Timestamptz
	var dueAt pgtype.Timestamptz
	var rawMetadata []byte

	err := row.Scan(
		&item.ID,
		&subscriptionID,
		&item.UserID,
		&item.Provider,
		&item.ProviderInvoiceID,
		&item.Status,
		&item.AmountCents,
		&item.Currency,
		&paidAt,
		&dueAt,
		&rawMetadata,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return Invoice{}, err
	}

	if subscriptionID.Valid {
		item.SubscriptionID = subscriptionID.String
	}
	if paidAt.Valid {
		item.PaidAt = &paidAt.Time
	}
	if dueAt.Valid {
		item.DueAt = &dueAt.Time
	}

	item.Metadata = map[string]any{}
	_ = json.Unmarshal(rawMetadata, &item.Metadata)

	return item, nil
}
