package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Pacotes de correções do Letramento no backoffice (DIDAX-COM-002): o
// catálogo editável, o lançamento de um pacote numa escola, o saldo e o custo
// medido por correção (com a geração de temas), para embutir no preço.

// KindPackOffers é a coleção do catálogo de pacotes.
const KindPackOffers = "literacy_pack_offers"

// costWindowDays é a janela do custo medido por correção.
const costWindowDays = 90

func (s *Service) needPacks() error {
	if s.packs == nil {
		return lessonplan.Internal("pacotes de correções indisponíveis", nil)
	}
	return nil
}

// EnsurePackOfferSeed cria o catálogo inicial na primeira subida.
func (s *Service) EnsurePackOfferSeed(ctx context.Context) error {
	if s.records == nil {
		return nil
	}
	list, err := s.PackOffers(ctx)
	if err != nil || len(list) > 0 {
		return err
	}
	now := s.clock.Now()
	for _, o := range correctionpack.Defaults() {
		o.CreatedAt, o.UpdatedAt = now, now
		if err := s.records.InsertRecord(ctx, KindPackOffers, o.ID, o); err != nil {
			return err
		}
	}
	return nil
}

// PackOffers lista o catálogo, ativos primeiro.
func (s *Service) PackOffers(ctx context.Context) ([]correctionpack.Offer, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var list []correctionpack.Offer
	if err := s.records.ListRecords(ctx, KindPackOffers, &list); err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Active != list[j].Active {
			return list[i].Active
		}
		return list[i].Corrections < list[j].Corrections
	})
	if list == nil {
		list = []correctionpack.Offer{}
	}
	return list, nil
}

// SavePackOffer cria (ID vazio) ou edita um item do catálogo. Pacote já
// lançado numa escola não muda: guarda quantidade, validade e preço da época.
func (s *Service) SavePackOffer(ctx context.Context, o correctionpack.Offer) (correctionpack.Offer, error) {
	if err := s.needRecords(); err != nil {
		return o, err
	}
	o = o.Normalize()
	if err := o.Validate(); err != nil {
		return o, err
	}
	now := s.clock.Now()
	action := "criado"
	if o.ID == "" {
		o.ID, o.CreatedAt = s.ids.NewID("lpo"), now
	} else {
		var cur correctionpack.Offer
		if err := s.records.GetRecord(ctx, KindPackOffers, o.ID, &cur); err != nil {
			return o, err
		}
		o.CreatedAt, action = cur.CreatedAt, "editado"
	}
	o.UpdatedAt = now
	if err := s.records.PutRecord(ctx, KindPackOffers, o.ID, o); err != nil {
		return o, err
	}
	state := "ativo"
	if !o.Active {
		state = "inativo"
	}
	return o, s.record(ctx, operator.ActionLiteracyPackOffer, "", o.ID,
		fmt.Sprintf("pacote %s %s: %d correções, %d meses, %s, %s", o.Name, action, o.Corrections, o.ValidityMonths, brl(o.PriceCents), state))
}

// SchoolPacks é a aba Letramento da escola: saldo, pacotes e consumo do mês.
type SchoolPacks struct {
	Balance correctionpack.Balance
	// UsedThisMonth: correções consumidas no mês corrente (sem as devolvidas).
	UsedThisMonth int
}

// SchoolPacks devolve o saldo e os pacotes da escola.
func (s *Service) SchoolPacks(ctx context.Context, schoolID string) (*SchoolPacks, error) {
	if err := s.needPacks(); err != nil {
		return nil, err
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	b, err := s.packs.Balance(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	from := monthStart(s.clock.Now())
	used, err := s.packs.Uses(ctx, schoolID, from, from.AddDate(0, 1, 0))
	if err != nil {
		return nil, err
	}
	return &SchoolPacks{Balance: b, UsedThisMonth: used[schoolID]}, nil
}

// GrantPack lança um pacote do catálogo na escola.
func (s *Service) GrantPack(ctx context.Context, schoolID, offerID, note string) (correctionpack.Pack, error) {
	if err := s.needPacks(); err != nil {
		return correctionpack.Pack{}, err
	}
	if err := s.needRecords(); err != nil {
		return correctionpack.Pack{}, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return correctionpack.Pack{}, err
	}
	var o correctionpack.Offer
	if err := s.records.GetRecord(ctx, KindPackOffers, offerID, &o); err != nil {
		if isNotFound(err) {
			return correctionpack.Pack{}, lessonplan.Invalid("pacote não encontrado no catálogo", lessonplan.FieldError{Field: "offer_id", Reason: "not_found"})
		}
		return correctionpack.Pack{}, err
	}
	p, err := s.packs.Grant(ctx, sc.ID, o, note, s.operatorName(ctx))
	if err != nil {
		return p, err
	}
	return p, s.record(ctx, operator.ActionLiteracyPackGrant, sc.ID, p.ID,
		fmt.Sprintf("%s: %d correções até %s, %s", p.Name, p.Corrections, p.ExpiresAt.In(statementZone).Format("02/01/2006"), brl(p.PriceCents)))
}

// PackCost é o custo medido do Letramento por correção, nos últimos 90
// dias, em todas as escolas: o custo de toda a IA do Letramento (temas,
// transcrição e correção) dividido pelas correções consumidas.
type PackCost struct {
	From, To           string
	Corrections        int
	CostMicroUSD       int64
	CostCents          int64
	PerCorrectionCents float64
	ThemesCostMicroUSD int64 // parte da geração de temas
	BRLPerUSDCents     int64
}

// LiteracyPackCost calcula o custo por correção.
func (s *Service) LiteracyPackCost(ctx context.Context) (*PackCost, error) {
	if err := s.needPacks(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	from := now.AddDate(0, 0, -costWindowDays)
	out := &PackCost{From: from.In(statementZone).Format(time.DateOnly), To: s.today(), BRLPerUSDCents: defaultBRLPerUSDCents}
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return nil, err
	}
	if r, ok := sched.On(s.today()); ok {
		out.BRLPerUSDCents = r.BRLPerUSDCents
	}
	used, err := s.packs.Uses(ctx, "", from, now.Add(time.Second))
	if err != nil {
		return nil, err
	}
	for _, n := range used {
		out.Corrections += n
	}
	if s.usage != nil {
		rows, err := s.usage.AIUsageSince(ctx, out.From)
		if err != nil {
			return nil, err
		}
		for _, d := range rows {
			if !d.Feature.Literacy() {
				continue
			}
			out.CostMicroUSD += d.CostMicroUSD
			out.CostCents += costCents(d.CostMicroUSD, rateOn(sched, d.Day, defaultBRLPerUSDCents))
			if d.Feature == usage.FeatureLiteracyPrompt {
				out.ThemesCostMicroUSD += d.CostMicroUSD
			}
		}
	}
	if out.Corrections > 0 {
		out.PerCorrectionCents = float64(out.CostCents) / float64(out.Corrections)
	}
	return out, nil
}

func monthStart(t time.Time) time.Time {
	l := t.In(statementZone)
	return time.Date(l.Year(), l.Month(), 1, 0, 0, 0, 0, statementZone)
}

// ExtraInput são as correções extras digitadas pela operação.
type ExtraInput struct {
	Corrections             int
	PricePerCorrectionCents int64
	Scope                   []school.Module
	Note                    string
}

// GrantExtra libera correções extras na escola (2026-12-23), quando a
// franquia do mês acaba: valem até o fim do contrato vigente (como a
// franquia, e são cortadas se ele for encerrado antes); sem contrato, 12
// meses.
func (s *Service) GrantExtra(ctx context.Context, schoolID string, in ExtraInput) (correctionpack.Pack, error) {
	if err := s.needPacks(); err != nil {
		return correctionpack.Pack{}, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return correctionpack.Pack{}, err
	}
	in.Note = strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(in.Note) > correctionpack.MaxNote {
		return correctionpack.Pack{}, lessonplan.Invalid("observação longa demais", lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	if err := correctionpack.ValidateExtra(in.Corrections, in.PricePerCorrectionCents, in.Scope); err != nil {
		return correctionpack.Pack{}, err
	}
	now := s.clock.Now()
	p := correctionpack.Pack{TenantID: sc.ID, Name: "Correções extras", Corrections: in.Corrections,
		PriceCents: int64(in.Corrections) * in.PricePerCorrectionCents, Scope: correctionpack.NormalizedScope(in.Scope),
		StartsAt: now, ExpiresAt: now.AddDate(1, 0, 0), Note: in.Note, CreatedBy: s.operatorName(ctx)}
	if s.contracts != nil {
		if cur, err := s.contracts.CurrentContract(ctx, sc.ID); err == nil && cur != nil {
			if end, err := time.ParseInLocation(time.DateOnly, cur.EndsOn, statementZone); err == nil {
				p.ContractID, p.ExpiresAt = cur.ID, end.AddDate(0, 0, 1)
			}
		} else if err != nil && !isNotFound(err) {
			return correctionpack.Pack{}, err
		}
	}
	p, err = s.packs.GrantExtra(ctx, p)
	if err != nil {
		return p, err
	}
	return p, s.record(ctx, operator.ActionLiteracyPackGrant, sc.ID, p.ID,
		fmt.Sprintf("correções extras: %d a %s cada (%s), até %s", p.Corrections, brl(in.PricePerCorrectionCents), brl(p.PriceCents),
			p.ExpiresAt.In(statementZone).AddDate(0, 0, -1).Format("02/01/2006")))
}
