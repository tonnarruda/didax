package materials

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// ExportPDF exporta o material em PDF: slides numa página paisagem por slide,
// sem as notas do professor nem o gabarito do quiz (como a impressão); os
// demais materiais em A4 retrato.
func (s *Service) ExportPDF(ctx context.Context, actor lessonplan.Actor, id string) (*Export, error) {
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	var d *pdfdoc.Doc
	if len(value.Slides) > 0 {
		d = buildSlidesPDF(value)
	} else {
		d = buildDocumentPDF(value)
	}
	body, err := d.Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF do material", err)
	}
	return &Export{Filename: fileSlug(value.Title) + ".pdf", ContentType: "application/pdf", Body: body}, nil
}

// fileSlug reduz o título a um nome de arquivo ASCII (o nome vai no cabeçalho
// Content-Disposition, que não aceita acento sem codificação).
func fileSlug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if r2, ok := unaccent[r]; ok {
			r = r2
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "material"
	}
	return out
}

var unaccent = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'é': 'e', 'ê': 'e', 'è': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ò': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c', 'ñ': 'n',
}

func buildDocumentPDF(value *material.Material) *pdfdoc.Doc {
	d := pdfdoc.New(pdfdoc.Options{Title: value.Title})
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: value.Title, Size: 20, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy), LineSpacing: 1.25},
		pdfdoc.Rule{Color: pdfdoc.Violet, Thickness: 1, Before: 3, After: 5},
	}})
	for _, item := range value.Outline {
		d.Add(pdfdoc.Block{Keep: true, After: 1, Items: []pdfdoc.Item{
			pdfdoc.Para{Text: item, Size: 10.5, Hang: "•", HangW: 5, HangColor: pdfdoc.Ptr(pdfdoc.Violet), Indent: 1},
		}})
	}
	if len(value.Outline) > 0 {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Space(4)}})
	}
	for _, para := range strings.Split(pdfdoc.Normalize(value.Body), "\n\n") {
		if para = strings.TrimSpace(para); para != "" {
			d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{Text: para, Size: 10.5}}, After: 2.5})
		}
	}
	return d
}

// slideTheme são as cores de cada tema, as mesmas do front (Slides.css) e do
// HTML exportado.
type slideTheme struct{ bg, ink, strong, accent, soft pdfdoc.Color }

var slideThemes = map[material.Theme]slideTheme{
	material.ThemeClassic: {pdfdoc.Hex("#ffffff"), pdfdoc.Hex("#2e3552"), pdfdoc.Hex("#101738"), pdfdoc.Hex("#5138cd"), pdfdoc.Hex("#efecfb")},
	material.ThemeDark:    {pdfdoc.Hex("#14182b"), pdfdoc.Hex("#d7dbeb"), pdfdoc.Hex("#ffffff"), pdfdoc.Hex("#a79bff"), pdfdoc.Hex("#232842")},
	material.ThemeSky:     {pdfdoc.Hex("#eef5ff"), pdfdoc.Hex("#23405e"), pdfdoc.Hex("#0d2a4a"), pdfdoc.Hex("#2f7de1"), pdfdoc.Hex("#dbe9fb")},
	material.ThemeNature:  {pdfdoc.Hex("#f3f7ef"), pdfdoc.Hex("#2f4a35"), pdfdoc.Hex("#183321"), pdfdoc.Hex("#2e7d4f"), pdfdoc.Hex("#e1eedb")},
}

const (
	slidePadX   = 24.0
	slideTop    = 24.0
	slideBottom = 20.0 // reserva do rodapé
)

func buildSlidesPDF(value *material.Material) *pdfdoc.Doc {
	theme, ok := slideThemes[value.Theme]
	if !ok {
		theme = slideThemes[material.ThemeClassic]
	}
	d := pdfdoc.New(pdfdoc.Options{Landscape: true, Margin: slidePadX, Title: value.Title, NoFooter: true})
	total := len(value.Slides)
	for i, s := range value.Slides {
		if i > 0 {
			d.NewPage()
		}
		drawSlide(d, value.Title, s, i+1, total, theme)
	}
	return d
}

func drawSlide(d *pdfdoc.Doc, deck string, s material.Slide, n, total int, t slideTheme) {
	p := d.PDF()
	w, h := d.PageSize()
	p.SetFillColor(t.bg.R, t.bg.G, t.bg.B)
	p.Rect(0, 0, w, h, "F")
	p.SetFillColor(t.accent.R, t.accent.G, t.accent.B)
	p.Rect(0, 0, w, 3.5, "F")

	foot := pdfdoc.Para{Text: deck, Size: 9, Color: &t.ink}
	d.DrawItems([]pdfdoc.Item{foot}, slidePadX, h-12, w/2)
	d.DrawItems([]pdfdoc.Item{pdfdoc.Para{Text: fmt.Sprintf("%d / %d", n, total), Size: 9, Color: &t.ink, Align: "R"}}, w/2, h-12, w/2-slidePadX)

	x, width := slidePadX, w-2*slidePadX
	avail := h - slideTop - slideBottom
	items := slideItems(s, t, 1)
	// Texto que não cabe encolhe até caber (ou até 60%).
	for scale := 0.9; d.MeasureItems(items, width) > avail && scale >= 0.6; scale -= 0.1 {
		items = slideItems(s, t, scale)
	}
	y := slideTop
	if s.Layout == material.LayoutCover {
		if used := d.MeasureItems(items, width); used < avail {
			y += (avail - used) / 2
		}
	}
	if s.Layout == material.LayoutCards || s.Layout == material.LayoutCompare {
		y += d.DrawItems(items, x, y, width)
		drawCards(d, s, t, x, y+4, width, h-slideBottom-(y+4))
		return
	}
	if s.Layout == material.LayoutQuote {
		head := d.DrawItems(items[:len(items)-1], x, y, width)
		q := items[len(items)-1]
		qh := d.MeasureItems([]pdfdoc.Item{q}, width-8)
		p.SetFillColor(t.accent.R, t.accent.G, t.accent.B)
		p.Rect(x, y+head+2, 1.6, qh, "F")
		d.DrawItems([]pdfdoc.Item{q}, x+8, y+head+2, width-8)
		return
	}
	d.DrawItems(items, x, y, width)
}

// slideItems monta o texto do slide (sem os cards, que são desenhados à parte)
// numa escala de fonte.
func slideItems(s material.Slide, t slideTheme, scale float64) []pdfdoc.Item {
	sz := func(v float64) float64 { return v * scale }
	var items []pdfdoc.Item
	if s.Kicker != "" {
		items = append(items, pdfdoc.Para{Text: strings.ToUpper(s.Kicker), Size: sz(13), Style: pdfdoc.Bold, Color: &t.accent}, pdfdoc.Space(2))
	}
	switch s.Layout {
	case material.LayoutCover:
		items = append(items, pdfdoc.Para{Text: s.Title, Size: sz(44), Style: pdfdoc.Bold, Color: &t.strong, LineSpacing: 1.2})
		for _, line := range s.Bullets {
			items = append(items, pdfdoc.Para{Text: line, Size: sz(21), Color: &t.ink, Before: 3})
		}
		return items
	case material.LayoutQuote:
		if s.Title != "" {
			items = append(items, pdfdoc.Para{Text: s.Title, Size: sz(32), Style: pdfdoc.Bold, Color: &t.strong, LineSpacing: 1.2}, pdfdoc.Space(4))
		}
		quote := "“" + s.Quote + "”"
		if s.Source != "" {
			quote += "\n— " + s.Source
		}
		return append(items, pdfdoc.Para{Text: quote, Size: sz(27), Color: &t.strong, LineSpacing: 1.4})
	}
	if s.Title != "" {
		items = append(items, pdfdoc.Para{Text: s.Title, Size: sz(32), Style: pdfdoc.Bold, Color: &t.strong, LineSpacing: 1.2}, pdfdoc.Space(5))
	}
	switch s.Layout {
	case material.LayoutCards, material.LayoutCompare:
		return items
	case material.LayoutQuiz:
		for i, choice := range s.Bullets {
			items = append(items, pdfdoc.Para{Text: choice, Size: sz(21), Color: &t.ink, Hang: string(rune('A'+i%26)) + ")", HangW: 10, HangColor: &t.accent, Before: 2.5})
		}
	default:
		for _, b := range s.Bullets {
			items = append(items, pdfdoc.Para{Text: b, Size: sz(21), Color: &t.ink, Hang: "•", HangW: 8, HangColor: &t.accent, Before: 2.5})
		}
	}
	return items
}

// drawCards desenha os blocos lado a lado (cards numerados ou comparação).
func drawCards(d *pdfdoc.Doc, s material.Slide, t slideTheme, x, y, width, maxH float64) {
	n := len(s.Items)
	if n == 0 {
		return
	}
	const gap, pad = 5.0, 5.0
	cw := (width - float64(n-1)*gap) / float64(n)
	build := func(item material.SlideItem, i int, scale float64) []pdfdoc.Item {
		var out []pdfdoc.Item
		if s.Layout == material.LayoutCards {
			out = append(out, pdfdoc.Space(9))
		}
		if item.Label != "" {
			out = append(out, pdfdoc.Para{Text: item.Label, Size: 17 * scale, Style: pdfdoc.Bold, Color: &t.strong})
		}
		if item.Text != "" {
			out = append(out, pdfdoc.Para{Text: item.Text, Size: 14 * scale, Color: &t.ink, Before: 1.5})
		}
		return out
	}
	scale := 1.0
	var tallest float64
	for ; scale >= 0.6; scale -= 0.1 {
		tallest = 0
		for i, item := range s.Items {
			if h := d.MeasureItems(build(item, i, scale), cw-2*pad); h > tallest {
				tallest = h
			}
		}
		if tallest+2*pad <= maxH {
			break
		}
	}
	p := d.PDF()
	for i, item := range s.Items {
		cx := x + float64(i)*(cw+gap)
		p.SetFillColor(t.soft.R, t.soft.G, t.soft.B)
		p.RoundedRect(cx, y, cw, tallest+2*pad, 3, "1234", "F")
		if s.Layout == material.LayoutCards {
			p.SetFillColor(t.accent.R, t.accent.G, t.accent.B)
			p.Circle(cx+pad+3.5, y+pad+3.5, 3.5, "F")
			d.DrawItems([]pdfdoc.Item{pdfdoc.Para{Text: fmt.Sprint(i + 1), Size: 10, Style: pdfdoc.Bold, Color: &t.bg, Align: "C", LineSpacing: 1.2}}, cx+pad, y+pad+1.4, 7)
		}
		d.DrawItems(build(item, i, scale), cx+pad, y+pad, cw-2*pad)
	}
}
