package plans_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

type fakeSchools struct {
	byID map[string]*school.School
	err  error
}

func (f fakeSchools) FindSchool(_ context.Context, id string) (*school.School, error) {
	if f.err != nil {
		return nil, f.err
	}
	if s, ok := f.byID[id]; ok {
		return s, nil
	}
	return nil, lessonplan.NotFound("escola")
}

// A exportação do plano identifica a escola em todos os formatos.
func TestExportIdentificaAEscola(t *testing.T) {
	h := newHarness(t)
	h.svc.SetSchools(fakeSchools{byID: map[string]*school.School{
		tenant:      {ID: tenant, Name: "Colégio Sol & Lua"},
		otherTenant: {ID: otherTenant, Name: "Escola Outra"},
	}})
	p := h.createPlan()

	md, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md.Body), "- **Escola:** Colégio Sol & Lua\n") {
		t.Errorf("markdown sem a escola:\n%s", md.Body)
	}

	htmlOut, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	body := string(htmlOut.Body)
	logo, title := strings.Index(body, `<img class="logo" alt="Didax" src="data:image/png;base64,`), strings.Index(body, "<h1>")
	school, subject := strings.Index(body, "<dt>Escola</dt><dd>Colégio Sol &amp; Lua</dd>"), strings.Index(body, "<dt>Disciplina</dt>")
	if logo < 0 || logo > title {
		t.Errorf("html sem o logo do Didax acima do título")
	}
	if school < title || school > subject {
		t.Errorf("html sem a escola escapada no quadro, antes da disciplina:\n%s", body)
	}

	js, err := h.svc.Export(h.ctx(), h.ana, p.ID, lessonplan.ExportJSON)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		School *struct{ Name string } `json:"school"`
	}
	if err := json.Unmarshal(js.Body, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.School == nil || doc.School.Name != "Colégio Sol & Lua" {
		t.Errorf("json school = %+v", doc.School)
	}

	// Falsificação: nenhum formato leva o nome de outra escola.
	for _, out := range [][]byte{md.Body, htmlOut.Body, js.Body} {
		if strings.Contains(string(out), "Escola Outra") {
			t.Fatalf("exportação com escola de outro tenant:\n%s", out)
		}
	}
}

// Sem a escola (cadastro fora do ar ou serviço sem cadastro), o plano ainda
// exporta, só que sem o timbre.
func TestExportSemEscolaNaoFalha(t *testing.T) {
	for name, src := range map[string]*fakeSchools{
		"sem cadastro":  nil,
		"leitura falha": {err: errors.New("mongo fora")},
		"escola sumiu":  {byID: map[string]*school.School{}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			if src != nil {
				h.svc.SetSchools(*src)
			}
			p := h.createPlan()
			for _, f := range []lessonplan.ExportFormat{lessonplan.ExportMarkdown, lessonplan.ExportHTML, lessonplan.ExportJSON, lessonplan.ExportPDF} {
				out, err := h.svc.Export(h.ctx(), h.ana, p.ID, f)
				if err != nil {
					t.Fatalf("%s: %v", f, err)
				}
				s := string(out.Body)
				if strings.Contains(s, "Escola:") || strings.Contains(s, "<dt>Escola</dt>") || strings.Contains(s, `"school"`) {
					t.Fatalf("%s com escola vazia:\n%s", f, s)
				}
			}
		})
	}
}

// addNamedClass grava a turma com o nome que aparece para a escola.
func (h *harness) addNamedClass(id, name string) {
	h.t.Helper()
	c, err := classroom.New(id, tenant, "usr_ana", name, "9º ano", "História", h.clock.Now())
	if err != nil {
		h.t.Fatal(err)
	}
	if err := h.repo.InsertClass(h.ctx(), c); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) planWithClasses(ids ...string) *lessonplan.Plan {
	h.t.Helper()
	p, err := h.svc.Create(h.ctx(), h.ana, plans.CreateInput{Info: lessonplan.Info{
		Title: "Revolução Francesa", Subject: "História", Grade: "9º ano", ClassIDs: ids, DurationMinutes: 50,
	}})
	if err != nil {
		h.t.Fatal(err)
	}
	return p
}

// O quadro mostra o nome da turma, nunca o código interno, logo depois da
// escola.
func TestExportMostraONomeDaTurma(t *testing.T) {
	h := newHarness(t)
	h.svc.SetSchools(fakeSchools{byID: map[string]*school.School{tenant: {ID: tenant, Name: "Colégio Sol"}}})
	h.addNamedClass("cls_9a", "9º A")
	h.addNamedClass("cls_9b", "9º B")

	one := h.planWithClasses("cls_9a")
	md, err := h.svc.Export(h.ctx(), h.ana, one.ID, lessonplan.ExportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md.Body), "- **Escola:** Colégio Sol\n- **Turma:** 9º A\n- **Disciplina:** História\n") {
		t.Errorf("markdown sem a turma entre escola e disciplina:\n%s", md.Body)
	}

	two := h.planWithClasses("cls_9a", "cls_9b")
	htmlOut, err := h.svc.Export(h.ctx(), h.ana, two.ID, lessonplan.ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(htmlOut.Body), "<dt>Turmas</dt><dd>9º A, 9º B</dd>") {
		t.Errorf("html sem as duas turmas:\n%s", htmlOut.Body)
	}
	js, err := h.svc.Export(h.ctx(), h.ana, two.ID, lessonplan.ExportJSON)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Info struct {
			ClassIDs   []string `json:"class_ids"`
			ClassNames []string `json:"class_names"`
		} `json:"info"`
	}
	if err := json.Unmarshal(js.Body, &doc); err != nil {
		t.Fatal(err)
	}
	if strings.Join(doc.Info.ClassNames, "|") != "9º A|9º B" || len(doc.Info.ClassIDs) != 2 {
		t.Errorf("json info = %+v", doc.Info)
	}

	// Falsificação: turma apagada some do quadro; o código interno nunca
	// aparece no documento.
	gone := h.planWithClasses("cls_9a", "cls_apagada")
	for _, f := range []lessonplan.ExportFormat{lessonplan.ExportMarkdown, lessonplan.ExportHTML} {
		out, err := h.svc.Export(h.ctx(), h.ana, gone.ID, f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(out.Body)
		if strings.Contains(s, "cls_") || !strings.Contains(s, "Turma") || strings.Contains(s, "Turmas") {
			t.Errorf("%s com código de turma ou rótulo errado:\n%s", f, s)
		}
	}
}
