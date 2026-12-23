package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollProposals guarda as propostas comerciais do backoffice. Não é de uma
// escola: a proposta pode ser para quem ainda não está no Didax.
const CollProposals = "commercial_proposals"

const (
	priceTableDocID  = "price_table"
	proposalSeqDocID = "proposal_seq"
)

var _ ports.ProposalStore = (*Repo)(nil)

func (r *Repo) settingsColl() *mongo.Collection {
	return r.schools.Database().Collection(CollBackofficeSettings)
}

func (r *Repo) proposalsColl() *mongo.Collection {
	return r.schools.Database().Collection(CollProposals)
}

type priceTableDoc struct {
	// Levels só existe no documento da tabela antiga, por professor.
	Levels             map[string]int64 `bson:"levels,omitempty"`
	SetupFeeCents      int64            `bson:"setup_fee_cents"`
	UpfrontDiscountPct int              `bson:"upfront_discount_pct"`
	PilotMonths        int              `bson:"pilot_months"`
	PilotDiscountPct   int              `bson:"pilot_discount_pct"`
	// Campos do DIDAX-COM-005: nil no documento gravado antes deles, lido
	// com o valor padrão.
	StrategicDiscountPct *int      `bson:"strategic_discount_pct,omitempty"`
	CommissionPct        *int      `bson:"commission_pct,omitempty"`
	CommissionMonths     *int      `bson:"commission_months,omitempty"`
	Version              int       `bson:"version"`
	UpdatedAt            time.Time `bson:"updated_at"`
}

// PriceTable devolve as condições comerciais; as padrão se nunca configuradas
// (ou se o documento é da tabela antiga, por professor).
func (r *Repo) PriceTable(ctx context.Context) (proposal.PriceTable, error) {
	var d priceTableDoc
	err := r.settingsColl().FindOne(ctx, bson.M{"_id": priceTableDocID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return proposal.DefaultTable(), nil
	}
	if err != nil {
		return proposal.PriceTable{}, err
	}
	if d.Levels != nil {
		// Tabela antiga (por professor): valem as condições padrão, com a
		// versão gravada para o próximo salvamento substituí-la.
		t := proposal.DefaultTable()
		t.Version = d.Version
		return t, nil
	}
	t := proposal.PriceTable{
		SetupFeeCents: d.SetupFeeCents, UpfrontDiscountPct: d.UpfrontDiscountPct,
		PilotMonths: d.PilotMonths, PilotDiscountPct: d.PilotDiscountPct, Version: d.Version, UpdatedAt: d.UpdatedAt,
		StrategicDiscountPct: intOr(d.StrategicDiscountPct, max(proposal.DefaultStrategicDiscountPct, d.UpfrontDiscountPct)),
		CommissionPct:        intOr(d.CommissionPct, proposal.DefaultCommissionPct),
		CommissionMonths:     intOr(d.CommissionMonths, proposal.DefaultCommissionMonths),
	}
	return t, nil
}

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

// SavePriceTable grava se a versão gravada for base (0 = nunca gravada).
func (r *Repo) SavePriceTable(ctx context.Context, t proposal.PriceTable, base int) error {
	doc := priceTableDoc{
		SetupFeeCents: t.SetupFeeCents, UpfrontDiscountPct: t.UpfrontDiscountPct,
		PilotMonths: t.PilotMonths, PilotDiscountPct: t.PilotDiscountPct, Version: base + 1, UpdatedAt: t.UpdatedAt,
		StrategicDiscountPct: &t.StrategicDiscountPct, CommissionPct: &t.CommissionPct, CommissionMonths: &t.CommissionMonths,
	}
	if base == 0 {
		_, err := r.settingsColl().InsertOne(ctx, bson.M{"_id": priceTableDocID, "setup_fee_cents": doc.SetupFeeCents,
			"upfront_discount_pct": doc.UpfrontDiscountPct, "pilot_months": doc.PilotMonths, "pilot_discount_pct": doc.PilotDiscountPct,
			"strategic_discount_pct": t.StrategicDiscountPct, "commission_pct": t.CommissionPct, "commission_months": t.CommissionMonths,
			"version": doc.Version, "updated_at": doc.UpdatedAt})
		if mongo.IsDuplicateKeyError(err) {
			return proposal.VersionConflict("as condições comerciais")
		}
		return err
	}
	res, err := r.settingsColl().ReplaceOne(ctx, bson.M{"_id": priceTableDocID, "version": base}, doc)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return proposal.VersionConflict("as condições comerciais")
	}
	return nil
}

// NextProposalNumber soma 1 ao contador, atômico.
func (r *Repo) NextProposalNumber(ctx context.Context) (int, error) {
	var d struct {
		Seq int `bson:"seq"`
	}
	err := r.settingsColl().FindOneAndUpdate(ctx, bson.M{"_id": proposalSeqDocID}, bson.M{"$inc": bson.M{"seq": 1}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&d)
	return d.Seq, err
}

type proposalDoc struct {
	ID        string    `bson:"_id"`
	Number    int       `bson:"number"`
	Status    string    `bson:"status"`
	Version   int       `bson:"version"`
	CreatedBy string    `bson:"created_by"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
	SentAt    time.Time `bson:"sent_at,omitempty"`
	DecidedAt time.Time `bson:"decided_at,omitempty"`
	// ContractID: contrato criado pela proposta (SPEC-024 CT-02).
	ContractID string `bson:"contract_id,omitempty"`
	Direct     bool   `bson:"direct,omitempty"`

	SchoolID     string `bson:"school_id,omitempty"`
	Name         string `bson:"name"`
	LegalName    string `bson:"legal_name,omitempty"`
	CNPJ         string `bson:"cnpj,omitempty"`
	City         string `bson:"city,omitempty"`
	UF           string `bson:"uf,omitempty"`
	ContactName  string `bson:"contact_name,omitempty"`
	ContactEmail string `bson:"contact_email,omitempty"`
	ContactPhone string `bson:"contact_phone,omitempty"`

	Mode               string       `bson:"mode"`
	Package            string       `bson:"package"`
	PlanID             string       `bson:"plan_id,omitempty"`
	PlanVersion        int          `bson:"plan_version,omitempty"`
	PlanName           string       `bson:"plan_name,omitempty"`
	Modules            []string     `bson:"modules,omitempty"`
	Plans              []planRefDoc `bson:"plans,omitempty"`
	AddonFixedCents    int64        `bson:"addon_fixed_cents,omitempty"`
	NoSetupFee         bool         `bson:"no_setup_fee,omitempty"`
	Students           int          `bson:"students"`
	StudentPriceCents  int64        `bson:"student_price_cents"`
	MinimumCents       int64        `bson:"minimum_cents"`
	SetupFeeCents      int64        `bson:"setup_fee_cents"`
	Upfront            bool         `bson:"upfront,omitempty"`
	UpfrontDiscountPct int          `bson:"upfront_discount_pct,omitempty"`
	Pilot              bool         `bson:"pilot,omitempty"`
	PilotMonths        int          `bson:"pilot_months,omitempty"`
	PilotDiscountPct   int          `bson:"pilot_discount_pct,omitempty"`
	FixedCents         int64        `bson:"fixed_cents"`
	FixedPeriod        string       `bson:"fixed_period,omitempty"`
	Months             int          `bson:"months"`
	ValidUntil         string       `bson:"valid_until"`
	Notes              string       `bson:"notes,omitempty"`
	// DIDAX-COM-005.
	StrategicDiscount     bool   `bson:"strategic_discount,omitempty"`
	DiscountJustification string `bson:"discount_justification,omitempty"`
	DiscountApprovedBy    string `bson:"discount_approved_by,omitempty"`
	SalesRep              string `bson:"sales_rep,omitempty"`
	CommissionPct         int    `bson:"commission_pct,omitempty"`
	CommissionMonths      int    `bson:"commission_months,omitempty"`
}

type planRefDoc struct {
	ID        string `bson:"id"`
	Version   int    `bson:"version"`
	Name      string `bson:"name"`
	Principal bool   `bson:"principal,omitempty"`
}

func plansToDoc(in []proposal.PlanRef) []planRefDoc {
	out := make([]planRefDoc, 0, len(in))
	for _, p := range in {
		out = append(out, planRefDoc(p))
	}
	return out
}

func plansFromDoc(in []planRefDoc) []proposal.PlanRef {
	if len(in) == 0 {
		return nil
	}
	out := make([]proposal.PlanRef, 0, len(in))
	for _, p := range in {
		out = append(out, proposal.PlanRef(p))
	}
	return out
}

func toProposalDoc(p *proposal.Proposal) proposalDoc {
	c, t := p.Customer, p.Terms
	return proposalDoc{
		ID: p.ID, Number: p.Number, Status: p.Status, Version: p.Version, CreatedBy: p.CreatedBy,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, SentAt: p.SentAt, DecidedAt: p.DecidedAt, ContractID: p.ContractID, Direct: p.Direct,
		SchoolID: c.SchoolID, Name: c.Name, LegalName: c.LegalName, CNPJ: c.CNPJ, City: c.City, UF: c.UF,
		ContactName: c.ContactName, ContactEmail: c.ContactEmail, ContactPhone: c.ContactPhone,
		Mode: t.Mode, Package: t.Package, PlanID: t.PlanID, PlanVersion: t.PlanVersion, Students: t.Students,
		PlanName: t.PlanName, Modules: listToDoc(t.Modules), Plans: plansToDoc(t.Plans), AddonFixedCents: t.AddonFixedCents, NoSetupFee: t.NoSetupFee,
		StudentPriceCents: t.StudentPriceCents, MinimumCents: t.MinimumCents, SetupFeeCents: t.SetupFeeCents,
		Upfront: t.Upfront, UpfrontDiscountPct: t.UpfrontDiscountPct, Pilot: t.Pilot, PilotMonths: t.PilotMonths, PilotDiscountPct: t.PilotDiscountPct,
		FixedCents: t.FixedCents, FixedPeriod: t.FixedPeriod, Months: t.Months, ValidUntil: t.ValidUntil, Notes: t.Notes,
		StrategicDiscount: t.StrategicDiscount, DiscountJustification: t.DiscountJustification, DiscountApprovedBy: t.DiscountApprovedBy,
		SalesRep: t.SalesRep, CommissionPct: t.CommissionPct, CommissionMonths: t.CommissionMonths,
	}
}

func (d proposalDoc) toDomain() proposal.Proposal {
	return proposal.Proposal{
		ID: d.ID, Number: d.Number, Status: d.Status, Version: d.Version, CreatedBy: d.CreatedBy,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt, SentAt: d.SentAt, DecidedAt: d.DecidedAt, ContractID: d.ContractID, Direct: d.Direct,
		Customer: proposal.Customer{
			SchoolID: d.SchoolID, Name: d.Name, LegalName: d.LegalName, CNPJ: d.CNPJ, City: d.City, UF: d.UF,
			ContactName: d.ContactName, ContactEmail: d.ContactEmail, ContactPhone: d.ContactPhone,
		},
		Terms: proposal.Terms{
			Mode: d.Mode, Package: d.Package, PlanID: d.PlanID, PlanVersion: d.PlanVersion, Students: d.Students,
			PlanName: d.PlanName, Modules: listFromDoc(d.Modules), Plans: plansFromDoc(d.Plans), AddonFixedCents: d.AddonFixedCents, NoSetupFee: d.NoSetupFee,
			StudentPriceCents: d.StudentPriceCents, MinimumCents: d.MinimumCents, SetupFeeCents: d.SetupFeeCents,
			Upfront: d.Upfront, UpfrontDiscountPct: d.UpfrontDiscountPct, Pilot: d.Pilot, PilotMonths: d.PilotMonths, PilotDiscountPct: d.PilotDiscountPct,
			FixedCents: d.FixedCents, FixedPeriod: d.FixedPeriod, Months: d.Months, ValidUntil: d.ValidUntil, Notes: d.Notes,
			StrategicDiscount: d.StrategicDiscount, DiscountJustification: d.DiscountJustification, DiscountApprovedBy: d.DiscountApprovedBy,
			SalesRep: d.SalesRep, CommissionPct: d.CommissionPct, CommissionMonths: d.CommissionMonths,
		},
	}
}

// InsertProposal grava uma proposta nova.
func (r *Repo) InsertProposal(ctx context.Context, p *proposal.Proposal) error {
	_, err := r.proposalsColl().InsertOne(ctx, toProposalDoc(p))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("proposta já existe")
	}
	return err
}

// UpdateProposal grava se a versão gravada for base.
func (r *Repo) UpdateProposal(ctx context.Context, p *proposal.Proposal, base int) error {
	next := *p
	next.Version = base + 1
	res, err := r.proposalsColl().ReplaceOne(ctx, bson.M{"_id": p.ID, "version": base}, toProposalDoc(&next))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		if n, _ := r.proposalsColl().CountDocuments(ctx, bson.M{"_id": p.ID}); n == 0 {
			return lessonplan.NotFound("proposta não encontrada")
		}
		return proposal.VersionConflict("a proposta")
	}
	p.Version = next.Version
	return nil
}

// GetProposal devolve uma proposta.
func (r *Repo) GetProposal(ctx context.Context, id string) (*proposal.Proposal, error) {
	var d proposalDoc
	err := r.proposalsColl().FindOne(ctx, bson.M{"_id": id}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("proposta não encontrada")
	}
	if err != nil {
		return nil, err
	}
	p := d.toDomain()
	return &p, nil
}

// ListProposals devolve da mais recente (maior número) para a mais antiga.
func (r *Repo) ListProposals(ctx context.Context) ([]proposal.Proposal, error) {
	cur, err := r.proposalsColl().Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "number", Value: -1}}))
	if err != nil {
		return nil, err
	}
	var docs []proposalDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]proposal.Proposal, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.toDomain())
	}
	return out, nil
}

// DeleteProposal apaga uma proposta.
func (r *Repo) DeleteProposal(ctx context.Context, id string) error {
	res, err := r.proposalsColl().DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("proposta não encontrada")
	}
	return nil
}
