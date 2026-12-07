package mongo

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/pkg/dbstats"
)

// WithDBStats soma cada comando no dbstats.Stats do contexto da requisição:
// tempo de ida e volta, bytes da resposta e coleção. Sem Stats no contexto
// (jobs, inicialização), não faz nada. Encadeia com o monitor que já estiver
// ligado (o vigia de escola): o driver só aceita um.
func WithDBStats() ConnectOption {
	return func(o *options.ClientOptions) {
		prev := o.Monitor
		// O evento de sucesso não traz a coleção: guarda a do início pelo
		// RequestID do comando, só enquanto ele está no ar.
		var inflight sync.Map
		o.SetMonitor(&event.CommandMonitor{
			Started: func(ctx context.Context, e *event.CommandStartedEvent) {
				if prev != nil && prev.Started != nil {
					prev.Started(ctx, e)
				}
				if dbstats.From(ctx) != nil {
					inflight.Store(e.RequestID, commandCollection(e.CommandName, e.Command))
				}
			},
			Succeeded: func(ctx context.Context, e *event.CommandSucceededEvent) {
				if prev != nil && prev.Succeeded != nil {
					prev.Succeeded(ctx, e)
				}
				if s := dbstats.From(ctx); s != nil {
					coll, _ := inflight.LoadAndDelete(e.RequestID)
					name, _ := coll.(string)
					s.Add(name, e.Duration, int64(len(e.Reply)))
				}
			},
			Failed: func(ctx context.Context, e *event.CommandFailedEvent) {
				if prev != nil && prev.Failed != nil {
					prev.Failed(ctx, e)
				}
				if s := dbstats.From(ctx); s != nil {
					coll, _ := inflight.LoadAndDelete(e.RequestID)
					name, _ := coll.(string)
					s.Add(name, e.Duration, 0)
				}
			},
		})
	}
}

// commandCollection tira a coleção do comando: o primeiro campo de find,
// aggregate, count, insert, update e afins; o campo collection do getMore.
func commandCollection(name string, cmd bson.Raw) string {
	if name == "getMore" {
		if v, ok := cmd.Lookup("collection").StringValueOK(); ok {
			return v
		}
		return ""
	}
	first, err := cmd.IndexErr(0)
	if err != nil {
		return ""
	}
	v, _ := first.Value().StringValueOK()
	return v
}
