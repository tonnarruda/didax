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
	// CollCharges guarda as cobranças: _id = contrato + período (BL-01).
	CollCharges = "contract_charges"
)

var _ ports.ContractStore = (*Repo)(nil)

func (r *Repo) contractsColl() *mongo.Collection {
	return r.schools.Database().Collection(CollContracts)
}

func (r *Repo) chargesColl() *mongo.Collection {
	return r.schools.Database().Collection(CollCharges)
}

type contractDoc struct {
	DocID              string    `bson:"_id"`
	ID                 string    `bson:"contract_id"`
	SchoolID           string    `bson:"school_id"`
	ProposalID         string    `bson:"proposal_id,omitempty"`
	Version            int       `bson:"version"`
	Status             string    `bson:"status"`
	Mode               string    `bson:"mode"`
	Package            string    `bson:"package"`
	Fluency            bool      `bson:"fluency"`
	LetramentoTeachers int       `bson:"letramento_teachers,omitempty"`
	Teachers           int       `bson:"teachers"`
	CreditsPerTeacher  int       `bson:"credits_per_teacher"`
	MonthlyCents       int64     `bson:"monthly_cents"`
	AnnualCents        int64     `bson:"annual_cents,omitempty"`
	BRLPerUSDCents     int64     `bson:"brl_per_usd_cents"`
	StartsOn           string    `bson:"starts_on"`
	EndsOn             string    `bson:"ends_on"`
	BillingDay         int       `bson:"billing_day"`
	Notes              string    `bson:"notes,omitempty"`
	CreatedBy          string    `bson:"created_by,omitempty"`
	CreatedAt          time.Time `bson:"created_at"`
}

func contractDocID(id string, version int) string { return id + ":v" + strconv.Itoa(version) }

func toContractDoc(c *contract.Contract) contractDoc {
	return contractDoc{
		DocID: contractDocID(c.ID, c.Version), ID: c.ID, SchoolID: c.SchoolID, ProposalID: c.ProposalID,
		Version: c.Version, Status: c.Status, Mode: c.Mode, Package: c.Package, Fluency: c.Fluency,
		LetramentoTeachers: c.LetramentoTeachers, Teachers: c.Teachers, CreditsPerTeacher: c.CreditsPerTeacher,
		MonthlyCents: c.MonthlyCents, AnnualCents: c.AnnualCents, BRLPerUSDCents: c.BRLPerUSDCents,
		StartsOn: c.StartsOn, EndsOn: c.EndsOn, BillingDay: c.BillingDay, Notes: c.Notes,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt,
	}
}

func (d contractDoc) toDomain() contract.Contract {
	return contract.Contract{
		ID: d.ID, SchoolID: d.SchoolID, ProposalID: d.ProposalID, Version: d.Version, Status: d.Status,
		Mode: d.Mode, Package: d.Package, Fluency: d.Fluency, LetramentoTeachers: d.LetramentoTeachers,
		Teachers: d.Teachers, CreditsPerTeacher: d.CreditsPerTeacher, MonthlyCents: d.MonthlyCents,
		AnnualCents: d.AnnualCents, BRLPerUSDCents: d.BRLPerUSDCents, StartsOn: d.StartsOn, EndsOn: d.EndsOn,
		BillingDay: d.BillingDay, Notes: d.Notes, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt,
	}
}

type chargeDoc struct {
	ID          string    `bson:"_id"`
	SchoolID    string    `bson:"school_id"`
	ContractID  string    `bson:"contract_id"`
	Period      string    `bson:"period"`
	AmountCents int64     `bson:"amount_cents"`
	DueOn       string    `bson:"due_on"`
	PaidOn      string    `bson:"paid_on,omitempty"`
	PaidNote    string    `bson:"paid_note,omitempty"`
	PaidBy      string    `bson:"paid_by,omitempty"`
	CreatedAt   time.Time `bson:"created_at"`
}

func (d chargeDoc) toDomain() contract.Charge {
	return contract.Charge{ID: d.ID, SchoolID: d.SchoolID, ContractID: d.ContractID, Period: d.Period,
		AmountCents: d.AmountCents, DueOn: d.DueOn, PaidOn: d.PaidOn, PaidNote: d.PaidNote, PaidBy: d.PaidBy,
		CreatedAt: d.CreatedAt}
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
		doc := chargeDoc{ID: ch.ID, SchoolID: ch.SchoolID, ContractID: ch.ContractID, Period: ch.Period,
			AmountCents: ch.AmountCents, DueOn: ch.DueOn, CreatedAt: ch.CreatedAt}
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

// SetChargePaid marca ou desmarca o pagamento.
func (r *Repo) SetChargePaid(ctx context.Context, schoolID, chargeID, paidOn, note, by string) (*contract.Charge, error) {
	update := bson.M{"$set": bson.M{"paid_on": paidOn, "paid_note": note, "paid_by": by}}
	if paidOn == "" {
		update = bson.M{"$unset": bson.M{"paid_on": "", "paid_note": "", "paid_by": ""}}
	}
	var d chargeDoc
	err := r.chargesColl().FindOneAndUpdate(ctx, bson.M{"_id": chargeID, "school_id": schoolID}, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("cobrança não encontrada")
	}
	if err != nil {
		return nil, err
	}
	c := d.toDomain()
	return &c, nil
}
