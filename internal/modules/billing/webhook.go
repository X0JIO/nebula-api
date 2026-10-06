package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrWebhookNotConfigured = errors.New("YooKassa webhook is not configured")
	ErrInvalidWebhook       = errors.New("invalid YooKassa webhook")
)

type YooKassaClient struct {
	shopID    string
	secretKey string
	baseURL   string
	client    *http.Client
}

func (c *YooKassaClient) Configured() bool {
	return c != nil && c.shopID != "" && c.secretKey != "" && c.baseURL != ""
}

func NewYooKassaClient(shopID, secretKey, baseURL string, timeout time.Duration) *YooKassaClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &YooKassaClient{
		shopID: shopID, secretKey: secretKey, baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{Timeout: timeout},
	}
}

type yooAmount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type yooPayment struct {
	ID           string            `json:"id"`
	Status       string            `json:"status"`
	Paid         bool              `json:"paid"`
	Amount       yooAmount         `json:"amount"`
	Metadata     map[string]string `json:"metadata"`
	Confirmation struct {
		ConfirmationURL string `json:"confirmation_url"`
	} `json:"confirmation"`
}

type PaymentVerification struct {
	ID       string            `json:"id"`
	Status   string            `json:"status"`
	Paid     bool              `json:"paid"`
	Amount   string            `json:"amount"`
	Currency string            `json:"currency"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

func (s *Service) VerifyYooKassaPayment(ctx context.Context, id string, client *YooKassaClient) (PaymentVerification, error) {
	if strings.TrimSpace(id) == "" {
		return PaymentVerification{}, errors.New("payment id is required")
	}
	if client == nil {
		return PaymentVerification{}, ErrWebhookNotConfigured
	}
	payment, err := client.payment(ctx, strings.TrimSpace(id))
	if err != nil {
		return PaymentVerification{}, err
	}
	return PaymentVerification{
		ID: payment.ID, Status: payment.Status, Paid: payment.Paid,
		Amount: payment.Amount.Value, Currency: payment.Amount.Currency, Metadata: payment.Metadata,
	}, nil
}

type yooWebhook struct {
	Type   string          `json:"type"`
	Event  string          `json:"event"`
	Object json.RawMessage `json:"object"`
}

type yooRefund struct {
	ID        string    `json:"id"`
	PaymentID string    `json:"payment_id"`
	Status    string    `json:"status"`
	Amount    yooAmount `json:"amount"`
}

func (c *YooKassaClient) payment(ctx context.Context, id string) (yooPayment, error) {
	var payment yooPayment
	if err := c.get(ctx, "/payments/"+id, &payment); err != nil {
		return yooPayment{}, err
	}
	return payment, nil
}

func (c *YooKassaClient) refund(ctx context.Context, id string) (yooRefund, error) {
	var refund yooRefund
	if err := c.get(ctx, "/refunds/"+id, &refund); err != nil {
		return yooRefund{}, err
	}
	return refund, nil
}

func (c *YooKassaClient) createPayment(ctx context.Context, userID string, plan Plan, returnURL string) (yooPayment, error) {
	if c.shopID == "" || c.secretKey == "" || returnURL == "" {
		return yooPayment{}, ErrWebhookNotConfigured
	}
	payload := map[string]any{
		"amount": map[string]string{
			"value": fmt.Sprintf("%d.%02d", plan.PriceCents/100, plan.PriceCents%100), "currency": plan.Currency,
		},
		"capture":      true,
		"description":  "Nebula VPN: " + plan.Name,
		"confirmation": map[string]string{"type": "redirect", "return_url": returnURL},
		"metadata":     map[string]string{"user_id": userID, "plan_code": plan.Code},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return yooPayment{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/payments", bytes.NewReader(body))
	if err != nil {
		return yooPayment{}, err
	}
	req.SetBasicAuth(c.shopID, c.secretKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Idempotence-Key", uuid.NewString())
	resp, err := c.client.Do(req)
	if err != nil {
		return yooPayment{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return yooPayment{}, fmt.Errorf("create YooKassa payment failed (%d): %s", resp.StatusCode, bytes.TrimSpace(raw))
	}
	var payment yooPayment
	if err := json.NewDecoder(resp.Body).Decode(&payment); err != nil {
		return yooPayment{}, err
	}
	return payment, nil
}

func (s *Service) CreateYooKassaCheckout(
	ctx context.Context,
	userID string,
	planCode string,
	returnURL string,
	client *YooKassaClient,
) (CheckoutResponse, error) {
	plan, err := s.repository.GetPlanByCode(ctx, planCode)
	if err != nil || !plan.Active {
		return CheckoutResponse{}, ErrInvalidPlan
	}
	payment, err := client.createPayment(ctx, userID, plan, returnURL)
	if err != nil {
		return CheckoutResponse{}, err
	}
	if _, err := s.repository.CreateInvoice(ctx, CreateInvoiceRequest{
		UserID: userID, Status: "open", AmountCents: plan.PriceCents,
		Currency: plan.Currency, Provider: "yookassa", ProviderID: payment.ID,
		Metadata: map[string]any{"plan_code": plan.Code, "source": "checkout"},
	}); err != nil {
		return CheckoutResponse{}, err
	}
	return CheckoutResponse{
		PaymentID: payment.ID, Status: payment.Status,
		ConfirmationURL: payment.Confirmation.ConfirmationURL,
	}, nil
}

func (c *YooKassaClient) get(ctx context.Context, path string, result any) error {
	if c.shopID == "" || c.secretKey == "" {
		return ErrWebhookNotConfigured
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.shopID, c.secretKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("YooKassa verification failed (%d): %s", resp.StatusCode, bytes.TrimSpace(body))
	}
	return json.NewDecoder(resp.Body).Decode(result)
}

func (s *Service) ProcessYooKassaWebhook(ctx context.Context, payload []byte, client *YooKassaClient) error {
	var notification yooWebhook
	if err := json.Unmarshal(payload, &notification); err != nil || notification.Type != "notification" {
		return ErrInvalidWebhook
	}

	var objectID string
	var paymentID string
	switch notification.Event {
	case "payment.succeeded", "payment.canceled":
		var payment yooPayment
		if err := json.Unmarshal(notification.Object, &payment); err != nil {
			return ErrInvalidWebhook
		}
		objectID, paymentID = payment.ID, payment.ID
	case "refund.succeeded":
		var refund yooRefund
		if err := json.Unmarshal(notification.Object, &refund); err != nil {
			return ErrInvalidWebhook
		}
		objectID, paymentID = refund.ID, refund.PaymentID
	default:
		return nil
	}
	if objectID == "" || paymentID == "" {
		return ErrInvalidWebhook
	}

	eventKey := notification.Event + ":" + objectID
	claimed, err := s.repository.ClaimWebhookEvent(ctx, "yookassa", eventKey, notification.Event, payload)
	if err != nil || !claimed {
		return err
	}

	processErr := s.processVerifiedYooKassaEvent(ctx, notification.Event, objectID, paymentID, client)
	status := "processed"
	message := ""
	if processErr != nil {
		status = "failed"
		message = processErr.Error()
	}
	if err := s.repository.FinishWebhookEvent(ctx, "yookassa", eventKey, status, message); err != nil {
		return err
	}
	return processErr
}

func (s *Service) processVerifiedYooKassaEvent(
	ctx context.Context,
	event string,
	objectID string,
	paymentID string,
	client *YooKassaClient,
) error {
	switch event {
	case "payment.succeeded":
		payment, err := client.payment(ctx, paymentID)
		if err != nil {
			return err
		}
		if payment.Status != "succeeded" || !payment.Paid {
			return ErrInvalidWebhook
		}
		userID := payment.Metadata["user_id"]
		planCode := payment.Metadata["plan_code"]
		if userID == "" || planCode == "" {
			return fmt.Errorf("%w: user_id and plan_code metadata are required", ErrInvalidWebhook)
		}
		amountCents, err := decimalToCents(payment.Amount.Value)
		if err != nil {
			return err
		}
		plan, err := s.repository.GetPlanByCode(ctx, planCode)
		if err != nil {
			return ErrInvalidPlan
		}
		if plan.PriceCents != amountCents || !strings.EqualFold(plan.Currency, payment.Amount.Currency) {
			return fmt.Errorf("%w: payment amount does not match plan", ErrInvalidWebhook)
		}
		_, err = s.CreateSubscription(ctx, CreateSubscriptionRequest{
			UserID: userID, PlanCode: planCode, Status: "active", Provider: "yookassa",
			ProviderID: payment.ID, CreatePaidInvoice: false,
		})
		if err != nil {
			return err
		}
		return s.repository.MarkPaymentInvoicePaid(ctx, "yookassa", payment.ID, userID, plan, payment.Metadata)

	case "payment.canceled":
		payment, err := client.payment(ctx, paymentID)
		if err != nil {
			return err
		}
		if payment.Status != "canceled" {
			return ErrInvalidWebhook
		}
		return nil

	case "refund.succeeded":
		refund, err := client.refund(ctx, objectID)
		if err != nil {
			return err
		}
		if refund.Status != "succeeded" || refund.PaymentID != paymentID {
			return ErrInvalidWebhook
		}
		if err := s.repository.CancelSubscriptionByPayment(ctx, "yookassa", paymentID); err != nil {
			return err
		}
		if s.reconciler != nil {
			return s.reconciler.Sync(ctx)
		}
	}
	return nil
}

func decimalToCents(value string) (int64, error) {
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, ErrInvalidWebhook
	}
	fraction := "00"
	if len(parts) == 2 {
		fraction = parts[1]
		if len(fraction) == 1 {
			fraction += "0"
		}
		if len(fraction) != 2 {
			return 0, ErrInvalidWebhook
		}
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return 0, ErrInvalidWebhook
	}
	cents, err := strconv.ParseInt(fraction, 10, 64)
	if err != nil {
		return 0, ErrInvalidWebhook
	}
	return whole*100 + cents, nil
}
