package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/X0JIO/nebula-api/internal/platform/web/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Node struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Host       string    `json:"host"`
	Port       int       `json:"port"`
	Country    string    `json:"country"`
	City       string    `json:"city"`
	Provider   string    `json:"provider"`
	Status     string    `json:"status"`
	Capacity   int       `json:"capacity"`
	Weight     int       `json:"weight"`
	Visibility string    `json:"visibility"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type NodeMetrics struct {
	CPUPercent     float64   `json:"cpu_percent"`
	MemoryPercent  float64   `json:"memory_percent"`
	DiskPercent    float64   `json:"disk_percent"`
	ActiveSessions int       `json:"active_sessions"`
	NetworkInBPS   int64     `json:"network_in_bps"`
	NetworkOutBPS  int64     `json:"network_out_bps"`
	CollectedAt    time.Time `json:"collected_at"`
}

type OperationNode struct {
	Node
	Health  string       `json:"health"`
	Metrics *NodeMetrics `json:"metrics,omitempty"`
}

type Incident struct {
	ID             string     `json:"id"`
	NodeID         string     `json:"node_id"`
	NodeName       string     `json:"node_name"`
	Kind           string     `json:"kind"`
	Severity       string     `json:"severity"`
	Status         string     `json:"status"`
	Message        string     `json:"message"`
	OpenedAt       time.Time  `json:"opened_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

func (n *Node) normalize() {
	n.Name = strings.TrimSpace(n.Name)
	n.Host = strings.TrimSpace(n.Host)
	n.Country = strings.ToUpper(strings.TrimSpace(n.Country))
	n.City = strings.TrimSpace(n.City)
	n.Provider = strings.TrimSpace(n.Provider)
	n.Status = strings.TrimSpace(n.Status)
	n.Visibility = strings.TrimSpace(n.Visibility)
	if n.Status == "" {
		n.Status = "active"
	}
	if n.Capacity == 0 {
		n.Capacity = 100
	}
	if n.Weight == 0 {
		n.Weight = 100
	}
	if n.Visibility == "" {
		n.Visibility = "public"
	}
}

func (n Node) validate() error {
	if n.Name == "" || net.ParseIP(n.Host) == nil {
		return errors.New("name and a valid IP host are required")
	}
	if n.Port < 1 || n.Port > 65535 || len(n.Country) != 2 || n.Capacity < 1 || n.Weight < 1 || n.Weight > 10000 {
		return errors.New("invalid node parameters")
	}
	if n.Status != "active" && n.Status != "maintenance" && n.Status != "drain" && n.Status != "disabled" && n.Status != "inactive" {
		return errors.New("invalid node status")
	}
	if n.Visibility != "public" && n.Visibility != "hidden" && n.Visibility != "premium" {
		return errors.New("invalid node visibility")
	}
	return nil
}

const nodeSelect = `SELECT id::text,name,host,port,country,city,provider,status,capacity,weight,visibility,created_at,updated_at FROM vpn_servers`

func scanNode(row pgx.Row) (Node, error) {
	var n Node
	err := row.Scan(&n.ID, &n.Name, &n.Host, &n.Port, &n.Country, &n.City, &n.Provider, &n.Status, &n.Capacity, &n.Weight, &n.Visibility, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

func (h *Handler) ListNodes(w http.ResponseWriter, r *http.Request) {
	if h.service.repository.pool == nil {
		http.Error(w, "database unavailable", 503)
		return
	}
	rows, err := h.service.repository.pool.Query(r.Context(), nodeSelect+` ORDER BY created_at DESC`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	items := []Node{}
	for rows.Next() {
		var n Node
		if err = rows.Scan(&n.ID, &n.Name, &n.Host, &n.Port, &n.Country, &n.City, &n.Provider, &n.Status, &n.Capacity, &n.Weight, &n.Visibility, &n.CreatedAt, &n.UpdatedAt); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		items = append(items, n)
	}
	writeJSON(w, 200, items)
}

func (h *Handler) CreateNode(w http.ResponseWriter, r *http.Request) { h.mutateNode(w, r, true) }
func (h *Handler) UpdateNode(w http.ResponseWriter, r *http.Request) { h.mutateNode(w, r, false) }
func (h *Handler) mutateNode(w http.ResponseWriter, r *http.Request, create bool) {
	var n Node
	if json.NewDecoder(r.Body).Decode(&n) != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	n.normalize()
	if err := n.validate(); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	tx, err := h.service.repository.pool.Begin(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer tx.Rollback(r.Context())
	var row pgx.Row
	action := "node.update"
	if create {
		action = "node.create"
		row = tx.QueryRow(r.Context(), `INSERT INTO vpn_servers(name,host,port,country,city,provider,status,capacity,weight,visibility) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id::text,name,host,port,country,city,provider,status,capacity,weight,visibility,created_at,updated_at`, n.Name, n.Host, n.Port, n.Country, n.City, n.Provider, n.Status, n.Capacity, n.Weight, n.Visibility)
	} else {
		id := chi.URLParam(r, "id")
		if uuid.Validate(id) != nil {
			http.Error(w, "invalid node id", 400)
			return
		}
		row = tx.QueryRow(r.Context(), `UPDATE vpn_servers SET name=$2,host=$3,port=$4,country=$5,city=$6,provider=$7,status=$8,capacity=$9,weight=$10,visibility=$11,updated_at=now() WHERE id=$1 RETURNING id::text,name,host,port,country,city,provider,status,capacity,weight,visibility,created_at,updated_at`, id, n.Name, n.Host, n.Port, n.Country, n.City, n.Provider, n.Status, n.Capacity, n.Weight, n.Visibility)
	}
	saved, err := scanNode(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "node not found", 404)
		} else {
			http.Error(w, err.Error(), 500)
		}
		return
	}
	var actor any
	if id := middleware.UserID(r.Context()); uuid.Validate(id) == nil {
		actor = id
	}
	meta, _ := json.Marshal(saved)
	_, err = tx.Exec(r.Context(), `INSERT INTO admin_audit_logs(actor_user_id,action,target_type,target_id,metadata) VALUES($1,$2,'node',$3,$4)`, actor, action, saved.ID, meta)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if create {
		writeJSON(w, 201, saved)
	} else {
		writeJSON(w, 200, saved)
	}
}

func (h *Handler) DeleteNode(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		http.Error(w, "invalid node id", 400)
		return
	}
	tx, err := h.service.repository.pool.Begin(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer tx.Rollback(r.Context())
	var actor any
	if actorID := middleware.UserID(r.Context()); uuid.Validate(actorID) == nil {
		actor = actorID
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO admin_audit_logs(actor_user_id,action,target_type,target_id) SELECT $2,'node.delete','node',id FROM vpn_servers WHERE id=$1`, id, actor)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tag, err := tx.Exec(r.Context(), `DELETE FROM vpn_servers WHERE id=$1`, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "node not found", 404)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(204)
}

func (m NodeMetrics) validate() error {
	if m.CPUPercent < 0 || m.CPUPercent > 100 || m.MemoryPercent < 0 || m.MemoryPercent > 100 || m.DiskPercent < 0 || m.DiskPercent > 100 || m.ActiveSessions < 0 || m.NetworkInBPS < 0 || m.NetworkOutBPS < 0 {
		return errors.New("invalid metrics")
	}
	return nil
}
func (h *Handler) RecordNodeMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		http.Error(w, "invalid node id", 400)
		return
	}
	var m NodeMetrics
	if json.NewDecoder(r.Body).Decode(&m) != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	if err := m.validate(); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if m.CollectedAt.IsZero() {
		m.CollectedAt = time.Now()
	}
	_, err := h.service.repository.pool.Exec(r.Context(), `INSERT INTO vpn_node_metrics(node_id,cpu_percent,memory_percent,disk_percent,active_sessions,network_in_bps,network_out_bps,collected_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, m.CPUPercent, m.MemoryPercent, m.DiskPercent, m.ActiveSessions, m.NetworkInBPS, m.NetworkOutBPS, m.CollectedAt)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 202, m)
}

func (h *Handler) Operations(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.repository.pool.Query(r.Context(), nodeSelect+` ORDER BY name`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	out := []OperationNode{}
	for rows.Next() {
		var n Node
		if err = rows.Scan(&n.ID, &n.Name, &n.Host, &n.Port, &n.Country, &n.City, &n.Provider, &n.Status, &n.Capacity, &n.Weight, &n.Visibility, &n.CreatedAt, &n.UpdatedAt); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		op := OperationNode{Node: n, Health: "offline"}
		var m NodeMetrics
		err = h.service.repository.pool.QueryRow(r.Context(), `SELECT cpu_percent,memory_percent,disk_percent,active_sessions,network_in_bps,network_out_bps,collected_at FROM vpn_node_metrics WHERE node_id=$1 ORDER BY collected_at DESC LIMIT 1`, n.ID).Scan(&m.CPUPercent, &m.MemoryPercent, &m.DiskPercent, &m.ActiveSessions, &m.NetworkInBPS, &m.NetworkOutBPS, &m.CollectedAt)
		if err == nil {
			op.Metrics = &m
			age := time.Since(m.CollectedAt)
			if age <= 90*time.Second {
				op.Health = "online"
				if m.CPUPercent >= 90 || m.MemoryPercent >= 90 || m.DiskPercent >= 90 {
					op.Health = "degraded"
				}
			}
		}
		out = append(out, op)
	}
	writeJSON(w, 200, out)
}

func (h *Handler) ListIncidents(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.repository.pool.Query(r.Context(), `SELECT i.id::text,i.node_id::text,n.name,i.kind,i.severity,i.status,i.message,i.opened_at,i.acknowledged_at,i.resolved_at FROM vpn_incidents i JOIN vpn_servers n ON n.id=i.node_id ORDER BY i.opened_at DESC LIMIT 200`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	items := []Incident{}
	for rows.Next() {
		var x Incident
		if err = rows.Scan(&x.ID, &x.NodeID, &x.NodeName, &x.Kind, &x.Severity, &x.Status, &x.Message, &x.OpenedAt, &x.AcknowledgedAt, &x.ResolvedAt); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		items = append(items, x)
	}
	writeJSON(w, 200, items)
}
func (h *Handler) ScanIncidents(w http.ResponseWriter, r *http.Request) {
	count, err := h.service.repository.ScanIncidents(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, map[string]int64{"changes": count})
}
func (h *Handler) AcknowledgeIncident(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		http.Error(w, "invalid incident id", 400)
		return
	}
	actor := middleware.UserID(r.Context())
	tag, err := h.service.repository.pool.Exec(r.Context(), `UPDATE vpn_incidents SET status='acknowledged',acknowledged_at=now(),acknowledged_by=NULLIF($2,'')::uuid WHERE id=$1 AND status='open'`, id, actor)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "open incident not found", 404)
		return
	}
	w.WriteHeader(204)
}

func (h *Handler) SetNodeStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		http.Error(w, "invalid node id", 400)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	if req.Status != "active" && req.Status != "maintenance" && req.Status != "drain" && req.Status != "disabled" {
		http.Error(w, "invalid node status", 400)
		return
	}
	tx, err := h.service.repository.pool.Begin(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer tx.Rollback(r.Context())
	tag, err := tx.Exec(r.Context(), `UPDATE vpn_servers SET status=$2,updated_at=now() WHERE id=$1`, id, req.Status)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "node not found", 404)
		return
	}
	meta, _ := json.Marshal(map[string]string{"source": "telegram", "status": req.Status})
	if _, err = tx.Exec(r.Context(), `INSERT INTO admin_audit_logs(action,target_type,target_id,metadata) VALUES('node.status','node',$1,$2)`, id, meta); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, map[string]string{"id": id, "status": req.Status})
}

func incidentMessage(node, kind string) string {
	return fmt.Sprintf("Nebula VPN: node %s is %s", node, kind)
}
