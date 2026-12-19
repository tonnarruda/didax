package assessments

import (
	"context"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// PlanReader lê um plano de aula com as regras de acesso do ator: o
// professor usa os próprios planos e os compartilhados com ele.
type PlanReader interface {
	Get(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error)
}

// WithPlans liga a geração da prova a partir de planos de aula.
func (s *Service) WithPlans(p PlanReader) *Service {
	s.plans = p
	return s
}

// Limites do resumo: a prova cobre o que foi ensinado, e o pedido à IA não
// pode crescer com o tamanho dos planos (custo e tempo).
const (
	MaxSourcePlans    = 10
	briefObjectives   = 6
	briefSyllabusLen  = 1200
	briefOutlineItems = 8
	briefOutlineLen   = 280
	themeFromPlansLen = 200
)

// planBriefs lê os planos escolhidos, na ordem, sem repetir. Plano que o
// professor não vê (ou que não existe) é erro de validação, não 404: o resto
// do briefing está certo.
func (s *Service) planBriefs(ctx context.Context, actor lessonplan.Actor, ids []string) ([]ports.PlanBrief, error) {
	seen := map[string]bool{}
	var clean []string
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			seen[id] = true
			clean = append(clean, id)
		}
	}
	if len(clean) == 0 {
		return nil, nil
	}
	if len(clean) > MaxSourcePlans {
		return nil, lessonplan.Invalid("escolha até 10 planos de aula",
			lessonplan.FieldError{Field: "plan_ids", Reason: "too_many"})
	}
	if s.plans == nil {
		return nil, lessonplan.Internal("planos de aula indisponíveis na geração da prova", nil)
	}
	out := make([]ports.PlanBrief, 0, len(clean))
	for _, id := range clean {
		p, err := s.plans.Get(ctx, actor, id)
		if err != nil {
			if c := lessonplan.CodeOf(err); c == lessonplan.CodeNotFound || c == lessonplan.CodeForbidden {
				return nil, lessonplan.Invalid("um dos planos escolhidos não existe mais ou não está disponível para você",
					lessonplan.FieldError{Field: "plan_ids", Reason: "not_found"})
			}
			return nil, err
		}
		out = append(out, PlanBriefOf(p))
	}
	return out, nil
}

// PlanBriefOf resume o plano para a IA da prova: título, objetivos,
// conteúdo programático, roteiro das etapas e habilidades BNCC.
func PlanBriefOf(p *lessonplan.Plan) ports.PlanBrief {
	c := p.Content
	b := ports.PlanBrief{Title: strings.TrimSpace(p.Info.Title), Syllabus: clip(c.Syllabus, briefSyllabusLen)}
	for _, o := range c.Objectives {
		if o = strings.TrimSpace(o); o != "" && len(b.Objectives) < briefObjectives {
			b.Objectives = append(b.Objectives, clip(o, briefOutlineLen))
		}
	}
	for _, st := range c.Stages {
		if len(b.Outline) >= briefOutlineItems {
			break
		}
		line := strings.TrimSpace(st.Name)
		if d := strings.TrimSpace(st.Description); d != "" {
			if line != "" {
				line += ": "
			}
			line += d
		}
		if line != "" {
			b.Outline = append(b.Outline, clip(line, briefOutlineLen))
		}
	}
	seen := map[string]bool{}
	add := func(code string) {
		if code = strings.TrimSpace(code); code != "" && !seen[code] {
			seen[code] = true
			b.SkillCodes = append(b.SkillCodes, code)
		}
	}
	for _, sk := range c.Skills {
		add(sk.Code)
	}
	for _, st := range c.Stages {
		for _, code := range st.Skills {
			add(code)
		}
	}
	return b
}

// themeFromPlans é o assunto quando o professor escolheu planos e não
// escreveu um: os títulos, na ordem.
func themeFromPlans(briefs []ports.PlanBrief) string {
	titles := make([]string, 0, len(briefs))
	for _, b := range briefs {
		if b.Title != "" {
			titles = append(titles, b.Title)
		}
	}
	return clip(strings.Join(titles, "; "), themeFromPlansLen)
}

// titleFromPlans é o título da prova feita só de planos: "Era Vargas" ou
// "Era Vargas e mais 2 planos". O professor renomeia no editor.
func titleFromPlans(briefs []ports.PlanBrief) string {
	if len(briefs) == 0 {
		return ""
	}
	first := clip(briefs[0].Title, 80)
	switch rest := len(briefs) - 1; rest {
	case 0:
		return first
	case 1:
		return first + " e mais 1 plano"
	default:
		return first + " e mais " + strconv.Itoa(rest) + " planos"
	}
}

// clip corta em n runas, com reticências.
func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}
