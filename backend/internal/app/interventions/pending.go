package interventions

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Alunos com dificuldade sem intervenção (F-02 do PRD de acessos): cruza o
// diagnóstico com as intervenções em andamento. O Letramento tem o próprio
// cruzamento (literacy/management.go), com outros critérios: os dois
// resultados não se somam.

// PendingState separa a boa notícia da falta de informação.
type PendingState string

const (
	// PendingOpen: há aluno com dificuldade e sem intervenção.
	PendingOpen PendingState = "pending"
	// PendingClear: há dados suficientes e ninguém sem intervenção.
	PendingClear PendingState = "clear"
	// PendingNoData: nenhum aluno tem evidência suficiente; não dá para dizer.
	PendingNoData PendingState = "insufficient_data"
)

// PendingFilter recorta a consulta. O período é sempre o ano letivo atual,
// como no diagnóstico: pendência é sobre o que fazer agora.
type PendingFilter struct {
	ClassID string
	Subject string
}

// PendingStudent é um aluno sem intervenção numa habilidade.
type PendingStudent struct {
	StudentID   string `json:"student_id"`
	StudentName string `json:"student_name"`
	ClassID     string `json:"class_id"`
	ClassName   string `json:"class_name"`
	// Subject é a disciplina para registrar a intervenção.
	Subject     string               `json:"subject"`
	Percent     float64              `json:"percent"`
	Questions   int                  `json:"questions"`
	Assessments int                  `json:"assessments"`
	Confidence  diagnosis.Confidence `json:"confidence"`
	// HadIntervention: já teve intervenção concluída nesta habilidade (F02-5).
	HadIntervention bool `json:"had_intervention"`
}

// PendingSkill são os alunos sem intervenção numa habilidade.
type PendingSkill struct {
	SkillCode   string           `json:"skill_code"`
	Description string           `json:"description,omitempty"`
	Students    []PendingStudent `json:"students"`
}

// PendingClass é o total de alunos sem intervenção de uma turma.
type PendingClass struct {
	ClassID   string `json:"class_id"`
	ClassName string `json:"class_name"`
	Students  int    `json:"students"`
}

// PendingResult é a resposta. Os totais contam alunos, uma vez cada (F02-6).
type PendingResult struct {
	UpdatedAt time.Time           `json:"updated_at"`
	Period    analytics.PeriodRef `json:"period"`
	Criteria  diagnosis.Criteria  `json:"criteria"`
	State     PendingState        `json:"state"`
	// Students é o número principal: com dificuldade identificada e sem
	// intervenção em andamento em pelo menos uma habilidade.
	Students int `json:"students"`
	// InDifficulty são todos com dificuldade identificada, com ou sem
	// intervenção. Conclusive e Enrolled dão a base: quantos alunos têm
	// evidência suficiente, e de quantos.
	InDifficulty int `json:"students_in_difficulty"`
	Conclusive   int `json:"students_conclusive"`
	Enrolled     int `json:"students_enrolled"`
	// Skills e Classes vêm da maior pendência para a menor.
	Skills  []PendingSkill `json:"skills"`
	Classes []PendingClass `json:"classes"`
	// Hypotheses é a mesma lista para as hipóteses, fora de todos os totais
	// (F02-3).
	Hypotheses []PendingSkill `json:"hypotheses"`
	// CanCreate: o ator registra intervenção (a direção só consulta).
	CanCreate bool `json:"can_create"`
}

// Pending lista quem está com dificuldade e sem intervenção, no recorte do
// ator (F02-7): o professor, as disciplinas dele nas turmas dele; a
// coordenação, as turmas que acompanha; a direção, a escola.
func (s *Service) Pending(ctx context.Context, actor lessonplan.Actor, f PendingFilter) (*PendingResult, error) {
	if err := s.canView(actor); err != nil {
		return nil, err
	}
	att, err := s.diag.Attention(ctx, actor, analytics.AttentionQuery{DiagnosisQuery: analytics.DiagnosisQuery{
		ClassID: strings.TrimSpace(f.ClassID), Subject: strings.TrimSpace(f.Subject),
	}})
	if err != nil {
		return nil, err
	}
	res := &PendingResult{UpdatedAt: att.UpdatedAt, Period: att.Period, Criteria: att.Criteria,
		Conclusive: att.Coverage.Conclusive, Enrolled: att.Coverage.Enrolled,
		Skills: []PendingSkill{}, Classes: []PendingClass{}, Hypotheses: []PendingSkill{}, CanCreate: s.canCreate(actor) == nil}

	type key struct{ class, student, skill string }
	var flags []intervention.Flag
	rows := map[key]analytics.AttentionStudent{}
	descriptions := map[string]string{}
	inDifficulty, classSeen := map[string]bool{}, map[string]bool{}
	classIDs := []string{}
	for _, g := range att.Groups {
		descriptions[g.SkillCode] = g.Description
		for _, st := range g.Students {
			// Quem saiu da turma, ou é de turma encerrada, não tem mais como
			// ser acompanhado ali.
			if !st.Current {
				continue
			}
			flags = append(flags, intervention.Flag{StudentID: st.StudentID, ClassID: st.ClassID, SkillCode: g.SkillCode, Status: st.Status})
			rows[key{st.ClassID, st.StudentID, g.SkillCode}] = st
			if st.Status == diagnosis.StatusDifficulty {
				inDifficulty[st.StudentID] = true
			}
			if !classSeen[st.ClassID] {
				classSeen[st.ClassID] = true
				classIDs = append(classIDs, st.ClassID)
			}
		}
	}
	res.InDifficulty = len(inDifficulty)

	var list []*intervention.Intervention
	if len(classIDs) > 0 {
		// Uma leitura para todas as turmas. Vale a intervenção de qualquer
		// professor: o que importa é o aluno estar acompanhado.
		sort.Strings(classIDs)
		if list, err = s.repo.ListInterventions(ctx, actor.TenantID, ports.InterventionFilter{ClassIDs: classIDs}); err != nil {
			return nil, err
		}
	}

	students := map[string]bool{}
	byClass := map[string]map[string]bool{}
	classNames := map[string]string{}
	skills, hypotheses := map[string]*PendingSkill{}, map[string]*PendingSkill{}
	for _, p := range intervention.Pending(flags, list) {
		st := rows[key{p.ClassID, p.StudentID, p.SkillCode}]
		into := hypotheses
		if p.Status == diagnosis.StatusDifficulty {
			into = skills
			students[p.StudentID] = true
			if byClass[p.ClassID] == nil {
				byClass[p.ClassID] = map[string]bool{}
			}
			byClass[p.ClassID][p.StudentID] = true
			classNames[p.ClassID] = st.ClassName
		}
		g := into[p.SkillCode]
		if g == nil {
			g = &PendingSkill{SkillCode: p.SkillCode, Description: descriptions[p.SkillCode]}
			into[p.SkillCode] = g
		}
		// A ordem dos alunos é a do diagnóstico: menor acerto primeiro.
		g.Students = append(g.Students, PendingStudent{StudentID: st.StudentID, StudentName: st.StudentName,
			ClassID: st.ClassID, ClassName: st.ClassName, Subject: st.Subject, Percent: st.Percent, Questions: st.Questions,
			Assessments: st.Assessments, Confidence: st.Confidence, HadIntervention: p.Returned})
	}
	res.Students = len(students)
	res.Skills, res.Hypotheses = sortedSkills(skills), sortedSkills(hypotheses)
	for id, sts := range byClass {
		res.Classes = append(res.Classes, PendingClass{ClassID: id, ClassName: classNames[id], Students: len(sts)})
	}
	sort.Slice(res.Classes, func(i, j int) bool {
		a, b := res.Classes[i], res.Classes[j]
		if a.Students != b.Students {
			return a.Students > b.Students
		}
		if a.ClassName != b.ClassName {
			return a.ClassName < b.ClassName
		}
		return a.ClassID < b.ClassID
	})
	switch {
	case res.Students > 0:
		res.State = PendingOpen
	case res.Conclusive == 0:
		res.State = PendingNoData
	default:
		res.State = PendingClear
	}
	return res, nil
}

func sortedSkills(in map[string]*PendingSkill) []PendingSkill {
	out := make([]PendingSkill, 0, len(in))
	for _, g := range in {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].Students) != len(out[j].Students) {
			return len(out[i].Students) > len(out[j].Students)
		}
		return out[i].SkillCode < out[j].SkillCode
	})
	return out
}
