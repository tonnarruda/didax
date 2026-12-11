package literacy

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // decodifica fotos para a checagem técnica
	_ "image/png"
	"net/http"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfimages"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Produção manuscrita (SPEC-023 Entrega F, PRD §6.4).

// Limites do upload (MS-01).
const (
	MaxImageBytes = 15 << 20
	MaxPDFBytes   = 20 << 20
	MinImageSide  = 1000
)

// UploadFile é um arquivo enviado.
type UploadFile struct {
	Data []byte
	Name string
}

func detectType(data []byte) string {
	switch ct := http.DetectContentType(data); ct {
	case "image/jpeg", "image/png", "application/pdf":
		return ct
	}
	return ""
}

// checkImage é a validação técnica antes de gastar IA (MS-03): resolução
// mínima e imagem que não é toda escura nem toda branca.
func checkImage(data []byte) error {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return lessonplan.Invalid("não foi possível abrir a foto: envie JPEG ou PNG", lessonplan.FieldError{Field: "files", Reason: "unreadable"})
	}
	b := img.Bounds()
	if min(b.Dx(), b.Dy()) < MinImageSide {
		return lessonplan.Invalid("foto pequena demais: fotografe de perto, com a folha ocupando a tela (mínimo 1000 pixels no lado menor)",
			lessonplan.FieldError{Field: "files", Reason: "low_resolution"})
	}
	var dark, light, n int
	step := max(1, min(b.Dx(), b.Dy())/40)
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r, g, bl, _ := img.At(x, y).RGBA()
			lum := (299*r + 587*g + 114*bl) / 1000 >> 8
			switch {
			case lum < 40:
				dark++
			case lum > 245:
				light++
			}
			n++
		}
	}
	if n > 0 && (dark*100/n > 97 || light*100/n > 99) {
		return lessonplan.Invalid("a foto parece toda escura ou toda branca: fotografe a folha com boa luz",
			lessonplan.FieldError{Field: "files", Reason: "blank"})
	}
	return nil
}

// pagesFrom valida os arquivos e devolve as páginas em imagem.
func pagesFrom(files []UploadFile) ([]ports.HandwritingPage, error) {
	if len(files) == 0 {
		return nil, lessonplan.Invalid("envie ao menos uma foto ou um PDF", lessonplan.FieldError{Field: "files", Reason: "required"})
	}
	var pages []ports.HandwritingPage
	for _, f := range files {
		ct := detectType(f.Data)
		switch ct {
		case "application/pdf":
			if len(files) > 1 || len(f.Data) > MaxPDFBytes {
				return nil, lessonplan.Invalid("envie um PDF só, de até 20 MB e 4 páginas", lessonplan.FieldError{Field: "files", Reason: "pdf_limits"})
			}
			ps, err := pdfimages.Pages(f.Data, lit.MaxHandwritingPages)
			if err != nil {
				return nil, lessonplan.Invalid(err.Error(), lessonplan.FieldError{Field: "files", Reason: "pdf"})
			}
			for _, p := range ps {
				if p.Err != nil {
					return nil, lessonplan.Invalid(p.Err.Error(), lessonplan.FieldError{Field: "files", Reason: "pdf_page"})
				}
				pages = append(pages, ports.HandwritingPage{Data: p.Data, MediaType: p.ContentType})
			}
		case "image/jpeg", "image/png":
			if len(f.Data) > MaxImageBytes {
				return nil, lessonplan.Invalid("foto acima de 15 MB", lessonplan.FieldError{Field: "files", Reason: "too_large"})
			}
			if err := checkImage(f.Data); err != nil {
				return nil, err
			}
			pages = append(pages, ports.HandwritingPage{Data: f.Data, MediaType: ct})
		default:
			return nil, lessonplan.Invalid("arquivo não aceito: envie fotos JPEG ou PNG, ou um PDF", lessonplan.FieldError{Field: "files", Reason: "type"})
		}
	}
	if len(pages) > lit.MaxHandwritingPages {
		return nil, lessonplan.Invalid("no máximo 4 páginas", lessonplan.FieldError{Field: "files", Reason: "count"})
	}
	return pages, nil
}

// handwritingTarget carrega a produção para o upload: o próprio aluno, ou o
// professor dono da atividade enviando por ele (MS-04).
func (s *Service) handwritingTarget(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, *lit.Activity, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, nil, err
	}
	if s.blobs == nil {
		return nil, nil, lessonplan.Internal("armazenamento de manuscritos indisponível", nil)
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, nil, err
	}
	a, err := s.canSeeSubmission(ctx, actor, sub)
	if err != nil {
		return nil, nil, err
	}
	if actor.Role != lessonplan.RoleStudent && access.ScopeOf(actor.Role, access.Literacy, access.Manage) == access.None {
		return nil, nil, lessonplan.Forbidden("sem permissão para enviar a redação")
	}
	if !a.AllowsMode(lit.ModeHandwritten) {
		return nil, nil, lessonplan.Invalid("esta atividade não aceita entrega manuscrita", lessonplan.FieldError{Field: "mode", Reason: "not_allowed"})
	}
	return sub, a, nil
}

// TeacherOpenSubmission abre a produção de um aluno para o professor enviar
// a foto por ele (aluno sem celular, MS-04).
func (s *Service) TeacherOpenSubmission(ctx context.Context, actor lessonplan.Actor, activityID, studentID string) (*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	a, err := s.GetActivity(ctx, actor, activityID)
	if err != nil {
		return nil, err
	}
	for _, st := range s.studentsOf(ctx, a) {
		if st.ID != studentID {
			continue
		}
		if sub, err := s.subs.FindStudentWritingSubmission(ctx, actor.TenantID, a.ID, studentID); err == nil {
			return sub, nil
		}
		classID := ""
		for _, id := range a.ClassIDs {
			if c, err := s.classes.FindClassByID(ctx, actor.TenantID, id); err == nil && c.HasStudent(studentID) {
				classID = id
				break
			}
		}
		sub := lit.NewSubmission(s.ids.NewID("wsb"), actor.TenantID, a.ID, studentID, st.Name, classID, s.clock.Now())
		return sub, s.subs.InsertWritingSubmission(ctx, sub)
	}
	return nil, lessonplan.Invalid("aluno fora da atividade", lessonplan.FieldError{Field: "student_id", Reason: "invalid"})
}

// UploadHandwriting guarda as páginas do manuscrito (MS-01..04). Se o upload
// falhar no meio, os arquivos já gravados são apagados (OB-05).
func (s *Service) UploadHandwriting(ctx context.Context, actor lessonplan.Actor, id string, files []UploadFile) (*lit.Submission, error) {
	sub, _, err := s.handwritingTarget(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if actor.Role == lessonplan.RoleStudent && sub.StudentID != actor.UserID {
		return nil, lessonplan.NotFound("produção não encontrada")
	}
	pages, err := pagesFrom(files)
	if err != nil {
		return nil, err
	}
	var keys, types []string
	nonce := s.ids.NewID("hw")
	for i, p := range pages {
		key := fmt.Sprintf("literacy-handwriting/%s/%s/%s-%d", sub.TenantID, sub.ID, nonce, i+1)
		if err := s.blobs.Put(ctx, key, p.Data, p.MediaType); err != nil {
			s.deleteBlobs(ctx, keys)
			return nil, lessonplan.Internal("falha ao guardar a foto", err)
		}
		keys, types = append(keys, key), append(types, p.MediaType)
	}
	old, err := sub.AttachFiles(keys, types, actor.UserID, s.clock.Now())
	if err != nil {
		s.deleteBlobs(ctx, keys)
		return nil, err
	}
	if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
		s.deleteBlobs(ctx, keys)
		return nil, err
	}
	s.deleteBlobs(ctx, old)
	return sub, nil
}

func (s *Service) deleteBlobs(ctx context.Context, keys []string) {
	for _, k := range keys {
		_ = s.blobs.Delete(ctx, k)
	}
}

// submitHandwritten entrega as fotos; a leitura começa quando o professor
// pede a correção por IA (D-18).
func (s *Service) submitHandwritten(ctx context.Context, sub *lit.Submission, a *lit.Activity) error {
	late, err := a.AcceptsSubmission(s.clock.Now())
	if err != nil {
		return err
	}
	if err := sub.SubmitHandwritten(late, s.clock.Now()); err != nil {
		return err
	}
	return s.subs.UpdateWritingSubmission(ctx, sub)
}

// enqueueTranscription põe a leitura das fotos na fila.
func (s *Service) enqueueTranscription(ctx context.Context, a *lit.Activity, sub *lit.Submission) error {
	return s.enqueue(ctx, a, sub, lit.JobTranscribe, sub.ID+":"+strconv.Itoa(len(sub.FileKeys))+":"+sub.FileKeys[0])
}

// SubmitHandwritten é o envio do manuscrito pelo professor em nome do aluno.
func (s *Service) SubmitHandwritten(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, error) {
	sub, a, err := s.handwritingTarget(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if actor.Role == lessonplan.RoleStudent && sub.StudentID != actor.UserID {
		return nil, lessonplan.NotFound("produção não encontrada")
	}
	return sub, s.submitHandwritten(ctx, sub, a)
}

// transcribe lê o manuscrito (tarefa da fila, MS-10..14).
func (s *Service) transcribe(ctx context.Context, j *lit.Job) error {
	sub, err := s.subs.FindWritingSubmission(ctx, j.TenantID, j.SubmissionID)
	if err != nil {
		return err
	}
	if sub.Status != lit.SubmissionProcessing {
		return nil // já lida (tarefa repetida)
	}
	a, err := s.activities.FindActivity(ctx, j.TenantID, sub.ActivityID)
	if err != nil {
		return err
	}
	if s.ai == nil || s.blobs == nil {
		return lessonplan.AIUnavailable(nil)
	}
	var pages []ports.HandwritingPage
	for i, k := range sub.FileKeys {
		data, ct, err := s.blobs.Get(ctx, k)
		if err != nil {
			return err
		}
		if (ct == "" || ct == "application/octet-stream") && i < len(sub.FileTypes) {
			ct = sub.FileTypes[i]
		}
		pages = append(pages, ports.HandwritingPage{Data: data, MediaType: ct})
	}
	aictx := usage.WithOrigin(ctx, usage.Origin{TenantID: j.TenantID, UserID: j.ChargedTo, Feature: usage.FeatureLiteracyTranscribe})
	t, err := s.ai.TranscribeHandwriting(aictx, pages, ports.TranscriptionHints{Grade: a.Prompt.Grade.Label(), Genre: a.Prompt.Genre.Label(), Title: a.Prompt.Title})
	if err != nil {
		return err
	}
	lines := make([]lit.TranscriptionLine, 0, len(t.Lines))
	for _, l := range t.Lines {
		lines = append(lines, lit.TranscriptionLine{Text: l.Text, Confidence: l.Confidence})
	}
	text, conf := lit.JoinTranscription(lines)
	v, err := sub.ApplyTranscription(text, conf, t.Model, s.ids.NewID("wvr"), s.clock.Now())
	if err != nil {
		return err
	}
	if v != nil {
		if err := s.subs.InsertWritingVersion(ctx, v); err != nil {
			return err
		}
	}
	if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
		return err
	}
	if v != nil {
		return s.enqueue(ctx, a, sub, lit.JobEvaluate, v.ID)
	}
	s.notifyValidation(ctx, a, sub)
	return nil
}

// validatorIsTeacher: quem confere a leitura com baixa confiança. Com a
// correção por IA virando ação do professor (D-18), é sempre ele: o aluno não
// precisa voltar para conferir (antes, do 6º ano em diante era o aluno, D-06).
func validatorIsTeacher(_ *lit.Activity) bool { return true }

func (s *Service) notifyValidation(ctx context.Context, a *lit.Activity, sub *lit.Submission) {
	if s.notify == nil {
		return
	}
	user, reason := sub.StudentID, "Confira se a leitura da sua redação está certa antes da correção."
	if validatorIsTeacher(a) {
		user, reason = a.AuthorID, "A leitura de uma redação manuscrita ficou com baixa confiança: confira antes da correção."
	}
	now := s.clock.Now()
	_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: sub.TenantID, UserID: user,
		Key: "literacy_validation:" + sub.ID, Kind: notification.KindLiteracyPending, Title: "Transcrição para conferir",
		Body: a.Prompt.Title, Reason: reason, Link: "/letramento/producao-textual", CreatedAt: now, UpdatedAt: now})
}

// ValidateTranscription confirma a leitura e manda para a correção (MS-20,
// MS-21). Quem valida depende da série.
func (s *Service) ValidateTranscription(ctx context.Context, actor lessonplan.Actor, id, text string) (*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	a, err := s.canSeeSubmission(ctx, actor, sub)
	if err != nil {
		return nil, err
	}
	teacher := validatorIsTeacher(a)
	switch {
	case teacher && actor.Role == lessonplan.RoleStudent:
		return nil, lessonplan.Forbidden("o professor confere a transcrição nesta série")
	case !teacher && actor.Role == lessonplan.RoleStudent && sub.StudentID != actor.UserID:
		return nil, lessonplan.NotFound("produção não encontrada")
	case actor.Role != lessonplan.RoleStudent && access.ScopeOf(actor.Role, access.Literacy, access.Manage) == access.None:
		return nil, lessonplan.Forbidden("sem permissão")
	}
	v, err := sub.ValidateTranscription(text, s.ids.NewID("wvr"), s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.subs.InsertWritingVersion(ctx, v); err != nil {
		return nil, err
	}
	if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
		return nil, err
	}
	return sub, s.enqueue(ctx, a, sub, lit.JobEvaluate, v.ID)
}

// GetFile devolve uma página do manuscrito para a revisão (MS-22).
func (s *Service) GetFile(ctx context.Context, actor lessonplan.Actor, id string, n int) ([]byte, string, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, "", err
	}
	if s.blobs == nil {
		return nil, "", lessonplan.NotFound("arquivo não encontrado")
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, "", err
	}
	if _, err := s.canSeeSubmission(ctx, actor, sub); err != nil {
		return nil, "", err
	}
	if n < 1 || n > len(sub.FileKeys) {
		return nil, "", lessonplan.NotFound("arquivo não encontrado")
	}
	return s.blobs.Get(ctx, sub.FileKeys[n-1])
}
