package ports

import "context"

// RecordStore guarda os cadastros próprios do backoffice 2.0 (organizações,
// vínculos, planos comerciais, chamados, configurações, políticas de IA):
// coleções pequenas, lidas inteiras e filtradas no serviço
// (DIDAX-BACKOFFICE-003 D-23). kind é o nome lógico da coleção.
type RecordStore interface {
	// InsertRecord grava um registro novo; Conflict se o ID já existe.
	InsertRecord(ctx context.Context, kind, id string, v any) error
	// PutRecord grava ou substitui o registro.
	PutRecord(ctx context.Context, kind, id string, v any) error
	// GetRecord lê o registro em out (ponteiro); NotFound se não existe.
	GetRecord(ctx context.Context, kind, id string, out any) error
	// ListRecords lê todos os registros do tipo em out (ponteiro para slice).
	ListRecords(ctx context.Context, kind string, out any) error
	// DeleteRecord apaga o registro; NotFound se não existe.
	DeleteRecord(ctx context.Context, kind, id string) error
}
