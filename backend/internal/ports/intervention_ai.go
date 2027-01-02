package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
)

// InterventionBrief é o que a IA recebe para sugerir um plano: números do
// grupo, sem nome nem código de aluno.
type InterventionBrief struct {
	Subject  string                   `json:"subject"`
	Grade    string                   `json:"grade"`
	Students int                      `json:"students"`
	Skills   []InterventionBriefSkill `json:"skills"`
}

// InterventionBriefSkill é a situação do grupo numa habilidade.
type InterventionBriefSkill struct {
	Code        string  `json:"code"`
	Description string  `json:"description"`
	Difficulty  int     `json:"students_in_difficulty"`
	Hypothesis  int     `json:"students_in_hypothesis"`
	AvgPercent  float64 `json:"average_percent"`
	// Conclusions conta as investigações encerradas, por conclusão.
	Conclusions map[diagnosis.Conclusion]int `json:"investigation_conclusions,omitempty"`
	// Prerequisites são os que aparecem como possível causa.
	Prerequisites []InterventionBriefPrerequisite `json:"possible_causes,omitempty"`
}

// InterventionBriefPrerequisite é um pré-requisito aprovado com dificuldade.
type InterventionBriefPrerequisite struct {
	Code          string `json:"code"`
	Description   string `json:"description"`
	Justification string `json:"justification"`
	Students      int    `json:"students"`
}

// SuggestedPlan é o plano sugerido e quem o escreveu.
type SuggestedPlan struct {
	Plan   intervention.Plan
	Model  string
	Prompt string
}

// InterventionAI sugere o plano de uma intervenção (Radar 4.1).
type InterventionAI interface {
	SuggestIntervention(ctx context.Context, in InterventionBrief) (SuggestedPlan, error)
}
