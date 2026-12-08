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
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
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
}

func (s *Service) renderSheets(asm *assessment.Assessment, class *classroom.Class, sheets []*answersheet.Sheet, school string) ([]byte, error) {
	d := pdfdoc.New(pdfdoc.Options{Title: "Folhas de resposta · " + asm.Title, NoFooter: true})
	pdf := d.PDF()
	pdf.SetAutoPageBreak(false, 0)
	info := sheetInfo{school: school, asm: asm, class: class, open: answersheet.OpenItems(asm)}
	for i, sh := range sheets {
		if i > 0 {
			pdf.AddPage()
		}
		qr, err := qrMatrix(answersheet.QRText(answersheet.Token(s.tokenKey, sh.ID, sh.Nonce)))
		if err != nil {
			return nil, err
		}
		layout, ok := answersheet.LayoutByName(sh.Layout)
		if !ok {
			return nil, fmt.Errorf("versão de folha desconhecida: %q", sh.Layout)
		}
		drawSheet(pdf, layout, info, sh, qr)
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
	label := "Questão discursiva: " + strings.Join(nums, ", ") + " (responda no caderno de questões)."
	if len(open) > 1 {
		label = "Questões discursivas: " + strings.Join(nums, ", ") + " (responda no caderno de questões)."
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
	n := len(sh.Items)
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
		for _, it := range sh.Items[first : first+rows] {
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
			it := sh.Items[first+r]
			slot := l.SlotFor(first + r)
			pdf.SetTextColor(16, 23, 56)
			pdf.SetFont(font, "B", 8.5)
			pdf.SetXY(x0+1, slot.Y-2.2)
			pdf.CellFormat(10, 4.4, fmt.Sprintf("%d", it.ItemIndex+1), "", 0, "R", false, 0, "")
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
	drawFooter(pdf, info.open, 268)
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
