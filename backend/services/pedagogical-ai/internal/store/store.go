// Package store é o repositório Mongo do pedagogical-ai (SPEC-004 §5, T-08).
//
// Só toca as collections ai_* (AR-05). Sem transação: a carteira muda numa
// escrita condicional pela versão (BR-41), com as reservas dentro dela (D-35);
// o ledger é só inserção, com _id idempotente (BR-45).
package store

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/mongox"
)

// Mensagens.
const (
	MsgWalletNotFound = "carteira de IA não encontrada"
	// MsgStale é o conflito do compare-and-set: o caso de uso relê e tenta de novo.
	MsgStale = "a carteira mudou durante a operação"
)

// Limites das listagens.
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Repo é o repositório do pedagogical-ai.
type Repo struct {
	wallets *mongo.Collection
	ledger  *mongo.Collection
	calls   *mongo.Collection
	plans   *mongo.Collection
}

// New cria o repositório sobre o banco da aplicação.
func New(db *mongo.Database) *Repo {
	return &Repo{
		wallets: db.Collection(CollWallets), ledger: db.Collection(CollLedger),
		calls: db.Collection(CollCalls), plans: db.Collection(CollPlans),
	}
}

func keys(pairs ...any) bson.D {
	d := bson.D{}
	for i := 0; i < len(pairs); i += 2 {
		d = append(d, bson.E{Key: pairs[i].(string), Value: pairs[i+1]})
	}
	return d
}

// EnsureIndexes cria os índices da §5.
func (r *Repo) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		coll   *mongo.Collection
		models []mongo.IndexModel
	}{
		{r.wallets, []mongo.IndexModel{
			{Keys: keys("schoolId", 1), Options: options.Index().SetUnique(true)},
			{Keys: keys("reservations.at", 1), Options: options.Index().SetPartialFilterExpression(bson.M{"reservations.at": bson.M{"$exists": true}})},
		}},
		{r.ledger, []mongo.IndexModel{
			{Keys: keys("schoolId", 1, "createdAt", -1)},
			{Keys: keys("schoolId", 1, "userId", 1, "createdAt", -1)},
		}},
		{r.calls, []mongo.IndexModel{
			{Keys: keys("schoolId", 1, "createdAt", -1)},
			{Keys: keys("createdAt", -1)},
		}},
		{r.plans, []mongo.IndexModel{
			{Keys: keys("schoolId", 1, "classGroupId", 1, "subjectId", 1, "createdAt", -1)},
			{Keys: keys("schoolId", 1, "authorUserId", 1, "createdAt", -1)},
			{Keys: keys("schoolId", 1, "createdAt", -1, "_id", -1)},
			{Keys: keys("schoolId", 1, "authorUserId", 1, "idempotencyKey", 1), Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.M{"idempotencyKey": bson.M{"$type": "string"}})},
			{Keys: keys("sourcePlanId", 1, "adaptation", 1, "authorUserId", 1), Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.M{"adaptation": bson.M{"$type": "string"}})},
		}},
	}
	for _, s := range sets {
		if err := mongox.EnsureIndexes(ctx, s.coll, s.models); err != nil {
			return err
		}
	}
	return nil
}

func oid(field, hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewInvalid(field, errs.ReasonInvalid)
	}
	return id, nil
}

func lookupID(hex, msg string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewNotFound(msg)
	}
	return id, nil
}

func translate(err error, notFound, conflict string) error {
	err = mongox.Translate(err)
	e, ok := errs.As(err)
	if !ok || e.Message != "" {
		return err
	}
	switch e.Kind {
	case errs.NotFound:
		return errs.Wrap(errs.NotFound, notFound, e.Cause)
	case errs.Conflict:
		return errs.Wrap(errs.Conflict, conflict, e.Cause)
	}
	return err
}

// --- carteira (BR-41..BR-44) -------------------------------------------------------------------

// CreateWallet grava a carteira se a escola ainda não tem uma (FR-57).
// created false: já existia (2ª entrega do SchoolCreated, BR-37).
func (r *Repo) CreateWallet(ctx context.Context, w domain.Wallet) (created bool, err error) {
	schoolID, err := oid("schoolId", w.SchoolID)
	if err != nil {
		return false, err
	}
	id := bson.NewObjectID()
	if w.ID != "" {
		if id, err = oid("id", w.ID); err != nil {
			return false, err
		}
	}
	_, err = r.wallets.InsertOne(ctx, walletDoc{
		ID: id, SchoolID: schoolID, Period: w.Period, MonthlyAllowance: w.MonthlyAllowance, MonthlyRemaining: w.MonthlyRemaining,
		ExtraCredits: w.ExtraCredits, Reservations: reservationsDoc(w.Reservations), Version: w.Version,
		CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
	})
	switch {
	case err == nil:
		return true, nil
	case mongo.IsDuplicateKeyError(err):
		return false, nil
	}
	return false, mongox.Translate(err)
}

// WalletBySchool devolve a carteira. Sem carteira ou ID mal formado → NotFound.
func (r *Repo) WalletBySchool(ctx context.Context, schoolID string) (domain.Wallet, error) {
	sID, err := lookupID(schoolID, MsgWalletNotFound)
	if err != nil {
		return domain.Wallet{}, err
	}
	var d walletDoc
	if err := r.wallets.FindOne(ctx, bson.M{"schoolId": sID}).Decode(&d); err != nil {
		return domain.Wallet{}, translate(err, MsgWalletNotFound, "")
	}
	return d.toDomain(), nil
}

// SaveWallet grava a carteira só se a versão no banco ainda é expected (BR-41),
// e sobe a versão. Outra escrita no meio → Conflict MsgStale: o caso de uso relê
// e refaz a operação no domínio.
func (r *Repo) SaveWallet(ctx context.Context, w domain.Wallet, expected int64) (domain.Wallet, error) {
	id, err := oid("id", w.ID)
	if err != nil {
		return domain.Wallet{}, err
	}
	res, err := r.wallets.UpdateOne(ctx, bson.M{"_id": id, "version": expected}, bson.M{"$set": bson.M{
		"period": w.Period, "monthlyAllowance": w.MonthlyAllowance, "monthlyRemaining": w.MonthlyRemaining,
		"extraCredits": w.ExtraCredits, "reservations": reservationsDoc(w.Reservations), "version": expected + 1, "updatedAt": w.UpdatedAt,
	}})
	if err != nil {
		return domain.Wallet{}, mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return domain.Wallet{}, errs.NewConflict(MsgStale)
	}
	w.Version = expected + 1
	return w, nil
}

// IsStale diz se o erro é o conflito do compare-and-set.
func IsStale(err error) bool {
	e, ok := errs.As(err)
	return ok && e.Kind == errs.Conflict && e.Message == MsgStale
}

// WalletsWithReservationsBefore devolve as carteiras com alguma reserva feita
// antes de t, para o varredor (BR-44). Usa o índice parcial de reservations.at.
func (r *Repo) WalletsWithReservationsBefore(ctx context.Context, t time.Time) ([]domain.Wallet, error) {
	cur, err := r.wallets.Find(ctx, bson.M{"reservations.at": bson.M{"$lt": t}})
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var docs []walletDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, mongox.Translate(err)
	}
	out := make([]domain.Wallet, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// --- ledger (BR-45) --------------------------------------------------------------------------

// InsertLedger grava o movimento. inserted false: o _id já existia (o mesmo
// débito ou a mesma renovação gravados de novo); nada muda.
func (r *Repo) InsertLedger(ctx context.Context, e domain.LedgerEntry) (inserted bool, err error) {
	sID, err := oid("schoolId", e.SchoolID)
	if err != nil {
		return false, err
	}
	if e.ID == "" {
		e.ID = bson.NewObjectID().Hex()
	}
	_, err = r.ledger.InsertOne(ctx, ledgerDoc{
		ID: e.ID, SchoolID: sID, UserID: e.UserID, Kind: string(e.Kind), Action: string(e.Action), Credits: e.Credits,
		FromMonthly: e.FromMonthly, FromExtra: e.FromExtra, Period: e.Period, CreditTableVersion: e.CreditTableVersion,
		LessonPlanID: e.LessonPlanID, Reason: e.Reason, CreatedAt: e.CreatedAt,
	})
	switch {
	case err == nil:
		return true, nil
	case mongo.IsDuplicateKeyError(err):
		return false, nil
	}
	return false, mongox.Translate(err)
}

// LedgerExists diz se há movimento com esse _id (o varredor procura o débito da operação, BR-44).
func (r *Repo) LedgerExists(ctx context.Context, id string) (bool, error) {
	n, err := r.ledger.CountDocuments(ctx, bson.M{"_id": id}, options.Count().SetLimit(1))
	if err != nil {
		return false, mongox.Translate(err)
	}
	return n > 0, nil
}

// LedgerOfSchool devolve os últimos movimentos da escola, do mais novo para o mais velho.
func (r *Repo) LedgerOfSchool(ctx context.Context, schoolID string, limit int) ([]domain.LedgerEntry, error) {
	sID, err := lookupID(schoolID, MsgWalletNotFound)
	if err != nil {
		return nil, err
	}
	cur, err := r.ledger.Find(ctx, bson.M{"schoolId": sID}, options.Find().SetSort(keys("createdAt", -1, "_id", -1)).SetLimit(int64(limit)))
	if err != nil {
		return nil, mongox.Translate(err)
	}
	var docs []ledgerDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, mongox.Translate(err)
	}
	out := make([]domain.LedgerEntry, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, nil
}

// --- chamadas (BR-47) --------------------------------------------------------------------------

// InsertCall grava uma chamada ao modelo.
func (r *Repo) InsertCall(ctx context.Context, c CallRecord) error {
	sID, err := oid("schoolId", c.SchoolID)
	if err != nil {
		return err
	}
	_, err = r.calls.InsertOne(ctx, callDoc{
		ID: bson.NewObjectID(), SchoolID: sID, UserID: c.UserID, OperationID: c.OperationID, Action: string(c.Action), Model: c.Model,
		OK: c.OK, Partial: c.Partial, ErrorKind: c.ErrorKind, InputTokens: c.InputTokens, OutputTokens: c.OutputTokens,
		CacheReadTokens: c.CacheReadTokens, CacheWriteTokens: c.CacheWriteTokens, CostMicroUSD: c.CostMicroUSD, Priced: c.Priced,
		DurationMs: c.DurationMs, CreatedAt: c.CreatedAt,
	})
	return mongox.Translate(err)
}

// CostBetween soma o custo das chamadas da escola em [from, to) e conta as sem
// preço (custo desconhecido), para o backoffice (FR-60).
func (r *Repo) CostBetween(ctx context.Context, schoolID string, from, to time.Time) (micro int64, unpriced int, err error) {
	sID, err := lookupID(schoolID, MsgWalletNotFound)
	if err != nil {
		return 0, 0, err
	}
	cur, err := r.calls.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"schoolId": sID, "createdAt": bson.M{"$gte": from, "$lt": to}}}},
		{{Key: "$group", Value: bson.M{"_id": nil,
			"micro":    bson.M{"$sum": "$costMicroUSD"},
			"unpriced": bson.M{"$sum": bson.M{"$cond": bson.A{"$priced", 0, 1}}}}}},
	})
	if err != nil {
		return 0, 0, mongox.Translate(err)
	}
	var rows []struct {
		Micro    int64 `bson:"micro"`
		Unpriced int   `bson:"unpriced"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return 0, 0, mongox.Translate(err)
	}
	if len(rows) == 0 {
		return 0, 0, nil
	}
	return rows[0].Micro, rows[0].Unpriced, nil
}

// --- planos ------------------------------------------------------------------------------------

// Mensagens dos planos.
const (
	MsgDuplicateKey        = "Esta ação ainda está em andamento."
	MsgDuplicateAdaptation = "Esta adaptação já existe."
)

func (r *Repo) planDoc(p domain.Plan) (planDoc, error) {
	d := planDoc{AcademicYearID: p.AcademicYearID, GradeLevelID: p.GradeLevelID, Kind: string(p.Kind), Origin: string(p.Origin),
		SourcePlanID: p.SourcePlanID, Adaptation: p.Adaptation, Title: p.Title, DurationMinutes: p.DurationMinutes,
		Wizard: wizardToDoc(p.Wizard), Content: contentToDoc(p.Content), Annual: annualToDoc(p.Annual),
		BnccSkillCodes: strs(p.SkillCodes()), BnccRemoved: strs(p.BnccRemoved), OperationID: p.OperationID,
		IdempotencyKey: p.IdempotencyKey, Version: p.Version, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
	var err error
	if d.ID, err = oidOr(p.ID); err != nil {
		return planDoc{}, err
	}
	for _, f := range []struct {
		field string
		hex   string
		dst   *bson.ObjectID
	}{{"schoolId", p.SchoolID, &d.SchoolID}, {"classGroupId", p.ClassGroupID, &d.ClassGroupID}, {"subjectId", p.SubjectID, &d.SubjectID},
		{"authorUserId", p.AuthorUserID, &d.AuthorUserID}} {
		if *f.dst, err = oid(f.field, f.hex); err != nil {
			return planDoc{}, err
		}
	}
	return d, nil
}

func oidOr(hex string) (bson.ObjectID, error) {
	if hex == "" {
		return bson.NewObjectID(), nil
	}
	return oid("id", hex)
}

// InsertPlan grava o plano. Mesma Idempotency-Key do autor ou mesma adaptação → Conflict.
func (r *Repo) InsertPlan(ctx context.Context, p domain.Plan) (domain.Plan, error) {
	d, err := r.planDoc(p)
	if err != nil {
		return domain.Plan{}, err
	}
	if _, err := r.plans.InsertOne(ctx, d); err != nil {
		msg := MsgDuplicateKey
		if p.Adaptation != "" {
			msg = MsgDuplicateAdaptation
		}
		return domain.Plan{}, translate(err, domain.MsgPlanNotFound, msg)
	}
	return d.toDomain(), nil
}

// PlanByID devolve o plano da escola. De outra escola ou ID mal formado → NotFound.
func (r *Repo) PlanByID(ctx context.Context, schoolID, id string) (domain.Plan, error) {
	return r.onePlan(ctx, schoolID, bson.M{"_id": id}, true)
}

func (r *Repo) onePlan(ctx context.Context, schoolID string, filter bson.M, idIsHex bool) (domain.Plan, error) {
	sID, err := lookupID(schoolID, domain.MsgPlanNotFound)
	if err != nil {
		return domain.Plan{}, err
	}
	if idIsHex {
		pid, err := lookupID(filter["_id"].(string), domain.MsgPlanNotFound)
		if err != nil {
			return domain.Plan{}, err
		}
		filter["_id"] = pid
	}
	filter["schoolId"] = sID
	var d planDoc
	if err := r.plans.FindOne(ctx, filter).Decode(&d); err != nil {
		return domain.Plan{}, translate(err, domain.MsgPlanNotFound, "")
	}
	return d.toDomain(), nil
}

// PlanByIdempotencyKey devolve o plano gravado com a chave do autor (FR-70).
func (r *Repo) PlanByIdempotencyKey(ctx context.Context, schoolID, authorUserID, key string) (domain.Plan, error) {
	aID, err := lookupID(authorUserID, domain.MsgPlanNotFound)
	if err != nil {
		return domain.Plan{}, err
	}
	return r.onePlan(ctx, schoolID, bson.M{"authorUserId": aID, "idempotencyKey": key}, false)
}

// AdaptationOf devolve a adaptação do plano já feita pelo autor com a ação (FR-73).
func (r *Repo) AdaptationOf(ctx context.Context, schoolID, sourcePlanID, action, authorUserID string) (domain.Plan, error) {
	aID, err := lookupID(authorUserID, domain.MsgPlanNotFound)
	if err != nil {
		return domain.Plan{}, err
	}
	return r.onePlan(ctx, schoolID, bson.M{"sourcePlanId": sourcePlanID, "adaptation": action, "authorUserId": aID}, false)
}

// UpdatePlan grava o plano só se a versão no banco ainda é expected (FR-71, FR-76).
func (r *Repo) UpdatePlan(ctx context.Context, p domain.Plan, expected int) error {
	d, err := r.planDoc(p)
	if err != nil {
		return err
	}
	res, err := r.plans.UpdateOne(ctx, bson.M{"_id": d.ID, "schoolId": d.SchoolID, "version": expected}, bson.M{"$set": bson.M{
		"title": d.Title, "durationMinutes": d.DurationMinutes, "content": d.Content, "annual": d.Annual,
		"bnccSkillCodes": d.BnccSkillCodes, "bnccRemoved": d.BnccRemoved, "version": d.Version, "updatedAt": d.UpdatedAt,
	}})
	if err != nil {
		return mongox.Translate(err)
	}
	if res.MatchedCount == 0 {
		return errs.NewConflict(domain.MsgVersionConflict)
	}
	return nil
}

// DeletePlan apaga o plano da escola (o débito no ledger fica, FR-76).
func (r *Repo) DeletePlan(ctx context.Context, schoolID, id string) error {
	sID, err := lookupID(schoolID, domain.MsgPlanNotFound)
	if err != nil {
		return err
	}
	pid, err := lookupID(id, domain.MsgPlanNotFound)
	if err != nil {
		return err
	}
	res, err := r.plans.DeleteOne(ctx, bson.M{"_id": pid, "schoolId": sID})
	if err != nil {
		return mongox.Translate(err)
	}
	if res.DeletedCount == 0 {
		return errs.NewNotFound(domain.MsgPlanNotFound)
	}
	return nil
}

// PlanFilter é a busca da listagem (FR-75).
type PlanFilter struct {
	SchoolID     string
	AuthorUserID string // professor: só os próprios
	ClassGroupID string
	SubjectID    string
	Kind         domain.Kind
	Origin       domain.Origin
	SourcePlanID string // adaptações de um plano (FR-73)
	Cursor       string
	Limit        int
}

// ListPlans devolve os planos do mais novo para o mais velho, sem o conteúdo,
// e o cursor da próxima página ("" quando acabou).
func (r *Repo) ListPlans(ctx context.Context, f PlanFilter) ([]domain.Plan, string, error) {
	sID, err := lookupID(f.SchoolID, domain.MsgPlanNotFound)
	if err != nil {
		return nil, "", err
	}
	filter := bson.M{"schoolId": sID}
	for _, x := range []struct {
		field, hex string
	}{{"authorUserId", f.AuthorUserID}, {"classGroupId", f.ClassGroupID}, {"subjectId", f.SubjectID}} {
		if x.hex == "" {
			continue
		}
		id, err := oid(x.field, x.hex)
		if err != nil {
			return nil, "", err
		}
		filter[x.field] = id
	}
	if f.Kind != "" {
		filter["kind"] = string(f.Kind)
	}
	if f.Origin != "" {
		filter["origin"] = string(f.Origin)
	}
	if f.SourcePlanID != "" {
		filter["sourcePlanId"] = f.SourcePlanID
	}
	if f.Cursor != "" {
		at, id, err := decodeCursor(f.Cursor)
		if err != nil {
			return nil, "", err
		}
		filter["$or"] = bson.A{bson.M{"createdAt": bson.M{"$lt": at}}, bson.M{"createdAt": at, "_id": bson.M{"$lt": id}}}
	}
	limit := f.Limit
	if limit <= 0 {
		limit = DefaultPageSize
	}
	limit = min(limit, MaxPageSize)
	cur, err := r.plans.Find(ctx, filter, options.Find().
		SetSort(keys("createdAt", -1, "_id", -1)).SetLimit(int64(limit+1)).
		SetProjection(bson.M{"content": 0, "annual": 0, "wizardInput": 0}))
	if err != nil {
		return nil, "", mongox.Translate(err)
	}
	var docs []planDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, "", mongox.Translate(err)
	}
	next := ""
	if len(docs) > limit {
		docs = docs[:limit]
		last := docs[limit-1]
		next = encodeCursor(last.CreatedAt, last.ID)
	}
	out := make([]domain.Plan, len(docs))
	for i, d := range docs {
		out[i] = d.toDomain()
	}
	return out, next, nil
}

func encodeCursor(at time.Time, id bson.ObjectID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%d|%s", at.UnixMilli(), id.Hex())))
}

func decodeCursor(c string) (time.Time, bson.ObjectID, error) {
	bad := errs.NewInvalid("cursor", errs.ReasonInvalid)
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return time.Time{}, bson.ObjectID{}, bad
	}
	ms, hex, ok := strings.Cut(string(raw), "|")
	if !ok {
		return time.Time{}, bson.ObjectID{}, bad
	}
	var n int64
	if _, err := fmt.Sscanf(ms, "%d", &n); err != nil {
		return time.Time{}, bson.ObjectID{}, bad
	}
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return time.Time{}, bson.ObjectID{}, bad
	}
	return time.UnixMilli(n).UTC(), id, nil
}
