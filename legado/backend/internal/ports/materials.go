package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

// MaterialFilter contém os filtros de materiais.
type MaterialFilter struct {
	Text, Subject, Grade, ClassID string
	// SourcePlanID lista só os materiais associados a um plano de aula.
	SourcePlanID string
	Status       material.Status
	Type         material.Type
}

// MaterialRepository persiste materiais.
type MaterialRepository interface {
	InsertMaterial(context.Context, *material.Material) error
	UpdateMaterial(context.Context, *material.Material) error
	FindMaterialByID(ctx context.Context, tenantID, id string) (*material.Material, error)
	FindMaterialByIdempotencyKey(ctx context.Context, tenantID, ownerID, key string) (*material.Material, error)
	ListMaterials(ctx context.Context, tenantID, ownerID string, filter MaterialFilter) ([]*material.Material, error)
	DeleteMaterial(ctx context.Context, tenantID, id string) error
}

// MaterialGeneration contém o briefing para geração.
type MaterialGeneration struct {
	Title, Type, Subject, Grade string
	Outline                     []string
	// Context é o conteúdo do plano de aula de origem, quando o material vem
	// de um handoff. Vazio na geração pela tela de materiais.
	Context string `json:",omitempty"`
}

// MaterialAI gera conteúdo de materiais didáticos.
type MaterialAI interface {
	GenerateMaterials(context.Context, MaterialGeneration) (material.Input, error)
}
