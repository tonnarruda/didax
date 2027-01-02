package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
)

// InvestigationFilter recorta as investigações. ClassIDs nil é a escola
// inteira; vazio (não nil) é nenhuma turma.
type InvestigationFilter struct {
	ClassIDs       []string
	StudentID      string
	SkillCode      string
	InterventionID string
	Status         investigation.Status
}

// InvestigationRepository guarda os conjuntos de questões e as investigações
// (Radar, R3).
type InvestigationRepository interface {
	SaveKit(context.Context, *investigation.Kit) error
	FindKit(ctx context.Context, tenantID, id string) (*investigation.Kit, error)
	// ListKits devolve do mais novo para o mais antigo; skill vazia não filtra.
	ListKits(ctx context.Context, tenantID, skill string) ([]*investigation.Kit, error)

	// InsertInvestigation recusa com conflito quando o aluno já tem uma em
	// andamento na mesma habilidade.
	InsertInvestigation(context.Context, *investigation.Investigation) error
	// UpdateInvestigation grava só se a versão no banco for a lida (x.Version)
	// e a aumenta; senão, conflito. É o que impede perder ou duplicar resposta.
	UpdateInvestigation(context.Context, *investigation.Investigation) error
	FindInvestigation(ctx context.Context, tenantID, id string) (*investigation.Investigation, error)
	// ListInvestigations devolve da mais nova para a mais antiga.
	ListInvestigations(ctx context.Context, tenantID string, f InvestigationFilter) ([]*investigation.Investigation, error)
}

// InterventionSuggestionRepository guarda as sugestões da IA e o destino delas.
type InterventionSuggestionRepository interface {
	SaveSuggestion(context.Context, *intervention.Suggestion) error
	FindSuggestion(ctx context.Context, tenantID, id string) (*intervention.Suggestion, error)
}

// SkillLinkRepository guarda as ligações entre habilidades (Radar, R2), iguais
// para todas as escolas.
type SkillLinkRepository interface {
	SaveSkillLink(context.Context, *skilllink.Link) error
	// AddSkillLinks grava só as que ainda não existem e diz quantas entraram: a
	// carga inicial e a IA nunca passam por cima de uma revisão.
	AddSkillLinks(context.Context, []*skilllink.Link) (int, error)
	FindSkillLink(ctx context.Context, id string) (*skilllink.Link, error)
	// ListSkillLinks: status vazio não filtra. Ordem por habilidade.
	ListSkillLinks(ctx context.Context, status skilllink.Status) ([]*skilllink.Link, error)
}
