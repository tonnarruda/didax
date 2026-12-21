package backoffice

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

func TestProposalPDFText(t *testing.T) {
	p := proposal.Proposal{
		Number: 7, Status: proposal.StatusSent, CreatedBy: "Ops",
		SentAt:   time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC),
		Customer: proposal.Customer{Name: "Colégio Exemplo", CNPJ: "12345678000190", City: "Fortaleza", UF: "CE", ContactName: "Maria", ContactPhone: "85999990000"},
		Terms: proposal.Terms{Mode: proposal.ModePerStudent, Package: "gestao", Students: 400,
			StudentPriceCents: 790, MinimumCents: 149_000, SetupFeeCents: 150_000,
			Months: 12, ValidUntil: "2027-01-15", Notes: "Pagamento por boleto."},
	}
	text := strings.Join(RenderProposalPDF(p, time.Now()).Drawn(), "\n")
	for _, want := range []string{
		"Nº 0007 · emitida em 10/12/2026 · válida até 15/01/2027",
		"CNPJ 12.345.678/0001-90", "(85) 99999-0000",
		"Didax Gestão para 400 alunos, com professores ilimitados.",
		"Portal dos responsáveis", "R$ 7,90",
		// 400 × 7,90 = 3.160 por mês; 12 meses + 1.500 de implantação.
		"R$ 3.160,00 por mês · contrato de 12 meses · R$ 39.420,00 no total",
		"Implantação (uma vez, na primeira mensalidade)", "R$ 1.500,00",
		"pacotes de correções", "Pagamento por boleto.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("faltou %q", want)
		}
	}
	// Conta interna do Didax não vai para a escola.
	for _, no := range []string{"RASCUNHO", "custo", "margem", "câmbio", "15%", "crédito", "Avaliação de fluência leitora"} {
		if strings.Contains(text, no) {
			t.Errorf("PDF traz %q", no)
		}
	}
	p.Status = proposal.StatusDraft
	if text := strings.Join(RenderProposalPDF(p, time.Now()).Drawn(), "\n"); !strings.Contains(text, "RASCUNHO") {
		t.Error("rascunho sem marca")
	}

	// Escola pequena no mínimo, escola-piloto: implantação isenta e desconto nos 3 primeiros meses.
	small := p
	small.Terms.Package, small.Terms.Students, small.Terms.StudentPriceCents, small.Terms.MinimumCents = "core", 150, 490, 99_000
	small.Terms.Pilot, small.Terms.PilotMonths, small.Terms.PilotDiscountPct = true, 3, 50
	text = strings.Join(RenderProposalPDF(small, time.Now()).Drawn(), "\n")
	for _, want := range []string{"Mínimo mensal do plano", "R$ 990,00", "Escola-piloto: 50% nos 3 primeiros meses", "−R$ 1.485,00", "isenta"} {
		if !strings.Contains(text, want) {
			t.Errorf("piloto: faltou %q", want)
		}
	}

	// Valor fechado anual (prefeitura): o PDF fala em ano, sem o mensal arredondado.
	p.Terms.Mode, p.Terms.FixedCents, p.Terms.FixedPeriod, p.Terms.SetupFeeCents = proposal.ModeFixed, 6_500_000, proposal.PeriodYear, 0
	text = strings.Join(RenderProposalPDF(p, time.Now()).Drawn(), "\n")
	for _, want := range []string{"Por ano", "R$ 65.000,00 por ano · contrato de 12 meses · R$ 65.000,00 no total"} {
		if !strings.Contains(text, want) {
			t.Errorf("anual: faltou %q", want)
		}
	}
	if strings.Contains(text, "5.416,67") || strings.Contains(text, "65.000,04") {
		t.Error("anual: PDF traz o mensal arredondado")
	}
}
