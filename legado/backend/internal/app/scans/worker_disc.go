package scans

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// processDisc lê uma página de respostas discursivas (PRD correcao-unificada,
// RN-U05 e U06): alinha pelas marcas, manda a página alinhada à IA, que
// transcreve cada quadro, e lança o texto na correção do aluno. Quadro
// ilegível manda a página para revisão; em branco vale 0 depois.
//
// Os quadros da página seguem a ordem do aluno da folha (prova embaralhada,
// 17/12/2026); a ordem impressa precisa ser a de agora, senão a página é de
// uma impressão anterior (SC-05).
func (s *Service) processDisc(ctx context.Context, p *scan.Page, im *omr.Image, qrCenter omr.Point, asm *assessment.Assessment, sheet *answersheet.Sheet, page int, retry func(error)) {
	now := s.clock.Now()
	pages := answersheet.DiscursivePagesForStudent(asm, sheet.StudentID)
	if page > len(pages) || !answersheet.SameDiscItems(sheet, asm) {
		p.Fail(scan.ReasonLayoutChanged, now)
		return
	}
	p.DiscPage = page
	numbers := sheetNumbers(asm, sheet)
	res, err := omr.Read(im, answersheet.DiscTemplate(), qrCenter)
	if err != nil {
		if errors.Is(err, omr.ErrNoMarkers) {
			p.Fail(scan.ReasonNoMarkers, now)
			return
		}
		p.Fail(scan.ReasonProcessing, now)
		p.LastError = err.Error()
		return
	}
	if len(res.Normalized) > 0 && !p.Normalized {
		key := strings.TrimSuffix(strings.TrimSuffix(p.ImageKey, ".jpg"), ".png") + "-discursivas.jpg"
		if err := s.store.Put(ctx, key, res.Normalized, "image/jpeg"); err != nil {
			retry(err)
			return
		}
		_ = s.store.Delete(ctx, p.ImageKey)
		p.ImageKey, p.ImageType, p.Normalized = key, "image/jpeg", true
	}
	p.Sharpness = res.Sharpness
	if res.Blurry {
		p.Answers = numbered(writtenPlaceholders(pages[page-1]), numbers)
		p.Status, p.Reason = scan.StatusNeedsReview, scan.ReasonBlurry
		return
	}
	if s.handwriting == nil {
		p.Fail(scan.ReasonProcessing, now)
		p.LastError = "transcrição da letra indisponível"
		return
	}
	data, _, err := s.store.Get(ctx, p.ImageKey)
	if err != nil {
		retry(err)
		return
	}
	chargeKey := "transcricao:" + p.ID
	if s.charger != nil {
		if err := s.charger.ChargeTranscription(ctx, p.TenantID, p.OwnerID, chargeKey); err != nil {
			p.Answers = numbered(writtenPlaceholders(pages[page-1]), numbers)
			p.Status, p.Reason, p.LastError = scan.StatusNeedsReview, scan.ReasonNoCredits, err.Error()
			return
		}
	}
	in := ports.HandwritingInput{Image: data, ContentType: "image/jpeg"}
	for i, idx := range pages[page-1] {
		in.Questions = append(in.Questions, ports.HandwritingQuestion{ItemIndex: idx, Box: i + 1, Prompt: clip(asm.Items[idx].Prompt, 120)})
	}
	actx := usage.WithOrigin(ctx, usage.Origin{TenantID: p.TenantID, UserID: p.OwnerID, Feature: usage.FeatureTranscription})
	got, err := s.handwriting.TranscribeAnswers(actx, in)
	if err != nil {
		if s.charger != nil {
			s.charger.RefundTranscription(ctx, p.TenantID, chargeKey)
		}
		retry(err)
		return
	}
	p.Answers = numbered(writtenAnswers(pages[page-1], got), numbers)
	p.Reason, p.LastError = "", ""
	if p.Pending() > 0 {
		p.Status, p.Reason = scan.StatusNeedsReview, scan.ReasonIllegible
		return
	}
	s.commitWith(ctx, p, asm)
}

// writtenPlaceholders são os quadros da página sem leitura (para revisão).
func writtenPlaceholders(items []int) []scan.Answer {
	out := make([]scan.Answer, 0, len(items))
	for _, idx := range items {
		out = append(out, scan.Answer{ItemIndex: idx, Type: question.TypeOpen, Written: true, State: scan.StateUnreadable, Choice: -1})
	}
	return out
}

// writtenAnswers junta a transcrição aos quadros da página. Quadro que a IA
// não devolveu fica ilegível (vai para revisão, nunca vira em branco calado).
func writtenAnswers(items []int, got []ports.HandwritingAnswer) []scan.Answer {
	by := map[int]ports.HandwritingAnswer{}
	for _, g := range got {
		by[g.ItemIndex] = g
	}
	out := writtenPlaceholders(items)
	for i := range out {
		g, ok := by[out[i].ItemIndex]
		if !ok {
			continue
		}
		text := strings.TrimSpace(g.Text)
		switch {
		case g.State == ports.HandwritingBlank || (g.State == ports.HandwritingRead && text == ""):
			out[i].State = scan.StateBlank
		case g.State == ports.HandwritingRead:
			out[i].State, out[i].Text = scan.StateRecognized, text
		default:
			out[i].Text = text
		}
	}
	return out
}
