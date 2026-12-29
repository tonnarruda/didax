// Package recovery gera a atividade de recuperação a partir do diagnóstico
// (F2-07, PRD §7.3) dentro de uma intervenção pedagógica (F2-08).
//
// Regras:
//   - os alunos e as habilidades vêm do diagnóstico recalculado no servidor,
//     com o acesso do professor (interventions.Baseline); a lista que a tela
//     mostrou não é confiável;
//   - só entra aluno em dificuldade ou em hipótese numa das habilidades;
//   - sem intervenção indicada, a geração abre uma intervenção nova com a
//     atividade; com uma intervenção em andamento, a atividade entra nela, só
//     com alunos e habilidades dela, e a foto é a da intervenção;
//   - a atividade nasce como rascunho, tipo "atividade", direcionada aos
//     alunos (F2-06) e sem contar para a média: o professor revisa e publica.
package recovery

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Limites da geração.
const (
	MaxSkills    = intervention.MaxSkills
	DefaultCount = 5
	MaxCount     = 20
)

// Interventions é o que a recuperação usa das intervenções.
type Interventions interface {
	Baseline(ctx context.Context, actor lessonplan.Actor, in interventions.BaselineInput) (*diagnosis.Snapshot, *classroom.Class, map[string]string, error)
	NewID() string
	Open(ctx context.Context, actor lessonplan.Actor, in interventions.OpenInput) (*intervention.Intervention, error)
	ForActivity(ctx context.Context, actor lessonplan.Actor, id string) (*intervention.Intervention, *classroom.Class, error)
	AttachGenerated(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, activityID, title string) error
}

// Generator gera a avaliação com IA (assessments.Service).
type Generator interface {
	Generate(ctx context.Context, actor lessonplan.Actor, in assessments.GenerateInput) (*assessment.Assessment, error)
}

// Service gera recuperações.
type Service struct {
	itv     Interventions
	gen     Generator
	catalog ports.SkillCatalog
}

// WithCatalog liga a descrição oficial das habilidades: o pedido à IA leva a
// descrição, não só o código, também quando a atividade nasce dentro de uma
// intervenção (sem o diagnóstico recalculado, que traria a descrição).
func (s *Service) WithCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

// New monta o serviço.
func New(itv Interventions, gen Generator) *Service {
	return &Service{itv: itv, gen: gen}
}

// Input é o pedido do professor.
type Input struct {
	// InterventionID liga a atividade a uma intervenção em andamento; vazio
	// abre uma intervenção nova. Com ela, ClassID, Subject e Period vêm dela.
	InterventionID string
	ClassID        string
	Subject        string
	Period         string
	// SkillCodes vazio só com intervenção (as dela).
	SkillCodes []string
	// StudentIDs vazio são todos os sinalizados (ou todos os da intervenção).
	StudentIDs   []string
	Count        int
	Difficulties []question.Difficulty
}

// Generate gera a atividade de recuperação em rascunho, dentro de uma
// intervenção.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in Input) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores geram atividades de recuperação")
	}
	if in.Count == 0 {
		in.Count = DefaultCount
	}
	if in.Count < 1 || in.Count > MaxCount {
		return nil, lessonplan.Invalid("a quantidade de questões vai de 1 a 20", lessonplan.FieldError{Field: "count", Reason: "invalid"})
	}
	if len(in.Difficulties) == 0 {
		in.Difficulties = []question.Difficulty{question.DifficultyEasy, question.DifficultyMedium}
	}
	if strings.TrimSpace(in.InterventionID) != "" {
		return s.intoIntervention(ctx, actor, in)
	}

	snap, class, desc, err := s.itv.Baseline(ctx, actor, interventions.BaselineInput{
		ClassID: in.ClassID, Subject: in.Subject, Period: in.Period, SkillCodes: in.SkillCodes,
	})
	if err != nil {
		return nil, err
	}
	flagged := map[string]bool{}
	for _, id := range snap.StudentIDs() {
		flagged[id] = true
	}
	chosen := uniqueStrings(in.StudentIDs)
	if len(chosen) == 0 {
		chosen = snap.StudentIDs()
		sort.Strings(chosen)
	}
	for _, id := range chosen {
		if !flagged[id] {
			return nil, lessonplan.Invalid("aluno sem dificuldade nem hipótese nestas habilidades",
				lessonplan.FieldError{Field: "student_ids", Reason: "not_flagged"})
		}
	}
	// A atividade é gravada já ligada à intervenção que vai ser aberta: se a
	// IA falhar, nem a atividade nem a intervenção existem.
	itvID := s.itv.NewID()
	asm, err := s.generate(ctx, actor, class, snap.Only(chosen, snap.SkillCodes), chosen, desc, in, itvID)
	if err != nil {
		return nil, err
	}
	if _, err := s.itv.Open(ctx, actor, interventions.OpenInput{ID: itvID, Baseline: snap, Class: class,
		StudentIDs: chosen, ActivityID: asm.ID}); err != nil {
		return nil, err
	}
	return asm, nil
}

// intoIntervention gera a atividade para uma intervenção em andamento.
func (s *Service) intoIntervention(ctx context.Context, actor lessonplan.Actor, in Input) (*assessment.Assessment, error) {
	it, class, err := s.itv.ForActivity(ctx, actor, strings.TrimSpace(in.InterventionID))
	if err != nil {
		return nil, err
	}
	skills := normalizeCodes(in.SkillCodes)
	if len(skills) == 0 {
		skills = it.SkillCodes
	}
	for _, c := range skills {
		if !it.HasSkill(c) {
			return nil, lessonplan.Invalid("habilidade fora da intervenção", lessonplan.FieldError{Field: "skill_codes", Reason: "not_in_intervention"})
		}
	}
	chosen := uniqueStrings(in.StudentIDs)
	if len(chosen) == 0 {
		chosen = append([]string(nil), it.StudentIDs...)
	}
	for _, id := range chosen {
		if !it.HasStudent(id) {
			return nil, lessonplan.Invalid("aluno fora da intervenção", lessonplan.FieldError{Field: "student_ids", Reason: "not_in_intervention"})
		}
	}
	snap := it.Baseline.Only(chosen, skills)
	asm, err := s.generate(ctx, actor, class, snap, chosen, nil, in, it.ID)
	if err != nil {
		return nil, err
	}
	if err := s.itv.AttachGenerated(ctx, actor, it, asm.ID, asm.Title); err != nil {
		return nil, err
	}
	return asm, nil
}

func (s *Service) generate(ctx context.Context, actor lessonplan.Actor, class *classroom.Class, snap *diagnosis.Snapshot,
	chosen []string, desc map[string]string, in Input, itvID string) (*assessment.Assessment, error) {
	var described []string
	for _, code := range snap.SkillCodes {
		d := desc[code]
		if d == "" && s.catalog != nil {
			if _, cd, ok := s.catalog.SkillDescription(code); ok {
				d = cd
			}
		}
		if d != "" {
			described = append(described, code+" ("+d+")")
		} else {
			described = append(described, code)
		}
	}
	counts := false
	return s.gen.Generate(ctx, actor, assessments.GenerateInput{
		Theme:   "Atividade de recuperação das habilidades " + strings.Join(described, "; ") + ". Retome o conceito desde a base, com questões graduais.",
		Title:   "Recuperação · " + strings.Join(snap.SkillCodes, ", "),
		Subject: snap.Subject, Grade: class.Grade, Count: in.Count, SkillCodes: snap.SkillCodes,
		ClassIDs: []string{class.ID}, StudentIDs: chosen, Difficulties: in.Difficulties,
		Kind: assessment.KindActivity, CountsForGrade: &counts,
		Recovery: snap, InterventionID: itvID,
	})
}

func normalizeCodes(in []string) []string {
	out := make([]string, 0, len(in))
	for _, c := range in {
		if c = strings.ToUpper(strings.TrimSpace(c)); c != "" {
			out = append(out, c)
		}
	}
	return uniqueStrings(out)
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}
