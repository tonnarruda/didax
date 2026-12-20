// Package corrections executa a fila, a correção e o lote de folhas.
package corrections

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é registro inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
	// ErrConflict é regra de negócio impedindo a ação.
	ErrConflict = errors.New("conflito")
)

// Store persiste correções, lotes e o que a avaliação já gravou.
type Store interface {
	FindAssessment(ctx context.Context, tenantID, id string) (assessment.Assessment, error)
	ListAssessments(ctx context.Context, tenantID string) ([]assessment.Assessment, error)
	ListAttempts(ctx context.Context, tenantID, assessmentID string) ([]assessment.Attempt, error)
	ListSheets(ctx context.Context, tenantID, assessmentID string) ([]assessment.Sheet, error)
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error)
	InsertCorrection(ctx context.Context, value correction.Correction) error
	UpdateCorrection(ctx context.Context, value correction.Correction) error
	FindCorrection(ctx context.Context, tenantID, id string) (correction.Correction, error)
	ListCorrections(ctx context.Context, tenantID string) ([]correction.Correction, error)
	InsertScanBatch(ctx context.Context, value scan.Batch) error
	FindScanBatch(ctx context.Context, tenantID, id string) (scan.Batch, error)
	ListScanBatches(ctx context.Context, tenantID, assessmentID string) ([]scan.Batch, error)
	InsertScanPage(ctx context.Context, value scan.Page) error
	UpdateScanPage(ctx context.Context, value scan.Page) error
	FindScanPage(ctx context.Context, tenantID, id string) (scan.Page, error)
	ListScanPages(ctx context.Context, tenantID, batchID string) ([]scan.Page, error)
}

// QueueItem é o que falta corrigir em uma avaliação e turma.
type QueueItem struct {
	AssessmentID string
	Title        string
	ClassID      string
	ClassName    string
	Pending      int
}

// GradeInput é a correção manual do professor.
type GradeInput struct {
	Items    []correction.ItemGrade
	Feedback string
}

// FileInput é a folha enviada no lote.
type FileInput struct {
	Filename string
	QRText   string
	Readable bool
	Answers  []assessment.Answer
}

// ReviewInput identifica o aluno e as respostas da página.
type ReviewInput struct {
	StudentID string
	Answers   []assessment.Answer
}

// QuestionRow é a resposta de uma questão em todas as entregas.
type QuestionRow struct {
	CorrectionID string
	StudentID    string
	StudentName  string
	Answer       string
	Score        float64
	Status       correction.ItemStatus
}

// GradeView é a nota que o aluno vê.
type GradeView struct {
	AssessmentID string
	Title        string
	Score        float64
	Feedback     string
}

// Service executa as regras da Fase 7.
type Service struct {
	store      Store
	campus     *campus.Service
	assessments *assessments.Service
	ai         ai.FeedbackEngine
	clock      sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, assessmentSvc *assessments.Service, engine ai.FeedbackEngine, clock sys.Clock) *Service {
	if engine == nil {
		engine = ai.Fake{}
	}
	return &Service{store: store, campus: campusSvc, assessments: assessmentSvc, ai: engine, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canSeeQueue(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func canGrade(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleAdmin
}

func canScan(actor campus.Actor) bool {
	return canGrade(actor)
}

// Queue lista o que falta corrigir, por avaliação e turma.
func (s *Service) Queue(ctx context.Context, actor campus.Actor) ([]QueueItem, error) {
	if !canSeeQueue(actor) {
		return nil, ErrForbidden
	}
	if err := s.ingest(ctx, actor); err != nil {
		return nil, err
	}
	items, err := s.store.ListCorrections(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	type key struct{ assessmentID, classID string }
	grouped := map[key]*QueueItem{}
	order := []key{}
	for _, item := range items {
		exam, err := s.visibleExam(ctx, actor, item.AssessmentID)
		if err != nil {
			continue
		}
		if item.Status != correction.StatusPending {
			continue
		}
		k := key{item.AssessmentID, item.ClassID}
		if grouped[k] == nil {
			grouped[k] = &QueueItem{AssessmentID: exam.ID, Title: exam.Title, ClassID: item.ClassID, ClassName: s.className(ctx, actor, item.ClassID)}
			order = append(order, k)
		}
		grouped[k].Pending++
	}
	out := make([]QueueItem, 0, len(order))
	for _, k := range order {
		out = append(out, *grouped[k])
	}
	return out, nil
}

// List lista as entregas da avaliação.
func (s *Service) List(ctx context.Context, actor campus.Actor, assessmentID string) ([]correction.Correction, error) {
	if !canSeeQueue(actor) {
		return nil, ErrForbidden
	}
	if _, err := s.visibleExam(ctx, actor, assessmentID); err != nil {
		return nil, err
	}
	if err := s.ingest(ctx, actor); err != nil {
		return nil, err
	}
	items, err := s.store.ListCorrections(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []correction.Correction{}
	for _, item := range items {
		if item.AssessmentID == assessmentID {
			out = append(out, item)
		}
	}
	return out, nil
}

// Get devolve a entrega.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (correction.Correction, error) {
	if !canSeeQueue(actor) {
		return correction.Correction{}, ErrForbidden
	}
	item, err := s.store.FindCorrection(ctx, actor.TenantID, id)
	if err != nil {
		return correction.Correction{}, ErrNotFound
	}
	if _, err := s.visibleExam(ctx, actor, item.AssessmentID); err != nil {
		return correction.Correction{}, ErrNotFound
	}
	return item, nil
}

// Grade registra a nota por questão e conclui quando todas tiverem nota.
func (s *Service) Grade(ctx context.Context, actor campus.Actor, id string, in GradeInput) (correction.Correction, error) {
	if !canGrade(actor) {
		return correction.Correction{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return correction.Correction{}, err
	}
	now := s.clock.Now()
	for _, grade := range in.Items {
		if err := item.GradeItem(grade.Index, grade.Score, grade.Feedback, now); err != nil {
			return correction.Correction{}, errors.Join(ErrValidation, err)
		}
	}
	if err := item.Conclude(in.Feedback, now); err != nil {
		return correction.Correction{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateCorrection(ctx, item); err != nil {
		return correction.Correction{}, err
	}
	return item, nil
}

// SuggestFeedback pede o comentário da IA sem gravar a nota final.
func (s *Service) SuggestFeedback(ctx context.Context, actor campus.Actor, id string) (correction.Correction, error) {
	if !canGrade(actor) {
		return correction.Correction{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return correction.Correction{}, err
	}
	exam, err := s.store.FindAssessment(ctx, actor.TenantID, item.AssessmentID)
	if err != nil {
		return correction.Correction{}, ErrNotFound
	}
	answers := make([]string, 0, len(item.Items))
	for _, questionItem := range item.Items {
		answers = append(answers, questionItem.StudentAnswer)
	}
	text, err := s.ai.SuggestFeedback(ctx, ai.FeedbackInput{Title: exam.Title, Answers: answers})
	if err != nil {
		return correction.Correction{}, err
	}
	item.Suggest(text, s.clock.Now())
	if err := s.store.UpdateCorrection(ctx, item); err != nil {
		return correction.Correction{}, err
	}
	return item, nil
}

// ByQuestion lista as respostas de uma questão.
func (s *Service) ByQuestion(ctx context.Context, actor campus.Actor, assessmentID string, itemIndex int) ([]QuestionRow, error) {
	if !canGrade(actor) {
		return nil, ErrForbidden
	}
	listed, err := s.List(ctx, actor, assessmentID)
	if err != nil {
		return nil, err
	}
	out := []QuestionRow{}
	for _, item := range listed {
		if itemIndex < 0 || itemIndex >= len(item.Items) {
			return nil, ErrValidation
		}
		questionItem := item.Items[itemIndex]
		out = append(out, QuestionRow{
			CorrectionID: item.ID, StudentID: item.StudentID, StudentName: item.StudentName,
			Answer: questionItem.StudentAnswer, Score: questionItem.Score, Status: questionItem.Status,
		})
	}
	return out, nil
}

// StudentGrades devolve as notas concluídas do aluno.
func (s *Service) StudentGrades(ctx context.Context, actor campus.Actor) ([]GradeView, error) {
	if roleOf(actor) != identity.RoleStudent {
		return nil, ErrForbidden
	}
	st, err := s.studentOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	items, err := s.store.ListCorrections(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []GradeView{}
	for _, item := range items {
		if item.StudentID != st.ID || item.Status != correction.StatusGraded {
			continue
		}
		title := ""
		if exam, findErr := s.store.FindAssessment(ctx, actor.TenantID, item.AssessmentID); findErr == nil {
			title = exam.Title
		}
		out = append(out, GradeView{AssessmentID: item.AssessmentID, Title: title, Score: item.Score, Feedback: item.Feedback})
	}
	return out, nil
}

// CreateBatch abre o lote de folhas.
func (s *Service) CreateBatch(ctx context.Context, actor campus.Actor, assessmentID string) (scan.Batch, error) {
	if !canScan(actor) {
		return scan.Batch{}, ErrForbidden
	}
	exam, err := s.visibleExam(ctx, actor, assessmentID)
	if err != nil {
		return scan.Batch{}, err
	}
	if exam.Status != assessment.StatusPublished {
		return scan.Batch{}, ErrConflict
	}
	batch, err := scan.NewBatch(sys.NewID(), actor.TenantID, assessmentID, s.clock.Now())
	if err != nil {
		return scan.Batch{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertScanBatch(ctx, *batch); err != nil {
		return scan.Batch{}, err
	}
	return *batch, nil
}

// ListBatches lista os lotes da avaliação.
func (s *Service) ListBatches(ctx context.Context, actor campus.Actor, assessmentID string) ([]scan.Batch, error) {
	if !canScan(actor) {
		return nil, ErrForbidden
	}
	if _, err := s.visibleExam(ctx, actor, assessmentID); err != nil {
		return nil, err
	}
	return s.store.ListScanBatches(ctx, actor.TenantID, assessmentID)
}

// GetBatch devolve o lote com as páginas.
func (s *Service) GetBatch(ctx context.Context, actor campus.Actor, id string) (scan.Batch, []scan.Page, error) {
	if !canScan(actor) {
		return scan.Batch{}, nil, ErrForbidden
	}
	batch, err := s.store.FindScanBatch(ctx, actor.TenantID, id)
	if err != nil {
		return scan.Batch{}, nil, ErrNotFound
	}
	if _, err := s.visibleExam(ctx, actor, batch.AssessmentID); err != nil {
		return scan.Batch{}, nil, ErrNotFound
	}
	pages, err := s.store.ListScanPages(ctx, actor.TenantID, id)
	if err != nil {
		return scan.Batch{}, nil, err
	}
	return batch, pages, nil
}

// AddFile lê a folha e grava a página.
func (s *Service) AddFile(ctx context.Context, actor campus.Actor, batchID string, in FileInput) (scan.Page, error) {
	if !canScan(actor) {
		return scan.Page{}, ErrForbidden
	}
	batch, _, err := s.GetBatch(ctx, actor, batchID)
	if err != nil {
		return scan.Page{}, err
	}
	page, err := scan.NewPage(sys.NewID(), batch.ID, actor.TenantID, in.Filename, s.clock.Now())
	if err != nil {
		return scan.Page{}, errors.Join(ErrValidation, err)
	}
	page.Answers = in.Answers
	page.Read(scan.ReadResult{Readable: in.Readable && !strings.Contains(strings.ToLower(in.Filename), "ilegivel"), QRText: in.QRText}, s.clock.Now())
	if err := s.finishPage(ctx, actor, batch, page); err != nil {
		return scan.Page{}, err
	}
	if err := s.store.InsertScanPage(ctx, *page); err != nil {
		return scan.Page{}, err
	}
	return *page, nil
}

// ReviewPage identifica o aluno e tenta gravar a entrega.
func (s *Service) ReviewPage(ctx context.Context, actor campus.Actor, pageID string, in ReviewInput) (scan.Page, error) {
	if !canScan(actor) {
		return scan.Page{}, ErrForbidden
	}
	page, batch, err := s.ownedPage(ctx, actor, pageID)
	if err != nil {
		return scan.Page{}, err
	}
	if page.Status == scan.StatusDiscarded {
		return scan.Page{}, ErrConflict
	}
	page.StudentID = strings.TrimSpace(in.StudentID)
	if len(in.Answers) > 0 {
		page.Answers = in.Answers
	}
	page.Readable = true
	page.Reason = ""
	if err := s.finishPage(ctx, actor, batch, &page); err != nil {
		return scan.Page{}, err
	}
	if err := s.store.UpdateScanPage(ctx, page); err != nil {
		return scan.Page{}, err
	}
	return page, nil
}

// ReprocessPage lê a folha de novo.
func (s *Service) ReprocessPage(ctx context.Context, actor campus.Actor, pageID string) (scan.Page, error) {
	if !canScan(actor) {
		return scan.Page{}, ErrForbidden
	}
	page, batch, err := s.ownedPage(ctx, actor, pageID)
	if err != nil {
		return scan.Page{}, err
	}
	if page.Status == scan.StatusDiscarded {
		return scan.Page{}, ErrConflict
	}
	page.Read(scan.ReadResult{Readable: page.Readable, QRText: page.QRText}, s.clock.Now())
	if err := s.finishPage(ctx, actor, batch, &page); err != nil {
		return scan.Page{}, err
	}
	if err := s.store.UpdateScanPage(ctx, page); err != nil {
		return scan.Page{}, err
	}
	return page, nil
}

// DiscardPage descarta a folha.
func (s *Service) DiscardPage(ctx context.Context, actor campus.Actor, pageID string) error {
	if !canScan(actor) {
		return ErrForbidden
	}
	page, _, err := s.ownedPage(ctx, actor, pageID)
	if err != nil {
		return err
	}
	page.Discard(s.clock.Now())
	return s.store.UpdateScanPage(ctx, page)
}

func (s *Service) finishPage(ctx context.Context, actor campus.Actor, batch scan.Batch, page *scan.Page) error {
	if page.Status == scan.StatusNeedsReview && (page.Reason == scan.ReasonIllegible || page.Reason == scan.ReasonUnidentified) {
		return nil
	}
	sheet, studentID, err := s.resolveStudent(ctx, actor, batch.AssessmentID, page)
	if err != nil {
		return err
	}
	if studentID == "" {
		page.Status = scan.StatusNeedsReview
		page.Reason = scan.ReasonUnidentified
		return nil
	}
	page.StudentID = studentID
	if sheet.ClassID != "" {
		_ = sheet
	}
	if s.alreadyDelivered(ctx, actor.TenantID, batch.AssessmentID, studentID, page.ID) {
		page.MarkDuplicate(s.clock.Now())
		return nil
	}
	if err := s.commitDelivery(ctx, actor, batch.AssessmentID, studentID, page.Answers); err != nil {
		return err
	}
	page.Commit(studentID, s.clock.Now())
	return nil
}

func (s *Service) resolveStudent(ctx context.Context, actor campus.Actor, assessmentID string, page *scan.Page) (assessment.Sheet, string, error) {
	if page.StudentID != "" {
		return assessment.Sheet{}, page.StudentID, nil
	}
	sheets, err := s.store.ListSheets(ctx, actor.TenantID, assessmentID)
	if err != nil {
		return assessment.Sheet{}, "", err
	}
	qr := strings.TrimSpace(page.QRText)
	for _, sheet := range sheets {
		if qr != "" && (sheet.QRText == qr || sheet.Token == qr || strings.HasSuffix(qr, sheet.Token)) {
			return sheet, sheet.StudentID, nil
		}
	}
	return assessment.Sheet{}, "", nil
}

func (s *Service) alreadyDelivered(ctx context.Context, tenantID, assessmentID, studentID, pageID string) bool {
	items, err := s.store.ListCorrections(ctx, tenantID)
	if err != nil {
		return false
	}
	for _, item := range items {
		if item.AssessmentID == assessmentID && item.StudentID == studentID {
			return true
		}
	}
	batches, err := s.store.ListScanBatches(ctx, tenantID, assessmentID)
	if err != nil {
		return false
	}
	for _, batch := range batches {
		pages, listErr := s.store.ListScanPages(ctx, tenantID, batch.ID)
		if listErr != nil {
			continue
		}
		for _, page := range pages {
			if page.ID != pageID && page.StudentID == studentID && page.Status == scan.StatusCommitted {
				return true
			}
		}
	}
	return false
}

func (s *Service) commitDelivery(ctx context.Context, actor campus.Actor, assessmentID, studentID string, answers []assessment.Answer) error {
	exam, err := s.store.FindAssessment(ctx, actor.TenantID, assessmentID)
	if err != nil {
		return ErrNotFound
	}
	st, classID, err := s.studentByID(ctx, actor.TenantID, studentID, exam)
	if err != nil {
		return err
	}
	items := itemsFromExam(exam)
	corrAnswers := make([]correction.Answer, 0, len(answers))
	for _, answer := range answers {
		corrAnswers = append(corrAnswers, correction.Answer{ItemIndex: answer.ItemIndex, Text: answer.Text})
	}
	created, err := correction.New(sys.NewID(), actor.TenantID, assessmentID, studentID, classID, items, corrAnswers, s.clock.Now())
	if err != nil {
		return errors.Join(ErrValidation, err)
	}
	created.StudentName = st.Name
	created.AutoGrade(s.clock.Now())
	if allGraded(created) {
		_ = created.Conclude("", s.clock.Now())
	}
	return s.store.InsertCorrection(ctx, *created)
}

func (s *Service) ingest(ctx context.Context, actor campus.Actor) error {
	exams, err := s.store.ListAssessments(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	existing, err := s.store.ListCorrections(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, item := range existing {
		seen[item.AssessmentID+":"+item.StudentID] = true
	}
	for _, exam := range exams {
		if _, visErr := s.visibleExam(ctx, actor, exam.ID); visErr != nil {
			continue
		}
		attempts, listErr := s.store.ListAttempts(ctx, actor.TenantID, exam.ID)
		if listErr != nil {
			return listErr
		}
		for _, attempt := range attempts {
			if attempt.Status != assessment.AttemptSubmitted || seen[exam.ID+":"+attempt.StudentID] {
				continue
			}
			answers := make([]correction.Answer, 0, len(attempt.Answers))
			for _, answer := range attempt.Answers {
				answers = append(answers, correction.Answer{ItemIndex: answer.ItemIndex, Text: answer.Text})
			}
			st, classID, studentErr := s.studentByID(ctx, actor.TenantID, attempt.StudentID, exam)
			if studentErr != nil {
				continue
			}
			created, newErr := correction.New(sys.NewID(), actor.TenantID, exam.ID, attempt.StudentID, classID, itemsFromExam(exam), answers, s.clock.Now())
			if newErr != nil {
				return newErr
			}
			created.StudentName = st.Name
			created.AutoGrade(s.clock.Now())
			if allGraded(created) {
				_ = created.Conclude("", s.clock.Now())
			}
			if err := s.store.InsertCorrection(ctx, *created); err != nil {
				return err
			}
			seen[exam.ID+":"+attempt.StudentID] = true
		}
	}
	return nil
}

func (s *Service) visibleExam(ctx context.Context, actor campus.Actor, id string) (assessment.Assessment, error) {
	if s.assessments != nil {
		item, err := s.assessments.Get(ctx, actor, id)
		if err != nil {
			if errors.Is(err, assessments.ErrForbidden) {
				return assessment.Assessment{}, ErrForbidden
			}
			return assessment.Assessment{}, ErrNotFound
		}
		return item, nil
	}
	item, err := s.store.FindAssessment(ctx, actor.TenantID, id)
	if err != nil {
		return assessment.Assessment{}, ErrNotFound
	}
	return item, nil
}

func (s *Service) ownedPage(ctx context.Context, actor campus.Actor, pageID string) (scan.Page, scan.Batch, error) {
	page, err := s.store.FindScanPage(ctx, actor.TenantID, pageID)
	if err != nil {
		return scan.Page{}, scan.Batch{}, ErrNotFound
	}
	batch, err := s.store.FindScanBatch(ctx, actor.TenantID, page.BatchID)
	if err != nil {
		return scan.Page{}, scan.Batch{}, ErrNotFound
	}
	if _, err := s.visibleExam(ctx, actor, batch.AssessmentID); err != nil {
		return scan.Page{}, scan.Batch{}, ErrNotFound
	}
	return page, batch, nil
}

func (s *Service) studentOf(ctx context.Context, actor campus.Actor) (student.Student, error) {
	students, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return student.Student{}, err
	}
	for _, item := range students {
		if item.UserID == actor.UserID {
			return item, nil
		}
	}
	return student.Student{}, ErrNotFound
}

func (s *Service) studentByID(ctx context.Context, tenantID, studentID string, exam assessment.Assessment) (student.Student, string, error) {
	students, err := s.store.ListStudents(ctx, tenantID)
	if err != nil {
		return student.Student{}, "", err
	}
	var found student.Student
	for _, item := range students {
		if item.ID == studentID {
			found = item
			break
		}
	}
	if found.ID == "" {
		return student.Student{}, "", ErrNotFound
	}
	enrollments, err := s.store.ListEnrollments(ctx, tenantID)
	if err != nil {
		return student.Student{}, "", err
	}
	classes := map[string]bool{}
	for _, classID := range exam.ClassIDs {
		classes[classID] = true
	}
	classID := ""
	if len(exam.ClassIDs) > 0 {
		classID = exam.ClassIDs[0]
	}
	for _, enrollment := range enrollments {
		if enrollment.StudentID == studentID && enrollment.Status == student.EnrollmentActive && classes[enrollment.ClassID] {
			classID = enrollment.ClassID
			break
		}
	}
	return found, classID, nil
}

func (s *Service) className(ctx context.Context, actor campus.Actor, classID string) string {
	if s.campus == nil || classID == "" {
		return ""
	}
	class, err := s.campus.GetClass(ctx, actor, classID)
	if err != nil {
		return ""
	}
	return class.Name
}

func itemsFromExam(exam assessment.Assessment) []correction.Item {
	out := make([]correction.Item, 0, len(exam.Items))
	for _, item := range exam.Items {
		out = append(out, correction.Item{Prompt: item.Prompt, Type: item.Type, Answer: item.Answer, Points: item.Points})
	}
	return out
}

func allGraded(item *correction.Correction) bool {
	for _, questionItem := range item.Items {
		if questionItem.Status != correction.ItemGraded {
			return false
		}
	}
	return len(item.Items) > 0
}
