package interventions

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
)

// WithInvestigations liga as investigações feitas como reavaliação (Radar 3.6).
func (s *Service) WithInvestigations(r ports.InvestigationRepository) *Service {
	s.investigations = r
	return s
}

// WithSuggestions liga a sugestão de plano com IA (Radar 4.1 e 4.2).
func (s *Service) WithSuggestions(r ports.InterventionSuggestionRepository, ai ports.InterventionAI) *Service {
	s.suggestions, s.ai = r, ai
	return s
}

// WithCatalog liga a descrição oficial das habilidades.
func (s *Service) WithCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

// after é o "depois" da intervenção: as notas das atividades dela e as
// investigações feitas como reavaliação.
func (s *Service) after(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, c *classroom.Class, students []string) (*diagnosis.Snapshot, map[string][2]int, error) {
	snap, evidence, last, err := s.graded(ctx, actor, it, c, students)
	if err != nil {
		return nil, nil, err
	}
	if s.investigations == nil || it.Baseline == nil {
		return snap, evidence, nil
	}
	list, err := s.investigations.ListInvestigations(ctx, actor.TenantID, ports.InvestigationFilter{InterventionID: it.ID, Status: investigation.StatusDone})
	if err != nil {
		return nil, nil, err
	}
	// Da mais nova para a mais antiga: vale a última conclusiva de cada par.
	latest := map[string]*diagnosis.Finding{}
	for _, x := range list {
		if f := x.Finding(); f.Conclusive() && !f.At.Before(it.CreatedAt) {
			if k := x.StudentID + "|" + x.SkillCode; latest[k] == nil || f.At.After(latest[k].At) {
				latest[k] = f
			}
		}
	}
	at := map[string]int{}
	for i, st := range snap.Students {
		at[st.StudentID+"|"+st.SkillCode] = i
	}
	for _, b := range it.Baseline.Only(students, it.SkillCodes).Students {
		k := b.StudentID + "|" + b.SkillCode
		if latest[k] == nil {
			continue
		}
		if i, ok := at[k]; ok {
			snap.Students[i] = *diagnosis.Reassess(b, &snap.Students[i], latest[k], last[k])
		} else if r := diagnosis.Reassess(b, nil, latest[k], last[k]); r != nil {
			snap.Students = append(snap.Students, *r)
		}
	}
	return snap, evidence, nil
}

// rounds são as investigações ligadas a cada intervenção.
func (s *Service) rounds(ctx context.Context, tenantID string, list []*intervention.Intervention) (map[string][]*investigation.Investigation, error) {
	out := map[string][]*investigation.Investigation{}
	if s.investigations == nil || len(list) == 0 {
		return out, nil
	}
	ids, seen := []string{}, map[string]bool{}
	for _, it := range list {
		if !seen[it.ClassID] {
			seen[it.ClassID] = true
			ids = append(ids, it.ClassID)
		}
	}
	all, err := s.investigations.ListInvestigations(ctx, tenantID, ports.InvestigationFilter{ClassIDs: ids})
	if err != nil {
		return nil, err
	}
	for _, x := range all {
		if x.InterventionID != "" {
			out[x.InterventionID] = append(out[x.InterventionID], x)
		}
	}
	return out, nil
}

// ---- sugestão da IA (4.1 e 4.2) ----

// Suggest pede à IA um plano para o grupo e guarda a sugestão à espera da
// decisão. Nada vale até alguém salvar a intervenção.
func (s *Service) Suggest(ctx context.Context, actor lessonplan.Actor, in BaselineInput, studentIDs []string) (*intervention.Suggestion, error) {
	if err := s.canCreate(actor); err != nil {
		return nil, err
	}
	if s.ai == nil || s.suggestions == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	snap, class, desc, err := s.Baseline(ctx, actor, in)
	if err != nil {
		return nil, err
	}
	if !s.manageClass(actor, class) {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	if len(studentIDs) > 0 {
		snap = snap.Only(studentIDs, snap.SkillCodes)
	}
	if len(snap.Students) == 0 {
		return nil, lessonplan.Invalid("escolha alunos com dificuldade nestas habilidades", lessonplan.FieldError{Field: "student_ids", Reason: "not_flagged"})
	}
	att, err := s.diag.Attention(ctx, actor, analytics.AttentionQuery{DiagnosisQuery: analytics.DiagnosisQuery{Period: in.Period, ClassID: class.ID, Subject: snap.Subject}})
	if err != nil {
		return nil, err
	}
	brief := ports.InterventionBrief{Subject: snap.Subject, Grade: class.Grade, Students: len(snap.StudentIDs())}
	chosen := map[string]bool{}
	for _, id := range snap.StudentIDs() {
		chosen[id] = true
	}
	for _, code := range snap.SkillCodes {
		sk := ports.InterventionBriefSkill{Code: code, Description: desc[code], Conclusions: map[diagnosis.Conclusion]int{}}
		n := 0
		for _, st := range snap.Students {
			if st.SkillCode != code {
				continue
			}
			n++
			sk.AvgPercent += st.Percent
			if st.Status == diagnosis.StatusDifficulty {
				sk.Difficulty++
			} else {
				sk.Hypothesis++
			}
		}
		if n > 0 {
			sk.AvgPercent = float64(int(sk.AvgPercent/float64(n)*10+0.5)) / 10
		}
		causes := map[string]*ports.InterventionBriefPrerequisite{}
		order := []string{}
		for _, g := range att.Groups {
			if g.SkillCode != code {
				continue
			}
			for _, st := range g.Students {
				if !chosen[st.StudentID] {
					continue
				}
				if st.Investigation != nil {
					sk.Conclusions[st.Investigation.Conclusion]++
				}
				for _, p := range st.PossibleCauses {
					c := causes[p.SkillCode]
					if c == nil {
						c = &ports.InterventionBriefPrerequisite{Code: p.SkillCode, Description: p.Description, Justification: p.Justification}
						causes[p.SkillCode] = c
						order = append(order, p.SkillCode)
					}
					c.Students++
				}
			}
		}
		for _, c := range order {
			sk.Prerequisites = append(sk.Prerequisites, *causes[c])
		}
		brief.Skills = append(brief.Skills, sk)
	}
	got, err := s.ai.SuggestIntervention(ctx, brief)
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	plan, err := intervention.NormalizePlan(&got.Plan)
	if err != nil || plan == nil {
		return nil, lessonplan.AIInvalidOutput("plano de intervenção inválido", err)
	}
	sug := &intervention.Suggestion{ID: s.ids.NewID("sug"), TenantID: actor.TenantID, ClassID: class.ID, Subject: snap.Subject,
		SkillCodes: snap.SkillCodes, Plan: *plan, Model: got.Model, Prompt: got.Prompt, RequestedBy: actor.UserID, CreatedAt: s.clock.Now(),
		Decision: intervention.DecisionPending}
	if err := s.suggestions.SaveSuggestion(ctx, sug); err != nil {
		return nil, err
	}
	return sug, nil
}

// Discard registra que a sugestão foi descartada.
func (s *Service) Discard(ctx context.Context, actor lessonplan.Actor, id string) error {
	sug, err := s.suggestion(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := sug.Decide(intervention.DecisionDiscarded, actor.UserID, "", s.clock.Now()); err != nil {
		return err
	}
	return s.suggestions.SaveSuggestion(ctx, sug)
}

func (s *Service) suggestion(ctx context.Context, actor lessonplan.Actor, id string) (*intervention.Suggestion, error) {
	if err := s.canCreate(actor); err != nil {
		return nil, err
	}
	if s.suggestions == nil {
		return nil, lessonplan.NotFound("sugestão não encontrada")
	}
	sug, err := s.suggestions.FindSuggestion(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	// Só quem pediu decide sobre ela.
	if sug.RequestedBy != actor.UserID {
		return nil, lessonplan.NotFound("sugestão não encontrada")
	}
	return sug, nil
}

// applyPlan põe o plano na intervenção e diz o que a pessoa fez com a
// sugestão: igual ao texto da IA é aceita; diferente, editada.
func (s *Service) applyPlan(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, p *intervention.Plan, suggestionID string, now time.Time) (*intervention.Suggestion, error) {
	if p == nil {
		return nil, nil
	}
	if err := it.SetPlan(p, now); err != nil {
		return nil, err
	}
	if strings.TrimSpace(suggestionID) == "" || it.Plan == nil {
		return nil, nil
	}
	sug, err := s.suggestion(ctx, actor, suggestionID)
	if err != nil {
		return nil, err
	}
	if sug.ClassID != it.ClassID {
		return nil, lessonplan.Invalid("a sugestão é de outra turma", lessonplan.FieldError{Field: "suggestion_id", Reason: "other_class"})
	}
	d := intervention.DecisionEdited
	if it.Plan.Equal(&sug.Plan) {
		d = intervention.DecisionAccepted
	}
	if err := sug.Decide(d, actor.UserID, it.ID, now); err != nil {
		return nil, err
	}
	it.SuggestionID = sug.ID
	return sug, nil
}

// saveDecision grava o destino da sugestão depois da intervenção. Falhar aqui
// não desfaz o que a pessoa salvou: vai para o log.
func (s *Service) saveDecision(ctx context.Context, sug *intervention.Suggestion) {
	if sug == nil {
		return
	}
	if err := s.suggestions.SaveSuggestion(ctx, sug); err != nil {
		slog.Default().WarnContext(ctx, "intervenção: destino da sugestão não gravado", slog.String("error", err.Error()))
	}
}
