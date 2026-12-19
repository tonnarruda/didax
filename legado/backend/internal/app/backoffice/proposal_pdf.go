package backoffice

import (
	"fmt"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// dateBR: "2026-12-25" → "25/12/2026".
func dateBR(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return t.Format("02/01/2006")
}

func phoneBR(d string) string {
	switch len(d) {
	case 11:
		return fmt.Sprintf("(%s) %s-%s", d[:2], d[2:7], d[7:])
	case 10:
		return fmt.Sprintf("(%s) %s-%s", d[:2], d[2:6], d[6:])
	}
	return d
}

// ProposalLevelLabel: "Didax Engajamento + Letramento".
func ProposalLevelLabel(t proposal.Terms) string {
	l := "Didax " + proposal.PackageLabel(t.Package)
	if t.Fluency {
		l += " + Letramento"
	}
	return l
}

// scopeLine: "Didax Engajamento para 30 professores, com Letramento para 8
// deles." Letramento para todos dispensa o número.
func scopeLine(t proposal.Terms) string {
	base := fmt.Sprintf("Didax %s para %d %s", proposal.PackageLabel(t.Package), t.Teachers, plural(t.Teachers, "professor", "professores"))
	n := t.LetramentoTeachersOrAll()
	switch {
	case !t.Fluency:
		return base + "."
	case n >= t.Teachers:
		return base + ", com Letramento para todos."
	default:
		return fmt.Sprintf("%s, com Letramento para %d deles.", base, n)
	}
}

// RenderProposalPDF desenha a proposta que vai para a escola. Não traz o
// custo de IA nem a margem: isso é conta interna do Didax.
func RenderProposalPDF(p proposal.Proposal, now time.Time) *pdfdoc.Doc {
	c, t := p.Customer, p.Terms
	tot := t.Compute()
	number := proposal.NumberLabel(p.Number)
	d := pdfdoc.New(pdfdoc.Options{Title: "Proposta comercial Didax nº " + number + " · " + c.Name})
	navy, muted, violet := pdfdoc.Ptr(pdfdoc.Navy), pdfdoc.Ptr(pdfdoc.Muted), pdfdoc.Ptr(pdfdoc.Violet)

	issued := p.SentAt
	if issued.IsZero() {
		issued = now
	}
	meta := fmt.Sprintf("Nº %s · emitida em %s · válida até %s", number, issued.In(statementZone).Format("02/01/2006"), dateBR(t.ValidUntil))
	if p.CreatedBy != "" {
		meta += " · preparada por " + p.CreatedBy
	}
	if p.Status == proposal.StatusDraft {
		meta += " · RASCUNHO"
	}
	d.Logo(8, 3)
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Proposta comercial", Size: 18, Style: pdfdoc.Bold, Color: navy},
		pdfdoc.Para{Text: meta, Size: 9, Color: muted, Before: 1},
		pdfdoc.Rule{Color: pdfdoc.Violet, Thickness: 0.8, Before: 3, After: 4},
	}})

	// Para quem.
	who := []pdfdoc.Item{
		pdfdoc.Para{Text: "Para", Size: 8.5, Color: muted},
		pdfdoc.Para{Text: c.Name, Size: 13, Style: pdfdoc.Bold, Color: navy, Before: 0.5},
	}
	var legal []string
	for _, v := range []string{c.LegalName, cnpjLabel(c.CNPJ), strings.Trim(c.City+"/"+c.UF, "/")} {
		if strings.TrimSpace(v) != "" {
			legal = append(legal, v)
		}
	}
	if len(legal) > 0 {
		who = append(who, pdfdoc.Para{Text: strings.Join(legal, " · "), Size: 9, Color: muted, Before: 1})
	}
	var contact []string
	for _, v := range []string{c.ContactName, c.ContactEmail, phoneBR(c.ContactPhone)} {
		if strings.TrimSpace(v) != "" {
			contact = append(contact, v)
		}
	}
	if len(contact) > 0 {
		who = append(who, pdfdoc.Para{Text: "A/C " + strings.Join(contact, " · "), Size: 9, Color: muted, Before: 1})
	}
	d.Add(pdfdoc.Block{Items: who, After: 6})

	// O que entra.
	level := ProposalLevelLabel(t)
	includes := []pdfdoc.Item{
		pdfdoc.Para{Text: "O que a escola recebe", Size: 11, Style: pdfdoc.Bold, Color: navy},
		pdfdoc.Para{Text: scopeLine(t), Size: 10, Before: 1.5},
		pdfdoc.Space(1),
	}
	for _, f := range proposal.Features(t.Package, t.Fluency) {
		includes = append(includes, pdfdoc.Para{Text: f, Size: 9.5, Hang: "•", HangW: 4, HangColor: violet, Before: 0.8})
	}
	d.Add(pdfdoc.Block{Items: includes, Keep: true, After: 6})

	// Investimento.
	invest := pdfdoc.Table{Size: 9.5, Wrap: true, Columns: []pdfdoc.TableColumn{
		{Label: "Descrição", Weight: 4.5}, {Label: "Professores", Weight: 1.3, Right: true},
		{Label: "Por professor/mês", Weight: 1.8, Right: true}, {Label: "Por mês", Weight: 1.6, Right: true},
	}}
	annual := tot.AnnualCents > 0
	if t.Mode == proposal.ModeFixed {
		if annual {
			// Valor por ano: a última coluna vira "Por ano", sem o mensal
			// arredondado que a escola não contratou.
			invest.Columns[3].Label = "Por ano"
			invest.Rows = append(invest.Rows, []string{level, thousands(t.Teachers), "—", brl(tot.AnnualCents)})
		} else {
			invest.Rows = append(invest.Rows, []string{level, thousands(t.Teachers), "—", brl(tot.MonthlyCents)})
		}
	} else {
		invest.Rows = append(invest.Rows, []string{"Didax " + proposal.PackageLabel(t.Package), thousands(t.Teachers), brl(t.LevelPriceCents), brl(t.LevelPriceCents * int64(t.Teachers))})
		if t.Fluency {
			invest.Rows = append(invest.Rows, []string{"Letramento", thousands(t.LetramentoTeachersOrAll()), brl(t.LetramentoPriceCents), brl(tot.LetramentoCents)})
		}
		if tot.DiscountCents > 0 {
			invest.Rows = append(invest.Rows, []string{fmt.Sprintf("Desconto de %d%%", t.DiscountPct), "", "", "−" + brl(tot.DiscountCents)})
		}
	}
	totalLine := fmt.Sprintf("%s por mês · contrato de %d %s · %s no total", brl(tot.MonthlyCents), t.Months, plural(t.Months, "mês", "meses"), brl(tot.TotalCents))
	if annual {
		totalLine = fmt.Sprintf("%s por ano · contrato de %d %s · %s no total", brl(tot.AnnualCents), t.Months, plural(t.Months, "mês", "meses"), brl(tot.TotalCents))
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Investimento", Size: 11, Style: pdfdoc.Bold, Color: navy},
		pdfdoc.Space(1.5), invest,
	}, Keep: true, After: 3})
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Total", Size: 8.5, Color: muted},
		pdfdoc.Para{Text: totalLine, Size: 11.5, Style: pdfdoc.Bold, Color: navy, Before: 0.5},
		pdfdoc.Para{Text: "Valores em reais.", Size: 8.5, Color: muted, Before: 1},
	}, Fill: pdfdoc.Ptr(pdfdoc.Soft), Bar: violet, Pad: 3, Keep: true, After: 6})

	// Franquia de IA.
	if tot.MonthlyCredits > 0 {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
			pdfdoc.Para{Text: "Inteligência artificial incluída", Size: 11, Style: pdfdoc.Bold, Color: navy},
			pdfdoc.Para{Text: fmt.Sprintf("Franquia de %s créditos de IA por mês (%s por professor), num saldo único da escola. "+
				"A franquia renova todo dia 1º e não acumula para o mês seguinte. Se acabar, a escola pode contratar pacotes de créditos extras; "+
				"o restante do Didax continua funcionando.", thousands(tot.MonthlyCredits), thousands(t.CreditsPerTeacher)), Size: 9.5, Before: 1.5},
		}, Keep: true, After: 6})
	}

	if t.Notes != "" {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
			pdfdoc.Para{Text: "Condições", Size: 11, Style: pdfdoc.Bold, Color: navy},
			pdfdoc.Para{Text: t.Notes, Size: 9.5, Before: 1.5},
		}, After: 6})
	}

	return d
}
