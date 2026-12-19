package literacy

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Proposta de produção textual (SPEC-023 Entrega C, PRD §6.2). Conteúdo
// reutilizável da biblioteca; o prazo e as turmas ficam na atividade, que
// congela uma cópia da proposta ao publicar.

// PromptStatus é o estado da proposta.
type PromptStatus string

const (
	PromptDraft    PromptStatus = "draft"
	PromptApproved PromptStatus = "approved"
	PromptArchived PromptStatus = "archived"
)

// PromptOrigin diz de onde veio o conteúdo.
type PromptOrigin string

const (
	OriginManual PromptOrigin = "manual"
	OriginAI     PromptOrigin = "ai"
)

// AIMotivatingSource marca o texto motivador escrito pela IA (PP-12): nunca
// atribuído a autor real.
const AIMotivatingSource = "Texto gerado por IA para fins didáticos"

// MotivatingText é um texto de apoio da proposta.
type MotivatingText struct {
	Title  string
	Body   string
	Source string
}

// Limites de tamanho da proposta.
const (
	MaxMotivatingTexts = 4
	MaxPromptTextLen   = 6000
)

// PromptInput é o que o professor edita.
type PromptInput struct {
	Title               string
	Theme               string
	Description         string
	Grade               Grade
	Genre               Genre
	Goal                string
	Instructions        string
	MinWords            int
	MaxWords            int
	SkillCodes          []string
	SuggestedSkillCodes []string
	RubricID            string
	MotivatingTexts     []MotivatingText
	Shared              bool
}

// WritingPrompt é uma proposta.
type WritingPrompt struct {
	ID       string
	TenantID string
	AuthorID string
	PromptInput
	Stage      Stage
	Status     PromptStatus
	Origin     PromptOrigin
	CopiedFrom string
	Version    int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (in *PromptInput) normalize() {
	in.Title = strings.TrimSpace(in.Title)
	in.Theme = strings.TrimSpace(in.Theme)
	in.Description = strings.TrimSpace(in.Description)
	in.Goal = strings.TrimSpace(in.Goal)
	in.Instructions = strings.TrimSpace(in.Instructions)
	in.SkillCodes = dedupeUpper(in.SkillCodes)
	in.SuggestedSkillCodes = dedupeUpper(in.SuggestedSkillCodes)
	for i := range in.MotivatingTexts {
		t := &in.MotivatingTexts[i]
		t.Title, t.Body, t.Source = strings.TrimSpace(t.Title), strings.TrimSpace(t.Body), strings.TrimSpace(t.Source)
	}
}

func dedupeUpper(xs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range xs {
		x = strings.ToUpper(strings.TrimSpace(x))
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// Validate confere a proposta para rascunho: título, série, gênero da etapa e
// limites. A rubrica só é exigida para aprovar.
func (in PromptInput) Validate() error {
	var fields []lessonplan.FieldError
	add := func(f, r string) { fields = append(fields, lessonplan.FieldError{Field: f, Reason: r}) }
	if in.Title == "" {
		add("title", "required")
	}
	if !in.Grade.Valid() {
		add("grade", "invalid")
	} else if !in.Genre.AllowedForGrade(in.Grade) {
		add("genre", "not_allowed_for_stage")
	}
	if in.MinWords < 0 || in.MaxWords < 0 || (in.MaxWords > 0 && in.MinWords > in.MaxWords) || in.MaxWords > 5000 {
		add("length_hint", "invalid")
	}
	if len(in.MotivatingTexts) > MaxMotivatingTexts {
		add("motivating_texts", "too_many")
	}
	for i, t := range in.MotivatingTexts {
		if t.Body == "" || len(t.Body) > MaxPromptTextLen {
			add("motivating_texts["+itoa(i)+"].body", "invalid")
		}
	}
	for _, f := range []struct{ name, v string }{{"description", in.Description}, {"instructions", in.Instructions}, {"goal", in.Goal}} {
		if len(f.v) > MaxPromptTextLen {
			add(f.name, "too_long")
		}
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("proposta inválida", fields...)
	}
	return nil
}

// NewPrompt cria um rascunho.
func NewPrompt(id, tenantID, authorID string, in PromptInput, origin PromptOrigin, now time.Time) (*WritingPrompt, error) {
	in.normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return &WritingPrompt{ID: id, TenantID: tenantID, AuthorID: authorID, PromptInput: in, Stage: in.Grade.Stage(),
		Status: PromptDraft, Origin: origin, Version: 1, CreatedAt: now, UpdatedAt: now}, nil
}

// Update troca o conteúdo, com controle de versão (PP-03). Proposta arquivada
// não se edita. Atividade já publicada não muda: ela guarda uma cópia.
func (p *WritingPrompt) Update(in PromptInput, expectedVersion int, now time.Time) error {
	if p.Status == PromptArchived {
		return lessonplan.Conflict("proposta arquivada não se edita: copie para reutilizar")
	}
	if expectedVersion != p.Version {
		return lessonplan.VersionConflict(expectedVersion, p.Version)
	}
	in.normalize()
	if err := in.Validate(); err != nil {
		return err
	}
	p.PromptInput = in
	p.Stage = in.Grade.Stage()
	p.Version++
	p.UpdatedAt = now
	return nil
}

// Approve libera a proposta para publicação (PRD §6.3: o professor aprova o
// conteúdo, inclusive o gerado por IA). Exige a rubrica escolhida e
// compatível com a série e o gênero.
func (p *WritingPrompt) Approve(r *Rubric, now time.Time) error {
	if p.Status == PromptArchived {
		return lessonplan.Conflict("proposta arquivada")
	}
	if r == nil || p.RubricID == "" || r.RubricID != p.RubricID {
		return lessonplan.Invalid("escolha a rubrica antes de aprovar", lessonplan.FieldError{Field: "rubric_id", Reason: "required"})
	}
	if !r.FitsGrade(p.Grade) || !r.FitsGenre(p.Genre) {
		return lessonplan.Invalid("a rubrica não serve para esta série ou este gênero", lessonplan.FieldError{Field: "rubric_id", Reason: "incompatible"})
	}
	p.Status = PromptApproved
	p.UpdatedAt = now
	return nil
}

// Archive tira a proposta da biblioteca.
func (p *WritingPrompt) Archive(now time.Time) {
	p.Status = PromptArchived
	p.UpdatedAt = now
}

// Copy cria um rascunho novo a partir desta proposta (PP-21).
func (p *WritingPrompt) Copy(id, tenantID, authorID string, now time.Time) *WritingPrompt {
	in := p.PromptInput
	in.Title = p.Title + " (cópia)"
	in.Shared = false
	in.SkillCodes = append([]string(nil), p.SkillCodes...)
	in.SuggestedSkillCodes = append([]string(nil), p.SuggestedSkillCodes...)
	in.MotivatingTexts = append([]MotivatingText(nil), p.MotivatingTexts...)
	return &WritingPrompt{ID: id, TenantID: tenantID, AuthorID: authorID, PromptInput: in, Stage: p.Stage,
		Status: PromptDraft, Origin: p.Origin, CopiedFrom: p.ID, Version: 1, CreatedAt: now, UpdatedAt: now}
}

// Matches diz se a proposta casa com a busca livre (título e tema), sem
// acento nem caixa.
func (p *WritingPrompt) Matches(query string) bool {
	q := fold(query)
	return q == "" || strings.Contains(fold(p.Title), q) || strings.Contains(fold(p.Theme), q)
}

// HasSkill diz se a proposta usa a habilidade.
func (p *WritingPrompt) HasSkill(code string) bool {
	code = strings.ToUpper(strings.TrimSpace(code))
	for _, c := range p.SkillCodes {
		if c == code {
			return true
		}
	}
	return false
}
