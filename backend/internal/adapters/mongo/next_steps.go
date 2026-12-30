package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
)

// CollNextStepSnoozes guarda os passos adiados pelo professor (F03-5). Não tem
// dado de aluno, e o banco apaga sozinho o que venceu.
const CollNextStepSnoozes = "next_step_snoozes"

type snoozeDoc struct {
	TenantID  string        `bson:"tenant_id"`
	UserID    string        `bson:"user_id"`
	ClassID   string        `bson:"class_id"`
	Subject   string        `bson:"subject"`
	Step      nextstep.Kind `bson:"step"`
	Until     time.Time     `bson:"until"`
	CreatedAt time.Time     `bson:"created_at"`
}

func (r *Repo) ensureNextStepIndexes(ctx context.Context) error {
	_, err := r.snoozes.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}, {Key: "class_id", Value: 1},
				{Key: "subject", Value: 1}, {Key: "step", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{Keys: bson.D{{Key: "until", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	return err
}

func snoozeFilter(tenantID, userID, classID, subject string, k nextstep.Kind) bson.M {
	return bson.M{"tenant_id": tenantID, "user_id": userID, "class_id": classID, "subject": subject, "step": k}
}

func (r *Repo) SaveSnooze(ctx context.Context, z nextstep.Snooze) error {
	doc := snoozeDoc{TenantID: z.TenantID, UserID: z.UserID, ClassID: z.ClassID, Subject: z.Subject, Step: z.Kind, Until: z.Until, CreatedAt: z.CreatedAt}
	if _, err := r.snoozes.ReplaceOne(ctx, snoozeFilter(z.TenantID, z.UserID, z.ClassID, z.Subject, z.Kind), doc,
		options.Replace().SetUpsert(true)); err != nil {
		return lessonplan.Internal("falha ao adiar o passo", err)
	}
	return nil
}

func (r *Repo) DeleteSnooze(ctx context.Context, tenantID, userID, classID, subject string, k nextstep.Kind) error {
	if _, err := r.snoozes.DeleteOne(ctx, snoozeFilter(tenantID, userID, classID, subject, k)); err != nil {
		return lessonplan.Internal("falha ao retomar o passo", err)
	}
	return nil
}

func (r *Repo) ListSnoozes(ctx context.Context, tenantID, userID string, now time.Time) ([]nextstep.Snooze, error) {
	// O índice de vencimento do banco passa a cada minuto: o filtro é quem
	// garante que o adiamento acaba na hora.
	cur, err := r.snoozes.Find(ctx, bson.M{"tenant_id": tenantID, "user_id": userID, "until": bson.M{"$gt": now}})
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler os passos adiados", err)
	}
	var docs []snoozeDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler os passos adiados", err)
	}
	out := make([]nextstep.Snooze, 0, len(docs))
	for _, d := range docs {
		out = append(out, nextstep.Snooze{TenantID: d.TenantID, UserID: d.UserID, ClassID: d.ClassID, Subject: d.Subject,
			Kind: d.Step, Until: d.Until.UTC(), CreatedAt: d.CreatedAt.UTC()})
	}
	return out, nil
}
