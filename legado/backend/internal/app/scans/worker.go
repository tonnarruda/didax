package scans

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/pkg/omr"
)

// idleWait é a espera do worker com a fila vazia; o envio acorda antes (Wake).
const idleWait = 5 * time.Second

// Run lê as páginas da fila, uma por vez, até o contexto acabar (SC-12).
func (s *Service) Run(ctx context.Context) {
	for {
		worked, err := s.ProcessNext(ctx)
		if err != nil && ctx.Err() == nil {
			s.log.Error("folhas de resposta: falha na fila", slog.String("error", err.Error()))
		}
		if worked {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-time.After(idleWait):
		}
	}
}

// ProcessNext lê a próxima página da fila. Devolve falso com a fila vazia.
func (s *Service) ProcessNext(ctx context.Context) (bool, error) {
	p, err := s.repo.ClaimScanPage(ctx, s.clock.Now(), scan.LeaseFor)
	if err != nil || p == nil {
		return false, err
	}
	start := time.Now()
	s.process(ctx, p)
	p.LeaseUntil, p.UpdatedAt = nil, s.clock.Now()
	if err := s.repo.UpdateScanPage(context.WithoutCancel(ctx), p); err != nil {
		return true, err
	}
	s.log.Info("folha de resposta lida",
		slog.String("tenant_id", p.TenantID), slog.String("page_id", p.ID), slog.String("status", string(p.Status)),
		slog.String("reason", p.Reason), slog.Int("attempt", p.Attempts), slog.Duration("took", time.Since(start)))
	return true, nil
}

// process lê a página e decide o estado. Erro de infraestrutura (armazenamento,
// banco) devolve a página à fila até MaxAttempts.
func (s *Service) process(ctx context.Context, p *scan.Page) {
	now := s.clock.Now()
	retry := func(err error) {
		p.LastError = err.Error()
		if p.Attempts >= scan.MaxAttempts {
			p.Fail(scan.ReasonProcessing, now)
			return
		}
		p.Status = scan.StatusQueued
	}
	if p.ImageKey == "" {
		p.Fail(scan.ReasonProcessing, now)
		return
	}
	data, _, err := s.store.Get(ctx, p.ImageKey)
	if err != nil {
		retry(err)
		return
	}
	im, err := omr.Decode(data)
	data = nil
	if err != nil {
		p.Fail(scan.ReasonUnsupported, now)
		p.LastError = err.Error()
		return
	}
	text, qrCenter, err := im.FindQR()
	if err != nil {
		p.Fail(scan.ReasonInvalidQR, now)
		return
	}
	token, discPage, ok := answersheet.ParsePageQR(text)
	if !ok {
		p.Fail(scan.ReasonInvalidQR, now)
		return
	}
	sheet, err := s.sheets.FindAnswerSheetByTokenHash(ctx, p.TenantID, answersheet.HashToken(token))
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			p.Fail(scan.ReasonInvalidQR, now)
			return
		}
		retry(err)
		return
	}
	if sheet.AssessmentID != p.AssessmentID {
		p.Fail(scan.ReasonWrongAssessment, now)
		return
	}
	p.SheetID, p.StudentID, p.StudentName, p.ClassID = sheet.ID, sheet.StudentID, sheet.StudentName, sheet.ClassID
	asm, err := s.assessments.FindAssessmentByID(ctx, p.TenantID, p.AssessmentID)
	if err != nil {
		retry(err)
		return
	}
	// A folha guarda as bolhas na ordem do aluno (prova embaralhada): o
	// esperado é calculado para o aluno da folha.
	items, err := answersheet.ExpectedItems(asm, sheet.Layout, sheet.StudentID)
	if err != nil || !answersheet.SameItems(items, sheet.Items) {
		p.Fail(scan.ReasonLayoutChanged, now)
		return
	}
	class, err := s.classes.FindClassByID(ctx, p.TenantID, sheet.ClassID)
	if err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		retry(err)
		return
	}
	if class == nil || !class.HasStudent(sheet.StudentID) || !asm.VisibleTo(sheet.StudentID) {
		p.Fail(scan.ReasonStudentRemoved, now)
		return
	}
	if discPage > 0 {
		s.processDisc(ctx, p, im, qrCenter, asm, sheet, discPage, retry)
		return
	}
	layout, ok := answersheet.LayoutByName(sheet.Layout)
	if !ok {
		p.Fail(scan.ReasonOldSheet, now)
		return
	}
	res, err := omr.Read(im, layout.Template(sheet.Items), qrCenter)
	im = nil
	if err != nil {
		if errors.Is(err, omr.ErrNoMarkers) {
			p.Fail(scan.ReasonNoMarkers, now)
			return
		}
		p.Fail(scan.ReasonProcessing, now)
		p.LastError = err.Error()
		return
	}
	// Folha alinhada no lugar da foto original (SC-17).
	if len(res.Normalized) > 0 && !p.Normalized {
		key := strings.TrimSuffix(strings.TrimSuffix(p.ImageKey, ".jpg"), ".png") + "-folha.jpg"
		if err := s.store.Put(ctx, key, res.Normalized, "image/jpeg"); err != nil {
			retry(err)
			return
		}
		_ = s.store.Delete(ctx, p.ImageKey)
		p.ImageKey, p.ImageType, p.Normalized = key, "image/jpeg", true
	}
	p.Answers = numbered(sheetAnswers(sheet.Items, res.Items), sheetNumbers(asm, sheet))
	p.Sharpness, p.Reason, p.LastError = res.Sharpness, "", ""
	switch {
	case res.Blurry:
		p.Status, p.Reason = scan.StatusNeedsReview, scan.ReasonBlurry
	case p.Pending() > 0:
		p.Status, p.Reason = scan.StatusNeedsReview, scan.ReasonPendingItems
	default:
		s.commitWith(ctx, p, asm)
	}
}

// commit lança a página revisada.
func (s *Service) commit(ctx context.Context, p *scan.Page) {
	asm, err := s.assessments.FindAssessmentByID(ctx, p.TenantID, p.AssessmentID)
	if err != nil {
		p.Status, p.Reason, p.LastError = scan.StatusNeedsReview, scan.ReasonCommitBlocked, err.Error()
		return
	}
	s.commitWith(ctx, p, asm)
}

// commitWith lança a nota (SC-20). Um lançamento por vez: duas páginas da
// mesma folha nunca geram duas notas (SC-22).
func (s *Service) commitWith(ctx context.Context, p *scan.Page, asm *assessment.Assessment) {
	s.commitMu.Lock()
	defer s.commitMu.Unlock()
	choices := make(map[int][]string, len(asm.Items))
	for i, it := range asm.Items {
		choices[i] = it.Choices
	}
	sub, err := s.committer.CreateFromSheet(ctx, ownerActor(p.TenantID, p.OwnerID), corrections.SheetInput{
		AssessmentID: p.AssessmentID, ClassID: p.ClassID, StudentID: p.StudentID, StudentName: p.StudentName,
		Answers:    p.CorrectionAnswers(choices),
		OpenPoints: p.OpenPoints(), FinalWithGrades: s.gradesFinal,
		Part: pagePart(p), Items: pageItems(p),
		Attachment: correction.Attachment{Name: attachmentName(p), ContentType: p.ImageType, StorageKey: p.ImageKey},
	})
	switch {
	case err == nil:
		p.Status, p.Reason, p.LastError, p.SubmissionID = scan.StatusCommitted, "", "", sub.ID
	case errors.Is(err, corrections.ErrAlreadySubmitted):
		p.Status, p.Reason = scan.StatusDuplicate, scan.ReasonAlreadyGraded
	case lessonplan.CodeOf(err) == lessonplan.CodeNotFound:
		p.Fail(scan.ReasonStudentRemoved, s.clock.Now())
		p.LastError = err.Error()
	default:
		p.Status, p.Reason, p.LastError = scan.StatusNeedsReview, scan.ReasonCommitBlocked, err.Error()
	}
}

// pagePart é o nome da página do caderno na correção (RN-U09).
func pagePart(p *scan.Page) string {
	if p.DiscPage > 0 {
		return "Respostas discursivas " + itoa(p.DiscPage)
	}
	return corrections.PartBubbles
}

// pageItems são as questões que a página traz.
func pageItems(p *scan.Page) []int {
	out := make([]int, 0, len(p.Answers))
	for _, a := range p.Answers {
		out = append(out, a.ItemIndex)
	}
	return out
}

func attachmentName(p *scan.Page) string {
	if p.PageNumber > 1 {
		return p.FileName + " (pág. " + itoa(p.PageNumber) + ")"
	}
	return p.FileName
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// sheetNumbers é o número que o aluno viu de cada questão (índice original
// -> número), na ordem da folha dele. A v3 é anterior ao embaralhamento e foi
// impressa na ordem original.
func sheetNumbers(asm *assessment.Assessment, sheet *answersheet.Sheet) map[int]int {
	if sheet.Layout == answersheet.LayoutV3 {
		return assessment.Numbers(asm.ItemOrder(""))
	}
	return assessment.Numbers(answersheet.StudentOrder(asm, sheet.StudentID))
}

// numbered grava em cada resposta o número que o aluno viu, para a revisão
// mostrar a questão como ela saiu na folha.
func numbered(answers []scan.Answer, numbers map[int]int) []scan.Answer {
	for i := range answers {
		answers[i].Number = numbers[answers[i].ItemIndex]
	}
	return answers
}

// sheetAnswers converte a leitura do OMR nas respostas da página: uma por
// objetiva e uma por linha de nota, que junta a nota inteira e a "+½"
// (lidas como duas questões do leitor, answersheet.HalfItemBase).
func sheetAnswers(items []answersheet.Item, read []omr.ItemResult) []scan.Answer {
	byItem := make(map[int]omr.ItemResult, len(read))
	for _, r := range read {
		byItem[r.Item] = r
	}
	out := make([]scan.Answer, 0, len(items))
	for _, it := range items {
		r, ok := byItem[it.ItemIndex]
		if !ok {
			r = omr.ItemResult{Item: it.ItemIndex, Choice: -1, State: omr.StateUnreadable}
		}
		if !it.GradeRow() {
			choice := -1
			if r.State == omr.StateRecognized {
				choice = r.Choice
			}
			out = append(out, scan.Answer{ItemIndex: it.ItemIndex, Type: it.Type, State: string(r.State),
				Choice: choice, Fills: r.Fills, Confidence: r.Confidence})
			continue
		}
		h, ok := byItem[answersheet.HalfItemBase+it.ItemIndex]
		if !ok {
			h = omr.ItemResult{State: omr.StateUnreadable}
		}
		fills := append(append([]float64(nil), r.Fills...), h.Fills...)
		conf := r.Confidence
		if h.Confidence < conf {
			conf = h.Confidence
		}
		out = append(out, scan.GradeFromMarks(it.ItemIndex, it.Points, string(r.State), r.Choice, string(h.State), fills, conf))
	}
	return out
}
