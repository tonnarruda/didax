package backoffice

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
)

// Comissão comercial (DIDAX-COM-005 §8): CommissionPct do que a escola pagou
// nas primeiras CommissionMonths mensalidades do contrato, para o
// responsável comercial do contrato. Incide só sobre o recebido (não sobre o
// inadimplente), sem estornos, sem a parte dos impostos e sem a
// implantação; renovação não tem comissão (Renew zera a condição).

// CommissionLine é a comissão de um contrato num mês de recebimento.
type CommissionLine struct {
	SchoolID   string
	SchoolName string
	ContractID string
	SalesRep   string
	Pct        int
	Months     int
	// ReceivedCents: pago no mês nas mensalidades elegíveis, sem a implantação.
	ReceivedCents int64
	// TaxCents: parte dos impostos, fora da base.
	TaxCents int64
	// BaseCents = ReceivedCents − TaxCents.
	BaseCents       int64
	CommissionCents int64
}

// CommissionReport é a comissão de um mês, por contrato e por responsável.
type CommissionReport struct {
	Period string
	TaxPct int
	Lines  []CommissionLine
	// ByRep: comissão somada por responsável comercial ("" = sem responsável).
	ByRep      map[string]int64
	TotalCents int64
}

// eligibleCents é a parte de cada mensalidade sobre a qual a comissão
// incide: as CommissionMonths primeiras do contrato, sem a implantação
// (que vem na primeira). Devolve chargeID → (fração em ppm do pago que conta).
func eligibleCharges(c contract.Contract, charges []contract.Charge) map[string]int64 {
	out := map[string]int64{}
	if c.CommissionPct <= 0 || c.CommissionMonths <= 0 {
		return out
	}
	var own []contract.Charge
	for _, ch := range charges {
		if ch.ContractID == c.ID {
			own = append(own, ch)
		}
	}
	sort.Slice(own, func(i, j int) bool { return own[i].Period < own[j].Period })
	limit := c.CommissionMonths
	if c.Annual() {
		// No anual à vista a mensalidade é o ano: conta a parte dos meses.
		limit = (c.CommissionMonths + 11) / 12
	}
	for i, ch := range own {
		if i >= limit {
			break
		}
		ppm := int64(1_000_000)
		if i == 0 && c.SetupFeeCents > 0 && ch.AmountCents > 0 {
			ppm = max(ch.AmountCents-c.SetupFeeCents, 0) * 1_000_000 / ch.AmountCents
		}
		if c.Annual() && i == limit-1 && c.CommissionMonths%12 != 0 {
			ppm = ppm * int64(c.CommissionMonths%12) / 12
		}
		out[ch.ID] = ppm
	}
	return out
}

// Commissions calcula a comissão dos pagamentos com data no mês period
// (AAAA-MM; vazio = mês corrente).
func (s *Service) Commissions(ctx context.Context, period string) (*CommissionReport, error) {
	if err := s.contractStore(); err != nil {
		return nil, err
	}
	if period == "" {
		period = monthOf(s.clock.Now())
	}
	if _, err := time.Parse("2006-01", period); err != nil {
		return nil, invalidPeriod()
	}
	rep := &CommissionReport{Period: period, TaxPct: s.settingInt(ctx, SettingTaxPct), ByRep: map[string]int64{}, Lines: []CommissionLine{}}
	contracts, err := s.allContracts(ctx)
	if err != nil {
		return nil, err
	}
	books, err := s.books(ctx)
	if err != nil {
		return nil, err
	}
	charges, err := s.contracts.ListCharges(ctx, "")
	if err != nil {
		return nil, err
	}
	bySchool := map[string][]contract.Charge{}
	for _, ch := range charges {
		bySchool[ch.SchoolID] = append(bySchool[ch.SchoolID], ch)
	}
	names := map[string]string{}
	for _, c := range contracts {
		elig := eligibleCharges(c, bySchool[c.SchoolID])
		if len(elig) == 0 {
			continue
		}
		book := books[c.SchoolID]
		var received int64
		for _, e := range book.Entries {
			if e.Kind != contract.EntryPayment || !book.Active(e) || !strings.HasPrefix(e.On, period) {
				continue
			}
			for _, a := range e.Allocations {
				if ppm, ok := elig[a.ChargeID]; ok {
					received += (a.Cents*ppm + 500_000) / 1_000_000
				}
			}
		}
		if received == 0 {
			continue
		}
		name, ok := names[c.SchoolID]
		if !ok {
			if sc, err := s.schools.FindSchool(ctx, c.SchoolID); err == nil {
				name = sc.Name
			}
			names[c.SchoolID] = name
		}
		tax := pct(received, rep.TaxPct)
		base := received - tax
		l := CommissionLine{SchoolID: c.SchoolID, SchoolName: name, ContractID: c.ID, SalesRep: c.SalesRep,
			Pct: c.CommissionPct, Months: c.CommissionMonths, ReceivedCents: received, TaxCents: tax, BaseCents: base,
			CommissionCents: pct(base, c.CommissionPct)}
		rep.Lines = append(rep.Lines, l)
		rep.ByRep[l.SalesRep] += l.CommissionCents
		rep.TotalCents += l.CommissionCents
	}
	sort.Slice(rep.Lines, func(i, j int) bool {
		if rep.Lines[i].SalesRep != rep.Lines[j].SalesRep {
			return rep.Lines[i].SalesRep < rep.Lines[j].SalesRep
		}
		return rep.Lines[i].SchoolName < rep.Lines[j].SchoolName
	})
	return rep, nil
}

// allContracts é a versão mais nova de cada contrato de todas as escolas
// (vigentes, encerrados e renovados): a comissão de um contrato já
// renovado continua valendo para o que foi pago nos primeiros meses dele.
func (s *Service) allContracts(ctx context.Context) ([]contract.Contract, error) {
	current, err := s.contracts.CurrentContracts(ctx)
	if err != nil {
		return nil, err
	}
	seenSchool := map[string]bool{}
	byID := map[string]contract.Contract{}
	for _, c := range current {
		if seenSchool[c.SchoolID] {
			continue
		}
		seenSchool[c.SchoolID] = true
		versions, err := s.contracts.ContractVersions(ctx, c.SchoolID)
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			if old, ok := byID[v.ID]; !ok || v.Version > old.Version {
				byID[v.ID] = v
			}
		}
	}
	books, err := s.books(ctx)
	if err != nil {
		return nil, err
	}
	for schoolID := range books { // escola sem contrato vigente, com mensalidades antigas
		if seenSchool[schoolID] {
			continue
		}
		seenSchool[schoolID] = true
		versions, err := s.contracts.ContractVersions(ctx, schoolID)
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			if old, ok := byID[v.ID]; !ok || v.Version > old.Version {
				byID[v.ID] = v
			}
		}
	}
	out := make([]contract.Contract, 0, len(byID))
	for _, c := range byID {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// pct é p% de v, arredondado.
func pct(v int64, p int) int64 { return (v*int64(p) + 50) / 100 }
