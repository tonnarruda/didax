package mongo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F0-04: o vigia garante que todo comando filtra tenant_id; este teste garante
// que o filtro usa a escola certa. Cada repositório grava um registro na
// escola A e é lido, listado, alterado e apagado como escola B: nada pode
// vazar nem mudar.
func TestRepositoriesIsolateTenants(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	const other = "sch_outra"
	from, to := t0.Add(-24*time.Hour), t0.Add(48*time.Hour)

	class := moduleClass(t, "cls_iso", "usr_ana", "6º A")
	question := moduleQuestion(t, "qst_iso", "usr_ana")
	asm := moduleAssessment(t, "asm_iso", "usr_ana")
	mat := moduleMaterial(t, "mat_iso", "usr_ana")
	sub := moduleSubmission(t, "sub_iso", "usr_ana")
	ev := moduleEvent(t, "evt_iso", "usr_ana", "Prova", t0, t0.Add(time.Hour))
	for name, insert := range map[string]func() error{
		"turma":     func() error { return repo.InsertClass(ctx, class) },
		"questão":   func() error { return repo.InsertQuestion(ctx, question) },
		"avaliação": func() error { return repo.InsertAssessment(ctx, asm) },
		"material":  func() error { return repo.InsertMaterial(ctx, mat) },
		"correção":  func() error { return repo.InsertSubmission(ctx, sub) },
		"evento":    func() error { return repo.InsertCalendarEvent(ctx, ev) },
	} {
		if err := insert(); err != nil {
			t.Fatalf("inserir %s: %v", name, err)
		}
	}

	type check struct {
		name string
		find func(tenantID string) error
		list func(tenantID string) (int, error)
	}
	checks := []check{
		{"turma", func(tn string) error { _, err := repo.FindClassByID(ctx, tn, class.ID); return err },
			func(tn string) (int, error) { l, err := repo.ListClasses(ctx, tn, ""); return len(l), err }},
		{"questão", func(tn string) error { _, err := repo.FindQuestionByID(ctx, tn, question.ID); return err },
			func(tn string) (int, error) {
				l, err := repo.ListQuestions(ctx, tn, "", ports.QuestionFilter{})
				return len(l), err
			}},
		{"avaliação", func(tn string) error { _, err := repo.FindAssessmentByID(ctx, tn, asm.ID); return err },
			func(tn string) (int, error) {
				l, err := repo.ListAssessments(ctx, tn, "", ports.AssessmentFilter{})
				return len(l), err
			}},
		{"material", func(tn string) error { _, err := repo.FindMaterialByID(ctx, tn, mat.ID); return err },
			func(tn string) (int, error) {
				l, err := repo.ListMaterials(ctx, tn, "", ports.MaterialFilter{})
				return len(l), err
			}},
		{"correção", func(tn string) error { _, err := repo.FindSubmissionByID(ctx, tn, sub.ID); return err },
			func(tn string) (int, error) {
				l, err := repo.ListSubmissions(ctx, tn, "", ports.CorrectionFilter{})
				return len(l), err
			}},
		{"evento", func(tn string) error { _, err := repo.FindCalendarEventByID(ctx, tn, ev.ID); return err },
			func(tn string) (int, error) {
				l, err := repo.ListCalendarEvents(ctx, tn, "usr_ana", from, to)
				return len(l), err
			}},
	}
	for _, c := range checks {
		if err := c.find(tenant); err != nil {
			t.Errorf("%s: a própria escola não achou: %v", c.name, err)
		}
		if err := c.find(other); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("%s: outra escola leu o registro (err=%v)", c.name, err)
		}
		if n, err := c.list(other); err != nil || n != 0 {
			t.Errorf("%s: outra escola listou %d registro(s) (err=%v)", c.name, n, err)
		}
	}

	// Alterar ou apagar pela outra escola não encontra nada.
	class.TenantID, question.TenantID, asm.TenantID, mat.TenantID = other, other, other, other
	writes := map[string]func() error{
		"alterar turma":     func() error { return repo.UpdateClass(ctx, class) },
		"alterar questão":   func() error { return repo.UpdateQuestion(ctx, question) },
		"alterar avaliação": func() error { return repo.UpdateAssessment(ctx, asm) },
		"alterar material":  func() error { return repo.UpdateMaterial(ctx, mat) },
		"apagar turma":      func() error { return repo.DeleteClass(ctx, other, "cls_iso") },
		"apagar questão":    func() error { return repo.DeleteQuestion(ctx, other, "qst_iso") },
		"apagar avaliação":  func() error { return repo.DeleteAssessment(ctx, other, "asm_iso") },
		"apagar evento":     func() error { return repo.DeleteCalendarEvent(ctx, other, "evt_iso") },
	}
	for name, write := range writes {
		if err := write(); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			t.Errorf("%s pela outra escola: err=%v, quer not_found", name, err)
		}
	}
	for _, c := range checks {
		if err := c.find(tenant); err != nil {
			t.Errorf("%s: sumiu ou mudou depois das tentativas da outra escola: %v", c.name, err)
		}
	}
}
