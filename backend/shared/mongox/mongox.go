// Package mongox concentra o acesso ao MongoDB comum a todos os serviços
// (SPEC-001 §4.4): conexão única, criação de índices com prazo, ping do healthz
// e tradução dos erros do driver em erros de domínio (BR-02, BR-14, BR-15).
package mongox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// ServerSelectionTimeout limita quanto uma operação espera achar um servidor.
// O padrão do driver (30s) deixaria requests pendurados com o banco fora do ar.
const ServerSelectionTimeout = 10 * time.Second

// Connect abre a conexão única da aplicação (BR-14) e confirma com um ping.
// O prazo do ping é o de ctx. Quem chama é dono do *mongo.Client e deve
// chamar Disconnect no desligamento.
func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	if uri == "" {
		return nil, errors.New("mongox: MONGO_URI vazia")
	}
	opts := options.Client().
		ApplyURI(uri).
		SetAppName("didax-api").
		SetServerSelectionTimeout(ServerSelectionTimeout)
	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("mongox: configurar cliente: %w", err)
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongox: ping: %w", err)
	}
	return client, nil
}

// Ping verifica se o banco responde dentro de timeout. Usado pelo healthz.
func Ping(ctx context.Context, client *mongo.Client, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return client.Ping(ctx, readpref.Primary())
}

// EnsureIndexes cria os índices da collection. É idempotente: índice que já
// existe com a mesma definição não é recriado. Índice que existe com outra
// definição (ex.: perdeu o unique) devolve erro, para o boot falhar em vez de
// seguir com uma garantia a menos. O prazo é o de ctx (BR-15).
func EnsureIndexes(ctx context.Context, coll *mongo.Collection, models []mongo.IndexModel) error {
	if len(models) == 0 {
		return nil
	}
	if _, err := coll.Indexes().CreateMany(ctx, models); err != nil {
		return fmt.Errorf("mongox: índices de %s: %w", coll.Name(), err)
	}
	return nil
}

// Translate converte erros do driver em erros de domínio (BR-02):
//
//   - chave duplicada (11000) → errs.Conflict;
//   - mongo.ErrNoDocuments → errs.NotFound;
//   - *errs.Error → inalterado;
//   - qualquer outro → inalterado (vira 500 no gateway).
//
// A mensagem do driver fica só como causa, para o log (BR-03).
func Translate(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errs.As(err); ok {
		return err
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return errs.Wrap(errs.NotFound, "", err)
	}
	if mongo.IsDuplicateKeyError(err) {
		return errs.Wrap(errs.Conflict, "", err)
	}
	return err
}
