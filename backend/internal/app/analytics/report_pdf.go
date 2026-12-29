package analytics

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// Export é um arquivo gerado.
type Export struct {
	Filename    string
	ContentType string
	Body        []byte
}

// ReportPDF gera o PDF do relatório (F1-13) a partir do mesmo Report que a
// tela recebe: mesmos filtros, mesmas células.
func (s *Service) ReportPDF(ctx context.Context, actor lessonplan.Actor, kind string, q Query) (*Export, error) {
	rep, err := s.Report(ctx, actor, kind, q)
	if err != nil {
		return nil, err
	}
	body, err := RenderReportPDF(rep).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF do relatório", err)
	}
	return &Export{Filename: "relatorio-" + kind + "-" + strings.ReplaceAll(rep.Period.ID, "/", "-") + ".pdf", ContentType: "application/pdf", Body: body}, nil
}

// smallMark marca a linha de amostra pequena no PDF; a nota explica.
const smallMark = " *"

// summaryText é um número do resumo no PDF, com a base e a marca de amostra
// pequena: no papel não há onde tocar para ver a explicação.
func summaryText(it SummaryItem) string {
	extra := it.Base
	if it.SmallSample {
		extra = strings.TrimPrefix(extra+", amostra pequena", ", ")
	}
	if extra == "" {
		return it.Label + ": " + it.Value
	}
	return it.Label + ": " + it.Value + " (" + extra + ")"
}

// RenderReportPDF desenha o relatório. Exposto para o teste comparar as
// linhas desenhadas com as células da resposta da API.
func RenderReportPDF(rep *Report) *pdfdoc.Doc {
	d := pdfdoc.New(pdfdoc.Options{Title: rep.Title + " · Didax", Landscape: len(rep.Columns) > 6})
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: rep.Title, Size: 18, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)},
		pdfdoc.Para{Text: rep.Subtitle, Size: 9.5, Color: pdfdoc.Ptr(pdfdoc.Muted), Before: 1},
		pdfdoc.Rule{Color: pdfdoc.Violet, Thickness: 0.8, Before: 3, After: 4},
	}})
	var summary []string
	for _, it := range rep.Summary {
		summary = append(summary, summaryText(it))
	}
	d.Add(pdfdoc.Block{After: 4, Items: []pdfdoc.Item{pdfdoc.Para{Text: strings.Join(summary, "   ·   "), Size: 10, Style: pdfdoc.SemiBold}}})
	if len(rep.Rows) == 0 {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{Text: "Nada neste recorte.", Size: 10, Color: pdfdoc.Ptr(pdfdoc.Muted)}}})
	} else {
		t := pdfdoc.Table{}
		for _, c := range rep.Columns {
			t.Columns = append(t.Columns, pdfdoc.TableColumn{Label: c.Label, Weight: c.Weight, Right: c.Numeric})
		}
		for _, r := range rep.Rows {
			cells := r.Cells
			if r.SmallSample {
				// No comparativo a primeira coluna é o recorte; o nome é a segunda.
				i := 0
				if rep.Kind == ReportCompare {
					i = 1
				}
				cells = append([]string{}, r.Cells...)
				cells[i] += smallMark
			}
			t.Rows = append(t.Rows, cells)
			t.Alert = append(t.Alert, r.Alert)
		}
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{t}, After: 4})
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{Text: rep.Note, Size: 8.5, Color: pdfdoc.Ptr(pdfdoc.Muted)}}})
	return d
}
