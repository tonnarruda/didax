package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Administradores e busca global de usuários (DIDAX-BACKOFFICE-001 §3.3, §3.7).

type adminOperatorResponse struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

type createOperatorRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type operatorRoleRequest struct {
	Role string `json:"role"`
}

type userSearchItem struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email,omitempty"`
	Username    string     `json:"username,omitempty"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	SchoolID    string     `json:"school_id"`
	SchoolName  string     `json:"school_name"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

func (s *Server) registerBackofficeAdmin(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/operators", s.operatorCan(operator.PermAdmins, s.boListOperators))
	mux.HandleFunc("POST /v1/backoffice/operators", s.operatorCan(operator.PermAdmins, s.boCreateOperator))
	mux.HandleFunc("PATCH /v1/backoffice/operators/{id}/role", s.operatorCan(operator.PermAdmins, s.boOperatorRole))
	mux.HandleFunc("POST /v1/backoffice/operators/{id}/disable", s.operatorCan(operator.PermAdmins, s.boOperatorStatus(operator.StatusDisabled)))
	mux.HandleFunc("POST /v1/backoffice/operators/{id}/enable", s.operatorCan(operator.PermAdmins, s.boOperatorStatus(operator.StatusActive)))
	mux.HandleFunc("GET /v1/backoffice/users", s.operatorCan(operator.PermUsersRead, s.boSearchUsers))
}

func toAdminOperator(o *operator.Operator) adminOperatorResponse {
	var last *time.Time
	if o.LastLoginAt != nil {
		t := o.LastLoginAt.UTC()
		last = &t
	}
	return adminOperatorResponse{
		ID: o.ID, Email: o.Email, Name: o.Name, Role: string(o.EffectiveRole()), Status: string(o.Status),
		CreatedAt: o.CreatedAt.UTC(), LastLoginAt: last,
	}
}

func (s *Server) boListOperators(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListOperators(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]adminOperatorResponse, 0, len(list))
	for _, o := range list {
		items = append(items, toAdminOperator(o))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boCreateOperator(w http.ResponseWriter, r *http.Request) {
	var req createOperatorRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	role, err := operator.ParseRole(req.Role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	o, password, err := s.backoffice.AddOperator(r.Context(), req.Email, req.Name, role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// A senha temporária sai só nesta resposta (no-store) e nunca é gravada em log.
	writeJSON(w, http.StatusCreated, map[string]any{"operator": toAdminOperator(o), "temporary_password": password})
}

func (s *Server) boOperatorRole(w http.ResponseWriter, r *http.Request) {
	var req operatorRoleRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	role, err := operator.ParseRole(req.Role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	o, err := s.backoffice.SetOperatorRole(r.Context(), r.PathValue("id"), role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAdminOperator(o))
}

func (s *Server) boOperatorStatus(status operator.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o, err := s.backoffice.SetOperatorStatusByID(r.Context(), r.PathValue("id"), status)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, toAdminOperator(o))
	}
}

func (s *Server) boSearchUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 25
	}
	res, err := s.backoffice.SearchUsers(r.Context(), ports.UserSearchFilter{
		Query: q.Get("q"), TenantID: q.Get("school_id"), Role: q.Get("role"), Status: q.Get("status"),
		Offset: (page - 1) * size, Limit: size,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": toUserSearchItems(res.Items), "total": res.Total, "page": page, "page_size": size,
	})
}

func toUserSearchItems(list []backoffice.UserListItem) []userSearchItem {
	out := make([]userSearchItem, 0, len(list))
	for _, u := range list {
		var last *time.Time
		if u.LastLoginAt != nil {
			t := u.LastLoginAt.UTC()
			last = &t
		}
		out = append(out, userSearchItem{
			ID: u.ID, Name: u.Name, Email: u.Email, Username: u.Username, Role: string(u.Role), Status: string(u.Status),
			SchoolID: u.SchoolID, SchoolName: u.SchoolName, CreatedAt: u.CreatedAt.UTC(), LastLoginAt: last,
		})
	}
	return out
}
