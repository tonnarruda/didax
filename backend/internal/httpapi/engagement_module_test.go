package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/live"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

var noEngagement = []school.Module{school.ModuleFamilia, school.ModuleVidaEscolar, school.ModuleFluencia}

// seedEngagement grava um material publicado da Ana na 9º A e uma partida
// aberta de sch_a, direto no repositório.
func (g *gatedAPI) seedEngagement() {
	g.t.Helper()
	now := g.clock.Now()
	c, _ := classroom.New("cls_9a", "sch_a", "usr_ana", "9º A", "9º ano", "História", now)
	c.Students = []classroom.Student{{ID: "usr_bia", Name: "Bia"}}
	if err := g.repo.InsertClass(context.Background(), c); err != nil {
		g.t.Fatal(err)
	}
	if err := g.repo.InsertMaterial(context.Background(), &material.Material{
		ID: "mat_1", TenantID: "sch_a", OwnerID: "usr_ana", Title: "Slides da Revolução", Type: material.TypeSlides,
		Subject: "História", Grade: "9º ano", ClassIDs: []string{"cls_9a"}, Status: material.StatusPublished,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		g.t.Fatal(err)
	}
	if err := g.repo.InsertSession(context.Background(), &live.Session{
		ID: "lsn_1", TenantID: "sch_a", OwnerID: "usr_ana", Code: "123456", State: live.StateLobby, Current: -1,
		CreatedAt: now, LastCommandAt: now,
	}); err != nil {
		g.t.Fatal(err)
	}
}

func hasMaterial(body string) bool { return strings.Contains(body, "Slides da Revolução") }

var coordinatorHeaders = map[string]string{
	httpapi.HeaderUser: "usr_celia", httpapi.HeaderName: "Célia", httpapi.HeaderRole: "coordenador", httpapi.HeaderTenant: "sch_a",
}

var studentHeaders = map[string]string{
	httpapi.HeaderUser: "usr_bia", httpapi.HeaderName: "Bia", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a", httpapi.HeaderClasses: "cls_9a",
}

// SPEC-022 MD-20 a MD-22: sem Engajamento, home, biblioteca e resumo não
// trazem materiais; com o módulo, trazem. O controle (com módulo) prova que
// o material semeado aparece nessas leituras.
func TestEngagementOffHidesMaterialsInCrossReads(t *testing.T) {
	for _, on := range []bool{true, false} {
		mods := school.AllModules()
		if !on {
			mods = noEngagement
		}
		g := newGatedAPI(t, mods)
		g.seedEngagement()

		home := g.do(http.MethodGet, "/v1/home", nil)
		lib := g.do(http.MethodGet, "/v1/library", nil)
		if home.Code != http.StatusOK || lib.Code != http.StatusOK {
			t.Fatalf("on=%v home=%d lib=%d", on, home.Code, lib.Code)
		}
		if hasMaterial(home.Body.String()) != on || hasMaterial(lib.Body.String()) != on {
			t.Errorf("on=%v: material na home=%v, na biblioteca=%v", on, hasMaterial(home.Body.String()), hasMaterial(lib.Body.String()))
		}

		typed := g.do(http.MethodGet, "/v1/library?type=material", nil)
		code, module := errCode(t, decodeLoose(typed.Body.Bytes()))
		if on && typed.Code != http.StatusOK {
			t.Errorf("biblioteca type=material com módulo = %d", typed.Code)
		}
		if !on && (typed.Code != http.StatusForbidden || code != "module_disabled" || module != "engajamento") {
			t.Errorf("biblioteca type=material sem módulo = %d %s %s", typed.Code, code, module)
		}

		coord := decodeLoose(g.doAs(http.MethodGet, "/v1/coordenador/home", nil, coordinatorHeaders).Body.Bytes())
		stats, _ := coord["stats"].(map[string]any)
		if _, has := stats["materials"]; has != on {
			t.Errorf("on=%v: resumo da coordenação com materials=%v (%v)", on, has, stats)
		}

		student := g.doAs(http.MethodGet, "/v1/aluno/home", nil, studentHeaders)
		if student.Code != http.StatusOK {
			t.Fatalf("home do aluno = %d %s", student.Code, student.Body)
		}
		if hasMaterial(student.Body.String()) != on {
			t.Errorf("on=%v: material na home do aluno=%v", on, hasMaterial(student.Body.String()))
		}
	}
}

// MD-23: sem Engajamento, o handoff para slides e a ação generate_slides
// respondem 403; o handoff para avaliação segue.
func TestEngagementOffBlocksSlidesHandoff(t *testing.T) {
	g := newGatedAPI(t, noEngagement)
	if status, code, _ := g.call(http.MethodGet, "/v1/handoffs/slides", nil); status != http.StatusForbidden || code != "module_disabled" {
		t.Fatalf("handoff slides = %d %s", status, code)
	}
	if _, code, _ := g.call(http.MethodGet, "/v1/handoffs/avaliacoes", nil); code == "module_disabled" {
		t.Fatal("handoff de avaliação bloqueado")
	}
	plan := g.createPlan()
	rec := g.do(http.MethodPost, "/v1/lesson-plans/"+plan["id"].(string)+"/ai/generate_slides", map[string]any{})
	if code, _ := errCode(t, decodeLoose(rec.Body.Bytes())); rec.Code != http.StatusForbidden || code != "module_disabled" {
		t.Fatalf("generate_slides = %d %s", rec.Code, rec.Body)
	}
}

// MD-14: as rotas do jogador conferem o módulo pela escola da partida.
func TestLivePlayerRoutesCheckSessionSchool(t *testing.T) {
	join := map[string]any{"code": "123456", "nickname": "Bia"}
	noAuth := map[string]string{}

	off := newGatedAPI(t, noEngagement)
	off.seedEngagement()
	for _, rt := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/v1/live/join", join},
		{http.MethodGet, "/v1/live/sessions/lsn_1/me", nil},
		{http.MethodPost, "/v1/live/sessions/lsn_1/answers", map[string]any{"question": 0, "choice": 0}},
		{http.MethodGet, "/v1/live/sessions/lsn_1/stream", nil},
	} {
		rec := off.doAs(rt.method, rt.path, rt.body, noAuth)
		if code, module := errCode(t, decodeLoose(rec.Body.Bytes())); rec.Code != http.StatusForbidden || code != "module_disabled" || module != "engajamento" {
			t.Errorf("%s %s sem módulo = %d %s", rt.method, rt.path, rec.Code, rec.Body)
		}
	}
	// Partida inexistente segue com o 404 de antes.
	if rec := off.doAs(http.MethodGet, "/v1/live/sessions/nao_existe/me", nil, noAuth); rec.Code == http.StatusForbidden {
		t.Errorf("partida inexistente = %d", rec.Code)
	}

	on := newGatedAPI(t, school.AllModules())
	on.seedEngagement()
	if rec := on.doAs(http.MethodPost, "/v1/live/join", join, noAuth); strings.Contains(rec.Body.String(), "module_disabled") {
		t.Errorf("join com módulo = %d %s", rec.Code, rec.Body)
	}
}
