package plans

import (
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// renderPDF monta o plano em PDF com as mesmas seções e a mesma ordem do HTML.
func renderPDF(p *lessonplan.Plan, head exportHead) ([]byte, error) {
	out, err := buildPlanPDF(p, head).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF do plano", err)
	}
	return out, nil
}

var (
	pdfNavy   = pdfdoc.Ptr(pdfdoc.Navy)
	pdfMuted  = pdfdoc.Ptr(pdfdoc.Muted)
	pdfViolet = pdfdoc.Ptr(pdfdoc.Violet)
)

func buildPlanPDF(p *lessonplan.Plan, head exportHead) *pdfdoc.Doc {
	d := pdfdoc.New(pdfdoc.Options{Title: p.Info.Title})
	c := p.Content

	// Timbre: o logo do Didax acima do título.
	d.Logo(7, 3)
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: p.Info.Title, Size: 20, Style: pdfdoc.Bold, Color: pdfNavy, LineSpacing: 1.25},
		pdfdoc.Rule{Color: pdfdoc.Violet, Thickness: 1, Before: 3, After: 5},
	}})

	var meta []pdfdoc.Item
	field := func(label, value string) {
		if strings.TrimSpace(value) != "" {
			meta = append(meta, pdfdoc.Para{Text: label + ": " + value, Size: 10})
		}
	}
	field("Escola", head.School)
	field(head.classesLabel(), strings.Join(head.Classes, ", "))
	field("Disciplina", p.Info.Subject)
	field("Série", p.Info.Grade)
	if p.Info.DurationMinutes > 0 {
		field("Tempo previsto", fmt.Sprintf("%d minutos", p.Info.DurationMinutes))
	}
	if len(meta) > 0 {
		d.Add(pdfdoc.Block{Items: meta, Keep: true, Pad: 4, Fill: pdfdoc.Ptr(pdfdoc.Soft), After: 2})
	}

	pdfList(d, "Objetivos", c.Objectives)
	pdfRefs(d, "Competências BNCC", c.Competencies)
	pdfRefs(d, "Habilidades BNCC", c.Skills)
	pdfText(d, "Conteúdo programático", c.Syllabus)
	pdfText(d, "Metodologia", c.Methodology)
	pdfAnnual(d, c.Annual)

	if len(c.Stages) > 0 {
		pdfHeading(d, "Desenvolvimento da aula")
		for _, s := range c.Stages {
			title := s.Name
			if s.DurationMinutes > 0 {
				title += fmt.Sprintf("  ·  %d min", s.DurationMinutes)
			}
			items := []pdfdoc.Item{pdfdoc.Para{Text: title, Size: 11, Style: pdfdoc.Bold, Color: pdfNavy}}
			if strings.TrimSpace(s.Description) != "" {
				items = append(items, pdfdoc.Para{Text: s.Description, Size: 10.5, Before: 1})
			}
			if strings.TrimSpace(s.TeacherScript) != "" {
				items = append(items, pdfdoc.Para{Text: "Professor: " + s.TeacherScript, Size: 10.5, Before: 1})
			}
			if strings.TrimSpace(s.StudentAction) != "" {
				items = append(items, pdfdoc.Para{Text: "Alunos: " + s.StudentAction, Size: 10.5, Before: 1})
			}
			if len(s.Skills) > 0 {
				items = append(items, pdfdoc.Para{Text: "BNCC: " + strings.Join(s.Skills, ", "), Size: 9.5, Color: pdfMuted, Before: 1})
			}
			d.Add(pdfdoc.Block{Items: items, Keep: true, Bar: pdfdoc.Ptr(pdfdoc.Hex("#eceaf4")), After: 4})
		}
	}

	pdfList(d, "Recursos", c.Resources)
	pdfList(d, "Avaliação", c.Assessment)

	if len(c.Activities) > 0 {
		pdfHeading(d, "Atividades")
		for _, a := range c.Activities {
			text := a.Title
			if a.DurationMinutes > 0 {
				text += fmt.Sprintf(" (%d min)", a.DurationMinutes)
			}
			if strings.TrimSpace(a.Description) != "" {
				text += " — " + a.Description
			}
			d.Add(pdfdoc.Block{Keep: true, After: 1, Items: []pdfdoc.Item{pdfBullet(text)}})
		}
	}

	pdfText(d, "Tarefa de casa", c.Homework)
	pdfText(d, "Observações", c.Notes)
	return d
}

// pdfHeading é um título de seção; fica preso ao conteúdo seguinte porque o
// bloco seguinte é Keep e o título é pequeno (não sobra título sozinho no fim
// da página na maioria dos casos).
func pdfHeading(d *pdfdoc.Doc, title string) {
	d.Add(pdfdoc.Block{Keep: true, Items: []pdfdoc.Item{
		pdfdoc.Space(5),
		pdfdoc.Para{Text: title, Size: 13, Style: pdfdoc.Bold, Color: pdfNavy},
		pdfdoc.Space(2),
	}})
}

func pdfBullet(text string) pdfdoc.Para {
	return pdfdoc.Para{Text: text, Size: 10.5, Hang: "•", HangW: 5, HangColor: pdfViolet, Indent: 1}
}

func pdfList(d *pdfdoc.Doc, heading string, items []string) {
	if len(items) == 0 {
		return
	}
	pdfHeading(d, heading)
	for _, it := range items {
		d.Add(pdfdoc.Block{Keep: true, After: 1, Items: []pdfdoc.Item{pdfBullet(it)}})
	}
}

func pdfRefs(d *pdfdoc.Doc, heading string, refs []lessonplan.BNCCRef) {
	if len(refs) == 0 {
		return
	}
	pdfHeading(d, heading)
	for _, r := range refs {
		text := r.Code
		if r.Description != "" {
			text += " — " + r.Description
		}
		d.Add(pdfdoc.Block{Keep: true, After: 1, Items: []pdfdoc.Item{pdfBullet(text)}})
	}
}

func pdfText(d *pdfdoc.Doc, heading, text string) {
	text = pdfdoc.Normalize(text)
	if text == "" {
		return
	}
	pdfHeading(d, heading)
	for _, para := range strings.Split(text, "\n\n") {
		if para = strings.TrimSpace(para); para != "" {
			d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{Text: para, Size: 10.5}}, After: 2})
		}
	}
}

func pdfAnnual(d *pdfdoc.Doc, a *lessonplan.Annual) {
	if a == nil {
		return
	}
	for _, p := range a.Periods {
		title := p.Name
		if r := periodRange(p); r != "" {
			title += "  ·  " + r
		}
		pdfHeading(d, title)
		for _, u := range p.Units {
			utitle := u.Title
			if u.Lessons > 0 {
				utitle += "  ·  " + lessonsLabel(u.Lessons)
			}
			items := []pdfdoc.Item{pdfdoc.Para{Text: utitle, Size: 11, Style: pdfdoc.Bold, Color: pdfNavy}}
			for _, c := range u.Contents {
				items = append(items, pdfBullet(c))
			}
			if len(u.Skills) > 0 {
				codes := make([]string, 0, len(u.Skills))
				for _, s := range u.Skills {
					codes = append(codes, s.Code)
				}
				items = append(items, pdfdoc.Para{Text: "Habilidades BNCC: " + strings.Join(codes, ", "), Size: 9.5, Color: pdfMuted, Before: 1})
			}
			if strings.TrimSpace(u.Methodology) != "" {
				items = append(items, pdfdoc.Para{Text: "Metodologia: " + u.Methodology, Size: 10.5, Before: 1})
			}
			d.Add(pdfdoc.Block{Items: items, Keep: true, Bar: pdfdoc.Ptr(pdfdoc.Hex("#eceaf4")), After: 4})
		}
		if len(p.Assessment) > 0 {
			d.Add(pdfdoc.Block{Keep: true, Items: []pdfdoc.Item{pdfdoc.Para{Text: "Avaliação do período", Size: 11, Style: pdfdoc.Bold, Color: pdfNavy, Before: 2}}, After: 1})
			for _, x := range p.Assessment {
				d.Add(pdfdoc.Block{Keep: true, After: 1, Items: []pdfdoc.Item{pdfBullet(x)}})
			}
		}
	}
}
