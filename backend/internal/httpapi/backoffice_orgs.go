package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/organization"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Organizações (DIDAX-BACKOFFICE2.0 RF-002, RF-003).
func (s *Server) registerBackofficeOrgs(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/organizations", s.operatorCan(operator.PermOrgsRead, s.boListOrgs))
	mux.HandleFunc("POST /v1/backoffice/organizations", s.operatorCan(operator.PermOrgsWrite, s.boCreateOrg))
	mux.HandleFunc("GET /v1/backoffice/organizations/{id}", s.operatorCan(operator.PermOrgsRead, s.boGetOrg))
	mux.HandleFunc("PATCH /v1/backoffice/organizations/{id}", s.operatorCan(operator.PermOrgsWrite, s.boUpdateOrg))
	mux.HandleFunc("DELETE /v1/backoffice/organizations/{id}", s.operatorCan(operator.PermOrgsWrite, s.boDeleteOrg))
	mux.HandleFunc("POST /v1/backoffice/organizations/{id}/status", s.operatorCan(operator.PermOrgsWrite, s.boOrgStatus))
	mux.HandleFunc("GET /v1/backoffice/organizations/{id}/history", s.operatorCan(operator.PermOrgsRead, s.boOrgHistory))
	mux.HandleFunc("POST /v1/backoffice/schools/{id}/transfer", s.operatorCan(operator.PermOrgsWrite, s.boTransferSchool))
	mux.HandleFunc("GET /v1/backoffice/schools/{id}/organizations", s.operatorCan(operator.PermOrgsRead, s.boSchoolOrgHistory))
}

type orgContactJSON struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type orgProfileJSON struct {
	Name              string         `json:"name"`
	LegalName         string         `json:"legal_name"`
	CNPJ              string         `json:"cnpj"`
	Email             string         `json:"email"`
	Phone             string         `json:"phone"`
	Address           addressJSON    `json:"address"`
	CommercialContact orgContactJSON `json:"commercial_contact"`
	AdminContact      orgContactJSON `json:"admin_contact"`
	Notes             string         `json:"notes"`
}

func (p orgProfileJSON) profile() organization.Profile {
	a := p.Address
	return organization.Profile{
		Name: p.Name, LegalName: p.LegalName, CNPJ: p.CNPJ, Email: p.Email, Phone: p.Phone,
		Address:           school.Address{CEP: a.CEP, Street: a.Street, Number: a.Number, Complement: a.Complement, District: a.District, City: a.City, UF: a.UF},
		CommercialContact: organization.Contact(p.CommercialContact),
		AdminContact:      organization.Contact(p.AdminContact),
		Notes:             p.Notes,
	}
}

func toOrgProfileJSON(p organization.Profile) orgProfileJSON {
	a := p.Address
	return orgProfileJSON{
		Name: p.Name, LegalName: p.LegalName, CNPJ: p.CNPJ, Email: p.Email, Phone: p.Phone,
		Address:           addressJSON{CEP: a.CEP, Street: a.Street, Number: a.Number, Complement: a.Complement, District: a.District, City: a.City, UF: a.UF},
		CommercialContact: orgContactJSON(p.CommercialContact),
		AdminContact:      orgContactJSON(p.AdminContact),
		Notes:             p.Notes,
	}
}

type orgSchoolJSON struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Students int    `json:"students"`
	Teachers int    `json:"teachers"`
	LinkedAt string `json:"linked_at"`
}

type orgResponse struct {
	ID string `json:"id"`
	orgProfileJSON
	Status           string          `json:"status"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	Schools          []orgSchoolJSON `json:"schools"`
	SchoolsActive    int             `json:"schools_active"`
	SchoolsSuspended int             `json:"schools_suspended"`
	Teachers         int             `json:"teachers"`
	Students         int             `json:"students"`
	MonthlyCents     int64           `json:"monthly_cents"`
	OverdueCents     int64           `json:"overdue_cents"`
	ContractEndsOn   string          `json:"contract_ends_on"`
	Expiring         bool            `json:"expiring"`
	Finance          string          `json:"finance"`
}

func toOrgResponse(o backoffice.OrganizationSummary) orgResponse {
	schools := make([]orgSchoolJSON, 0, len(o.Schools))
	for _, sc := range o.Schools {
		schools = append(schools, orgSchoolJSON{ID: sc.ID, Name: sc.Name, Status: string(sc.Status), Students: sc.Students, Teachers: sc.Teachers, LinkedAt: sc.LinkedAt})
	}
	return orgResponse{
		ID: o.ID, orgProfileJSON: toOrgProfileJSON(o.Profile), Status: string(o.Status),
		CreatedAt: o.CreatedAt.UTC(), UpdatedAt: o.UpdatedAt.UTC(), Schools: schools,
		SchoolsActive: o.SchoolsActive, SchoolsSuspended: o.SchoolsSuspended, Teachers: o.Teachers, Students: o.Students,
		MonthlyCents: o.MonthlyCents, OverdueCents: o.OverdueCents, ContractEndsOn: o.ContractEndsOn, Expiring: o.Expiring, Finance: o.Finance,
	}
}

func (s *Server) boListOrgs(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.ListOrganizations(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]orgResponse, 0, len(list))
	for _, o := range list {
		items = append(items, toOrgResponse(o))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) boGetOrg(w http.ResponseWriter, r *http.Request) {
	o, err := s.backoffice.GetOrganization(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrgResponse(*o))
}

type createOrgRequest struct {
	orgProfileJSON
	Status string `json:"status"`
}

func (s *Server) boCreateOrg(w http.ResponseWriter, r *http.Request) {
	var req createOrgRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	o, err := s.backoffice.CreateOrganization(r.Context(), req.profile(), organization.Status(req.Status))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toOrgResponse(backoffice.OrganizationSummary{Organization: *o, Schools: []backoffice.OrgSchool{}, Finance: "sem_contrato"}))
}

func (s *Server) boUpdateOrg(w http.ResponseWriter, r *http.Request) {
	var req orgProfileJSON
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if _, err := s.backoffice.UpdateOrganization(r.Context(), r.PathValue("id"), req.profile()); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.boGetOrg(w, r)
}

func (s *Server) boDeleteOrg(w http.ResponseWriter, r *http.Request) {
	if err := s.backoffice.DeleteOrganization(r.Context(), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type orgStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (s *Server) boOrgStatus(w http.ResponseWriter, r *http.Request) {
	var req orgStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	_, touched, err := s.backoffice.SetOrganizationStatus(r.Context(), r.PathValue("id"), organization.Status(req.Status), req.Reason)
	for _, id := range touched {
		s.schoolGate.Invalidate(id)
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.boGetOrg(w, r)
}

func (s *Server) boOrgHistory(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.OrganizationHistory(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": toAuditItems(list)})
}

type schoolTransferRequest struct {
	OrganizationID string `json:"organization_id"`
	Reason         string `json:"reason"`
}

func (s *Server) boTransferSchool(w http.ResponseWriter, r *http.Request) {
	var req schoolTransferRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.backoffice.TransferSchool(r.Context(), r.PathValue("id"), req.OrganizationID, req.Reason); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.boSchoolOrgHistory(w, r)
}

type orgLinkJSON struct {
	OrganizationID   string     `json:"organization_id"`
	OrganizationName string     `json:"organization_name"`
	StartedAt        time.Time  `json:"started_at"`
	EndedAt          *time.Time `json:"ended_at,omitempty"`
	By               string     `json:"by"`
	Reason           string     `json:"reason,omitempty"`
}

func (s *Server) boSchoolOrgHistory(w http.ResponseWriter, r *http.Request) {
	list, err := s.backoffice.SchoolLinkHistory(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	names, err := s.backoffice.OrganizationNames(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]orgLinkJSON, 0, len(list))
	for _, l := range list {
		items = append(items, orgLinkJSON{OrganizationID: l.OrganizationID, OrganizationName: names[l.OrganizationID], StartedAt: l.StartedAt.UTC(), EndedAt: l.EndedAt, By: l.By, Reason: l.Reason})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
