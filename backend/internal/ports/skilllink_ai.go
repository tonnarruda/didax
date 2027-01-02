package ports

import "context"

// SkillLinkBrief pede à IA os pré-requisitos de uma habilidade, escolhidos só
// entre as candidatas.
type SkillLinkBrief struct {
	Skill      SkillOption   `json:"skill"`
	Grade      string        `json:"grade"`
	Candidates []SkillOption `json:"candidates"`
}

// SuggestedLink é um pré-requisito sugerido.
type SuggestedLink struct {
	Requires      string
	Justification string
}

// SkillLinkAI sugere pré-requisitos (Radar 2.2). A sugestão espera revisão.
type SkillLinkAI interface {
	SuggestSkillLinks(ctx context.Context, in SkillLinkBrief) ([]SuggestedLink, error)
}

// BNCCCatalog é o catálogo com busca.
type BNCCCatalog interface {
	SkillCatalog
	BNCCSearcher
}
