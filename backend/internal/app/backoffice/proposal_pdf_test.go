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
		Terms: proposal.Terms{Mode: proposal.ModePerTeacher, Package: "engajamento", Fluency: true, Teachers: 30,
			LevelPriceCents: 8_000, LetramentoPriceCents: 2_000, LetramentoTeachers: 8, DiscountPct: 10, CreditsPerTeacher: 100, BRLPerUSDCents: 600,
			Months: 12, ValidUntil: "2027-01-15", Notes: "Pagamento por boleto."},
	}
	text := strings.Join(RenderProposalPDF(p, time.Now()).Drawn(), "\n")
	for _, want := range []string{
		"Nº 0007 · emitida em 10/12/2026 · válida até 15/01/2027",
		"CNPJ 12.345.678/0001-90", "(85) 99999-0000",
		"Didax Engajamento para 30 professores, com Letramento para 8 deles.",
		"Portal dos responsáveis", "Avaliação de fluência leitora",
		// 80 × 30 + 20 × 8 = 2.560; 10% = 256.
		"R$ 2.400,00", "R$ 160,00", "Desconto de 10%", "−R$ 256,00",
		"R$ 2.304,00 por mês · contrato de 12 meses · R$ 27.648,00 no total",
		"3.000 créditos", "Pagamento por boleto.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("faltou %q", want)
		}
	}
	// Conta interna do Didax não vai para a escola.
	for _, no := range []string{"RASCUNHO", "custo", "margem", "câmbio", "15%"} {
		if strings.Contains(text, no) {
			t.Errorf("PDF traz %q", no)
		}
	}
	p.Status = proposal.StatusDraft
	if text := strings.Join(RenderProposalPDF(p, time.Now()).Drawn(), "\n"); !strings.Contains(text, "RASCUNHO") {
		t.Error("rascunho sem marca")
	}

	// Valor fechado anual (prefeitura): o PDF fala em ano, sem o mensal arredondado.
	p.Terms.Mode, p.Terms.FixedCents, p.Terms.FixedPeriod, p.Terms.Teachers = proposal.ModeFixed, 6_500_000, proposal.PeriodYear, 120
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
