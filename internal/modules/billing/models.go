package billing

import "time"

type Plan struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceCents  int64     `json:"price_cents"`
	Currency    string    `json:"currency"`
	Interval    string    `json:"interval"`
	MaxDevices  int32     `json:"max_devices"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Subscription struct {
	ID                     string     `json:"id"`
	UserID                 string     `json:"user_id"`
	PlanID                 string     `json:"plan_id"`
	PlanCode               string     `json:"plan_code"`
	Status                 string     `json:"status"`
	Provider               string     `json:"provider"`
	ProviderSubscriptionID string     `json:"provider_subscription_id,omitempty"`
	CurrentPeriodStart     time.Time  `json:"current_period_start"`
	CurrentPeriodEnd       *time.Time `json:"current_period_end,omitempty"`
	CancelAtPeriodEnd      bool       `json:"cancel_at_period_end"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type Invoice struct {
	ID                string         `json:"id"`
	SubscriptionID    string         `json:"subscription_id,omitempty"`
	UserID            string         `json:"user_id"`
	Provider          string         `json:"provider"`
	ProviderInvoiceID string         `json:"provider_invoice_id,omitempty"`
	Status            string         `json:"status"`
	AmountCents       int64          `json:"amount_cents"`
	Currency          string         `json:"currency"`
	PaidAt            *time.Time     `json:"paid_at,omitempty"`
	DueAt             *time.Time     `json:"due_at,omitempty"`
	Metadata          map[string]any `json:"metadata"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type CreateSubscriptionRequest struct {
	UserID            string     `json:"user_id"`
	PlanCode          string     `json:"plan_code"`
	Status            string     `json:"status"`
	Provider          string     `json:"provider"`
	ProviderID        string     `json:"provider_subscription_id"`
	PeriodStart       *time.Time `json:"current_period_start,omitempty"`
	PeriodEnd         *time.Time `json:"current_period_end,omitempty"`
	CreatePaidInvoice bool       `json:"create_paid_invoice"`
}

type CreateInvoiceRequest struct {
	UserID         string         `json:"user_id"`
	SubscriptionID string         `json:"subscription_id,omitempty"`
	Status         string         `json:"status"`
	AmountCents    int64          `json:"amount_cents"`
	Currency       string         `json:"currency"`
	Provider       string         `json:"provider"`
	ProviderID     string         `json:"provider_invoice_id"`
	PaidAt         *time.Time     `json:"paid_at,omitempty"`
	DueAt          *time.Time     `json:"due_at,omitempty"`
	Metadata       map[string]any `json:"metadata"`
}

type CheckoutRequest struct {
	PlanCode string `json:"plan_code"`
}

type CheckoutResponse struct {
	PaymentID       string `json:"payment_id"`
	Status          string `json:"status"`
	ConfirmationURL string `json:"confirmation_url"`
}
