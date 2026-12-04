// Package recovery gera a atividade de recuperação a partir do diagnóstico
// por habilidade (F2-07, PRD §7.3).
//
// Regras:
//   - os alunos e as habilidades vêm do diagnóstico recalculado aqui, no
//     servidor, com o acesso do professor; a lista que a tela mostrou não é
//     confiável (pode estar velha ou adulterada);
//   - só entra aluno em dificuldade ou em hipótese numa das habilidades pedidas;
//   - a atividade nasce como rascunho, tipo "atividade", direcionada aos
//     alunos (F2-06) e sem contar para a média: o professor revisa, decide e
//     publica;
//   - a foto do diagnóstico fica na atividade (assessment.Recovery), para a
//     reavaliação (F2-09) comparar com o resultado original.
package recovery

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Limites da geração: poucas habilidades por atividade, para ela ter foco.
const (
	MaxSkills    = 3
	DefaultCount = 5
	MaxCount     = 20
)

// Diagnoser é a lista de alunos em atenção (analytics.Service).
type Diagnoser interface {
	Attention(ctx context.Context, actor lessonplan.Actor, q analytics.AttentionQuery) (*analytics.AttentionResult, error)
}

// Generator gera a avaliação com IA (assessments.Service).
type Generator interface {
	Generate(ctx context.Context, actor lessonplan.Actor, in assessments.GenerateInput) (*assessment.Assessment, error)
}

// Service gera recuperações.
type Service struct {
	diag    Diagnoser
	gen     Generator
	classes ports.ClassRepository
}

// New monta o serviço.
func New(diag Diagnoser, gen Generator, classes ports.ClassRepository) *Service {
	return &Service{diag: diag, gen: gen, classes: classes}
}

// Input é o pedido do professor.
type Input struct {
	ClassID string
	// Subject vazio vale quando o professor dá uma disciplina só na turma.
	Subject string
	// Period é o recorte do diagnóstico; vazio é o ano letivo.
	Period     string
	SkillCodes []string
	// StudentIDs vazio são todos os alunos sinalizados nas habilidades.
	StudentIDs []string
	// Count vazio é DefaultCount.
	Count int
	// Difficulties vazio começa mais fácil: fácil e média.
	Difficulties []question.Difficulty
}

// Generate gera a atividade de recuperação em rascunho.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in Input) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores geram atividades de recuperação")
	}
	in.ClassID = strings.TrimSpace(in.ClassID)
	if in.ClassID == "" {
		return nil, lessonplan.Invalid("escolha a turma", lessonplan.FieldError{Field: "class_id", Reason: "required"})
	}
	skills := normalizeCodes(in.SkillCodes)
	if len(skills) == 0 || len(skills) > MaxSkills {
		return nil, lessonplan.Invalid("escolha de 1 a 3 habilidades", lessonplan.FieldError{Field: "skill_codes", Reason: "invalid"})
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
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, in.ClassID)
	if err != nil {
		return nil, err
	}
	subject, err := pickSubject(class.Subjects(), class.SubjectsOf(actor.UserID), strings.TrimSpace(in.Subject))
	if err != nil {
		return nil, err
	}

	// O diagnóstico de novo, com o acesso de quem pede: professor que não dá
	// aula na turma não acha nada (e cai em "não encontrado" no recorte).
	att, err := s.diag.Attention(ctx, actor, analytics.AttentionQuery{DiagnosisQuery: analytics.DiagnosisQuery{
		Period: in.Period, ClassID: class.ID, Subject: subject,
	}})
	if err != nil {
		return nil, err
	}
	flagged := map[string][]assessment.RecoveryStudent{}
	var described []string
	for _, code := range skills {
		var group *analytics.AttentionGroup
		for i := range att.Groups {
			if att.Groups[i].SkillCode == code {
				group = &att.Groups[i]
				break
			}
		}
		count := 0
		if group != nil {
			for _, st := range group.Students {
				if st.ClassID != class.ID {
					continue
				}
				count++
				flagged[st.StudentID] = append(flagged[st.StudentID], assessment.RecoveryStudent{
					StudentID: st.StudentID, SkillCode: code, Status: st.Status, Confidence: st.Confidence,
					Percent: st.Percent, Questions: st.Questions, Assessments: st.Assessments,
				})
			}
		}
		if count == 0 {
			return nil, lessonplan.Invalid("nenhum aluno da turma em dificuldade ou hipótese em "+code,
				lessonplan.FieldError{Field: "skill_codes", Reason: "not_flagged"})
		}
		if group.Description != "" {
			described = append(described, code+" ("+group.Description+")")
		} else {
			described = append(described, code)
		}
	}

	chosen := uniqueStrings(in.StudentIDs)
	if len(chosen) == 0 {
		for id := range flagged {
			chosen = append(chosen, id)
		}
		sort.Strings(chosen)
	}
	var snapshot []assessment.RecoveryStudent
	for _, id := range chosen {
		rows, ok := flagged[id]
		if !ok {
			return nil, lessonplan.Invalid("aluno fora da lista de atenção destas habilidades",
				lessonplan.FieldError{Field: "student_ids", Reason: "not_flagged"})
		}
		snapshot = append(snapshot, rows...)
	}

	counts := false
	return s.gen.Generate(ctx, actor, assessments.GenerateInput{
		Theme:   "Atividade de recuperação das habilidades " + strings.Join(described, "; ") + ". Retome o conceito desde a base, com questões graduais.",
		Title:   "Recuperação · " + strings.Join(skills, ", "),
		Subject: subject, Grade: class.Grade, Count: in.Count, SkillCodes: skills,
		ClassIDs: []string{class.ID}, StudentIDs: chosen, Difficulties: in.Difficulties,
		Kind: assessment.KindActivity, CountsForGrade: &counts,
		Recovery: &assessment.Recovery{
			ClassID: class.ID, Subject: subject, Period: att.Period.ID, SkillCodes: skills,
			Students: snapshot, Criteria: att.Criteria, DiagnosedAt: att.UpdatedAt,
		},
	})
}

// pickSubject resolve a disciplina: a pedida, se a turma tem; vazia, a única
// do professor na turma (ou a única da turma).
func pickSubject(all, own []string, asked string) (string, error) {
	if asked != "" {
		for _, s := range all {
			if s == asked {
				return asked, nil
			}
		}
		return "", lessonplan.Invalid("a turma não tem esta disciplina", lessonplan.FieldError{Field: "subject", Reason: "invalid"})
	}
	if len(own) == 1 {
		return own[0], nil
	}
	if len(own) == 0 && len(all) == 1 {
		return all[0], nil
	}
	return "", lessonplan.Invalid("escolha a disciplina", lessonplan.FieldError{Field: "subject", Reason: "required"})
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
