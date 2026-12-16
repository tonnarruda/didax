package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-022 LP-01 a LP-05: limite de professores pelo backoffice.
func TestTeacherLimit(t *testing.T) {
	h := newBOHarnessGated(t)
	op := h.login(t)
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_l", "Escola L", 21), nil, op); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	// Professor entra pelo convite da escola (SPEC-025 PF); a gestão, pelo
	// backoffice. O limite vale nos dois caminhos.
	addUser := func(role, name string) (int, string) {
		email := strings.ToLower(strings.ReplaceAll(name, " ", ".")) + "@escola.com.br"
		if role == "professor" {
			adm := lessonplan.Actor{UserID: "usr_adm_l", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_l"}
			_, err := h.svc.InviteTeacher(t.Context(), adm, name, email)
			if _, limit := school.IsTeacherLimit(err); limit {
				return http.StatusUnprocessableEntity, "teacher_limit_reached"
			}
			if err != nil {
				return http.StatusInternalServerError, err.Error()
			}
			return http.StatusCreated, ""
		}
		rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_l/users", map[string]any{"role": role, "name": name, "email": email}, nil, op)
		code, _ := errCode(t, decodeLoose(rec.Body.Bytes()))
		return rec.Code, code
	}
	setLimit := func(n any) *http.Response {
		return doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_l/teacher-limit", map[string]any{"teacher_limit": n}, nil, op).Result()
	}

	// Sem limite (padrão): entra quanto professor quiser.
	if st, _ := addUser("professor", "Prof Um"); st != http.StatusCreated {
		t.Fatalf("professor sem limite = %d", st)
	}
	// Administração recebe o aviso (LP-03).
	if st, _ := addUser("administrador", "Adm Escola"); st != http.StatusCreated {
		t.Fatalf("administrador = %d", st)
	}

	if res := setLimit(-1); res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("limite negativo = %d", res.StatusCode)
	}
	if res := setLimit(2); res.StatusCode != http.StatusOK {
		t.Fatalf("limite 2 = %d", res.StatusCode)
	}
	if st, _ := addUser("professor", "Prof Dois"); st != http.StatusCreated {
		t.Fatalf("segundo professor = %d", st)
	}
	// No limite: professor novo é recusado; outros papéis entram (LP-02).
	if st, code := addUser("professor", "Prof Tres"); st != http.StatusUnprocessableEntity || code != "teacher_limit_reached" {
		t.Fatalf("terceiro professor = %d %s", st, code)
	}
	if st, _ := addUser("coordenador", "Coord Um"); st != http.StatusCreated {
		t.Fatalf("coordenação no limite = %d", st)
	}

	// Desativar libera a vaga; reativar no limite é recusado.
	users, _ := h.repo.ListUsersByTenant(t.Context(), "sch_l")
	profID := ""
	for _, u := range users {
		if u.Name == "Prof Um" {
			profID = u.ID
		}
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/"+profID+"/disable", nil, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("desativar = %d", rec.Code)
	}
	if st, _ := addUser("professor", "Prof Cinco"); st != http.StatusCreated {
		t.Fatalf("professor depois de liberar vaga = %d", st)
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/users/"+profID+"/enable", nil, nil, op)
	if code, _ := errCode(t, decodeLoose(rec.Body.Bytes())); rec.Code != http.StatusUnprocessableEntity || code != "teacher_limit_reached" {
		t.Fatalf("reativar no limite = %d %s", rec.Code, rec.Body)
	}

	// Lista e aba mostram ocupados / limite (LP-05).
	list := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_l", nil, nil, op))
	if list["teacher_limit"] != float64(2) || list["teachers_pending"] != float64(2) || list["teachers_active"] != float64(0) {
		t.Fatalf("escola = limit %v active %v pending %v", list["teacher_limit"], list["teachers_active"], list["teachers_pending"])
	}

	// Aviso no sino da administração, uma vez por faixa (LP-03).
	var adminID string
	for _, u := range users {
		if u.Name == "Adm Escola" {
			adminID = u.ID
		}
	}
	notes, _ := h.repo.ListNotifications(t.Context(), "sch_l", adminID, 50)
	count := map[string]int{}
	for _, n := range notes {
		if n.Kind == "teacher_limit" {
			count[n.Key]++
		}
	}
	if len(count) != 1 || count["teacher_limit:2:100"] != 1 {
		t.Fatalf("avisos = %v", count)
	}

	// Auditoria do limite (LP-01).
	entries, _ := h.repo.ListAudit(t.Context(), ports.AuditFilter{SchoolID: "sch_l"})
	var details []string
	for _, e := range entries {
		if e.Action == operator.ActionTeacherLimit {
			details = append(details, e.Detail)
		}
	}
	if fmt.Sprint(details) != "[limite de professores: sem limite → 2]" {
		t.Fatalf("auditoria = %v", details)
	}
}

// LP-03: a faixa de 90% avisa uma vez; a de 100% é outro aviso.
func TestTeacherLimitWarnsAtNinetyPercent(t *testing.T) {
	h := newBOHarnessGated(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_n", "Escola N", 22), nil, op)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_n/users", map[string]any{"role": "diretor", "name": "Dir N", "email": "dir.n@escola.com.br"}, nil, op)
	doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_n/teacher-limit", map[string]any{"teacher_limit": 10}, nil, op)
	adm := lessonplan.Actor{UserID: "usr_adm_n", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_n"}
	for i := 1; i <= 9; i++ {
		if _, err := h.svc.InviteTeacher(t.Context(), adm, fmt.Sprintf("Prof N%d", i), fmt.Sprintf("prof.n%d@escola.com.br", i)); err != nil {
			t.Fatalf("convidar professor %d = %v", i, err)
		}
	}
	// Mais uma mudança na mesma faixa não repete o aviso.
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_n/users", map[string]any{"role": "coordenador", "name": "Coord N", "email": "coord.n@escola.com.br"}, nil, op)
	users, _ := h.repo.ListUsersByTenant(t.Context(), "sch_n")
	var dirID string
	for _, u := range users {
		if u.Name == "Dir N" {
			dirID = u.ID
		}
	}
	notes, _ := h.repo.ListNotifications(t.Context(), "sch_n", dirID, 50)
	var keys []string
	for _, n := range notes {
		if n.Kind == "teacher_limit" {
			keys = append(keys, n.Key)
		}
	}
	if fmt.Sprint(keys) != "[teacher_limit:10:90]" {
		t.Fatalf("avisos = %v", keys)
	}
}
