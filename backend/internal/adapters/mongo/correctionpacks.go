package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções dos pacotes de correções do Letramento e do saldo na Anthropic.
const (
	// CollLiteracyPacks guarda os pacotes lançados nas escolas.
	CollLiteracyPacks = "literacy_packs"
	// CollLiteracyPackUses guarda cada correção consumida: {_id: escola|chave}.
	CollLiteracyPackUses = "literacy_pack_uses"
	// CollAnthropicTopups guarda os aportes na Anthropic informados pelo operador.
	CollAnthropicTopups = "anthropic_topups"
)

var _ ports.CorrectionPackStore = (*Repo)(nil)
var _ ports.AnthropicTopups = (*Repo)(nil)

type packDoc struct {
	ID          string    `bson:"_id"`
	TenantID    string    `bson:"tenant_id"`
	OfferID     string    `bson:"offer_id,omitempty"`
	Name        string    `bson:"name"`
	Corrections int       `bson:"corrections"`
	Used        int       `bson:"used"`
	PriceCents  int64     `bson:"price_cents"`
	Scope       []string  `bson:"scope,omitempty"`
	ContractID  string    `bson:"contract_id,omitempty"`
	StartsAt    time.Time `bson:"starts_at"`
	ExpiresAt   time.Time `bson:"expires_at"`
	Note        string    `bson:"note,omitempty"`
	CreatedBy   string    `bson:"created_by,omitempty"`
	CreatedAt   time.Time `bson:"created_at"`
}

type packUseDoc struct {
	ID       string    `bson:"_id"`
	TenantID string    `bson:"tenant_id"`
	Key      string    `bson:"key"`
	PackID   string    `bson:"pack_id"`
	UserID   string    `bson:"user_id,omitempty"`
	At       time.Time `bson:"at"`
	Refunded bool      `bson:"refunded"`
}

func packUseID(tenantID, key string) string { return tenantID + "|" + key }

type topupDoc struct {
	ID             string    `bson:"_id"`
	Kind           string    `bson:"kind,omitempty"` // vazio: aporte
	AmountMicroUSD int64     `bson:"amount_micro_usd"`
	At             time.Time `bson:"at"`
	Note           string    `bson:"note,omitempty"`
	OperatorID     string    `bson:"operator_id,omitempty"`
}

func (r *Repo) ensurePackIndexes(ctx context.Context) error {
	if _, err := r.packs.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "expires_at", Value: 1}}}); err != nil {
		return err
	}
	_, err := r.packUses.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "at", Value: 1}}})
	return err
}

// InsertCorrectionPack grava um pacote.
func (r *Repo) InsertCorrectionPack(ctx context.Context, p correctionpack.Pack) error {
	_, err := r.packs.InsertOne(ctx, packDoc{ID: p.ID, TenantID: p.TenantID, OfferID: p.OfferID, Name: p.Name, Corrections: p.Corrections, Scope: listToDoc(p.Scope), ContractID: p.ContractID,
		Used: p.Used, PriceCents: p.PriceCents, StartsAt: p.StartsAt, ExpiresAt: p.ExpiresAt, Note: p.Note, CreatedBy: p.CreatedBy, CreatedAt: p.CreatedAt})
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("pacote já existe")
	}
	return err
}

// ListCorrectionPacks devolve os pacotes da escola.
func (r *Repo) ListCorrectionPacks(ctx context.Context, tenantID string) ([]correctionpack.Pack, error) {
	cur, err := r.packs.Find(ctx, bson.M{"tenant_id": tenantID}, options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []correctionpack.Pack{}
	for cur.Next(ctx) {
		var d packDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, correctionpack.Pack{ID: d.ID, TenantID: d.TenantID, OfferID: d.OfferID, Name: d.Name, Corrections: d.Corrections, Scope: listFromDoc(d.Scope), ContractID: d.ContractID,
			Used: d.Used, PriceCents: d.PriceCents, StartsAt: d.StartsAt.UTC(), ExpiresAt: d.ExpiresAt.UTC(), Note: d.Note,
			CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt.UTC()})
	}
	return out, cur.Err()
}

// ConsumeCorrectionPack soma 1 ao uso com filtro de saldo e validade (atômico).
func (r *Repo) ConsumeCorrectionPack(ctx context.Context, tenantID, packID string, now time.Time) (bool, error) {
	res, err := r.packs.UpdateOne(ctx,
		bson.M{"_id": packID, "tenant_id": tenantID, "starts_at": bson.M{"$lte": now}, "expires_at": bson.M{"$gt": now}, "$expr": bson.M{"$lt": bson.A{"$used", "$corrections"}}},
		bson.M{"$inc": bson.M{"used": 1}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// ReturnCorrectionPack devolve 1 ao pacote.
func (r *Repo) ReturnCorrectionPack(ctx context.Context, tenantID, packID string) error {
	res, err := r.packs.UpdateOne(ctx, bson.M{"_id": packID, "tenant_id": tenantID, "used": bson.M{"$gt": 0}}, bson.M{"$inc": bson.M{"used": -1}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("pacote não encontrado")
	}
	return nil
}

// InsertCorrectionUse grava o consumo; a chave é o _id.
func (r *Repo) InsertCorrectionUse(ctx context.Context, u correctionpack.Use) error {
	_, err := r.packUses.InsertOne(ctx, packUseDoc{ID: packUseID(u.TenantID, u.Key), TenantID: u.TenantID, Key: u.Key,
		PackID: u.PackID, UserID: u.UserID, At: u.At, Refunded: u.Refunded})
	if mongo.IsDuplicateKeyError(err) {
		return ports.ErrCorrectionUseExists
	}
	return err
}

// FindCorrectionUse lê o consumo da chave.
func (r *Repo) FindCorrectionUse(ctx context.Context, tenantID, key string) (*correctionpack.Use, error) {
	var d packUseDoc
	err := r.packUses.FindOne(ctx, bson.M{"_id": packUseID(tenantID, key)}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("consumo não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return &correctionpack.Use{Key: d.Key, TenantID: d.TenantID, PackID: d.PackID, UserID: d.UserID, At: d.At.UTC(), Refunded: d.Refunded}, nil
}

// MarkCorrectionUseRefunded marca a devolução, uma vez.
func (r *Repo) MarkCorrectionUseRefunded(ctx context.Context, tenantID, key string) (bool, error) {
	res, err := r.packUses.UpdateOne(ctx, bson.M{"_id": packUseID(tenantID, key), "refunded": false}, bson.M{"$set": bson.M{"refunded": true}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// CountCorrectionUses conta os consumos não devolvidos em [from, to).
func (r *Repo) CountCorrectionUses(ctx context.Context, tenantID string, from, to time.Time) (map[string]int, error) {
	match := bson.M{"refunded": false, "at": bson.M{"$gte": from, "$lt": to}}
	if tenantID != "" {
		match["tenant_id"] = tenantID
	} else {
		ctx = CrossTenant(ctx, "custo medido por correção do Letramento, somado de todas as escolas")
	}
	cur, err := r.packUses.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.M{"_id": "$tenant_id", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := map[string]int{}
	for cur.Next(ctx) {
		var d struct {
			ID string `bson:"_id"`
			N  int    `bson:"n"`
		}
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out[d.ID] = d.N
	}
	return out, cur.Err()
}

// InsertAnthropicTopup grava um aporte.
func (r *Repo) InsertAnthropicTopup(ctx context.Context, t ports.AnthropicTopup) error {
	_, err := r.topups.InsertOne(ctx, topupDoc{ID: t.ID, Kind: t.Kind, AmountMicroUSD: t.AmountMicroUSD, At: t.At, Note: t.Note, OperatorID: t.OperatorID})
	return err
}

// ListAnthropicTopups devolve os aportes, o mais antigo primeiro.
func (r *Repo) ListAnthropicTopups(ctx context.Context) ([]ports.AnthropicTopup, error) {
	cur, err := r.topups.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "at", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]ports.AnthropicTopup, 0)
	for cur.Next(ctx) {
		var d topupDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, ports.AnthropicTopup{ID: d.ID, Kind: d.Kind, AmountMicroUSD: d.AmountMicroUSD, At: d.At.UTC(), Note: d.Note, OperatorID: d.OperatorID})
	}
	return out, cur.Err()
}

// CutContractPacks faz os pacotes do contrato vencerem em at.
func (r *Repo) CutContractPacks(ctx context.Context, tenantID, contractID string, at time.Time) (int, error) {
	res, err := r.packs.UpdateMany(ctx, bson.M{"tenant_id": tenantID, "contract_id": contractID, "expires_at": bson.M{"$gt": at}},
		bson.M{"$set": bson.M{"expires_at": at}})
	if err != nil {
		return 0, err
	}
	return int(res.ModifiedCount), nil
}
