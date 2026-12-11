package ports

import "context"

// BlobStorage guarda arquivos binários: áudio de leitura, fotos de manuscritos
// e digitalizações de prova.
type BlobStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, string, error)
	// Delete apaga o arquivo. Usado para não deixar áudio ou scan de aluno
	// órfão quando a operação falha depois do Put (M11).
	Delete(ctx context.Context, key string) error
}
