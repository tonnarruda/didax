package fluency

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// GenerateMaterialInput pede um rascunho de texto ou de lista de palavras.
type GenerateMaterialInput struct {
	Grade int
	Kind  fluency.MaterialKind
}

// GeneratedMaterial é o rascunho revisável. Não grava no banco oficial.
type GeneratedMaterial struct {
	Grade     int                  `json:"grade"`
	Kind      fluency.MaterialKind `json:"kind"`
	Title     string               `json:"title"`
	Body      string               `json:"body"`
	Words     []string             `json:"words,omitempty"`
	WordCount int                  `json:"word_count"`
	BNCCCodes []string             `json:"bncc_codes"`
}

// GenerateMaterial pede à IA um texto ou uma lista adequados ao ano.
// Professor e administração geram; o rascunho não é publicado.
func (s *Service) GenerateMaterial(ctx context.Context, actor lessonplan.Actor, in GenerateMaterialInput) (*GeneratedMaterial, error) {
	if !canGenerateMaterial(actor) {
		return nil, lessonplan.Forbidden("geração com IA disponível apenas para professores")
	}
	if in.Grade < 1 || in.Grade > 5 {
		return nil, lessonplan.Invalid("o módulo atende do 1º ao 5º ano", lessonplan.FieldError{Field: "grade", Reason: "out_of_range"})
	}
	kind, err := parseMaterialKind(in.Kind)
	if err != nil {
		return nil, err
	}
	if s.materialAI == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	draft, err := s.materialAI.GenerateFluencyMaterial(ctx, ports.FluencyMaterialInput{Grade: in.Grade, Kind: kind})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	return materialFromDraft(in.Grade, kind, draft)
}

func canGenerateMaterial(actor lessonplan.Actor) bool {
	return actor.Role == lessonplan.RoleProfessor || actor.Role == lessonplan.RoleAdmin
}

func parseMaterialKind(kind fluency.MaterialKind) (fluency.MaterialKind, error) {
	switch kind {
	case "", fluency.MaterialText:
		return fluency.MaterialText, nil
	case fluency.MaterialWords:
		return fluency.MaterialWords, nil
	default:
		return "", lessonplan.Invalid("escolha texto ou lista de palavras", lessonplan.FieldError{Field: "kind", Reason: "invalid"})
	}
}

func materialFromDraft(grade int, kind fluency.MaterialKind, draft ports.GeneratedFluencyMaterial) (*GeneratedMaterial, error) {
	out := &GeneratedMaterial{
		Grade: grade, Kind: kind, Title: strings.TrimSpace(draft.Title),
		BNCCCodes: fluency.FilterBNCCForGrade(grade, draft.BNCCCodes),
	}
	if kind == fluency.MaterialWords {
		raw := strings.Join(draft.Words, "\n")
		if strings.TrimSpace(raw) == "" {
			raw = draft.Body
		}
		words, err := fluency.ParseWordList(raw)
		if err != nil {
			return nil, lessonplan.AIInvalidOutput("a lista de palavras veio vazia", err)
		}
		out.Words = words
		out.Body = strings.Join(words, "\n")
		out.WordCount = len(words)
		return out, nil
	}
	body := strings.TrimSpace(draft.Body)
	if body == "" {
		return nil, lessonplan.AIInvalidOutput("o texto veio vazio", nil)
	}
	out.Body = body
	out.WordCount = fluency.CountWords(body)
	return out, nil
}
