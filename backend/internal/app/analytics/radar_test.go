package analytics

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
)

// radarFixture: s1 tem dificuldade em EF07CI01 (0 de 4, em 2 provas), e s2
// domina. As provas são de 20/05/2026.
func radarFixture(t *testing.T) (*Service, *memrepo.Repo) {
	t.Helper()
	svc, mem := newDiagnosisFixtureRepo(t, diagnosis.DefaultCriteria())
	return svc.WithInvestigations(mem).WithSkillLinks(mem), mem
}

func done(t *testing.T, mem *memrepo.Repo, id, student, subject, skill string, c diagnosis.Conclusion, at time.Time) {
	t.Helper()
	if err := mem.InsertInvestigation(context.Background(), &investigation.Investigation{ID: id, TenantID: tenant, ClassID: "cls_7a", StudentID: student,
		Subject: subject, SkillCode: skill, Status: investigation.StatusDone, Conclusion: c, Version: 1, CreatedAt: at, UpdatedAt: at, FinishedAt: &at}); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, mem *memrepo.Repo, skill, requires string, approve bool) {
	t.Helper()
	l, err := skilllink.New(skill, requires, skilllink.TypePrerequisite, "Usa a anterior.", skilllink.OriginSeed, t0)
	if err != nil {
		t.Fatal(err)
	}
	if approve {
		if err := l.Review(skilllink.StatusApproved, l.Type, l.Justification, "rev@didax", t0); err != nil {
			t.Fatal(err)
		}
	}
	if err := mem.SaveSkillLink(context.Background(), l); err != nil {
		t.Fatal(err)
	}
}

var t0 = time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)

func studentStatus(t *testing.T, svc *Service, actor lessonplan.Actor, student, skill string) (diag, att diagnosis.Status) {
	t.Helper()
	ctx := context.Background()
	d, err := svc.Diagnose(ctx, actor, DiagnosisQuery{StudentID: student})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range d.Students {
		for _, r := range s.Skills {
			if r.SkillCode == skill {
				diag = r.Status
			}
		}
	}
	a, err := svc.Attention(ctx, actor, AttentionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range a.Groups {
		for _, s := range g.Students {
			if s.StudentID == student && g.SkillCode == skill {
				att = s.Status
			}
		}
	}
	return diag, att
}

// A conclusão vale igual no diagnóstico e nos alunos em atenção, só depois da
// prova, e não muda o acerto nem o resultado da turma.
func TestInvestigationChangesEveryScreenTheSame(t *testing.T) {
	const skill = "EF07CI01"
	for _, c := range []struct {
		name       string
		conclusion diagnosis.Conclusion
		at         time.Time
	}{
		{"confirmada", diagnosis.ConclusionConfirmed, t0},
		{"não confirmada", diagnosis.ConclusionNotConfirmed, t0},
		{"inconclusiva", diagnosis.ConclusionInconclusive, t0},
		{"antes da prova", diagnosis.ConclusionNotConfirmed, t0.AddDate(0, 0, -30)},
	} {
		t.Run(c.name, func(t *testing.T) {
			svc, mem := radarFixture(t)
			ctx := context.Background()
			before, _ := svc.Diagnose(ctx, director, DiagnosisQuery{})
			was, _ := studentStatus(t, svc, director, "s1", skill)
			done(t, mem, "inv_1", "s1", "Ciências", skill, c.conclusion, c.at)
			d, a := studentStatus(t, svc, director, "s1", skill)
			if c.conclusion == diagnosis.ConclusionNotConfirmed && c.at.Equal(t0) {
				if d == was {
					t.Fatalf("a investigação não mudou nada: %s", d)
				}
			} else if d != was {
				t.Fatalf("situação = %s, quer %s", d, was)
			}
			if a != "" && a != d || a == "" && (d == diagnosis.StatusDifficulty || d == diagnosis.StatusHypothesis) {
				t.Fatalf("diagnóstico %s, atenção %s", d, a)
			}
			after, _ := svc.Diagnose(ctx, director, DiagnosisQuery{})
			if lines(before.Skills) != lines(after.Skills) {
				t.Fatalf("a investigação mudou a escola:\n%s\n%s", lines(before.Skills), lines(after.Skills))
			}
		})
	}
}

// Quem só tem investigação aparece, e o professor de outra disciplina não vê.
func TestInvestigationWithoutExams(t *testing.T) {
	svc, mem := radarFixture(t)
	done(t, mem, "inv_1", "s2", "Ciências", "EF07CI09", diagnosis.ConclusionConfirmed, t0)
	if d, a := studentStatus(t, svc, ana, "s2", "EF07CI09"); d != diagnosis.StatusDifficulty || a != d {
		t.Fatalf("professora = %q, %q", d, a)
	}
	beto := lessonplan.Actor{UserID: "usr_beto", Name: "Beto", Role: lessonplan.RoleProfessor, TenantID: tenant}
	if d, a := studentStatus(t, svc, beto, "s2", "EF07CI09"); d != "" || a != "" {
		t.Fatalf("professor de Matemática vê %q, %q", d, a)
	}
}

// Só ligação aprovada vira hipótese de causa, e sempre com a justificativa.
func TestPossibleCauseNeedsApprovedLink(t *testing.T) {
	for _, approved := range []bool{false, true} {
		svc, mem := radarFixture(t)
		link(t, mem, "EF07CI01", "EF07CI02", approved)
		done(t, mem, "inv_1", "s1", "Ciências", "EF07CI02", diagnosis.ConclusionConfirmed, t0)
		a, err := svc.Attention(context.Background(), ana, AttentionQuery{})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, g := range a.Groups {
			for _, s := range g.Students {
				if g.SkillCode == "EF07CI01" && s.StudentID == "s1" {
					for _, p := range s.PossibleCauses {
						got += p.SkillCode + ":" + p.Justification
					}
				}
			}
		}
		if want := map[bool]string{true: "EF07CI02:Usa a anterior."}[approved]; got != want {
			t.Fatalf("aprovada=%v: causas = %q, quer %q", approved, got, want)
		}
	}
}

func TestNotAssessedSkills(t *testing.T) {
	svc, _ := radarFixture(t)
	svc.WithWorkedSkills(func(_ context.Context, _ lessonplan.Actor, class, _ string, _, _ time.Time) ([]WorkedSkill, error) {
		return []WorkedSkill{{Code: "EF07CI01"}, {Code: "EF07CI08", Description: "Calor"}, {Code: "EF07CI08"}}, nil
	})
	codes := func(q DiagnosisQuery) string {
		d, err := svc.Diagnose(context.Background(), ana, q)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, w := range d.NotAssessed {
			out = append(out, w.Code)
		}
		return strings.Join(out, ",")
	}
	if got := codes(DiagnosisQuery{ClassID: "cls_7a"}); got != "EF07CI08" {
		t.Fatalf("na turma = %q", got)
	}
	if got := codes(DiagnosisQuery{}); got != "" {
		t.Fatalf("sem turma = %q", got)
	}
}
