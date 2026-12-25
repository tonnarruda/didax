// Package privacy atende os direitos do titular sobre os dados de um aluno
// (F4-03, LGPD art. 18): exportação (acesso e portabilidade), anonimização e
// exclusão. Só a administração da escola executa; tudo vai para o histórico.
package privacy

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domain "github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service executa os pedidos do titular.
type Service struct {
	store       ports.PrivacyStore
	assessments ports.AssessmentRepository
	scans       ports.BlobStorage
	audio       ports.BlobStorage
	handwriting ports.BlobStorage
	readings    ports.BlobStorage
	clock       sys.Clock
	audit       ports.AuditRecorder
	literacy    LiteracyExporter
}

// New monta o serviço. scans e audio podem ser nil (arquivo sem armazenamento
// configurado não é apagado, e o relatório conta só os apagados).
func New(store ports.PrivacyStore, assessments ports.AssessmentRepository, scans, audio ports.BlobStorage, clock sys.Clock) *Service {
	return &Service{store: store, assessments: assessments, scans: scans, audio: audio, clock: clock}
}

// WithLiteracy inclui as produções do Letramento na exportação (SPEC-023).
func (s *Service) WithLiteracy(l LiteracyExporter) *Service {
	s.literacy = l
	return s
}

// WithLiteracyFiles liga os arquivos do Letramento (fotos das redações e áudios
// das leituras), apagados na anonimização.
func (s *Service) WithLiteracyFiles(handwriting, readings ports.BlobStorage) *Service {
	s.handwriting, s.readings = handwriting, readings
	return s
}

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

func (s *Service) authorize(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Privacy, access.Manage) {
		return lessonplan.Forbidden("só a administração da escola atende os pedidos de dados de alunos (LGPD)")
	}
	return nil
}

// CatalogResult é o registro de finalidade e base legal.
type CatalogResult struct {
	Version            string            `json:"version"`
	LegalReviewPending bool              `json:"legal_review_pending"`
	Categories         []domain.Category `json:"categories"`
}

// Catalog devolve o registro de finalidade e base legal dos dados do aluno.
func (s *Service) Catalog(actor lessonplan.Actor) (*CatalogResult, error) {
	if err := s.authorize(actor); err != nil {
		return nil, err
	}
	return catalog(), nil
}

func catalog() *CatalogResult {
	return &CatalogResult{Version: domain.CatalogVersion, LegalReviewPending: domain.LegalReviewPending, Categories: domain.Catalog()}
}

func (s *Service) footprint(ctx context.Context, actor lessonplan.Actor, studentID string) (*ports.StudentFootprint, error) {
	if s.store == nil {
		return nil, lessonplan.Internal("dados de alunos indisponíveis", nil)
	}
	studentID = strings.TrimSpace(studentID)
	if studentID == "" {
		return nil, lessonplan.Invalid("aluno obrigatório", lessonplan.FieldError{Field: "student_id", Reason: "required"})
	}
	f, err := s.store.StudentFootprint(ctx, actor.TenantID, studentID)
	if err != nil {
		return nil, err
	}
	if f.Name == "" && f.Account == nil && !f.HasHistory() && len(f.Classes) == 0 {
		return nil, lessonplan.NotFound("aluno não encontrado")
	}
	return f, nil
}

// Export reúne os dados do aluno num formato estruturado (art. 18, II e V).
func (s *Service) Export(ctx context.Context, actor lessonplan.Actor, studentID string) (*Export, error) {
	if err := s.authorize(actor); err != nil {
		return nil, err
	}
	f, err := s.footprint(ctx, actor, studentID)
	if err != nil {
		return nil, err
	}
	out := buildExport(f, s.titles(ctx, actor.TenantID, f), actor.TenantID, s.clock.Now())
	if s.literacy != nil {
		if w, err := s.literacy.StudentWritings(ctx, actor.TenantID, studentID); err == nil {
			out.Writings = w
		} else {
			out.Notes = append(out.Notes, "As produções textuais do Letramento não puderam ser lidas agora; peça a exportação de novo.")
		}
		if rd, err := s.literacy.StudentReadings(ctx, actor.TenantID, studentID); err == nil {
			out.Readings = rd
		} else {
			out.Notes = append(out.Notes, "As leituras do Letramento não puderam ser lidas agora; peça a exportação de novo.")
		}
		if iv, err := s.literacy.StudentInterventions(ctx, actor.TenantID, studentID); err == nil {
			out.LiteracyInterventions = iv
		} else {
			out.Notes = append(out.Notes, "As intervenções do Letramento não puderam ser lidas agora; peça a exportação de novo.")
		}
	}
	s.record(ctx, actor, audit.PrivacyExport, f, f.Name, nil)
	return out, nil
}

// Result é o que a anonimização ou a exclusão fez.
type Result struct {
	Mode   string              `json:"mode"`
	Alias  string              `json:"alias,omitempty"`
	Report ports.ErasureReport `json:"report"`
	Kept   []string            `json:"kept"`
	Erased []string            `json:"erased"`
}

// Anonymize troca o nome do aluno pelo código anônimo e apaga o que não é
// registro da vida escolar. confirm é o nome do aluno digitado pela
// administração.
func (s *Service) Anonymize(ctx context.Context, actor lessonplan.Actor, studentID, confirm string) (*Result, error) {
	if err := s.authorize(actor); err != nil {
		return nil, err
	}
	f, err := s.footprint(ctx, actor, studentID)
	if err != nil {
		return nil, err
	}
	if !domain.ConfirmMatches(confirm, f.Name) {
		return nil, lessonplan.Invalid("para confirmar, digite o nome do aluno como aparece na turma",
			lessonplan.FieldError{Field: "confirm", Reason: "mismatch"})
	}
	alias := domain.Alias(actor.TenantID, f.StudentID)
	rep, err := s.store.AnonymizeStudent(ctx, actor.TenantID, f.StudentID, f.Name, alias)
	if err != nil {
		return nil, err
	}
	rep.FilesDeleted, rep.FilesFailed = s.deleteFiles(ctx, rep)
	res := &Result{Mode: "anonymized", Alias: alias, Report: rep}
	for _, c := range domain.Catalog() {
		if c.OnErasure == domain.FateAliased {
			res.Kept = append(res.Kept, c.Name)
		} else {
			res.Erased = append(res.Erased, c.Name)
		}
	}
	s.record(ctx, actor, audit.PrivacyAnonymize, f, alias, changes(rep))
	return res, nil
}

// Delete exclui o aluno por inteiro: só sem histórico (cadastro por engano).
// Com histórico, a escola usa Anonymize.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, studentID, confirm string) (*Result, error) {
	if err := s.authorize(actor); err != nil {
		return nil, err
	}
	f, err := s.footprint(ctx, actor, studentID)
	if err != nil {
		return nil, err
	}
	if !domain.ConfirmMatches(confirm, f.Name) {
		return nil, lessonplan.Invalid("para confirmar, digite o nome do aluno como aparece na turma",
			lessonplan.FieldError{Field: "confirm", Reason: "mismatch"})
	}
	if f.HasHistory() {
		return nil, lessonplan.Conflict(fmt.Sprintf(
			"o aluno tem registro da vida escolar (%d correção(ões), %d presença(s), %d leitura(s), %d boletim(ns), %d registro(s) no Letramento): use a anonimização, que mantém as notas sob um código",
			len(f.Submissions), len(f.Attendance), len(f.LegacyReadings), len(f.Results), f.LiteracyWorks))
	}
	rep, err := s.store.DeleteStudent(ctx, actor.TenantID, f.StudentID)
	if err != nil {
		return nil, err
	}
	// O nome sai do histórico: o rótulo da exclusão é o código.
	s.record(ctx, actor, audit.PrivacyDelete, f, domain.Alias(actor.TenantID, f.StudentID), changes(rep))
	return &Result{Mode: "deleted", Report: rep, Erased: []string{"Identificação", "Conta de acesso", "Observações pedagógicas"}}, nil
}

// deleteFiles apaga digitalizações e áudios. Uma falha não desfaz a
// anonimização: o arquivo fica sem referência e a purga periódica o apaga.
func (s *Service) deleteFiles(ctx context.Context, rep ports.ErasureReport) (deleted, failed int) {
	for _, set := range []struct {
		store ports.BlobStorage
		keys  []string
	}{{s.scans, rep.ScanFiles}, {s.audio, rep.AudioFiles}, {s.handwriting, rep.HandwritingFiles}, {s.readings, rep.ReadingAudioFiles}} {
		if set.store == nil {
			failed += len(set.keys)
			continue
		}
		for _, k := range set.keys {
			if err := set.store.Delete(ctx, k); err == nil {
				deleted++
			} else {
				failed++
			}
		}
	}
	return deleted, failed
}

func changes(rep ports.ErasureReport) []audit.Change {
	return []audit.Change{
		{Field: "Turmas", After: fmt.Sprint(rep.Classes)},
		{Field: "Correções", After: fmt.Sprint(rep.Submissions)},
		{Field: "Leituras", After: fmt.Sprint(rep.LegacyReadings + rep.Readings)},
		{Field: "Redações", After: fmt.Sprint(rep.Writings)},
		{Field: "Boletins", After: fmt.Sprint(rep.Results)},
		{Field: "Observações", After: fmt.Sprint(rep.Observations)},
		{Field: "Vínculos com responsáveis", After: fmt.Sprint(rep.GuardianLinks)},
		{Field: "Folhas de resposta", After: fmt.Sprint(rep.SheetPages)},
		{Field: "Conta", After: fmt.Sprint(rep.Account)},
		{Field: "Arquivos apagados", After: fmt.Sprint(rep.FilesDeleted)},
		{Field: "Arquivos com falha ao apagar", After: fmt.Sprint(rep.FilesFailed)},
	}
}

func (s *Service) record(ctx context.Context, actor lessonplan.Actor, action string, f *ports.StudentFootprint, label string, ch []audit.Change) {
	if s.audit == nil {
		return
	}
	classes := make([]string, 0, len(f.Classes))
	for _, c := range f.Classes {
		classes = append(classes, c.ID)
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: classes, Target: "student:" + f.StudentID, TargetLabel: label, Changes: ch})
}

// titles dá o título de cada avaliação das correções (a exportação mostra o
// título, não o ID).
func (s *Service) titles(ctx context.Context, tenantID string, f *ports.StudentFootprint) map[string]string {
	out := map[string]string{}
	if s.assessments == nil {
		return out
	}
	for _, sub := range f.Submissions {
		if _, ok := out[sub.AssessmentID]; ok {
			continue
		}
		if a, err := s.assessments.FindAssessmentByID(ctx, tenantID, sub.AssessmentID); err == nil {
			out[sub.AssessmentID] = a.Title
		} else {
			out[sub.AssessmentID] = ""
		}
	}
	return out
}
