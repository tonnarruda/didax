// Package store é o repositório Mongo do billing-service (SPEC-003 §5, T-05).
// Só toca bill_subscriptions (AR-05).
package store

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/services/billing/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
)

// CollSubscriptions é a única collection do serviço.
const CollSubscriptions = "bill_subscriptions"

// MsgNotFound é o 404 da assinatura (FR-49).
const MsgNotFound = "assinatura não encontrada"

type subscriptionDoc struct {
	ID                 bson.ObjectID `bson:"_id"`
	SchoolID           bson.ObjectID `bson:"schoolId"`
	PlanCode           string        `bson:"planCode"`
	Status             string        `bson:"status"`
	TeacherSeats       int           `bson:"teacherSeats"`
	AIMonthlyCredits   int           `bson:"aiMonthlyCredits"`
	CurrentPeriodStart time.Time     `bson:"currentPeriodStart"`
	CurrentPeriodEnd   time.Time     `bson:"currentPeriodEnd,omitempty"`
	UpdatedBy          string        `bson:"updatedBy"`
	UpdatedAt          time.Time     `bson:"updatedAt"`
}

func (d subscriptionDoc) toDomain() domain.Subscription {
	return domain.Subscription{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), PlanCode: d.PlanCode, Status: d.Status, TeacherSeats: d.TeacherSeats,
		AIMonthlyCredits: d.AIMonthlyCredits, CurrentPeriodStart: d.CurrentPeriodStart, CurrentPeriodEnd: d.CurrentPeriodEnd, UpdatedBy: d.UpdatedBy, UpdatedAt: d.UpdatedAt,
	}
}

// Repo é o repositório do billing.
type Repo struct {
	subs *mongo.Collection
}

// New cria o repositório sobre o banco da aplicação.
func New(db *mongo.Database) *Repo {
	return &Repo{subs: db.Collection(CollSubscriptions)}
}

// EnsureIndexes cria os índices da §5. O único em schoolId é o que torna o
// assinante do SchoolCreated idempotente (BR-37).
func (r *Repo) EnsureIndexes(ctx context.Context) error {
	return mongox.EnsureIndexes(ctx, r.subs, []mongo.IndexModel{
		{Keys: bson.D{{Key: "schoolId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}}},
	})
}

func schoolOID(hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewNotFound(MsgNotFound)
	}
	return id, nil
}

// CreateIfAbsent grava a assinatura se a escola ainda não tem uma (FR-48,
// BR-37). created é false quando já existia: a segunda entrega do SchoolCreated
// não cria nada nem muda a primeira.
func (r *Repo) CreateIfAbsent(ctx context.Context, s domain.Subscription) (created bool, err error) {
	schoolID, err := bson.ObjectIDFromHex(s.SchoolID)
	if err != nil {
		return false, errs.NewInvalid("schoolId", errs.ReasonInvalid)
	}
	id := bson.NewObjectID()
	if s.ID != "" {
		if id, err = bson.ObjectIDFromHex(s.ID); err != nil {
			return false, errs.NewInvalid("id", errs.ReasonInvalid)
		}
	}
	d := subscriptionDoc{
		ID: id, SchoolID: schoolID, PlanCode: s.PlanCode, Status: s.Status, TeacherSeats: s.TeacherSeats,
		AIMonthlyCredits: s.AIMonthlyCredits, CurrentPeriodStart: s.CurrentPeriodStart, CurrentPeriodEnd: s.CurrentPeriodEnd, UpdatedBy: s.UpdatedBy, UpdatedAt: s.UpdatedAt,
	}
	_, err = r.subs.InsertOne(ctx, d)
	switch {
	case err == nil:
		return true, nil
	case mongo.IsDuplicateKeyError(err):
		return false, nil
	}
	return false, mongox.Translate(err)
}

// BySchool devolve a assinatura da escola. Sem assinatura → NotFound.
func (r *Repo) BySchool(ctx context.Context, schoolID string) (domain.Subscription, error) {
	sID, err := schoolOID(schoolID)
	if err != nil {
		return domain.Subscription{}, err
	}
	var d subscriptionDoc
	if err := r.subs.FindOne(ctx, bson.M{"schoolId": sID}).Decode(&d); err != nil {
		err = mongox.Translate(err)
		if errs.Is(err, errs.NotFound) {
			return domain.Subscription{}, errs.Wrap(errs.NotFound, MsgNotFound, err)
		}
		return domain.Subscription{}, err
	}
	return d.toDomain(), nil
}

// BySchools devolve as assinaturas das escolas, por schoolId, numa consulta só
// (FR-50, até MaxSubscriptionBatch). Escola sem assinatura fica de fora; ID mal
// formado é ignorado.
func (r *Repo) BySchools(ctx context.Context, schoolIDs []string) (map[string]domain.Subscription, error) {
	if len(schoolIDs) > domain.MaxSubscriptionBatch {
		return nil, errs.NewInvalid("schoolIds", errs.ReasonTooLong)
	}
	ids := make([]bson.ObjectID, 0, len(schoolIDs))
	for _, h := range schoolIDs {
		if id, err := bson.ObjectIDFromHex(h); err == nil {
			ids = append(ids, id)
		}
	}
	out := map[string]domain.Subscription{}
	if len(ids) == 0 {
		return out, nil
	}
	cur, err := r.subs.Find(ctx, bson.M{"schoolId": bson.M{"$in": ids}})
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var docs []subscriptionDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, mongox.Translate(err)
	}
	for _, d := range docs {
		out[d.SchoolID.Hex()] = d.toDomain()
	}
	return out, nil
}

// Update grava plano, status, vagas, fim do período e autoria (FR-49). Fim
// zerado apaga o campo. Sem assinatura → NotFound.
func (r *Repo) Update(ctx context.Context, s domain.Subscription) error {
	sID, err := schoolOID(s.SchoolID)
	if err != nil {
		return err
	}
	set := bson.M{
		"planCode": s.PlanCode, "status": s.Status, "teacherSeats": s.TeacherSeats,
		"aiMonthlyCredits": s.AIMonthlyCredits,
		"updatedBy":        s.UpdatedBy, "updatedAt": s.UpdatedAt,
	}
	update := bson.M{"$set": set}
	if s.CurrentPeriodEnd.IsZero() {
		update["$unset"] = bson.M{"currentPeriodEnd": ""}
	} else {
		set["currentPeriodEnd"] = s.CurrentPeriodEnd
	}
	res, err := r.subs.UpdateOne(ctx, bson.M{"schoolId": sID}, update)
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewNotFound(MsgNotFound)
	}
	return nil
}
