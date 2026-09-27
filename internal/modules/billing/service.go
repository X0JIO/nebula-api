package billing

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidPlan               = errors.New("invalid billing plan")
	ErrInvalidSubscriptionStatus = errors.New("invalid subscription status")
	ErrInvalidInvoiceStatus      = errors.New("invalid invoice status")
)

type Service struct {
	repository *Repository
	reconciler interface {
		Sync(context.Context) error
	}
}

func NewService(
	repository *Repository,
	reconciler ...interface {
		Sync(context.Context) error
	},
) *Service {
	service := &Service{repository: repository}
	if len(reconciler) > 0 {
		service.reconciler = reconciler[0]
	}
	return service
}

func (s *Service) ListPublicPlans(ctx context.Context) ([]Plan, error) {
	return s.repository.ListPlans(ctx, true)
}

func (s *Service) ListPlans(ctx context.Context) ([]Plan, error) {
	return s.repository.ListPlans(ctx, false)
}

func (s *Service) CreateSubscription(
	ctx context.Context,
	req CreateSubscriptionRequest,
) (Subscription, error) {
	if req.Status == "" {
		req.Status = "active"
	}
	if req.Provider == "" {
		req.Provider = "manual"
	}
	if req.PeriodStart == nil {
		now := time.Now().UTC()
		req.PeriodStart = &now
	}

	switch req.Status {
	case "trialing", "active", "past_due", "paused", "cancelled":
	default:
		return Subscription{}, ErrInvalidSubscriptionStatus
	}

	plan, err := s.repository.GetPlanByCode(ctx, req.PlanCode)
	if err != nil {
		return Subscription{}, ErrInvalidPlan
	}

	if req.PeriodEnd == nil && plan.Interval == "month" {
		end := req.PeriodStart.AddDate(0, 1, 0)
		req.PeriodEnd = &end
	}
	if req.PeriodEnd == nil && plan.Interval == "year" {
		end := req.PeriodStart.AddDate(1, 0, 0)
		req.PeriodEnd = &end
	}

	subscription, err := s.repository.UpsertSubscription(ctx, req, plan)
	if err != nil {
		return Subscription{}, err
	}

	if err := s.repository.UpsertVPNEntitlementFromSubscription(
		ctx,
		subscription,
		plan,
	); err != nil {
		return Subscription{}, err
	}

	if req.CreatePaidInvoice {
		now := time.Now().UTC()
		if _, err := s.repository.CreateInvoice(ctx, CreateInvoiceRequest{
			UserID:         subscription.UserID,
			SubscriptionID: subscription.ID,
			Status:         "paid",
			AmountCents:    plan.PriceCents,
			Currency:       plan.Currency,
			Provider:       req.Provider,
			ProviderID:     req.ProviderID,
			PaidAt:         &now,
			Metadata: map[string]any{
				"plan_code": plan.Code,
				"source":    "admin_manual_subscription",
			},
		}); err != nil {
			return Subscription{}, err
		}
	}

	if s.reconciler != nil {
		if err := s.reconciler.Sync(ctx); err != nil {
			return Subscription{}, err
		}
	}

	return subscription, nil
}

func (s *Service) ListSubscriptions(ctx context.Context) ([]Subscription, error) {
	return s.repository.ListSubscriptions(ctx)
}

func (s *Service) CreateInvoice(
	ctx context.Context,
	req CreateInvoiceRequest,
) (Invoice, error) {
	if req.Status == "" {
		req.Status = "open"
	}
	if req.Currency == "" {
		req.Currency = "RUB"
	}
	if req.Provider == "" {
		req.Provider = "manual"
	}

	switch req.Status {
	case "draft", "open", "paid", "void", "failed":
	default:
		return Invoice{}, ErrInvalidInvoiceStatus
	}

	return s.repository.CreateInvoice(ctx, req)
}

func (s *Service) ListInvoices(
	ctx context.Context,
	userID string,
	limit int32,
) ([]Invoice, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	return s.repository.ListInvoices(ctx, userID, limit)
}
