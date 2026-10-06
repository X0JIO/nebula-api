package billing

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/X0JIO/nebula-api/internal/platform/web/middleware"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service   *Service
	yookassa  *YooKassaClient
	returnURL string
}

func (h *Handler) VerifyPayment(w http.ResponseWriter, r *http.Request) {
	verification, err := h.service.VerifyYooKassaPayment(r.Context(), chi.URLParam(r, "id"), h.yookassa)
	if err != nil {
		status := http.StatusBadGateway
		if errors.Is(err, ErrWebhookNotConfigured) {
			status = http.StatusServiceUnavailable
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, http.StatusOK, verification)
}

func (h *Handler) ProviderStatus(w http.ResponseWriter, _ *http.Request) {
	configured := h.yookassa != nil && h.yookassa.Configured()
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":   "yookassa",
		"configured": configured,
		"ready":      configured,
	})
}

func NewHandler(service *Service, returnURL string, yookassa ...*YooKassaClient) *Handler {
	handler := &Handler{service: service, returnURL: returnURL}
	if len(yookassa) > 0 {
		handler.yookassa = yookassa[0]
	}
	return handler
}

func (h *Handler) CreateCheckout(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	checkout, err := h.service.CreateYooKassaCheckout(r.Context(), userID, req.PlanCode, h.returnURL, h.yookassa)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, checkout)
}

func (h *Handler) YooKassaWebhook(w http.ResponseWriter, r *http.Request) {
	if h.yookassa == nil {
		http.Error(w, ErrWebhookNotConfigured.Error(), http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.service.ProcessYooKassaWebhook(r.Context(), payload, h.yookassa); err != nil {
		if errors.Is(err, ErrInvalidWebhook) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) PublicPlans(
	w http.ResponseWriter,
	r *http.Request,
) {
	plans, err := h.service.ListPublicPlans(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, plans)
}

func (h *Handler) AdminPlans(
	w http.ResponseWriter,
	r *http.Request,
) {
	plans, err := h.service.ListPlans(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, plans)
}

func (h *Handler) CreateSubscription(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	subscription, err := h.service.CreateSubscription(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, subscription)
}

func (h *Handler) ListSubscriptions(
	w http.ResponseWriter,
	r *http.Request,
) {
	subscriptions, err := h.service.ListSubscriptions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, subscriptions)
}

func (h *Handler) CreateInvoice(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	invoice, err := h.service.CreateInvoice(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, invoice)
}

func (h *Handler) ListInvoices(
	w http.ResponseWriter,
	r *http.Request,
) {
	limit := int32(50)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = int32(value)
	}

	invoices, err := h.service.ListInvoices(
		r.Context(),
		r.URL.Query().Get("user_id"),
		limit,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, invoices)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	v any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
