package corrections

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const maxScanBytes = 12 << 20

// ScanFile é um arquivo de prova respondida a importar.
type ScanFile struct {
	StudentID   string
	StudentName string
	Filename    string
	ContentType string
	Bytes       []byte
}

// ImportInput contém o lote de scans.
type ImportInput struct {
	AssessmentID string
	ClassID      string
	Files        []ScanFile
}

// ImportError descreve falha em um arquivo do lote.
type ImportError struct {
	Index    int
	Filename string
	Message  string
}

// ImportResult agrega sucessos e erros parciais.
type ImportResult struct {
	Items  []*correction.Submission
	Errors []ImportError
}

// ImportScans importa e corrige provas escaneadas (foto/PDF) em lote.
func (s *Service) ImportScans(ctx context.Context, actor lessonplan.Actor, in ImportInput) (ImportResult, error) {
	var out ImportResult
	if err := actor.Validate(); err != nil {
		return out, err
	}
	if !lessonplan.CanCreate(actor) {
		return out, lessonplan.Forbidden("apenas professores podem importar provas")
	}
	if s.assessments == nil || s.classes == nil {
		return out, lessonplan.Internal("módulo de avaliações/turmas indisponível", nil)
	}
	if s.store == nil {
		return out, lessonplan.Internal("armazenamento de scans indisponível", nil)
	}
	if s.ai == nil {
		return out, lessonplan.AIUnavailable(nil)
	}
	in.AssessmentID = strings.TrimSpace(in.AssessmentID)
	in.ClassID = strings.TrimSpace(in.ClassID)
	if in.AssessmentID == "" || in.ClassID == "" || len(in.Files) == 0 {
		return out, lessonplan.Invalid("importação inválida",
			lessonplan.FieldError{Field: "assessment_id", Reason: "required"},
			lessonplan.FieldError{Field: "class_id", Reason: "required"},
			lessonplan.FieldError{Field: "files", Reason: "required"},
		)
	}

	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, in.AssessmentID)
	if err != nil {
		return out, err
	}
	if asm.OwnerID != actor.UserID && !lessonplan.CanViewTenant(actor) {
		return out, lessonplan.NotFound("avaliação não encontrada")
	}
	if !containsID(asm.ClassIDs, in.ClassID) {
		return out, lessonplan.Invalid("turma não vinculada à avaliação", lessonplan.FieldError{Field: "class_id", Reason: "invalid"})
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, in.ClassID)
	if err != nil {
		return out, err
	}

	scanItems := make([]ports.ScanGradeItem, 0, len(asm.Items))
	for _, item := range asm.Items {
		scanItems = append(scanItems, ports.ScanGradeItem{
			Prompt: item.Prompt, Type: string(item.Type), Choices: item.Choices,
			Answer: item.Answer, Points: item.Points,
		})
	}

	out.Items = make([]*correction.Submission, 0, len(in.Files))
	out.Errors = make([]ImportError, 0)
	for i, file := range in.Files {
		sub, ferr := s.importOneScan(ctx, actor, in.AssessmentID, in.ClassID, class.HasStudent, file, asm, scanItems)
		if ferr != nil {
			out.Errors = append(out.Errors, ImportError{Index: i, Filename: file.Filename, Message: ferr.Error()})
			continue
		}
		out.Items = append(out.Items, sub)
	}
	return out, nil
}

func (s *Service) importOneScan(
	ctx context.Context,
	actor lessonplan.Actor,
	assessmentID, classID string,
	hasStudent func(string) bool,
	file ScanFile,
	asm *assessment.Assessment,
	items []ports.ScanGradeItem,
) (*correction.Submission, error) {
	file.StudentID = strings.TrimSpace(file.StudentID)
	file.StudentName = strings.TrimSpace(file.StudentName)
	file.Filename = strings.TrimSpace(file.Filename)
	file.ContentType = strings.ToLower(strings.TrimSpace(file.ContentType))
	if file.StudentID == "" || file.StudentName == "" {
		return nil, fmt.Errorf("aluno obrigatório")
	}
	if !hasStudent(file.StudentID) {
		return nil, fmt.Errorf("aluno não pertence à turma")
	}
	if len(file.Bytes) == 0 {
		return nil, fmt.Errorf("arquivo vazio")
	}
	if len(file.Bytes) > maxScanBytes {
		return nil, fmt.Errorf("arquivo excede 12MB")
	}
	if !allowedScanType(file.ContentType, file.Filename) {
		return nil, fmt.Errorf("tipo de arquivo não suportado")
	}

	existing, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{
		AssessmentID: assessmentID, StudentID: file.StudentID,
	})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, fmt.Errorf("já existe submissão deste aluno para a prova")
	}

	key := path.Join(actor.TenantID, assessmentID, file.StudentID+"-"+s.ids.NewID("scan"))
	if err := s.store.Put(ctx, key, file.Bytes, file.ContentType); err != nil {
		return nil, fmt.Errorf("falha ao gravar arquivo: %w", err)
	}

	graded, err := s.ai.GradeFromScan(ctx, ports.ScanGradeInput{
		StudentName: file.StudentName, Title: asm.Title, Subject: asm.Subject, Grade: asm.Grade,
		Items: items, Filename: file.Filename, ContentType: file.ContentType, Data: file.Bytes,
	})
	if err != nil {
		return nil, fmt.Errorf("falha na correção por IA: %w", err)
	}

	// Nota e devolutiva vêm do prompt (IA). O gabarito automático é outro fluxo.
	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, correction.Input{
		AssessmentID: assessmentID, ClassID: classID,
		StudentID: file.StudentID, StudentName: file.StudentName,
		Answers: graded.Answers, Origin: correction.OriginImport,
		Attachments: []correction.Attachment{{
			Name: file.Filename, ContentType: file.ContentType, StorageKey: key,
		}},
	}, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := value.Grade(graded.Score, graded.Feedback, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// GetAttachment devolve bytes de um anexo da submissão.
func (s *Service) GetAttachment(ctx context.Context, actor lessonplan.Actor, id string, index int) ([]byte, string, error) {
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, "", err
	}
	if index < 0 || index >= len(value.Attachments) {
		return nil, "", lessonplan.NotFound("anexo não encontrado")
	}
	if s.store == nil {
		return nil, "", lessonplan.Internal("armazenamento de scans indisponível", nil)
	}
	att := value.Attachments[index]
	data, _, err := s.store.Get(ctx, att.StorageKey)
	if err != nil {
		return nil, "", lessonplan.NotFound("anexo não encontrado")
	}
	ct := att.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	return data, ct, nil
}

func allowedScanType(contentType, filename string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/webp", "application/pdf":
		return true
	}
	lower := strings.ToLower(filename)
	return strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") ||
		strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".webp") ||
		strings.HasSuffix(lower, ".pdf")
}
