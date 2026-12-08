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
	body, err := s.renderSheets(asm, class, sheets)
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar as folhas de resposta", err)
	}
	name := "folhas-" + assessments.FileSlug(asm.Title)
	if class.Name != "" {
		name += "-" + assessments.FileSlug(class.Name)
	}
	return &Export{Filename: name + ".pdf", ContentType: "application/pdf", Body: body}, nil
}

func (s *Service) renderSheets(asm *assessment.Assessment, class *classroom.Class, sheets []*answersheet.Sheet) ([]byte, error) {
	d := pdfdoc.New(pdfdoc.Options{Title: "Folhas de resposta · " + asm.Title, NoFooter: true})
	pdf := d.PDF()
	pdf.SetAutoPageBreak(false, 0)
	open := answersheet.OpenItems(asm)
	for i, sh := range sheets {
		if i > 0 {
			pdf.AddPage()
		}
		qr, err := qrMatrix(answersheet.QRText(answersheet.Token(s.tokenKey, sh.ID, sh.Nonce)))
		if err != nil {
			return nil, err
		}
		drawSheet(pdf, asm, class, sh, qr, open)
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

func drawSheet(pdf *fpdf.Fpdf, asm *assessment.Assessment, class *classroom.Class, sh *answersheet.Sheet, qr *gozxing.BitMatrix, open []int) {
	font := pdfdoc.FontFamily
	// Marcas de referência (SC-04).
	pdf.SetFillColor(0, 0, 0)
	for _, c := range answersheet.MarkerCenters {
		h := answersheet.MarkerSize / 2
		pdf.Rect(c.X-h, c.Y-h, answersheet.MarkerSize, answersheet.MarkerSize, "F")
	}
	// QR: módulos desenhados como retângulos (vetor, nítido em qualquer impressora).
	n := qr.GetWidth()
	mod := answersheet.QRSize / float64(n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if qr.Get(x, y) {
				pdf.Rect(answersheet.QRX+float64(x)*mod, answersheet.QRY+float64(y)*mod, mod+0.02, mod+0.02, "F")
			}
		}
	}

	// Cabeçalho.
	left, width := 22.0, answersheet.QRX-22.0-6
	pdf.SetTextColor(16, 23, 56)
	pdf.SetFont(font, "B", 12.5)
	pdf.SetXY(left, 21)
	pdf.MultiCell(width, 5.4, clip(pdfdoc.Normalize(asm.Title), 90), "", "L", false)
	pdf.SetTextColor(90, 100, 120)
	pdf.SetFont(font, "", 8.5)
	meta := strings.Join(nonEmpty(asm.Subject, asm.Grade, class.Name), " · ")
	pdf.SetX(left)
	pdf.CellFormat(width, 4.5, meta, "", 1, "L", false, 0, "")
	pdf.SetTextColor(16, 23, 56)
	pdf.SetFont(font, "B", 10.5)
	pdf.SetX(left)
	pdf.CellFormat(width, 6.5, "Aluno(a): "+clip(sh.StudentName, 60), "", 1, "L", false, 0, "")
	pdf.SetTextColor(70, 78, 95)
	pdf.SetFont(font, "", 7.6)
	pdf.SetX(left)
	pdf.MultiCell(width, 3.6, "Pinte a bolha inteira com caneta preta ou azul, uma por questão. Para trocar, peça outra folha ao professor. "+
		"Não dobre a folha e não escreva perto do QR Code nem dos quadrados pretos.", "", "L", false)
	pdf.SetDrawColor(200, 205, 215)
	pdf.SetLineWidth(0.2)
	pdf.Line(22, answersheet.GridTop-5, 188, answersheet.GridTop-5)

	// Bolhas.
	for i, it := range sh.Items {
		slot := answersheet.SlotFor(i)
		pdf.SetTextColor(16, 23, 56)
		pdf.SetFont(font, "B", 9)
		pdf.SetXY(slot.X-2, slot.Y-2.5)
		pdf.CellFormat(9, 5, fmt.Sprintf("%d", it.ItemIndex+1), "", 0, "R", false, 0, "")
		for opt := 0; opt < it.Choices; opt++ {
			c := slot.BubbleCenter(opt)
			pdf.SetDrawColor(60, 66, 80)
			pdf.SetLineWidth(0.3)
			pdf.Circle(c.X, c.Y, answersheet.BubbleR, "D")
			pdf.SetTextColor(175, 180, 190)
			pdf.SetFont(font, "", 6)
			pdf.SetXY(c.X-answersheet.BubbleR, c.Y-1.5)
			pdf.CellFormat(answersheet.BubbleR*2, 3, optionLabel(it.Type, opt), "", 0, "C", false, 0, "")
		}
	}

	// Rodapé.
	pdf.SetTextColor(90, 100, 120)
	pdf.SetFont(font, "", 7.5)
	pdf.SetXY(22, 275)
	if len(open) > 0 {
		nums := make([]string, len(open))
		for i, v := range open {
			nums[i] = fmt.Sprint(v)
		}
		label := "Questão discursiva: " + strings.Join(nums, ", ") + " (responda no caderno de questões)."
		if len(open) > 1 {
			label = "Questões discursivas: " + strings.Join(nums, ", ") + " (responda no caderno de questões)."
		}
		pdf.CellFormat(166, 3.5, label, "", 2, "L", false, 0, "")
		pdf.SetX(22)
	}
	pdf.CellFormat(166, 3.5, "Didax · folha de respostas "+answersheet.LayoutV1+" · cada folha é de um só aluno: não faça cópias.", "", 0, "L", false, 0, "")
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
