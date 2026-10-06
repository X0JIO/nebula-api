package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/X0JIO/nebula-api/internal/modules/users"
	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"
)

type Handler struct {
	service        *Service
	telegramAccess *TelegramAccess
}

func NewHandler(service *Service, telegramAccess ...*TelegramAccess) *Handler {
	h := &Handler{
		service: service,
	}
	if len(telegramAccess) > 0 {
		h.telegramAccess = telegramAccess[0]
	}
	return h
}

type roleRequest struct {
	Role string `json:"role"`
}

type statusRequest struct {
	Status string `json:"status"`
}

type vpnAccessResponse struct {
	ID         string  `json:"id"`
	UserID     string  `json:"user_id"`
	Plan       string  `json:"plan"`
	Status     string  `json:"status"`
	MaxDevices int32   `json:"max_devices"`
	ExpiresAt  *string `json:"expires_at,omitempty"`
}

// Dashboard godoc
//
//	@Summary		Admin dashboard
//	@Description	Get dashboard statistics
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	Dashboard
//	@Failure		403	{string}	string
//	@Router			/admin/dashboard [get]
func (h *Handler) Dashboard(
	w http.ResponseWriter,
	r *http.Request,
) {
	stats, err := h.service.Dashboard(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

// ListUsers godoc
//
//	@Summary		List users
//	@Description	Get list of users
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{array}		users.UserResponse
//	@Failure		403	{string}	string
//	@Router			/admin/users [get]
func (h *Handler) ListUsers(
	w http.ResponseWriter,
	r *http.Request,
) {
	list, err := h.service.ListUsers(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := make([]users.UserResponse, 0, len(list))

	for _, u := range list {
		resp = append(resp, users.ToResponse(u))
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetUser godoc
//
//	@Summary		Get user
//	@Description	Get user by ID
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	users.UserResponse
//	@Failure		403	{string}	string
//	@Failure		404	{string}	string
//	@Router			/admin/users/{id} [get]
func (h *Handler) GetUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	user, err := h.service.GetUser(r.Context(), id)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		users.ToResponse(user),
	)
}

// ChangeRole godoc
//
//	@Summary		Change user role
//	@Description	Change the role of a user
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	users.UserResponse
//	@Failure		403	{string}	string
//	@Failure		404	{string}	string
//	@Router			/admin/users/{id}/role [put]
func (h *Handler) ChangeRole(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r, "id")

	var req roleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(
			w,
			"invalid request",
			http.StatusBadRequest,
		)
		return
	}

	user, err := h.service.ChangeRole(
		r.Context(),
		id,
		req.Role,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		users.ToResponse(user),
	)
}

// ChangeStatus godoc
//
//	@Summary		Change user status
//	@Description	Change the status of a user
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	users.UserResponse
//	@Failure		403	{string}	string
//	@Failure		404	{string}	string
//	@Router			/admin/users/{id}/status [put]
func (h *Handler) ChangeStatus(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r, "id")

	var req statusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(
			w,
			"invalid request",
			http.StatusBadRequest,
		)
		return
	}

	user, err := h.service.ChangeStatus(
		r.Context(),
		id,
		req.Status,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		users.ToResponse(user),
	)
}

// DeleteUser godoc
//
//	@Summary		Delete user
//	@Description	Delete a user by ID
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		204	{string}	string
//	@Failure		403	{string}	string
//	@Failure		404	{string}	string
//	@Router			/admin/users/{id} [delete]
func (h *Handler) DeleteUser(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r, "id")

	if err := h.service.DeleteUser(
		r.Context(),
		id,
	); err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// VPNDashboard godoc
//
//	@Summary		VPN dashboard
//	@Description	Get commercial VPN counters and traffic totals for admin dashboard
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{object}	VPNDashboard
//	@Failure		403	{string}	string
//	@Router			/admin/vpn/dashboard [get]
func (h *Handler) VPNDashboard(
	w http.ResponseWriter,
	r *http.Request,
) {

	dashboard, err := h.service.VPNDashboard(r.Context())
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		dashboard,
	)
}

func (h *Handler) VPNUsageHistory(w http.ResponseWriter, r *http.Request) {
	days := 30
	if raw := r.URL.Query().Get("days"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 366 {
			http.Error(w, "days must be between 1 and 366", http.StatusBadRequest)
			return
		}
		days = value
	}

	items, err := h.service.VPNUsageHistory(r.Context(), days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// ListVPNEntitlements godoc
//
//	@Summary		List VPN entitlements
//	@Description	Get users with commercial VPN access, device counts, and traffic stats
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Success		200	{array}	VPNEntitlementResponse
//	@Failure		403	{string}	string
//	@Router			/admin/vpn/entitlements [get]
func (h *Handler) ListVPNEntitlements(
	w http.ResponseWriter,
	r *http.Request,
) {

	entitlements, err := h.service.ListVPNEntitlements(r.Context())
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		entitlements,
	)
}

// ListAuditLogs godoc
//
//	@Summary		List admin audit logs
//	@Description	Get latest admin audit events
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Param			limit	query		int	false	"Limit"
//	@Success		200		{array}	AuditLogResponse
//	@Failure		403		{string}	string
//	@Router			/admin/audit [get]
func (h *Handler) ListAuditLogs(
	w http.ResponseWriter,
	r *http.Request,
) {

	limit := int32(50)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			http.Error(
				w,
				"invalid limit",
				http.StatusBadRequest,
			)
			return
		}

		limit = int32(value)
	}

	logs, err := h.service.ListAuditLogs(
		r.Context(),
		limit,
	)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		logs,
	)
}

// VPNConnection godoc
//
//	@Summary		Get VPN connection bundle
//	@Description	Get public connection parameters, subscription URLs, devices, and configs for a user
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	VPNConnectionResponse
//	@Failure		400	{string}	string
//	@Failure		403	{string}	string
//	@Router			/admin/users/{id}/vpn-connection [get]
func (h *Handler) VPNConnection(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r, "id")

	connection, err := h.service.VPNConnection(
		r.Context(),
		id,
	)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		connection,
	)
}

// GrantVPNAccess godoc
//
//	@Summary		Grant VPN access
//	@Description	Create or update a user's commercial VPN entitlement
//	@Tags			Admin
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string					true	"User ID"
//	@Param			request	body		GrantVPNAccessRequest	true	"VPN access request"
//	@Success		200		{object}	vpnAccessResponse
//	@Failure		400		{string}	string
//	@Failure		403		{string}	string
//	@Router			/admin/users/{id}/vpn-access [put]
func (h *Handler) GrantVPNAccess(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r, "id")

	var req GrantVPNAccessRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(
			w,
			"invalid request",
			http.StatusBadRequest,
		)
		return
	}

	entitlement, err := h.service.GrantVPNAccess(
		r.Context(),
		id,
		req,
	)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		toVPNAccessResponse(entitlement),
	)
}

// PauseVPNAccess godoc
//
//	@Summary		Pause VPN access
//	@Description	Pause a user's VPN entitlement and sync Xray
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	vpnAccessResponse
//	@Failure		400	{string}	string
//	@Failure		403	{string}	string
//	@Router			/admin/users/{id}/vpn-access/pause [post]
func (h *Handler) PauseVPNAccess(
	w http.ResponseWriter,
	r *http.Request,
) {

	h.updateVPNAccessStatus(
		w,
		r,
		h.service.PauseVPNAccess,
	)
}

// ResumeVPNAccess godoc
//
//	@Summary		Resume VPN access
//	@Description	Resume a user's VPN entitlement and sync Xray
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	vpnAccessResponse
//	@Failure		400	{string}	string
//	@Failure		403	{string}	string
//	@Router			/admin/users/{id}/vpn-access/resume [post]
func (h *Handler) ResumeVPNAccess(
	w http.ResponseWriter,
	r *http.Request,
) {

	h.updateVPNAccessStatus(
		w,
		r,
		h.service.ResumeVPNAccess,
	)
}

// CancelVPNAccess godoc
//
//	@Summary		Cancel VPN access
//	@Description	Cancel a user's VPN entitlement and sync Xray
//	@Tags			Admin
//	@Security		BearerAuth
//	@Produce		json
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	vpnAccessResponse
//	@Failure		400	{string}	string
//	@Failure		403	{string}	string
//	@Router			/admin/users/{id}/vpn-access/cancel [post]
func (h *Handler) CancelVPNAccess(
	w http.ResponseWriter,
	r *http.Request,
) {

	h.updateVPNAccessStatus(
		w,
		r,
		h.service.CancelVPNAccess,
	)
}

func (h *Handler) updateVPNAccessStatus(
	w http.ResponseWriter,
	r *http.Request,
	update func(context.Context, string) (db.VpnEntitlement, error),
) {

	id := chi.URLParam(r, "id")

	entitlement, err := update(
		r.Context(),
		id,
	)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		toVPNAccessResponse(entitlement),
	)
}

func toVPNAccessResponse(
	entitlement db.VpnEntitlement,
) vpnAccessResponse {

	var expiresAt *string
	if entitlement.ExpiresAt.Valid {
		value := entitlement.ExpiresAt.Time.Format("2006-01-02T15:04:05Z07:00")
		expiresAt = &value
	}

	return vpnAccessResponse{
		ID:         entitlement.ID.String(),
		UserID:     entitlement.UserID.String(),
		Plan:       entitlement.Plan,
		Status:     entitlement.Status,
		MaxDevices: entitlement.MaxDevices,
		ExpiresAt:  expiresAt,
	}
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	v any,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(v)
}
