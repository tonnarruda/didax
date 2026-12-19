package backoffice

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Etapas do onboarding da escola (SPEC-024 ON-02), calculadas na leitura.
const (
	// OnboardingDirection: ninguém da direção ou da coordenação aceitou o convite.
	OnboardingDirection = "aguardando_direcao"
	// OnboardingStructure: falta turma com disciplina, professor ativo e
	// aluno matriculado (SPEC-025 BO-03).
	OnboardingStructure = "estrutura"
	// OnboardingAI: estrutura pronta, nenhum plano gerado com IA.
	OnboardingAI = "aguardando_ia"
	// OnboardingInUse: a escola já gerou plano com IA.
	OnboardingInUse = "em_uso"
)

// OnboardingValues é a ordem das etapas, para os filtros.
var OnboardingValues = []string{OnboardingDirection, OnboardingStructure, OnboardingAI, OnboardingInUse}

// OnboardingStallDays: escola parada antes de "em uso" por mais que isso
// aparece no painel (PO-01).
const OnboardingStallDays = 7

// planFeatures são as ações que contam como "primeiro plano gerado com IA".
var planFeatures = map[usage.Feature]bool{
	usage.FeaturePlanGenerate: true, usage.FeaturePlanAnnual: true, usage.FeaturePlanSequence: true,
}

// onboardingStage calcula a etapa a partir dos usuários, das turmas e de se
// a escola já gerou plano com IA.
func onboardingStage(users []*domainid.User, classes []*classroom.Class, usedAI bool) string {
	active := map[string]bool{}
	direction := false
	for _, u := range users {
		if u.Status.Effective() != domainid.StatusActive {
			continue
		}
		switch u.Role {
		case lessonplan.RoleAdmin, lessonplan.RoleDirector, lessonplan.RoleCoordinator:
			direction = true
		case lessonplan.RoleProfessor:
			active[u.ID] = true
		}
	}
	if !direction {
		return OnboardingDirection
	}
	// A turma pronta tem disciplina com professor ativo e aluno matriculado
	// (Class.Students vem das matrículas).
	structure := false
	for _, c := range classes {
		if len(c.Students) == 0 {
			continue
		}
		for _, a := range c.Teachers {
			if a.Subject != "" && active[a.TeacherID] {
				structure = true
			}
		}
	}
	switch {
	case usedAI:
		return OnboardingInUse
	case !structure:
		return OnboardingStructure
	default:
		return OnboardingAI
	}
}

// schoolsWithPlans devolve as escolas que já geraram plano com IA desde
// fromDay (AAAA-MM-DD). Sem leitor de uso, ninguém.
func (s *Service) schoolsWithPlans(ctx context.Context, fromDay string) (map[string]bool, error) {
	out := map[string]bool{}
	if s.usage == nil {
		return out, nil
	}
	days, err := s.usage.AIUsageSince(ctx, fromDay)
	if err != nil {
		return nil, err
	}
	for _, d := range days {
		if planFeatures[d.Feature] && d.Count > d.Errors {
			out[d.TenantID] = true
		}
	}
	return out, nil
}

// stalledDays: dias desde o cadastro para escola que ainda não está em uso;
// 0 quando já está em uso.
func stalledDays(stage string, created, now time.Time) int {
	if stage == OnboardingInUse || created.IsZero() {
		return 0
	}
	return int(now.Sub(created).Hours() / 24)
}
