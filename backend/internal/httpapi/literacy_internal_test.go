package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/letramento"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-023 D-07 e LF-04: a porta da Produção Textual. O módulo é conferido
// antes, pelo dono da rota; aqui ficam a feature flag da escola e a licença
// do professor, nessa ordem.
func TestLiteracyReady(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	mk := func(id string, mods []school.Module, flag bool) {
		sc, _ := school.New(id, id, time.Now())
		sc.Modules = mods
		sc.LiteracyWriting = flag
		sc.FluencyLimit = 1
		sc.FluencyTeachers = []string{"usr_in"}
		if err := repo.InsertSchool(ctx, sc); err != nil {
			t.Fatal(err)
		}
	}
	mk("sch_on", school.WithFluency([]school.Module{}), true)
	mk("sch_off", school.WithFluency([]school.Module{}), false)
	// Flag ligada, mas o módulo saiu do contrato depois.
	mk("sch_gone", []school.Module{}, true)
	letr := letramento.New(repo, repo, repo, nil)
	prof := func(user, tenant string) lessonplan.Actor {
		return lessonplan.Actor{UserID: user, Role: lessonplan.RoleProfessor, TenantID: tenant}
	}

	cases := []struct {
		name     string
		withSvc  bool
		actor    lessonplan.Actor
		wantOK   bool
		wantCode int
		wantErr  string
	}{
		{"flag desligada barra até o professor escolhido", true, prof("usr_in", "sch_off"), false, http.StatusForbidden, string(lessonplan.CodeLiteracyWritingDisabled)},
		{"flag desligada barra o aluno", true, lessonplan.Actor{UserID: "usr_al", Role: lessonplan.RoleStudent, TenantID: "sch_off"}, false, http.StatusForbidden, string(lessonplan.CodeLiteracyWritingDisabled)},
		{"flag ligada sem módulo no contrato não vale", true, prof("usr_in", "sch_gone"), false, http.StatusForbidden, string(lessonplan.CodeLiteracyWritingDisabled)},
		{"professor fora da lista", true, prof("usr_out", "sch_on"), false, http.StatusForbidden, string(lessonplan.CodeLetramentoNotAllowed)},
		{"professor escolhido", true, prof("usr_in", "sch_on"), true, 0, ""},
		{"aluno passa", true, lessonplan.Actor{UserID: "usr_al", Role: lessonplan.RoleStudent, TenantID: "sch_on"}, true, 0, ""},
		{"coordenação passa", true, lessonplan.Actor{UserID: "usr_co", Role: lessonplan.RoleCoordinator, TenantID: "sch_on"}, true, 0, ""},
		{"sem serviço de letramento é erro interno, não liberação", false, prof("usr_in", "sch_on"), false, http.StatusInternalServerError, string(lessonplan.CodeInternal)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			deps := Deps{}
			if c.withSvc {
				deps.Letramento = letr
			}
			srv := NewServer(deps, NewDevAuth(), testLogger(), nil)
			req := httptest.NewRequest(http.MethodGet, "/v1/literacy/x", nil)
			req = req.WithContext(context.WithValue(req.Context(), actorCtxKey{}, c.actor))
			rec := httptest.NewRecorder()

			ok := srv.literacyReady(rec, req)
			if ok != c.wantOK {
				t.Fatalf("ok = %v, quer %v (status %d, corpo %s)", ok, c.wantOK, rec.Code, rec.Body.String())
			}
			if c.wantOK {
				return
			}
			if rec.Code != c.wantCode {
				t.Fatalf("status = %d, quer %d", rec.Code, c.wantCode)
			}
			var body errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != c.wantErr {
				t.Fatalf("código = %q, quer %q", body.Error.Code, c.wantErr)
			}
		})
	}
}
