package backoffice

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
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

// File é um arquivo gerado para download.
type File struct {
	Filename string
	Body     []byte
}

// ProposalLevelLabel: "Didax Gestão".
func ProposalLevelLabel(t proposal.Terms) string {
	return "Didax " + t.LevelLabel()
}

// scopeLine: "Didax Gestão para 400 alunos, com professores ilimitados."
func scopeLine(t proposal.Terms) string {
	if t.Mode == proposal.ModeFixed {
		return ProposalLevelLabel(t) + ", com professores ilimitados."
	}
	return fmt.Sprintf("%s para %s %s, com professores ilimitados.", ProposalLevelLabel(t), thousands(t.Students), plural(t.Students, "aluno", "alunos"))
}

func thousands(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if neg {
		return "−" + s
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func cnpjLabel(c string) string {
	if len(c) != 14 {
		return ""
	}
	return fmt.Sprintf("CNPJ %s.%s.%s/%s-%s", c[:2], c[2:5], c[5:8], c[8:12], c[12:])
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
	for _, f := range proposal.Features(t.ModulesOf()) {
		includes = append(includes, pdfdoc.Para{Text: f, Size: 9.5, Hang: "•", HangW: 4, HangColor: violet, Before: 0.8})
	}
	d.Add(pdfdoc.Block{Items: includes, Keep: true, After: 6})

	// Investimento.
	invest := pdfdoc.Table{Size: 9.5, Wrap: true, Columns: []pdfdoc.TableColumn{
		{Label: "Descrição", Weight: 4.5}, {Label: "Alunos", Weight: 1.3, Right: true},
		{Label: "Por aluno/mês", Weight: 1.8, Right: true}, {Label: "Por mês", Weight: 1.6, Right: true},
	}}
	annual := tot.AnnualCents > 0
	switch {
	case t.Mode == proposal.ModeFixed && annual:
		// Valor por ano: a última coluna vira "Por ano".
		invest.Columns[3].Label = "Por ano"
		invest.Rows = append(invest.Rows, []string{level, "—", "—", brl(tot.AnnualCents)})
	case t.Mode == proposal.ModeFixed:
		invest.Rows = append(invest.Rows, []string{level, "—", "—", brl(tot.MonthlyCents)})
	default:
		invest.Rows = append(invest.Rows, []string{level, thousands(t.Students), brl(t.StudentPriceCents), brl(tot.GrossCents)})
		if tot.MinimumApplied {
			invest.Rows = append(invest.Rows, []string{"Mínimo mensal do plano", "", "", brl(t.MinimumCents)})
		}
		fixedOnly := t.AddonFixedCents
		for _, p := range t.Plans {
			if p.Corrections > 0 {
				invest.Rows = append(invest.Rows, []string{fmt.Sprintf("%s: %s correções por mês (o que sobra acumula)", p.Name, thousands(p.Corrections)),
					"", brl(p.CorrectionPriceCents) + "/correção", brl(p.CorrectionCents())})
				fixedOnly -= p.CorrectionCents()
			}
		}
		if fixedOnly > 0 {
			invest.Rows = append(invest.Rows, []string{"Planos de valor fixo", "", "", brl(fixedOnly)})
		}
		if t.Upfront {
			invest.Rows = append(invest.Rows, []string{fmt.Sprintf("Pagamento anual à vista: %d%% de desconto por ano", t.UpfrontDiscountPct), "", "", "−" + brl(tot.UpfrontDiscountCents)})
		}
	}
	if tot.PilotMonths > 0 {
		invest.Rows = append(invest.Rows, []string{fmt.Sprintf("Escola-piloto: %d%% nos %d primeiros meses (desconto total)", t.PilotDiscountPct, tot.PilotMonths), "", "", "−" + brl(tot.PilotDiscountCents)})
	}
	setup := "Implantação (uma vez, na primeira mensalidade)"
	switch {
	case t.Pilot:
		invest.Rows = append(invest.Rows, []string{setup, "", "", "isenta"})
	case t.NoSetupFee:
		invest.Rows = append(invest.Rows, []string{setup, "", "", "não cobrada"})
	case tot.SetupFeeCents > 0:
		invest.Rows = append(invest.Rows, []string{setup, "", "", brl(tot.SetupFeeCents)})
	}
	totalLine := fmt.Sprintf("%s por mês · contrato de %d %s · %s no total", brl(tot.MonthlyCents), t.Months, plural(t.Months, "mês", "meses"), brl(tot.TotalCents))
	if annual {
		totalLine = fmt.Sprintf("%s por ano · contrato de %d %s · %s no total", brl(tot.AnnualCents), t.Months, plural(t.Months, "mês", "meses"), brl(tot.TotalCents))
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Investimento", Size: 11, Style: pdfdoc.Bold, Color: navy},
		pdfdoc.Space(1.5), invest,
	}, Keep: true, After: 3})
	note := "Valores em reais."
	if t.Mode == proposal.ModePerStudent {
		note += " A cobrança conta os alunos ativos no cadastro da escola."
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Total", Size: 8.5, Color: muted},
		pdfdoc.Para{Text: totalLine, Size: 11.5, Style: pdfdoc.Bold, Color: navy, Before: 0.5},
		pdfdoc.Para{Text: note, Size: 8.5, Color: muted, Before: 1},
	}, Fill: pdfdoc.Ptr(pdfdoc.Soft), Bar: violet, Pad: 3, Keep: true, After: 6})

	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Inteligência artificial incluída", Size: 11, Style: pdfdoc.Bold, Color: navy},
		pdfdoc.Para{Text: "Os professores usam a IA do Didax à vontade, sem limite nem contador por professor. " + letramentoNote(t), Size: 9.5, Before: 1.5},
	}, Keep: true, After: 6})

	if t.Notes != "" {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
			pdfdoc.Para{Text: "Condições", Size: 11, Style: pdfdoc.Bold, Color: navy},
			pdfdoc.Para{Text: t.Notes, Size: 9.5, Before: 1.5},
		}, After: 6})
	}

	return d
}

// letramentoNote: as correções do Letramento são pagas em pacotes; se a
// proposta não tem o Letramento, ele é oferecido à parte.
func letramentoNote(t proposal.Terms) string {
	for _, m := range t.ModulesOf() {
		if m == school.ModuleProducaoTextual || m == school.ModuleRedacaoEnem {
			return "As correções do Letramento são pagas em pacotes de correções."
		}
	}
	return "O Letramento (produção textual) é contratado à parte, em pacotes de correções."
}
