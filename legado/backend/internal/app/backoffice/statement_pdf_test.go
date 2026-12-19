package backoffice_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// CR-13 / SPEC-024 EX-01: o PDF do extrato traz o mesmo conteúdo da prévia:
// movimentações agrupadas por dia com o total do dia, usos agrupados por
// pessoa, funcionalidade e dia, devolução descontada, liberação com o rótulo
// da escola e sem a observação do operador, nada em dinheiro.
func TestStatementPDF(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 12, day, hour, 0, 0, 0, time.UTC) }
	e := func(kind credits.Kind, ts time.Time, user string, n int) credits.Entry {
		return credits.Entry{ID: string(kind) + ts.String() + user, Kind: kind, At: ts, UserID: user, Feature: usage.FeatureAssessment, Credits: n, Period: "2026-12"}
	}
	grant := credits.Entry{ID: "g1", Kind: credits.KindGrant, At: at(1, 12), Credits: 500, Reason: "pacote_vendido", Note: "interno: revisar contrato", Period: "2026-12"}
	st := appcredits.Statement{
		Period: "2026-12", Current: false, Allowance: 1000, Used: 16, FromAllowance: 16, Uses: 3, Refunded: 2, Granted: 500,
		Entries: []credits.Entry{grant,
			e(credits.KindDebit, at(3, 12), "u1", 6), e(credits.KindDebit, at(3, 15), "u1", 6), e(credits.KindRefund, at(3, 15), "u1", 2),
			e(credits.KindDebit, at(4, 2), "u2", 6), // 23h do dia 3 em Brasília
		},
		ByUser:    []appcredits.StatementUser{{UserID: "u1", Name: "Ana Souza", Role: "professor", Credits: 10, Uses: 2}, {UserID: "u2", Name: "Bia", Role: "coordenador", Credits: 6, Uses: 1}},
		ByFeature: []appcredits.StatementFeature{{Feature: usage.FeatureAssessment, Credits: 16, Uses: 3}},
		Names:     map[string]string{"u1": "Ana Souza", "u2": "Bia"},
	}
	sc := &school.School{ID: "sch_x", Name: "Colégio X", LegalName: "Colégio X Ltda", CNPJ: "11222333000181",
		Address: school.Address{City: "Fortaleza", UF: "CE"}}
	d := backoffice.RenderStatementPDF(sc, st, at(10, 12))
	text := strings.Join(d.Drawn(), "\n")
	for _, want := range []string{
		"Extrato de créditos de IA · dezembro de 2026", "Mês fechado", "Colégio X", "CNPJ 11.222.333/0001-81",
		"Fortaleza/CE", "1.000", "Ana Souza", "Professor", "63%", "Gerar prova",
		"Pacote de créditos contratado", "+500", "ter., 01/12", "qui., 03/12",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF sem %q:\n%s", want, text)
		}
	}
	// Dia 3 (a Bia às 23h de Brasília cai no dia 3): cabeçalho com 3 usos e
	// −16, depois Ana e Bia em ordem alfabética, uma linha cada.
	day3 := strings.Join([]string{"qui., 03/12", "", "3", "−16",
		"Gerar prova", "Ana Souza", "2", "−10",
		"Gerar prova", "Bia", "1", "−6"}, "\n")
	if !strings.Contains(text, day3) {
		t.Errorf("dia 3 fora do formato:\n%s", text)
	}
	for _, never := range []string{"interno", "US$", "usd"} {
		if strings.Contains(text, never) {
			t.Errorf("PDF da escola com %q", never)
		}
	}
	body, err := d.Bytes()
	if err != nil || !bytes.HasPrefix(body, []byte("%PDF")) {
		t.Fatalf("PDF inválido: %v", err)
	}
}
