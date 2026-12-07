package analytics

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Contadores de leitura: com o banco longe da API (~180 ms por ida), ler a
// mesma coisa duas vezes numa requisição é o que deixava a gestão em 14 s.
type countClasses struct {
	ports.ClassRepository
	n int
}

func (c *countClasses) ListClasses(ctx context.Context, tenantID, ownerID string) ([]*classroom.Class, error) {
	c.n++
	return c.ClassRepository.ListClasses(ctx, tenantID, ownerID)
}

type countAssessments struct {
	ports.AssessmentRepository
	n int
}

func (c *countAssessments) ListAssessments(ctx context.Context, tenantID, ownerID string, f ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	c.n++
	return c.AssessmentRepository.ListAssessments(ctx, tenantID, ownerID, f)
}

type countFacts struct {
	ports.SkillFactReader
	n int
}

func (c *countFacts) ListSkillFacts(ctx context.Context, tenantID string, f ports.SkillFactFilter) ([]correction.SkillFact, error) {
	c.n++
	return c.SkillFactReader.ListSkillFacts(ctx, tenantID, f)
}

// A gestão lê turmas, avaliações e fatos de habilidade uma vez só, e o
// resultado continua com as habilidades críticas do ano.
func TestManagementLeCadaColecaoUmaVez(t *testing.T) {
	svc, _ := newManagementFixture(t)
	cl := &countClasses{ClassRepository: svc.classes}
	as := &countAssessments{AssessmentRepository: svc.assessments}
	fa := &countFacts{SkillFactReader: svc.facts}
	svc.classes, svc.assessments, svc.facts = cl, as, fa

	r := management(t, svc, director, "")

	if cl.n != 1 || as.n != 1 || fa.n != 1 {
		t.Fatalf("leituras: turmas=%d avaliações=%d fatos=%d; quero 1 de cada", cl.n, as.n, fa.n)
	}
	if len(r.CriticalSkills) == 0 {
		t.Fatal("sem habilidades críticas: o diagnóstico do ano não entrou")
	}
}
