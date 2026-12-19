package scans

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/makiuchi-d/gozxing/qrcode/decoder"

	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfmerge"
)

// Export é o PDF para download.
type Export struct {
	Filename    string
	ContentType string
	Body        []byte
}

// SheetsPDF gera o PDF com uma folha por aluno (SC-01, SC-04).
func (s *Service) SheetsPDF(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string) (*Export, error) {
	asm, class, sheets, err := s.Sheets(ctx, actor, assessmentID, classID)
	if err != nil {
		return nil, err
	}
	body, err := s.renderSheets(asm, class, sheets, s.schoolName(ctx, actor.TenantID))
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar as folhas de resposta", err)
	}
	name := "folhas-" + assessments.FileSlug(asm.Title)
	if class.Name != "" {
		name += "-" + assessments.FileSlug(class.Name)
	}
	return &Export{Filename: name + ".pdf", ContentType: "application/pdf", Body: body}, nil
}

// schoolName é o nome da escola para o cabeçalho; vazio se não der para ler.
func (s *Service) schoolName(ctx context.Context, tenantID string) string {
	if s.schools == nil {
		return ""
	}
	sc, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil || sc == nil {
		return ""
	}
	return strings.TrimSpace(sc.Name)
}

// sheetInfo é o que o cabeçalho da folha mostra.
type sheetInfo struct {
	school string
	asm    *assessment.Assessment
	class  *classroom.Class
	open   []int
	// numbers: índice original da questão -> número que o aluno vê (prova
	// embaralhada, 17/12/2026; sem embaralhar, índice+1).
	numbers map[int]int
}

// newSheetInfo monta o cabeçalho da folha do aluno. Na ordem dele (prova
// embaralhada, 17/12/2026): a numeração das linhas, o rodapé e os quadros das
// páginas de discursivas seguem a folha dele.
func newSheetInfo(school string, asm *assessment.Assessment, class *classroom.Class, sh *answersheet.Sheet) sheetInfo {
	return sheetInfo{school: school, asm: asm, class: class,
		open:    answersheet.OpenItemsForStudent(asm, sh.StudentID),
		numbers: assessment.Numbers(answersheet.StudentOrder(asm, sh.StudentID))}
}

// number é o número da questão no caderno do aluno.
func (i sheetInfo) number(itemIndex int) int {
	if n, ok := i.numbers[itemIndex]; ok {
		return n
	}
	return itemIndex + 1
}

func (s *Service) renderSheets(asm *assessment.Assessment, class *classroom.Class, sheets []*answersheet.Sheet, school string) ([]byte, error) {
	return s.renderPages(asm, class, sheets, school, true, true)
}

// renderPages desenha, para cada folha, a folha de bolhas (se a prova tem
// objetiva) e as páginas de respostas discursivas (PRD correcao-unificada,
// D3). bubbles e disc escolhem o que sai.
func (s *Service) renderPages(asm *assessment.Assessment, class *classroom.Class, sheets []*answersheet.Sheet, school string, bubbles, disc bool) ([]byte, error) {
	d := pdfdoc.New(pdfdoc.Options{Title: "Folhas de resposta · " + asm.Title, NoFooter: true})
	pdf := d.PDF()
	pdf.SetAutoPageBreak(false, 0)
	first := true
	newPage := func() {
		if !first {
			pdf.AddPage()
		}
		first = false
	}
	for _, sh := range sheets {
		token := answersheet.Token(s.tokenKey, sh.ID, sh.Nonce)
		info := newSheetInfo(school, asm, class, sh)
		pages := answersheet.SplitDiscPages(answersheet.StoredDiscItems(sh, asm))
		if bubbles && len(answersheet.ObjectiveItems(sh.Items)) > 0 {
			qr, err := qrMatrix(answersheet.QRText(token))
			if err != nil {
				return nil, err
			}
			layout, ok := answersheet.LayoutByName(sh.Layout)
			if !ok {
				return nil, fmt.Errorf("versão de folha desconhecida: %q", sh.Layout)
			}
			newPage()
			drawSheet(pdf, layout, info, sh, qr)
		}
		if !disc {
			continue
		}
		for n, items := range pages {
			qr, err := qrMatrix(answersheet.PageQRText(token, n+1))
			if err != nil {
				return nil, err
			}
			newPage()
			drawDiscPage(pdf, info, sh, items, n+1, len(pages), qr)
		}
	}
	if first {
		return nil, fmt.Errorf("nenhuma página para imprimir")
	}
	return d.Bytes()
}

// qrMatrix codifica o texto do QR, sem margem (a folha deixa o espaço em branco).
func qrMatrix(text string) (*gozxing.BitMatrix, error) {
	hints := map[gozxing.EncodeHintType]interface{}{
		gozxing.EncodeHintType_ERROR_CORRECTION: decoder.ErrorCorrectionLevel_Q,
		gozxing.EncodeHintType_MARGIN:           0,
	}
	return qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 0, 0, hints)
}

// drawMarksAndQR desenha as 4 marcas de referência e o QR.
func drawMarksAndQR(pdf *fpdf.Fpdf, l answersheet.Layout, qr *gozxing.BitMatrix) {
	pdf.SetFillColor(0, 0, 0)
	for _, c := range answersheet.MarkerCenters {
		h := answersheet.MarkerSize / 2
		pdf.Rect(c.X-h, c.Y-h, answersheet.MarkerSize, answersheet.MarkerSize, "F")
	}
	// QR: módulos desenhados como retângulos (vetor, nítido em qualquer impressora).
	n := qr.GetWidth()
	mod := l.QRSize / float64(n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if qr.Get(x, y) {
				pdf.Rect(l.QRX+float64(x)*mod, l.QRY+float64(y)*mod, mod+0.02, mod+0.02, "F")
			}
		}
	}
}

// drawFooter lista as discursivas, respondidas no caderno de questões. Sem
// discursiva, o rodapé fica em branco.
func drawFooter(pdf *fpdf.Fpdf, open []int, y float64) {
	if len(open) == 0 {
		return
	}
	nums := make([]string, len(open))
	for i, v := range open {
		nums[i] = fmt.Sprint(v)
	}
	label := "Questão discursiva: " + strings.Join(nums, ", ") + " (responda na página Respostas discursivas, no fim do caderno)."
	if len(open) > 1 {
		label = "Questões discursivas: " + strings.Join(nums, ", ") + " (responda na página Respostas discursivas, no fim do caderno)."
	}
	pdf.SetTextColor(90, 100, 120)
	pdf.SetFont(pdfdoc.FontFamily, "", 7.5)
	pdf.SetXY(22, y)
	pdf.CellFormat(166, 3.5, label, "", 0, "L", false, 0, "")
}

// drawSheet desenha a folha: QR no alto à esquerda, cabeçalho ao lado,
// colunas com moldura e as letras das alternativas no topo.
func drawSheet(pdf *fpdf.Fpdf, l answersheet.Layout, info sheetInfo, sh *answersheet.Sheet, qr *gozxing.BitMatrix) {
	font := pdfdoc.FontFamily
	drawMarksAndQR(pdf, l, qr)

	// Cabeçalho, à direita do QR.
	left := l.QRX + l.QRSize + 6
	width := 190 - left
	pdf.SetTextColor(16, 23, 56)
	pdf.SetFont(font, "B", 12)
	pdf.SetXY(left, l.QRY-0.5)
	pdf.MultiCell(width, 5, clip(pdfdoc.Normalize(info.asm.Title), 80), "", "L", false)
	field := func(label, value string, bold bool, size, h float64) {
		pdf.SetX(left)
		pdf.SetFont(font, "", size)
		pdf.SetTextColor(90, 100, 120)
		lw := pdf.GetStringWidth(label) + 1.2
		pdf.CellFormat(lw, h, label, "", 0, "L", false, 0, "")
		style := ""
		if bold {
			style = "B"
		}
		pdf.SetFont(font, style, size)
		pdf.SetTextColor(16, 23, 56)
		pdf.CellFormat(width-lw, h, value, "", 1, "L", false, 0, "")
	}
	if info.school != "" {
		field("Escola:", clip(info.school, 70), false, 9, 4.6)
	}
	field("Aluno(a):", clip(sh.StudentName, 55), true, 10.5, 6)
	parts := []string{}
	if info.class.Name != "" {
		parts = append(parts, "Turma: "+info.class.Name)
	}
	if g := strings.TrimSpace(info.asm.Grade); g != "" {
		parts = append(parts, "Ano: "+g)
	}
	if subj := strings.TrimSpace(info.asm.Subject); subj != "" {
		parts = append(parts, "Disciplina: "+subj)
	}
	pdf.SetX(left)
	pdf.SetFont(font, "", 9)
	pdf.SetTextColor(16, 23, 56)
	pdf.CellFormat(width, 4.6, clip(strings.Join(parts, "   "), 95), "", 1, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetFont(font, "", 7.2)
	pdf.SetTextColor(70, 78, 95)
	pdf.MultiCell(width, 3.3, "Pinte a bolha inteira com caneta preta ou azul, uma por questão. Não rasure; "+
		"para trocar, peça outra folha. Não dobre e não escreva perto do QR Code nem dos quadrados pretos.", "", "L", false)

	// Colunas: só as usadas (até 30 questões cada), com moldura até o
	// rodapé, as letras no topo e uma linha por questão.
	objective := answersheet.ObjectiveItems(sh.Items)
	n := len(objective)
	bottom := l.GridBottom()
	for col := 0; col*l.RowsPerCol < n; col++ {
		first := col * l.RowsPerCol
		rows := n - first
		if rows > l.RowsPerCol {
			rows = l.RowsPerCol
		}
		x0 := l.ColumnX[col]
		pdf.SetDrawColor(40, 44, 56)
		pdf.SetLineWidth(0.35)
		pdf.Rect(x0, l.GridTop, l.ColumnW, bottom-l.GridTop, "D")
		// Letras do topo: as da questão com mais alternativas na coluna; só
		// V/F na coluna toda vira "V F".
		maxChoices, allTF := 0, true
		for _, it := range objective[first : first+rows] {
			if it.Choices > maxChoices {
				maxChoices = it.Choices
			}
			allTF = allTF && it.Type == question.TypeTrueFalse
		}
		head := l.SlotFor(first)
		pdf.SetTextColor(16, 23, 56)
		pdf.SetFont(font, "B", 8.5)
		for opt := 0; opt < maxChoices; opt++ {
			c := head.BubbleCenter(opt)
			label := string(rune('A' + opt))
			if allTF {
				label = optionLabel(question.TypeTrueFalse, opt)
			}
			pdf.SetXY(c.X-3, l.LabelY()-2)
			pdf.CellFormat(6, 4, label, "", 0, "C", false, 0, "")
		}
		pdf.SetLineWidth(0.2)
		pdf.SetDrawColor(190, 195, 205)
		pdf.Line(x0, l.GridTop+7.5, x0+l.ColumnW, l.GridTop+7.5)

		for r := 0; r < rows; r++ {
			it := objective[first+r]
			slot := l.SlotFor(first + r)
			pdf.SetTextColor(16, 23, 56)
			pdf.SetFont(font, "B", 8.5)
			pdf.SetXY(x0+1, slot.Y-2.2)
			pdf.CellFormat(10, 4.4, fmt.Sprintf("%d", info.number(it.ItemIndex)), "", 0, "R", false, 0, "")
			for opt := 0; opt < it.Choices; opt++ {
				c := slot.BubbleCenter(opt)
				pdf.SetDrawColor(60, 66, 80)
				pdf.SetLineWidth(0.3)
				pdf.Circle(c.X, c.Y, l.BubbleR, "D")
				// V/F numa coluna com múltipla escolha: a letra vai dentro da
				// bolha, para não confundir com o A/B do topo.
				if it.Type == question.TypeTrueFalse && !allTF {
					pdf.SetTextColor(175, 180, 190)
					pdf.SetFont(font, "", 5.5)
					pdf.SetXY(c.X-l.BubbleR, c.Y-1.4)
					pdf.CellFormat(l.BubbleR*2, 2.8, optionLabel(it.Type, opt), "", 0, "C", false, 0, "")
				}
			}
		}
	}
	if l.Grade != nil {
		drawGradeArea(pdf, l, answersheet.GradeRows(sh.Items))
	}
	drawFooter(pdf, info.open, 268)
}

// drawGradeArea desenha a Área do professor (layout v3): caixa com título e uma
// linha de nota por discursiva, duas por linha. Bolhas 0…N com o número em
// cinza dentro e a "+½" sempre na mesma coluna (RN-P2-01, P2-02).
func drawGradeArea(pdf *fpdf.Fpdf, l answersheet.Layout, rows []answersheet.Item) {
	if len(rows) == 0 {
		return
	}
	g := l.Grade
	font := pdfdoc.FontFamily
	x0, x1 := g.BlockX[0], g.BlockX[1]+g.BlockW
	pdf.SetDrawColor(40, 44, 56)
	pdf.SetLineWidth(0.35)
	pdf.Rect(x0, g.Top, x1-x0, g.BottomFor(len(rows))-g.Top, "D")
	pdf.SetFillColor(236, 239, 244)
	pdf.Rect(x0, g.Top, x1-x0, 7.5, "F")
	pdf.SetTextColor(16, 23, 56)
	pdf.SetFont(font, "B", 8.5)
	pdf.SetXY(x0+2, g.Top+1.6)
	pdf.CellFormat(70, 4.4, pdfdoc.Normalize("ÁREA DO PROFESSOR: o aluno não preenche"), "", 0, "L", false, 0, "")
	pdf.SetFont(font, "", 7)
	pdf.SetTextColor(70, 78, 95)
	pdf.SetXY(x0+72, g.Top+1.6)
	pdf.CellFormat(x1-x0-74, 4.4, pdfdoc.Normalize("Nota de cada discursiva: pinte o inteiro e, se houver meio ponto, o +½."), "", 0, "R", false, 0, "")
	for n, it := range rows {
		c0 := g.RowCenter(n, 0)
		block := g.BlockX[n%2]
		pdf.SetTextColor(16, 23, 56)
		pdf.SetFont(font, "B", 8.5)
		pdf.SetXY(block+1, c0.Y-2.2)
		pdf.CellFormat(g.BubbleOffset-4.5, 4.4, fmt.Sprintf("Q%d", it.ItemIndex+1), "", 0, "R", false, 0, "")
		draw := func(c omr.Point, label string) {
			pdf.SetDrawColor(60, 66, 80)
			pdf.SetLineWidth(0.3)
			pdf.Circle(c.X, c.Y, l.BubbleR, "D")
			pdf.SetTextColor(175, 180, 190)
			pdf.SetFont(font, "", 5.5)
			pdf.SetXY(c.X-l.BubbleR, c.Y-1.4)
			pdf.CellFormat(l.BubbleR*2, 2.8, label, "", 0, "C", false, 0, "")
		}
		for v := 0; v < it.Choices; v++ {
			draw(g.RowCenter(n, v), fmt.Sprint(v))
		}
		draw(g.HalfCenter(n, it), pdfdoc.Normalize("+½"))
	}
}

func optionLabel(t question.Type, opt int) string {
	if t == question.TypeTrueFalse {
		return [2]string{"V", "F"}[opt]
	}
	return string(rune('A' + opt))
}

func nonEmpty(values ...string) []string {
	var out []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n-1]) + "…"
}

// SheetsWithExam monta a prova impressa da turma: para cada aluno que recebe a
// avaliação, em ordem alfabética, a folha de respostas dele e depois as
// páginas da prova (PRD correcao-impressa-sem-ia, RN-P1-01 a P1-03). As
// folhas são as mesmas de SheetsPDF (mesmo registro e mesmo QR, SC-02).
//
// A prova de cada caderno é gerada para o aluno (opts com Booklet): escola,
// aluno e turma impressos no cabeçalho, instruções de onde responder e as
// questões na ordem dele (prova embaralhada), a mesma da folha de bolhas e
// das páginas de discursivas.
func (s *Service) SheetsWithExam(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string, opts assessments.ExportOptions) (*Export, error) {
	asm, class, sheets, err := s.Sheets(ctx, actor, assessmentID, classID)
	if err != nil {
		return nil, err
	}
	school := s.schoolName(ctx, actor.TenantID)
	parts := make([][]byte, 0, 2*len(sheets))
	hasBubbles := len(sheets) > 0 && len(answersheet.ObjectiveItems(sheets[0].Items)) > 0
	hasDisc := len(answersheet.DiscursivePages(asm)) > 0
	for _, sh := range sheets {
		// Caderno do aluno: folha de bolhas, prova e respostas discursivas.
		one := []*answersheet.Sheet{sh}
		if hasBubbles {
			b, err := s.renderPages(asm, class, one, school, true, false)
			if err != nil {
				return nil, lessonplan.Internal("falha ao gerar as folhas de resposta", err)
			}
			parts = append(parts, b)
		}
		examOpts := opts
		examOpts.SchoolName, examOpts.StudentName, examOpts.ClassName = school, sh.StudentName, class.Name
		examOpts.Order = answersheet.StudentOrder(asm, sh.StudentID)
		body, err := assessments.RenderBookletExamPDF(asm, examOpts)
		if err != nil {
			return nil, err
		}
		parts = append(parts, body)
		if hasDisc {
			d, err := s.renderPages(asm, class, one, school, false, true)
			if err != nil {
				return nil, lessonplan.Internal("falha ao gerar as respostas discursivas", err)
			}
			parts = append(parts, d)
		}
	}
	body, err := pdfmerge.Merge(parts)
	if err != nil {
		return nil, lessonplan.Internal("falha ao juntar a prova e as folhas", err)
	}
	name := "prova-com-folhas-" + assessments.FileSlug(asm.Title)
	if class.Name != "" {
		name += "-" + assessments.FileSlug(class.Name)
	}
	return &Export{Filename: name + ".pdf", ContentType: "application/pdf", Body: body}, nil
}

// drawDiscPage desenha a página de respostas discursivas (PRD
// correcao-unificada, D3): marcas e QR da v2, cabeçalho com o aluno e um
// quadro por discursiva, com o número, o começo do enunciado e linhas-guia.
func drawDiscPage(pdf *fpdf.Fpdf, info sheetInfo, sh *answersheet.Sheet, items []int, page, total int, qr *gozxing.BitMatrix) {
	font := pdfdoc.FontFamily
	l := answersheet.V2
	drawMarksAndQR(pdf, l, qr)
	left := l.QRX + l.QRSize + 6
	width := 190 - left
	pdf.SetTextColor(16, 23, 56)
	pdf.SetFont(font, "B", 12)
	pdf.SetXY(left, l.QRY-0.5)
	title := "Respostas discursivas"
	if total > 1 {
		title += fmt.Sprintf(" (página %d de %d)", page, total)
	}
	pdf.CellFormat(width, 6, title, "", 1, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetFont(font, "", 9)
	pdf.SetTextColor(90, 100, 120)
	pdf.CellFormat(width, 4.6, clip(pdfdoc.Normalize(info.asm.Title), 80), "", 1, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetFont(font, "B", 10.5)
	pdf.SetTextColor(16, 23, 56)
	who := sh.StudentName
	if info.class != nil && info.class.Name != "" {
		who += "  ·  " + info.class.Name
	}
	pdf.CellFormat(width, 6, clip(who, 70), "", 1, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetFont(font, "", 7.2)
	pdf.SetTextColor(70, 78, 95)
	pdf.MultiCell(width, 3.3, "Escreva a resposta de cada questão só dentro do quadro dela, com letra legível e caneta escura. "+
		"Não escreva perto do QR Code nem dos quadrados pretos.", "", "L", false)
	for _, b := range answersheet.DiscBoxes(items) {
		it := info.asm.Items[b.ItemIndex]
		pdf.SetDrawColor(40, 44, 56)
		pdf.SetLineWidth(0.35)
		pdf.Rect(b.X, b.Y, b.W, b.H, "D")
		pdf.SetXY(b.X+2, b.Y+1.5)
		pdf.SetFont(font, "B", 9.5)
		pdf.SetTextColor(16, 23, 56)
		label := fmt.Sprintf("Questão %d", info.number(b.ItemIndex))
		lw := pdf.GetStringWidth(label) + 3
		pdf.CellFormat(lw, 5, label, "", 0, "L", false, 0, "")
		pdf.SetFont(font, "", 8)
		pdf.SetTextColor(90, 100, 120)
		pdf.CellFormat(b.W-lw-4, 5, clip(pdfdoc.Normalize(it.Prompt), 95), "", 0, "L", false, 0, "")
		x, y, w, h := b.WriteArea()
		pdf.SetDrawColor(215, 218, 226)
		pdf.SetLineWidth(0.15)
		for ly := y + 8; ly < y+h-1; ly += 8 {
			pdf.Line(x+2, ly, x+w-2, ly)
		}
	}
}
