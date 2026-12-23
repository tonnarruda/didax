package mongo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções do contrato da escola (SPEC-024 §3).
const (
	// CollContracts guarda uma linha por versão: _id = ID do contrato + versão.
	CollContracts = "school_contracts"
	// CollCharges guarda as mensalidades: _id = contrato + período (SPEC-026 MS-01).
	CollCharges = "contract_charges"
	// CollLedger guarda o livro de pagamentos, ajustes e estornos de cada
	// escola; (school_id, seq) é único (SPEC-026 SD-01).
	CollLedger = "contract_ledger"
)

var _ ports.ContractStore = (*Repo)(nil)

func (r *Repo) contractsColl() *mongo.Collection {
	return r.schools.Database().Collection(CollContracts)
}

func (r *Repo) chargesColl() *mongo.Collection {
	return r.schools.Database().Collection(CollCharges)
}

func (r *Repo) ledgerColl() *mongo.Collection {
	return r.schools.Database().Collection(CollLedger)
}

type contractDoc struct {
	DocID              string               `bson:"_id"`
	ID                 string               `bson:"contract_id"`
	SchoolID           string               `bson:"school_id"`
	ProposalID         string               `bson:"proposal_id,omitempty"`
	Version            int                  `bson:"version"`
	Status             string               `bson:"status"`
	Mode               string               `bson:"mode"`
	Package            string               `bson:"package"`
	PlanID             string               `bson:"plan_id,omitempty"`
	PlanVersion        int                  `bson:"plan_version,omitempty"`
	PlanName           string               `bson:"plan_name,omitempty"`
	PlanModules        []string             `bson:"plan_modules,omitempty"`
	AddonFixedCents    int64                `bson:"addon_fixed_cents,omitempty"`
	Corrections        []correctionQuotaDoc `bson:"corrections,omitempty"`
	Students           int                  `bson:"students"`
	StudentPriceCents  int64                `bson:"student_price_cents"`
	MinimumCents       int64                `bson:"minimum_cents"`
	MonthlyCents       int64                `bson:"monthly_cents"`
	AnnualCents        int64                `bson:"annual_cents,omitempty"`
	UpfrontDiscountPct int                  `bson:"upfront_discount_pct,omitempty"`
	SetupFeeCents      int64                `bson:"setup_fee_cents,omitempty"`
	PilotMonths        int                  `bson:"pilot_months,omitempty"`
	PilotDiscountPct   int                  `bson:"pilot_discount_pct,omitempty"`
	StartsOn           string               `bson:"starts_on"`
	EndsOn             string               `bson:"ends_on"`
	BillingDay         int                  `bson:"billing_day"`
	Notes              string               `bson:"notes,omitempty"`
	EndedOn            string               `bson:"ended_on,omitempty"`
	EndReason          string               `bson:"end_reason,omitempty"`
	RenewedFrom        string               `bson:"renewed_from,omitempty"`
	CreatedBy          string               `bson:"created_by,omitempty"`
	CreatedAt          time.Time            `bson:"created_at"`
}

type correctionQuotaDoc struct {
	PlanName   string   `bson:"plan_name"`
	Monthly    int      `bson:"monthly"`
	PriceCents int64    `bson:"price_cents"`
	Scope      []string `bson:"scope,omitempty"`
}

func quotasToDoc(in []contract.CorrectionQuota) []correctionQuotaDoc {
	out := make([]correctionQuotaDoc, 0, len(in))
	for _, q := range in {
		out = append(out, correctionQuotaDoc{PlanName: q.PlanName, Monthly: q.Monthly, PriceCents: q.PriceCents, Scope: listToDoc(q.Scope)})
	}
	return out
}

func quotasFromDoc(in []correctionQuotaDoc) []contract.CorrectionQuota {
	if len(in) == 0 {
		return nil
	}
	out := make([]contract.CorrectionQuota, 0, len(in))
	for _, q := range in {
		out = append(out, contract.CorrectionQuota{PlanName: q.PlanName, Monthly: q.Monthly, PriceCents: q.PriceCents, Scope: listFromDoc(q.Scope)})
	}
	return out
}

func contractDocID(id string, version int) string { return id + ":v" + strconv.Itoa(version) }

func toContractDoc(c *contract.Contract) contractDoc {
	return contractDoc{
		DocID: contractDocID(c.ID, c.Version), ID: c.ID, SchoolID: c.SchoolID, ProposalID: c.ProposalID,
		Version: c.Version, Status: c.Status, Mode: c.Mode, Package: c.Package, PlanID: c.PlanID, PlanVersion: c.PlanVersion,
		PlanName: c.PlanName, PlanModules: listToDoc(c.PlanModules), AddonFixedCents: c.AddonFixedCents, Corrections: quotasToDoc(c.Corrections),
		Students: c.Students, StudentPriceCents: c.StudentPriceCents, MinimumCents: c.MinimumCents,
		MonthlyCents: c.MonthlyCents, AnnualCents: c.AnnualCents, UpfrontDiscountPct: c.UpfrontDiscountPct,
		SetupFeeCents: c.SetupFeeCents, PilotMonths: c.PilotMonths, PilotDiscountPct: c.PilotDiscountPct,
		StartsOn: c.StartsOn, EndsOn: c.EndsOn, BillingDay: c.BillingDay, Notes: c.Notes,
		EndedOn: c.EndedOn, EndReason: c.EndReason, RenewedFrom: c.RenewedFrom,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt,
	}
}

func (d contractDoc) toDomain() contract.Contract {
	return contract.Contract{
		ID: d.ID, SchoolID: d.SchoolID, ProposalID: d.ProposalID, Version: d.Version, Status: d.Status,
		Mode: d.Mode, Package: d.Package, PlanID: d.PlanID, PlanVersion: d.PlanVersion,
		PlanName: d.PlanName, PlanModules: listFromDoc(d.PlanModules), AddonFixedCents: d.AddonFixedCents, Corrections: quotasFromDoc(d.Corrections),
		Students: d.Students, StudentPriceCents: d.StudentPriceCents, MinimumCents: d.MinimumCents,
		MonthlyCents: d.MonthlyCents, AnnualCents: d.AnnualCents, UpfrontDiscountPct: d.UpfrontDiscountPct,
		SetupFeeCents: d.SetupFeeCents, PilotMonths: d.PilotMonths, PilotDiscountPct: d.PilotDiscountPct,
		StartsOn: d.StartsOn, EndsOn: d.EndsOn,
		BillingDay: d.BillingDay, Notes: d.Notes, EndedOn: d.EndedOn, EndReason: d.EndReason,
		RenewedFrom: d.RenewedFrom, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt,
	}
}

type chargeDoc struct {
	ID              string    `bson:"_id"`
	SchoolID        string    `bson:"school_id"`
	ContractID      string    `bson:"contract_id"`
	ContractVersion int       `bson:"contract_version"`
	Period          string    `bson:"period"`
	AmountCents     int64     `bson:"amount_cents"`
	DueOn           string    `bson:"due_on"`
	CancelledOn     string    `bson:"cancelled_on,omitempty"`
	CancelReason    string    `bson:"cancel_reason,omitempty"`
	PriceKept       bool      `bson:"price_kept,omitempty"`
	CreatedAt       time.Time `bson:"created_at"`
}

func toChargeDoc(ch contract.Charge) chargeDoc {
	return chargeDoc{ID: ch.ID, SchoolID: ch.SchoolID, ContractID: ch.ContractID, ContractVersion: ch.ContractVersion,
		Period: ch.Period, AmountCents: ch.AmountCents, DueOn: ch.DueOn, CancelledOn: ch.CancelledOn,
		CancelReason: ch.CancelReason, PriceKept: ch.PriceKept, CreatedAt: ch.CreatedAt}
}

func (d chargeDoc) toDomain() contract.Charge {
	return contract.Charge{ID: d.ID, SchoolID: d.SchoolID, ContractID: d.ContractID, ContractVersion: d.ContractVersion,
		Period: d.Period, AmountCents: d.AmountCents, DueOn: d.DueOn, CancelledOn: d.CancelledOn,
		CancelReason: d.CancelReason, PriceKept: d.PriceKept, CreatedAt: d.CreatedAt}
}

type allocationDoc struct {
	ChargeID string `bson:"charge_id"`
	Cents    int64  `bson:"cents"`
}

type entryDoc struct {
	ID          string          `bson:"_id"`
	SchoolID    string          `bson:"school_id"`
	Seq         int             `bson:"seq"`
	Kind        string          `bson:"kind"`
	On          string          `bson:"on,omitempty"`
	AmountCents int64           `bson:"amount_cents,omitempty"`
	Note        string          `bson:"note,omitempty"`
	ChargeID    string          `bson:"charge_id,omitempty"`
	TargetID    string          `bson:"target_id,omitempty"`
	Allocations []allocationDoc `bson:"allocations,omitempty"`
	CreatedBy   string          `bson:"created_by,omitempty"`
	CreatedAt   time.Time       `bson:"created_at"`
}

func toEntryDoc(e *contract.Entry) entryDoc {
	d := entryDoc{ID: e.ID, SchoolID: e.SchoolID, Seq: e.Seq, Kind: e.Kind, On: e.On, AmountCents: e.AmountCents,
		Note: e.Note, ChargeID: e.ChargeID, TargetID: e.TargetID, CreatedBy: e.CreatedBy, CreatedAt: e.CreatedAt}
	for _, a := range e.Allocations {
		d.Allocations = append(d.Allocations, allocationDoc(a))
	}
	return d
}

func (d entryDoc) toDomain() contract.Entry {
	e := contract.Entry{ID: d.ID, SchoolID: d.SchoolID, Seq: d.Seq, Kind: d.Kind, On: d.On, AmountCents: d.AmountCents,
		Note: d.Note, ChargeID: d.ChargeID, TargetID: d.TargetID, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt}
	for _, a := range d.Allocations {
		e.Allocations = append(e.Allocations, contract.Allocation(a))
	}
	return e
}

func (r *Repo) ensureContractIndexes(ctx context.Context) error {
	if _, err := r.contractsColl().Indexes().CreateMany(ctx, []mongo.IndexModel{
		// Uma versão vigente por escola.
		{Keys: bson.D{{Key: "school_id", Value: 1}}, Options: options.Index().SetUnique(true).
			SetPartialFilterExpression(bson.M{"status": contract.StatusCurrent}).SetName("school_current_unique")},
		{Keys: bson.D{{Key: "school_id", Value: 1}, {Key: "version", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollContracts, err)
	}
	if _, err := r.chargesColl().Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "school_id", Value: 1}, {Key: "period", Value: 1}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollCharges, err)
	}
	if _, err := r.ledgerColl().Indexes().CreateOne(ctx, mongo.IndexModel{
		// Um número por escola: o segundo lançamento com o mesmo número falha.
		Keys: bson.D{{Key: "school_id", Value: 1}, {Key: "seq", Value: 1}}, Options: options.Index().SetUnique(true).SetName("school_seq_unique"),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollLedger, err)
	}
	return nil
}

// CurrentContract devolve a versão vigente da escola.
func (r *Repo) CurrentContract(ctx context.Context, schoolID string) (*contract.Contract, error) {
	var d contractDoc
	err := r.contractsColl().FindOne(ctx, bson.M{"school_id": schoolID, "status": contract.StatusCurrent}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("a escola não tem contrato")
	}
	if err != nil {
		return nil, err
	}
	c := d.toDomain()
	return &c, nil
}

func (r *Repo) findContracts(ctx context.Context, filter bson.M, opts *options.FindOptions) ([]contract.Contract, error) {
	cur, err := r.contractsColl().Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var docs []contractDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]contract.Contract, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// CurrentContracts devolve as versões vigentes.
func (r *Repo) CurrentContracts(ctx context.Context) ([]contract.Contract, error) {
	return r.findContracts(ctx, bson.M{"status": contract.StatusCurrent}, nil)
}

// ContractVersions devolve as versões da escola, da mais nova para a mais antiga.
func (r *Repo) ContractVersions(ctx context.Context, schoolID string) ([]contract.Contract, error) {
	return r.findContracts(ctx, bson.M{"school_id": schoolID}, options.Find().SetSort(bson.D{{Key: "version", Value: -1}}))
}

// InsertContract grava a primeira versão.
func (r *Repo) InsertContract(ctx context.Context, c *contract.Contract) error {
	_, err := r.contractsColl().InsertOne(ctx, toContractDoc(c))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("a escola já tem contrato vigente")
	}
	return err
}

// ReplaceContract marca a vigente como substituída (só se for a versão
// anterior a next) e grava next. Sem transação: se a inclusão falhar, a
// anterior volta a ser a vigente.
func (r *Repo) ReplaceContract(ctx context.Context, next *contract.Contract) error {
	prev := bson.M{"school_id": next.SchoolID, "status": contract.StatusCurrent, "version": next.Version - 1}
	res, err := r.contractsColl().UpdateOne(ctx, prev, bson.M{"$set": bson.M{"status": contract.StatusReplaced}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return contract.VersionConflict()
	}
	if _, err := r.contractsColl().InsertOne(ctx, toContractDoc(next)); err != nil {
		_, _ = r.contractsColl().UpdateOne(ctx, bson.M{"_id": contractDocID(next.ID, next.Version-1)},
			bson.M{"$set": bson.M{"status": contract.StatusCurrent}})
		if mongo.IsDuplicateKeyError(err) {
			return contract.VersionConflict()
		}
		return err
	}
	return nil
}

// EnsureCharges grava as cobranças que faltam, sem mexer nas que existem.
func (r *Repo) EnsureCharges(ctx context.Context, charges []contract.Charge) error {
	if len(charges) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(charges))
	for _, ch := range charges {
		doc := toChargeDoc(ch)
		models = append(models, mongo.NewUpdateOneModel().SetFilter(bson.M{"_id": ch.ID}).
			SetUpdate(bson.M{"$setOnInsert": doc}).SetUpsert(true))
	}
	_, err := r.chargesColl().BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return err
}

// ListCharges devolve as cobranças por escola e período.
func (r *Repo) ListCharges(ctx context.Context, schoolID string) ([]contract.Charge, error) {
	filter := bson.M{}
	if schoolID != "" {
		filter["school_id"] = schoolID
	}
	cur, err := r.chargesColl().Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "school_id", Value: 1}, {Key: "period", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var docs []chargeDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]contract.Charge, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// SetContractStatus grava o fim da versão vigente (encerrada ou renovada).
func (r *Repo) SetContractStatus(ctx context.Context, c *contract.Contract, from string) error {
	res, err := r.contractsColl().UpdateOne(ctx,
		bson.M{"_id": contractDocID(c.ID, c.Version), "status": from},
		bson.M{"$set": bson.M{"status": c.Status, "ended_on": c.EndedOn, "end_reason": c.EndReason}})
	if mongo.IsDuplicateKeyError(err) { // voltar a vigente com outra vigente gravada
		return contract.VersionConflict()
	}
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return contract.VersionConflict()
	}
	return nil
}

// UpdateCharges troca as mensalidades dadas.
func (r *Repo) UpdateCharges(ctx context.Context, charges []contract.Charge) error {
	if len(charges) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(charges))
	for _, ch := range charges {
		models = append(models, mongo.NewReplaceOneModel().SetFilter(bson.M{"_id": ch.ID}).SetReplacement(toChargeDoc(ch)))
	}
	_, err := r.chargesColl().BulkWrite(ctx, models, options.BulkWrite().SetOrdered(true))
	return err
}

// AppendEntry grava um lançamento; o índice único (escola, número) barra o
// segundo com o mesmo número.
func (r *Repo) AppendEntry(ctx context.Context, e *contract.Entry) error {
	_, err := r.ledgerColl().InsertOne(ctx, toEntryDoc(e))
	if mongo.IsDuplicateKeyError(err) {
		return contract.VersionConflict()
	}
	return err
}

// ListEntries devolve os lançamentos em ordem de número.
func (r *Repo) ListEntries(ctx context.Context, schoolID string) ([]contract.Entry, error) {
	filter := bson.M{}
	if schoolID != "" {
		filter["school_id"] = schoolID
	}
	cur, err := r.ledgerColl().Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "school_id", Value: 1}, {Key: "seq", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var docs []entryDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]contract.Entry, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}
