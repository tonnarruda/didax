// Package ports declara as interfaces que os adaptadores implementam. Os casos
// de uso dependem só destas assinaturas — nunca de MongoDB, HTTP ou do SDK da
// Anthropic (ver specs/002-plano-aula/plan.md § Arquitetura).
package ports

import (
	"context"
	"errors"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// ErrVersionExists é devolvido por InsertVersion quando o snapshot já existe.
// A inserção é idempotente por `plan_id:number`, então reexecutá-la é seguro.
var ErrVersionExists = errors.New("ports: versão já existe")

// Repository persiste planos e o histórico de versões.
type Repository interface {
	// Insert grava um plano novo.
	Insert(ctx context.Context, p *lessonplan.Plan) error

	// Update grava um plano existente sob lock otimista: a escrita só se aplica
	// se a revisão persistida ainda for expectedRevision (FR-18). Devolve um
	// erro de domínio com CodeVersionConflict quando não se aplica.
	//
	// O lock é na revisão, não na versão, porque escritas que não geram snapshot
	// (favoritar, publicar) também precisam ser serializadas.
	Update(ctx context.Context, p *lessonplan.Plan, expectedRevision int) error

	// FindByID devolve o plano ou um erro de domínio CodeNotFound. O tenant faz
	// parte do filtro (BR-08).
	FindByID(ctx context.Context, tenantID, id string) (*lessonplan.Plan, error)

	// List devolve os planos visíveis ao ator, aplicando os filtros (FR-19..21).
	List(ctx context.Context, actor lessonplan.Actor, q lessonplan.Query) (*lessonplan.Page, error)

	// CountOwned conta os planos do professor, incluindo os que estão na lixeira
	// — quem excluiu tudo não deve receber onboarding de novo (FR-26).
	CountOwned(ctx context.Context, tenantID, ownerID string) (int64, error)

	// Delete remove o documento do plano definitivamente.
	Delete(ctx context.Context, tenantID, id string) error

	// DeleteVersions apaga todo o histórico de um plano e devolve quantos
	// snapshots removeu — FR-37, BR-04a.
	//
	// É a única operação que apaga versão. Existe separada de Delete porque o
	// serviço precisa ordenar as duas escritas: sem transação, apagar o
	// histórico antes do plano é o que faz uma nova tentativa convergir para a
	// exclusão completa.
	DeleteVersions(ctx context.Context, tenantID, planID string) (int64, error)

	// FindPurgeable devolve planos cujo prazo na lixeira expirou (FR-25).
	FindPurgeable(ctx context.Context, now time.Time, limit int) ([]*lessonplan.Plan, error)

	// InsertVersion grava um snapshot. Idempotente: devolve ErrVersionExists se
	// o par (plano, número) já existir.
	InsertVersion(ctx context.Context, v *lessonplan.Version) error

	// ListVersions devolve o histórico, do mais recente para o mais antigo.
	ListVersions(ctx context.Context, tenantID, planID string) ([]*lessonplan.Version, error)

	// FindVersion devolve um snapshot por número, ou CodeNotFound.
	FindVersion(ctx context.Context, tenantID, planID string, number int) (*lessonplan.Version, error)
}

// PlanAI é a porta de geração e transformação por IA — plan.md D5.
type PlanAI interface {
	// Generate produz um plano a partir do wizard (FR-02).
	Generate(ctx context.Context, in lessonplan.WizardInput) (lessonplan.Generated, error)

	// Transform reescreve ou acrescenta conteúdo (FR-31, FR-32).
	Transform(ctx context.Context, in lessonplan.TransformInput) (lessonplan.Transformed, error)

	// Sequence monta o esboço das aulas de uma unidade do plano anual (P1.2).
	Sequence(ctx context.Context, in lessonplan.SequenceInput) (lessonplan.SequenceOutline, error)

	// Clarify devolve as perguntas que faltam no briefing (P2.1).
	Clarify(ctx context.Context, in lessonplan.WizardInput) (lessonplan.ClarifyOutput, error)
}

// Nomes dos eventos analíticos — PRD §20, FR-35.
const (
	EventCreated         = "lesson.created"
	EventGeneratedAI     = "lesson.generated_ai"
	EventSaved           = "lesson.saved"
	EventUpdated         = "lesson.updated"
	EventDeleted         = "lesson.deleted"
	EventExported        = "lesson.exported"
	EventShared          = "lesson.shared"
	EventDuplicated      = "lesson.duplicated"
	EventRestored        = "lesson.restored"
	EventVersionRestored = "lesson.version_restored"
)

// Event é um evento analítico.
type Event struct {
	Name     string
	ActorID  string
	TenantID string
	PlanID   string
	Props    map[string]any
}

// Analytics recebe eventos analíticos.
//
// Track não devolve erro de propósito: telemetria nunca pode falhar uma operação
// de negócio (FR-36, plan.md D9).
type Analytics interface {
	Track(ctx context.Context, e Event)
}
