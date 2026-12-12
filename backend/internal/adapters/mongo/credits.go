package mongo

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções dos créditos de IA (SPEC-018 §3).
const (
	// CollCreditPeriods guarda a franquia de cada escola por mês:
	// {_id: tenant|AAAA-MM, allowance, used}.
	CollCreditPeriods = "ai_credit_periods"
	// CollCreditGrants guarda os pacotes de créditos extras.
	CollCreditGrants = "ai_credit_grants"
	// CollCreditLedger é o extrato, só inclusão; _id é a chave de idempotência.
	CollCreditLedger = "ai_credit_ledger"
	// CollAnthropicTopups guarda os aportes na Anthropic informados pelo operador.
	CollAnthropicTopups = "anthropic_topups"
	// CollTeacherCaps guarda os tetos por professor de cada escola:
	// {_id: tenant, default_cap, caps: {usuário: valor (-1 = sem limite)}}.
	CollTeacherCaps = "ai_teacher_caps"
	// CollCreditUserPeriods é o uso de cada professor no mês: {_id: tenant|AAAA-MM|usuário, used}.
	CollCreditUserPeriods = "ai_credit_user_periods"
	// CollCreditWeights guarda as versões da tabela de pesos (CR-21), só inclusão:
	// {_id: versão, weights: {funcionalidade: peso}, at, operator_id, note}.
	CollCreditWeights = "ai_credit_weights"
)

var _ ports.CreditStore = (*Repo)(nil)
var _ ports.TeacherDirectory = (*Repo)(nil)
var _ ports.AnthropicTopups = (*Repo)(nil)
var _ ports.CreditWeightsStore = (*Repo)(nil)

type topupDoc struct {
	ID             string    `bson:"_id"`
	Kind           string    `bson:"kind,omitempty"` // vazio: aporte (registros anteriores à conferência)
	AmountMicroUSD int64     `bson:"amount_micro_usd"`
	At             time.Time `bson:"at"`
	Note           string    `bson:"note,omitempty"`
	OperatorID     string    `bson:"operator_id,omitempty"`
}

type creditPeriodDoc struct {
	ID        string    `bson:"_id"`
	TenantID  string    `bson:"tenant_id"`
	Period    string    `bson:"period"`
	Allowance int       `bson:"allowance"`
	Used      int       `bson:"used"`
	CreatedAt time.Time `bson:"created_at"`
}

type creditGrantDoc struct {
	ID         string    `bson:"_id"`
	TenantID   string    `bson:"tenant_id"`
	Credits    int       `bson:"credits"`
	Remaining  int       `bson:"remaining"`
	Reason     string    `bson:"reason"`
	Note       string    `bson:"note,omitempty"`
	OperatorID string    `bson:"operator_id,omitempty"`
	CreatedAt  time.Time `bson:"created_at"`
	ExpiresAt  time.Time `bson:"expires_at"`
}

type creditEntryDoc struct {
	ID             string    `bson:"_id"`
	TenantID       string    `bson:"tenant_id"`
	UserID         string    `bson:"user_id,omitempty"`
	Period         string    `bson:"period,omitempty"`
	Kind           string    `bson:"kind"`
	Feature        string    `bson:"feature,omitempty"`
	Credits        int       `bson:"credits"`
	Source         string    `bson:"source,omitempty"`
	WeightsVersion string    `bson:"weights_version,omitempty"`
	Reason         string    `bson:"reason,omitempty"`
	Note           string    `bson:"note,omitempty"`
	OperatorID     string    `bson:"operator_id,omitempty"`
	At             time.Time `bson:"at"`
}

func (r *Repo) ensureCreditIndexes(ctx context.Context) error {
	if _, err := r.creditGrants.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "expires_at", Value: 1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCreditGrants, err)
	}
	if _, err := r.creditLedger.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "at", Value: -1}}},
		{Keys: bson.D{{Key: "period", Value: 1}, {Key: "feature", Value: 1}}},
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "period", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCreditLedger, err)
	}
	if _, err := r.creditWeights.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "at", Value: -1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCreditWeights, err)
	}
	return nil
}

func creditPeriodID(tenantID, period string) string { return tenantID + "|" + period }

// SyncCreditPeriod cria o período (upsert) e grava a franquia atual da escola
// num único update: a configuração vale no mês corrente e used é preservado.
func (r *Repo) SyncCreditPeriod(ctx context.Context, tenantID, period string, allowance int, at time.Time) (credits.PeriodState, error) {
	update := mongo.Pipeline{
		{{Key: "$set", Value: bson.M{
			"tenant_id":  tenantID,
			"period":     period,
			"allowance":  bson.M{"$literal": allowance},
			"used":       bson.M{"$ifNull": bson.A{"$used", 0}},
			"created_at": bson.M{"$ifNull": bson.A{"$created_at", at}},
		}}},
		// Campos do modelo antigo (franquia por professor) saem do documento.
		{{Key: "$unset", Value: bson.A{"per_teacher", "teachers"}}},
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var d creditPeriodDoc
	var err error
	// Dois upserts simultâneos do mesmo período: o perdedor recebe chave
	// duplicada e a segunda tentativa já encontra o documento.
	for attempt := 0; attempt < 2; attempt++ {
		err = r.creditPeriods.FindOneAndUpdate(ctx, bson.M{"_id": creditPeriodID(tenantID, period)}, update, opts).Decode(&d)
		if !mongo.IsDuplicateKeyError(err) {
			break
		}
	}
	if err != nil {
		return credits.PeriodState{}, err
	}
	return credits.PeriodState{
		TenantID: d.TenantID, Period: d.Period,
		Allowance: d.Allowance, Used: d.Used, CreatedAt: d.CreatedAt.UTC(),
	}, nil
}

// DebitAllowance soma amount a used com filtro used + amount <= allowance (atômico).
func (r *Repo) DebitAllowance(ctx context.Context, tenantID, period string, amount int) (bool, error) {
	res, err := r.creditPeriods.UpdateOne(ctx,
		bson.M{"_id": creditPeriodID(tenantID, period), "$expr": bson.M{"$lte": bson.A{bson.M{"$add": bson.A{"$used", amount}}, "$allowance"}}},
		bson.M{"$inc": bson.M{"used": amount}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// CreditAllowance desconta amount de used.
func (r *Repo) CreditAllowance(ctx context.Context, tenantID, period string, amount int) error {
	res, err := r.creditPeriods.UpdateOne(ctx, bson.M{"_id": creditPeriodID(tenantID, period)},
		bson.M{"$inc": bson.M{"used": -amount}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("período de créditos não encontrado")
	}
	return nil
}

// InsertCreditGrant grava um pacote.
func (r *Repo) InsertCreditGrant(ctx context.Context, g credits.Grant) error {
	_, err := r.creditGrants.InsertOne(ctx, creditGrantDoc{
		ID: g.ID, TenantID: g.TenantID, Credits: g.Credits, Remaining: g.Remaining,
		Reason: string(g.Reason), Note: g.Note, OperatorID: g.OperatorID,
		CreatedAt: g.CreatedAt, ExpiresAt: g.ExpiresAt,
	})
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("pacote já existe")
	}
	return err
}

// ListCreditGrants devolve os pacotes da escola, o que vence primeiro antes.
func (r *Repo) ListCreditGrants(ctx context.Context, tenantID string) ([]credits.Grant, error) {
	cur, err := r.creditGrants.Find(ctx, bson.M{"tenant_id": tenantID},
		options.Find().SetSort(bson.D{{Key: "expires_at", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]credits.Grant, 0)
	for cur.Next(ctx) {
		var d creditGrantDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, credits.Grant{
			ID: d.ID, TenantID: d.TenantID, Credits: d.Credits, Remaining: d.Remaining,
			Reason: credits.Reason(d.Reason), Note: d.Note, OperatorID: d.OperatorID,
			CreatedAt: d.CreatedAt.UTC(), ExpiresAt: d.ExpiresAt.UTC(),
		})
	}
	return out, cur.Err()
}

// DebitGrant desconta do pacote com filtro de saldo e validade (atômico).
func (r *Repo) DebitGrant(ctx context.Context, tenantID, grantID string, amount int, now time.Time) (bool, error) {
	res, err := r.creditGrants.UpdateOne(ctx,
		bson.M{"_id": grantID, "tenant_id": tenantID, "remaining": bson.M{"$gte": amount}, "expires_at": bson.M{"$gt": now}},
		bson.M{"$inc": bson.M{"remaining": -amount}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// CreditGrant devolve amount ao pacote.
func (r *Repo) CreditGrant(ctx context.Context, tenantID, grantID string, amount int) error {
	res, err := r.creditGrants.UpdateOne(ctx, bson.M{"_id": grantID, "tenant_id": tenantID}, bson.M{"$inc": bson.M{"remaining": amount}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("pacote não encontrado")
	}
	return nil
}

// AdjustCreditGrant tira créditos do pacote com filtro de saldo (atômico).
func (r *Repo) AdjustCreditGrant(ctx context.Context, tenantID, grantID string, amount int) (bool, error) {
	res, err := r.creditGrants.UpdateOne(ctx,
		bson.M{"_id": grantID, "tenant_id": tenantID, "remaining": bson.M{"$gte": amount}},
		bson.M{"$inc": bson.M{"remaining": -amount}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// InsertCreditEntry grava uma linha do extrato; ID repetido é recusado.
func (r *Repo) InsertCreditEntry(ctx context.Context, e credits.Entry) error {
	_, err := r.creditLedger.InsertOne(ctx, creditEntryDoc{
		ID: e.ID, TenantID: e.TenantID, UserID: e.UserID, Period: e.Period, Kind: string(e.Kind),
		Feature: string(e.Feature), Credits: e.Credits, Source: e.Source, WeightsVersion: e.WeightsVersion,
		Reason: string(e.Reason), Note: e.Note, OperatorID: e.OperatorID, At: e.At,
	})
	if mongo.IsDuplicateKeyError(err) {
		return ports.ErrCreditEntryExists
	}
	return err
}

func (d creditEntryDoc) toDomain() credits.Entry {
	return credits.Entry{
		ID: d.ID, TenantID: d.TenantID, UserID: d.UserID, Period: d.Period, Kind: credits.Kind(d.Kind),
		Feature: usage.Feature(d.Feature), Credits: d.Credits, Source: d.Source, WeightsVersion: d.WeightsVersion,
		Reason: credits.Reason(d.Reason), Note: d.Note, OperatorID: d.OperatorID, At: d.At.UTC(),
	}
}

// FindCreditEntry busca uma linha do extrato pelo ID.
func (r *Repo) FindCreditEntry(ctx context.Context, tenantID, id string) (*credits.Entry, error) {
	var d creditEntryDoc
	err := r.creditLedger.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("linha do extrato não encontrada")
	}
	if err != nil {
		return nil, err
	}
	e := d.toDomain()
	return &e, nil
}

// ListCreditEntries devolve o extrato da escola, mais recente primeiro.
func (r *Repo) ListCreditEntries(ctx context.Context, tenantID string, limit int) ([]credits.Entry, error) {
	opts := options.Find().SetSort(bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := r.creditLedger.Find(ctx, bson.M{"tenant_id": tenantID}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]credits.Entry, 0)
	for cur.Next(ctx) {
		var d creditEntryDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// ListCreditEntriesInPeriod devolve as linhas da escola num período.
func (r *Repo) ListCreditEntriesInPeriod(ctx context.Context, tenantID, period string) ([]credits.Entry, error) {
	cur, err := r.creditLedger.Find(ctx, bson.M{"tenant_id": tenantID, "period": period},
		options.Find().SetSort(bson.D{{Key: "at", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]credits.Entry, 0)
	for cur.Next(ctx) {
		var d creditEntryDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// ListCreditEntriesSince devolve as linhas de todas as escolas a partir do período.
func (r *Repo) ListCreditEntriesSince(ctx context.Context, fromPeriod string) ([]credits.Entry, error) {
	ctx = CrossTenant(ctx, "painel do backoffice: consumo de todas as escolas")
	cur, err := r.creditLedger.Find(ctx, bson.M{"period": bson.M{"$gte": fromPeriod}},
		options.Find().SetSort(bson.D{{Key: "period", Value: 1}, {Key: "at", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]credits.Entry, 0)
	for cur.Next(ctx) {
		var d creditEntryDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// ListCreditPeriods devolve os períodos de todas as escolas num mês. A coleção
// tem um documento por escola e mês: a busca por period dispensa índice.
func (r *Repo) ListCreditPeriods(ctx context.Context, period string) ([]credits.PeriodState, error) {
	ctx = CrossTenant(ctx, "painel do backoffice: saldo de todas as escolas")
	cur, err := r.creditPeriods.Find(ctx, bson.M{"period": period}, options.Find().SetSort(bson.D{{Key: "tenant_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]credits.PeriodState, 0)
	for cur.Next(ctx) {
		var d creditPeriodDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, credits.PeriodState{
			TenantID: d.TenantID, Period: d.Period,
			Allowance: d.Allowance, Used: d.Used, CreatedAt: d.CreatedAt.UTC(),
		})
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

// ActiveTeacherIDs lista os professores ativos da escola, só os IDs (CR-04).
func (r *Repo) ActiveTeacherIDs(ctx context.Context, tenantID string) ([]string, error) {
	cur, err := r.users.Find(ctx,
		// Status vazio é registro anterior à SPEC-015 e conta como ativo (Status.Effective).
		bson.M{"tenant_id": tenantID, "role": string(lessonplan.RoleProfessor),
			"status": bson.M{"$in": bson.A{string(identity.StatusActive), "", nil}}},
		options.Find().SetProjection(bson.M{"_id": 1}).SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]string, 0)
	for cur.Next(ctx) {
		var d struct {
			ID string `bson:"_id"`
		}
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.ID)
	}
	return out, cur.Err()
}

var _ ports.TeacherCapStore = (*Repo)(nil)

// unlimitedCap marcava a antiga exceção "sem limite"; hoje é ignorada e o
// professor volta à cota automática. default_cap (teto padrão manual) também.
const unlimitedCap = -1

type teacherExtraDoc struct {
	Period  string `bson:"period"`
	Credits int    `bson:"credits"`
}

type teacherCapsDoc struct {
	ID     string                     `bson:"_id"`
	Caps   map[string]int             `bson:"caps"`
	Extras map[string]teacherExtraDoc `bson:"extras"`
	// Members: professores que dividiam a franquia na regra antiga.
	Members *[]string `bson:"members,omitempty"`
	// Allocations: liberação mensal por professor; ausente = escola ainda na
	// cota automática, a migrar na primeira leitura.
	Allocations map[string]int `bson:"allocations,omitempty"`
	AllocRev    int            `bson:"alloc_rev,omitempty"`
	// Transfers: período → professor → saldo das transferências do mês.
	Transfers map[string]map[string]int `bson:"transfers,omitempty"`
	UpdatedBy string                    `bson:"updated_by,omitempty"`
	UpdatedAt time.Time                 `bson:"updated_at"`
}

// TeacherCaps devolve os tetos por professor da escola (CR-18).
func (r *Repo) TeacherCaps(ctx context.Context, tenantID string) (credits.TeacherCaps, error) {
	var d teacherCapsDoc
	err := r.teacherCaps.FindOne(ctx, bson.M{"_id": tenantID}).Decode(&d)
	out := credits.TeacherCaps{Overrides: map[string]credits.CapOverride{}, Extras: map[string]credits.Extra{}, Allocations: map[string]int{}}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.UpdatedBy, out.UpdatedAt = d.UpdatedBy, d.UpdatedAt.UTC()
	for user, v := range d.Caps {
		if v != unlimitedCap {
			out.Overrides[user] = credits.CapOverride{Value: v}
		}
	}
	for user, e := range d.Extras {
		out.Extras[user] = credits.Extra{Period: e.Period, Credits: e.Credits}
	}
	out.Transfers = d.Transfers
	if d.Allocations != nil {
		out.AllocationsSet = true
		maps.Copy(out.Allocations, d.Allocations)
	}
	out.AllocRev = d.AllocRev
	if d.Members != nil {
		out.MembersSet = true
		out.Members = make(map[string]bool, len(*d.Members))
		for _, id := range *d.Members {
			out.Members[id] = true
		}
	}
	return out, nil
}

// InitTeacherAllocations grava as liberações migradas só se a escola ainda
// não tem nenhuma. Com o documento já criado e as liberações gravadas, o
// upsert colide com o _id e a chave duplicada quer dizer "já migrada".
func (r *Repo) InitTeacherAllocations(ctx context.Context, tenantID string, alloc map[string]int) error {
	if alloc == nil {
		alloc = map[string]int{}
	}
	_, err := r.teacherCaps.UpdateOne(ctx,
		bson.M{"_id": tenantID, "allocations": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"allocations": alloc}},
		options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

// SetTeacherAllocations grava as liberações de alloc num único update,
// condicionado à revisão lida: duas gravações simultâneas não passam as duas.
func (r *Repo) SetTeacherAllocations(ctx context.Context, tenantID string, alloc map[string]int, rev int, by string, at time.Time) (bool, error) {
	set := bson.M{"updated_by": by, "updated_at": at}
	for id, v := range alloc {
		set["allocations."+id] = v
	}
	filter := bson.M{"_id": tenantID, "alloc_rev": rev}
	if rev == 0 {
		filter["alloc_rev"] = bson.M{"$in": bson.A{0, nil}}
	}
	res, err := r.teacherCaps.UpdateOne(ctx, filter, bson.M{"$set": set, "$inc": bson.M{"alloc_rev": 1}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// ClearTeacherAllocations apaga a liberação dos professores de userIDs, se
// as liberações ainda estão na revisão rev.
func (r *Repo) ClearTeacherAllocations(ctx context.Context, tenantID string, userIDs []string, rev int, by string, at time.Time) (bool, error) {
	if len(userIDs) == 0 {
		return true, nil
	}
	unset := bson.M{}
	for _, id := range userIDs {
		unset["allocations."+id] = ""
	}
	filter := bson.M{"_id": tenantID, "alloc_rev": rev}
	if rev == 0 {
		filter["alloc_rev"] = bson.M{"$in": bson.A{0, nil}}
	}
	res, err := r.teacherCaps.UpdateOne(ctx, filter, bson.M{
		"$unset": unset, "$set": bson.M{"updated_by": by, "updated_at": at}, "$inc": bson.M{"alloc_rev": 1},
	})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// transferLogDoc é uma transferência no histórico do documento da escola.
type transferLogDoc struct {
	Period  string    `bson:"period"`
	From    string    `bson:"from"`
	To      string    `bson:"to"`
	Credits int       `bson:"credits"`
	By      string    `bson:"by"`
	At      time.Time `bson:"at"`
}

// TransferTeacherCredits move créditos do mês entre dois professores num
// único update, condicionado ao saldo de quem envia ainda ser fromMoved: duas
// transferências simultâneas do mesmo professor não passam as duas.
func (r *Repo) TransferTeacherCredits(ctx context.Context, tenantID string, t credits.Transfer, fromMoved int) (bool, error) {
	fromField := "transfers." + t.Period + "." + t.From
	toField := "transfers." + t.Period + "." + t.To
	filter := bson.M{"_id": tenantID, fromField: fromMoved}
	if fromMoved == 0 {
		// Nunca transferiu: o campo não existe (null casa com ausente).
		filter[fromField] = bson.M{"$in": bson.A{0, nil}}
	}
	res, err := r.teacherCaps.UpdateOne(ctx, filter, bson.M{
		"$inc":  bson.M{fromField: -t.Credits, toField: t.Credits},
		"$set":  bson.M{"updated_by": t.By, "updated_at": t.At},
		"$push": bson.M{"transfer_log": transferLogDoc{Period: t.Period, From: t.From, To: t.To, Credits: t.Credits, By: t.By, At: t.At}},
	})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

// TeacherTransfers devolve as últimas limit transferências do histórico do
// documento da escola, a mais recente primeiro.
func (r *Repo) TeacherTransfers(ctx context.Context, tenantID string, limit int) ([]credits.Transfer, error) {
	var d struct {
		Log []transferLogDoc `bson:"transfer_log"`
	}
	err := r.teacherCaps.FindOne(ctx, bson.M{"_id": tenantID},
		options.FindOne().SetProjection(bson.M{"transfer_log": bson.M{"$slice": -limit}})).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return []credits.Transfer{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]credits.Transfer, 0, len(d.Log))
	for i := len(d.Log) - 1; i >= 0; i-- {
		l := d.Log[i]
		out = append(out, credits.Transfer{Period: l.Period, From: l.From, To: l.To, Credits: l.Credits, By: l.By, At: l.At.UTC()})
	}
	return out, nil
}

func userPeriodID(tenantID, period, userID string) string {
	return tenantID + "|" + period + "|" + userID
}

// DebitUserPeriod soma ao uso do professor com filtro used < cap (atômico).
// Sem documento ainda, o upsert cria; com o teto já atingido, o upsert colide
// com o _id existente e a chave duplicada vira "sem saldo".
func (r *Repo) DebitUserPeriod(ctx context.Context, tenantID, period, userID string, amount int, cap *int) (bool, int, error) {
	id := userPeriodID(tenantID, period, userID)
	if cap != nil && *cap < amount {
		return false, 0, nil
	}
	filter := bson.M{"_id": id}
	if cap != nil {
		filter["used"] = bson.M{"$lte": *cap - amount}
	}
	var d struct {
		Used int `bson:"used"`
	}
	err := r.userPeriods.FindOneAndUpdate(ctx, filter,
		bson.M{"$inc": bson.M{"used": amount}, "$setOnInsert": bson.M{"tenant_id": tenantID, "period": period, "user_id": userID}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&d)
	if mongo.IsDuplicateKeyError(err) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}
	return true, d.Used, nil
}

// AddBlockUses soma delta aos usos por bloco do professor no mês, no campo
// blocks.<funcionalidade> do mesmo documento do uso do professor.
func (r *Repo) AddBlockUses(ctx context.Context, tenantID, period, userID string, feature usage.Feature, delta int) (int, error) {
	field := "blocks." + string(feature)
	var d struct {
		Blocks map[string]int `bson:"blocks"`
	}
	err := r.userPeriods.FindOneAndUpdate(ctx, bson.M{"_id": userPeriodID(tenantID, period, userID)},
		bson.M{"$inc": bson.M{field: delta}, "$setOnInsert": bson.M{"tenant_id": tenantID, "period": period, "user_id": userID}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After).SetProjection(bson.M{field: 1})).Decode(&d)
	if err != nil {
		return 0, err
	}
	return d.Blocks[string(feature)], nil
}

// CreditUserPeriod desconta do uso do professor.
func (r *Repo) CreditUserPeriod(ctx context.Context, tenantID, period, userID string, amount int) error {
	_, err := r.userPeriods.UpdateOne(ctx, bson.M{"_id": userPeriodID(tenantID, period, userID)},
		bson.M{"$inc": bson.M{"used": -amount}})
	return err
}

// UserPeriodUsed devolve o uso do professor no mês.
func (r *Repo) UserPeriodUsed(ctx context.Context, tenantID, period, userID string) (int, error) {
	var d struct {
		Used int `bson:"used"`
	}
	err := r.userPeriods.FindOne(ctx, bson.M{"_id": userPeriodID(tenantID, period, userID)}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, nil
	}
	return d.Used, err
}

type creditWeightsDoc struct {
	ID         string         `bson:"_id"`
	Weights    map[string]int `bson:"weights"`
	At         time.Time      `bson:"at"`
	OperatorID string         `bson:"operator_id,omitempty"`
	Note       string         `bson:"note,omitempty"`
}

func (d creditWeightsDoc) toDomain() credits.WeightTable {
	m := make(map[usage.Feature]int, len(d.Weights))
	for f, w := range d.Weights {
		m[usage.Feature(f)] = w
	}
	return credits.WeightTable{Version: d.ID, Weights: m, At: d.At.UTC(), OperatorID: d.OperatorID, Note: d.Note}
}

// LatestCreditWeights devolve a versão mais recente da tabela de pesos.
func (r *Repo) LatestCreditWeights(ctx context.Context) (*credits.WeightTable, error) {
	var d creditWeightsDoc
	err := r.creditWeights.FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t := d.toDomain()
	return &t, nil
}

// ListCreditWeights devolve as últimas limit versões, a mais recente primeiro.
func (r *Repo) ListCreditWeights(ctx context.Context, limit int) ([]credits.WeightTable, error) {
	opts := options.Find().SetSort(bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := r.creditWeights.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]credits.WeightTable, 0)
	for cur.Next(ctx) {
		var d creditWeightsDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// InsertCreditWeights grava uma versão nova; a versão é o _id, então duas
// gravações simultâneas da mesma versão não passam as duas.
func (r *Repo) InsertCreditWeights(ctx context.Context, t credits.WeightTable) error {
	m := make(map[string]int, len(t.Weights))
	for f, w := range t.Weights {
		m[string(f)] = w
	}
	_, err := r.creditWeights.InsertOne(ctx, creditWeightsDoc{ID: t.Version, Weights: m, At: t.At, OperatorID: t.OperatorID, Note: t.Note})
	if mongo.IsDuplicateKeyError(err) {
		return ports.ErrCreditWeightsExists
	}
	return err
}
