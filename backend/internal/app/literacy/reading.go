package literacy

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Fluência Leitora (SPEC-023 Fase 3).

// MaxReadingAudioBytes é o tamanho máximo de uma gravação (90 s de áudio comprimido sobra).
const MaxReadingAudioBytes = 12 << 20

func (s *Service) readingReady() error {
	if s.reading == nil || s.classes == nil || s.jobs == nil {
		return lessonplan.Internal("fluência leitora indisponível", nil)
	}
	return nil
}

// ListReadingTexts é a biblioteca de leitura (FL-01).
func (s *Service) ListReadingTexts(ctx context.Context, actor lessonplan.Actor, f ports.ReadingTextFilter) ([]*lit.ReadingText, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.reading.ListReadingTexts(ctx, actor.TenantID, f)
}

// CreateReadingText cria um texto da escola.
func (s *Service) CreateReadingText(ctx context.Context, actor lessonplan.Actor, in lit.ReadingTextInput) (*lit.ReadingText, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := lit.NewReadingText(s.ids.NewID("rtx"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return t, s.reading.InsertReadingText(ctx, t)
}

// CreateReadingActivity cria e publica a avaliação de leitura para as turmas do professor.
func (s *Service) CreateReadingActivity(ctx context.Context, actor lessonplan.Actor, in lit.ReadingActivityInput, publish bool) (*lit.ReadingActivity, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	text, err := s.reading.FindReadingText(ctx, actor.TenantID, in.TextID)
	if err != nil {
		return nil, err
	}
	if _, err := s.classesFor(ctx, actor, in.ClassIDs); err != nil {
		return nil, err
	}
	for i := range in.Questions {
		if in.Questions[i].ID == "" {
			in.Questions[i].ID = fmt.Sprintf("q%d", i+1)
		}
	}
	var iv *lit.Intervention
	if in.InterventionID != "" {
		if iv, err = s.interventionFor(ctx, actor, in.InterventionID, in.ClassIDs); err != nil {
			return nil, err
		}
	}
	a, err := lit.NewReadingActivity(s.ids.NewID("rac"), actor.TenantID, actor.UserID, text, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if publish {
		if err := a.Publish(s.clock.Now()); err != nil {
			return nil, err
		}
	}
	if err := s.reading.InsertReadingActivity(ctx, a); err != nil {
		return nil, err
	}
	if publish {
		s.notifyReadingStudents(ctx, a)
	}
	if iv != nil {
		if err := iv.LinkActivity(a.ID, text.Title, actor.UserID, publish, s.clock.Now()); err != nil {
			return nil, err
		}
		if err := s.interv.UpdateLiteracyIntervention(ctx, iv); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (s *Service) notifyReadingStudents(ctx context.Context, a *lit.ReadingActivity) {
	if s.notify == nil {
		return
	}
	now := s.clock.Now()
	seen := map[string]bool{}
	for _, id := range a.ClassIDs {
		c, err := s.classes.FindClassByID(ctx, a.TenantID, id)
		if err != nil {
			continue
		}
		for _, st := range c.Students {
			if seen[st.ID] {
				continue
			}
			seen[st.ID] = true
			_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: a.TenantID, UserID: st.ID, Key: "literacy_reading:" + a.ID,
				Kind: notification.KindLiteracyActivity, Title: "Nova leitura em voz alta", Body: a.Text.Title,
				Reason: "Seu professor publicou uma avaliação de leitura.", Link: "/letramento/leitura", CreatedAt: now, UpdatedAt: now})
		}
	}
}

// readingVisible: aluno da turma (publicada), professor dono ou gestão.
func (s *Service) readingVisible(ctx context.Context, actor lessonplan.Actor, a *lit.ReadingActivity) (*classroom.Class, error) {
	if actor.Role == lessonplan.RoleStudent {
		if a.Status == lit.ActivityDraft {
			return nil, lessonplan.NotFound("avaliação não encontrada")
		}
		for _, id := range a.ClassIDs {
			if c, err := s.classes.FindClassByID(ctx, actor.TenantID, id); err == nil && c.Enrolls(actor) {
				return c, nil
			}
		}
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	if !seesReadingActivity(actor, a) || (access.ScopeFor(actor, access.Literacy, access.View) != access.Tenant && a.AuthorID != actor.UserID) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	return nil, nil
}

// GetReadingActivity devolve a avaliação a quem pode vê-la.
func (s *Service) GetReadingActivity(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingActivity, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	a, err := s.reading.FindReadingActivity(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.readingVisible(ctx, actor, a); err != nil {
		return nil, err
	}
	return a, nil
}

// ListReadingActivities: aluno vê as das turmas dele; professor, as próprias; gestão, a escola.
func (s *Service) ListReadingActivities(ctx context.Context, actor lessonplan.Actor) ([]*lit.ReadingActivity, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	f := ports.ActivityFilter{}
	if actor.Role == lessonplan.RoleStudent {
		ids, err := s.studentClassIDs(ctx, actor)
		if err != nil || len(ids) == 0 {
			return []*lit.ReadingActivity{}, err
		}
		f.AnyClassIDs, f.Status = ids, lit.ActivityPublished
		return s.reading.ListReadingActivities(ctx, actor.TenantID, f)
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	if access.ScopeFor(actor, access.Literacy, access.View) != access.Tenant {
		f.AuthorID = actor.UserID
	}
	list, err := s.reading.ListReadingActivities(ctx, actor.TenantID, f)
	if err != nil {
		return nil, err
	}
	return access.InScope(actor, list, seesReadingActivity), nil
}

// OpenReadingAttempt abre (ou retoma) a leitura do aluno.
func (s *Service) OpenReadingAttempt(ctx context.Context, actor lessonplan.Actor, activityID string) (*lit.ReadingAttempt, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("só o aluno grava a própria leitura")
	}
	a, err := s.reading.FindReadingActivity(ctx, actor.TenantID, activityID)
	if err != nil {
		return nil, err
	}
	c, err := s.readingVisible(ctx, actor, a)
	if err != nil {
		return nil, err
	}
	if t, err := s.reading.FindStudentReadingAttempt(ctx, actor.TenantID, a.ID, actor.UserID); err == nil {
		return t, nil
	}
	grade, _ := lit.ParseGrade(c.Grade)
	t := lit.NewReadingAttempt(s.ids.NewID("rat"), actor.TenantID, a.ID, actor.UserID, studentName(c, actor.UserID), c.ID, grade, s.clock.Now())
	if err := s.reading.InsertReadingAttempt(ctx, t); err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeConflict {
			return s.reading.FindStudentReadingAttempt(ctx, actor.TenantID, a.ID, actor.UserID)
		}
		return nil, err
	}
	return t, nil
}

func (s *Service) ownReadingAttempt(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, *lit.ReadingActivity, error) {
	if err := s.readingReady(); err != nil {
		return nil, nil, err
	}
	t, err := s.reading.FindReadingAttempt(ctx, actor.TenantID, id)
	if err != nil {
		return nil, nil, err
	}
	if actor.Role != lessonplan.RoleStudent || t.StudentID != actor.UserID {
		return nil, nil, lessonplan.NotFound("leitura não encontrada")
	}
	a, err := s.reading.FindReadingActivity(ctx, actor.TenantID, t.ActivityID)
	if err != nil {
		return nil, nil, err
	}
	return t, a, nil
}

// RecordReadingPart guarda a gravação de uma parte (FL-03).
func (s *Service) RecordReadingPart(ctx context.Context, actor lessonplan.Actor, id string, part lit.ReadingPart, audio []byte, contentType string, seconds float64) (*lit.ReadingAttempt, error) {
	t, a, err := s.ownReadingAttempt(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if s.raudio == nil {
		return nil, lessonplan.Internal("armazenamento de áudio indisponível", nil)
	}
	if len(audio) == 0 || len(audio) > MaxReadingAudioBytes {
		return nil, lessonplan.Invalid("gravação vazia ou grande demais", lessonplan.FieldError{Field: "audio", Reason: "size"})
	}
	ct := strings.ToLower(strings.TrimSpace(contentType))
	if ct == "" || ct == "application/octet-stream" {
		ct = http.DetectContentType(audio)
	}
	if !strings.HasPrefix(ct, "audio/") && !strings.HasPrefix(ct, "video/webm") {
		return nil, lessonplan.Invalid("envie uma gravação de áudio", lessonplan.FieldError{Field: "audio", Reason: "type"})
	}
	key := fmt.Sprintf("literacy-reading/%s/%s/%s-%s", t.TenantID, t.ID, part, s.ids.NewID("au"))
	if err := s.raudio.Put(ctx, key, audio, ct); err != nil {
		return nil, lessonplan.Internal("falha ao guardar a gravação", err)
	}
	old, err := t.RecordPart(a, part, key, ct, seconds, s.clock.Now())
	if err != nil {
		_ = s.raudio.Delete(ctx, key)
		return nil, err
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil {
		_ = s.raudio.Delete(ctx, key)
		return nil, err
	}
	if old != "" {
		_ = s.raudio.Delete(ctx, old)
	}
	return t, nil
}

// AnswerReading grava as respostas de compreensão (FL-08).
func (s *Service) AnswerReading(ctx context.Context, actor lessonplan.Actor, id string, answers []lit.ReadingAnswer) (*lit.ReadingAttempt, error) {
	t, a, err := s.ownReadingAttempt(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := t.Answer(a, answers, s.clock.Now()); err != nil {
		return nil, err
	}
	return t, s.reading.UpdateReadingAttempt(ctx, t)
}

// SubmitReading envia a leitura e põe cada parte no reconhecimento.
func (s *Service) SubmitReading(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, error) {
	t, a, err := s.ownReadingAttempt(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := t.Submit(a, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil {
		return nil, err
	}
	if err := s.enqueueRecognition(ctx, t, a); err != nil {
		return nil, err
	}
	return t, nil
}

// enqueueRecognition põe cada parte no reconhecimento. A revisão entra na chave
// da nova análise, que usa a mesma gravação e não pode ser tomada por repetida.
func (s *Service) enqueueRecognition(ctx context.Context, t *lit.ReadingAttempt, a *lit.ReadingActivity) error {
	for _, p := range t.Parts {
		now := s.clock.Now()
		ref := t.ID + ":" + string(p.Part) + ":" + p.AudioKey
		if t.Reanalyzing() {
			ref += fmt.Sprintf(":r%d", t.Revision())
		}
		j := lit.NewJob(s.ids.NewID("ljb"), t.TenantID, lit.JobRecognize, t.ID, string(p.Part), lit.JobKey(lit.JobRecognize, ref), s.ids.NewID("trc"), now)
		j.ChargedTo = a.AuthorID
		if _, _, err := s.jobs.EnqueueLiteracyJob(ctx, j); err != nil {
			return err
		}
	}
	s.Wake()
	return nil
}

// ReanalyzeReading analisa de novo a mesma gravação com o reconhecedor atual.
// Tudo é conferido antes de mudar a leitura: sem gravação ou reconhecedor, o
// resultado de agora fica como está.
func (s *Service) ReanalyzeReading(ctx context.Context, actor lessonplan.Actor, id, reason string) (*lit.ReadingAttempt, error) {
	t, a, err := s.readingForTeacher(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	if s.speech == nil || s.raudio == nil {
		return nil, lessonplan.Conflict("o reconhecimento automático não está configurado")
	}
	if err := t.Reanalyze(actor.UserID, reason, s.clock.Now()); err != nil {
		return nil, err
	}
	for _, p := range t.Parts {
		if data, _, err := s.raudio.Get(ctx, p.AudioKey); err != nil || len(data) == 0 {
			return nil, lessonplan.Conflict("a gravação não está mais disponível (é apagada depois de 90 dias) e não pode ser analisada de novo")
		}
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil {
		return nil, err
	}
	if err := s.enqueueRecognition(ctx, t, a); err != nil {
		t.CancelReanalysis(s.clock.Now())
		_ = s.reading.UpdateReadingAttempt(ctx, t)
		return nil, err
	}
	return t, nil
}

// RequestReadingRecording pede ao aluno outra gravação da leitura rejeitada.
func (s *Service) RequestReadingRecording(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, error) {
	var title string
	t, err := s.reviewReading(ctx, actor, id, func(t *lit.ReadingAttempt, a *lit.ReadingActivity) error {
		title = a.Text.Title
		return t.RequestRecording(actor.UserID, s.clock.Now())
	})
	if err != nil {
		return nil, err
	}
	if s.notify != nil {
		now := s.clock.Now()
		_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: t.TenantID, UserID: t.StudentID, Key: "literacy_reading_again:" + t.ID + versionSuffix(t),
			Kind: notification.KindLiteracyActivity, Title: "Grave a leitura de novo", Body: title,
			Reason: "Seu professor pediu outra gravação.", Link: "/letramento/leitura", CreatedAt: now, UpdatedAt: now})
	}
	return t, nil
}

// versionSuffix deixa avisar de novo a cada versão: a chave do aviso é única.
func versionSuffix(t *lit.ReadingAttempt) string {
	if len(t.Versions) == 0 {
		return ""
	}
	return fmt.Sprintf(":v%d", len(t.Versions)+1)
}

// ReadingAtVersion devolve a leitura como estava numa versão guardada. Só para
// a escola: o aluno vê apenas o resultado publicado.
func (s *Service) ReadingAtVersion(ctx context.Context, actor lessonplan.Actor, id string, number int) (*lit.ReadingAttempt, error) {
	t, _, err := s.readingForTeacher(ctx, actor, id, false)
	if err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleStudent {
		if v, ok := t.AtVersion(number); ok {
			return v, nil
		}
	}
	return nil, lessonplan.NotFound("versão não encontrada")
}

// runRecognize reconhece a fala de uma parte (tarefa da fila). Sem
// reconhecedor configurado, a parte fica sem palavras e pede revisão: o
// professor ouve e informa as contagens.
func (s *Service) runRecognize(ctx context.Context, j *lit.Job) error {
	t, err := s.reading.FindReadingAttempt(ctx, j.TenantID, j.SubmissionID)
	if err != nil {
		return err
	}
	a, err := s.reading.FindReadingActivity(ctx, j.TenantID, t.ActivityID)
	if err != nil {
		return err
	}
	part := lit.ReadingPart(j.VersionID)
	pr, ok := t.PartResult(part)
	if !ok {
		return nil
	}
	if pr.Metrics != nil {
		return nil // já medida
	}
	var heard lit.Recognition
	if s.speech != nil && s.raudio != nil {
		audio, ct, err := s.raudio.Get(ctx, pr.AudioKey)
		if err != nil {
			return err
		}
		if ct == "" {
			ct = pr.AudioType
		}
		rec, err := s.speech.RecognizeSpeech(ctx, audio, ct, "pt-BR")
		if err != nil {
			return err
		}
		heard = lit.Recognition{Model: rec.Model, Transcript: rec.Transcript, Words: rec.Words}
	}
	if err := t.ApplyRecognition(a, part, heard, s.confidence, s.clock.Now()); err != nil {
		return err
	}
	if s.speech == nil {
		if r, ok := t.PartResult(part); ok && r.Metrics != nil {
			r.Metrics.ReviewReasons = []string{"reconhecimento automático não configurado: ouça a gravação e informe as contagens"}
			r.Metrics.NeedsReview = true
			t.NeedsReview = true
		}
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil {
		return err
	}
	if t.Status == lit.ReadingCompleted {
		s.notifyReadingPending(ctx, a, t)
	}
	return nil
}

func (s *Service) notifyReadingPending(ctx context.Context, a *lit.ReadingActivity, t *lit.ReadingAttempt) {
	if s.notify == nil {
		return
	}
	key := "literacy_reading_pending:" + a.ID
	if len(t.Versions) > 0 {
		key += ":" + t.ID + versionSuffix(t)
	}
	now := s.clock.Now()
	_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: a.TenantID, UserID: a.AuthorID, Key: key,
		Kind: notification.KindLiteracyPending, Title: "Leituras para revisar", Body: a.Text.Title,
		Reason: "As leituras gravadas foram medidas e esperam a sua revisão.", Link: "/letramento/leitura", CreatedAt: now, UpdatedAt: now})
}

// readingFailed marca a parte para revisão quando o reconhecimento morre.
func (s *Service) readingFailed(ctx context.Context, j *lit.Job) {
	t, err := s.reading.FindReadingAttempt(ctx, j.TenantID, j.SubmissionID)
	if err != nil {
		return
	}
	a, err := s.reading.FindReadingActivity(ctx, j.TenantID, t.ActivityID)
	if err != nil {
		return
	}
	if t.CancelReanalysis(s.clock.Now()) {
		if s.reading.UpdateReadingAttempt(ctx, t) == nil && s.notify != nil {
			now := s.clock.Now()
			_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: a.TenantID, UserID: a.AuthorID, Key: fmt.Sprintf("literacy_reading_reanalysis_failed:%s:%d", t.ID, t.Revision()),
				Kind: notification.KindLiteracyPending, Title: "A nova análise da leitura falhou", Body: a.Text.Title + " · " + t.StudentName,
				Reason: "O resultado anterior foi mantido.", Link: "/letramento/leitura/" + a.ID, CreatedAt: now, UpdatedAt: now})
		}
		return
	}
	part := lit.ReadingPart(j.VersionID)
	if err := t.ApplyRecognition(a, part, lit.Recognition{}, s.confidence, s.clock.Now()); err == nil {
		if r, ok := t.PartResult(part); ok && r.Metrics != nil {
			r.Metrics.ReviewReasons = []string{"o reconhecimento de fala falhou: ouça a gravação e informe as contagens"}
		}
		t.NeedsReview = true
		_ = s.reading.UpdateReadingAttempt(ctx, t)
	}
}

// readingForTeacher carrega a tentativa para o professor dono da avaliação ou a gestão.
func (s *Service) readingForTeacher(ctx context.Context, actor lessonplan.Actor, id string, manage bool) (*lit.ReadingAttempt, *lit.ReadingActivity, error) {
	if err := s.readingReady(); err != nil {
		return nil, nil, err
	}
	t, err := s.reading.FindReadingAttempt(ctx, actor.TenantID, id)
	if err != nil {
		return nil, nil, err
	}
	a, err := s.reading.FindReadingActivity(ctx, actor.TenantID, t.ActivityID)
	if err != nil {
		return nil, nil, err
	}
	if actor.Role == lessonplan.RoleStudent {
		if t.StudentID != actor.UserID || manage {
			return nil, nil, lessonplan.NotFound("leitura não encontrada")
		}
		return t, a, nil
	}
	if !actor.SeesClass(t.ClassID) { // recorte da coordenação
		return nil, nil, lessonplan.NotFound("leitura não encontrada")
	}
	act := access.View
	if manage {
		act = access.Manage
	}
	switch access.ScopeFor(actor, access.Literacy, act) {
	case access.Tenant:
	case access.Own:
		if a.AuthorID != actor.UserID {
			return nil, nil, lessonplan.NotFound("leitura não encontrada")
		}
	default:
		return nil, nil, lessonplan.Forbidden("sem permissão")
	}
	return t, a, nil
}

// GetReadingAttempt devolve a tentativa (o aluno a dele; o corte do que ele
// vê antes da publicação é da camada HTTP).
func (s *Service) GetReadingAttempt(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, *lit.ReadingActivity, error) {
	return s.readingForTeacher(ctx, actor, id, false)
}

// ListReadingAttempts é o relatório da avaliação (FL-10).
func (s *Service) ListReadingAttempts(ctx context.Context, actor lessonplan.Actor, activityID string) ([]*lit.ReadingAttempt, error) {
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("sem permissão")
	}
	if _, err := s.GetReadingActivity(ctx, actor, activityID); err != nil {
		return nil, err
	}
	list, err := s.reading.ListReadingAttempts(ctx, actor.TenantID, ports.ReadingAttemptFilter{ActivityID: activityID})
	if err != nil {
		return nil, err
	}
	return visibleReadings(actor, list), nil
}

// MyReadingAttempts são as tentativas do próprio aluno, para a lista dele mostrar
// a situação de cada leitura (nova, enviada, publicada).
func (s *Service) MyReadingAttempts(ctx context.Context, actor lessonplan.Actor) ([]*lit.ReadingAttempt, error) {
	if actor.Role != lessonplan.RoleStudent {
		return nil, nil
	}
	return s.reading.ListReadingAttempts(ctx, actor.TenantID, ports.ReadingAttemptFilter{StudentID: actor.UserID})
}

// AdjustReadingCounts é o ajuste do professor (FL-09, RN-020).
func (s *Service) AdjustReadingCounts(ctx context.Context, actor lessonplan.Actor, id string, part lit.ReadingPart, c lit.CountsEdit, reason string) (*lit.ReadingAttempt, error) {
	t, a, err := s.readingForTeacher(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	if err := t.AdjustCounts(a, part, c, actor.UserID, reason, s.clock.Now()); err != nil {
		return nil, err
	}
	return t, s.reading.UpdateReadingAttempt(ctx, t)
}

// reviewReading carrega a leitura para quem pode avaliá-la, aplica e grava.
func (s *Service) reviewReading(ctx context.Context, actor lessonplan.Actor, id string, change func(*lit.ReadingAttempt, *lit.ReadingActivity) error) (*lit.ReadingAttempt, error) {
	t, a, err := s.readingForTeacher(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	if err := change(t, a); err != nil {
		return nil, err
	}
	return t, s.reading.UpdateReadingAttempt(ctx, t)
}

// ReviewReadingWords corrige palavras do alinhamento (PRD FL-001 §6.2).
func (s *Service) ReviewReadingWords(ctx context.Context, actor lessonplan.Actor, id string, part lit.ReadingPart, edits []lit.WordEdit, revision int, reason string) (*lit.ReadingAttempt, error) {
	return s.reviewReading(ctx, actor, id, func(t *lit.ReadingAttempt, a *lit.ReadingActivity) error {
		return t.ReviewWords(a, part, edits, revision, actor.UserID, reason, s.clock.Now())
	})
}

// AdjustReadingProsody grava a expressividade avaliada pelo professor.
func (s *Service) AdjustReadingProsody(ctx context.Context, actor lessonplan.Actor, id, label, reason string) (*lit.ReadingAttempt, error) {
	return s.reviewReading(ctx, actor, id, func(t *lit.ReadingAttempt, _ *lit.ReadingActivity) error {
		return t.AdjustProsody(label, actor.UserID, reason, s.clock.Now())
	})
}

// RejectReading descarta o resultado da leitura.
func (s *Service) RejectReading(ctx context.Context, actor lessonplan.Actor, id, reason string) (*lit.ReadingAttempt, error) {
	return s.reviewReading(ctx, actor, id, func(t *lit.ReadingAttempt, _ *lit.ReadingActivity) error {
		return t.Reject(actor.UserID, reason, s.clock.Now())
	})
}

// ReopenReading desfaz a rejeição.
func (s *Service) ReopenReading(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, error) {
	return s.reviewReading(ctx, actor, id, func(t *lit.ReadingAttempt, _ *lit.ReadingActivity) error {
		return t.Reopen(actor.UserID, s.clock.Now())
	})
}

// ConfirmReadingProfile grava a decisão do professor sobre o perfil (FL-07).
func (s *Service) ConfirmReadingProfile(ctx context.Context, actor lessonplan.Actor, id string, p lit.ReaderProfile) (*lit.ReadingAttempt, error) {
	t, _, err := s.readingForTeacher(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	if err := t.ConfirmProfile(p, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	return t, s.reading.UpdateReadingAttempt(ctx, t)
}

// PublishReading libera os indicadores ao aluno.
func (s *Service) PublishReading(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, error) {
	t, a, err := s.readingForTeacher(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	if err := t.Publish(actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil {
		return nil, err
	}
	if s.notify != nil {
		now := s.clock.Now()
		_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: t.TenantID, UserID: t.StudentID, Key: "literacy_reading_done:" + t.ID + versionSuffix(t),
			Kind: notification.KindLiteracyFeedback, Title: "Sua leitura foi avaliada", Body: a.Text.Title,
			Reason: "O professor publicou o resultado da sua leitura.", Link: "/letramento/leitura", CreatedAt: now, UpdatedAt: now})
	}
	return t, nil
}

// ReadingAudio devolve a gravação de uma parte (PRD §5.5: conforme permissão).
func (s *Service) ReadingAudio(ctx context.Context, actor lessonplan.Actor, id string, part lit.ReadingPart, version int) ([]byte, string, error) {
	t, _, err := s.readingForTeacher(ctx, actor, id, false)
	if err == nil && version > 0 {
		t, err = s.ReadingAtVersion(ctx, actor, id, version)
	}
	if err != nil {
		return nil, "", err
	}
	if s.raudio == nil {
		return nil, "", lessonplan.NotFound("gravação não encontrada")
	}
	pr, ok := t.PartResult(part)
	if !ok || pr.AudioKey == "" {
		return nil, "", lessonplan.NotFound("gravação não encontrada")
	}
	data, ct, err := s.raudio.Get(ctx, pr.AudioKey)
	if err != nil {
		return nil, "", lessonplan.NotFound("gravação não encontrada (pode ter sido apagada pela política de retenção)")
	}
	if ct == "" {
		ct = pr.AudioType
	}
	return data, ct, nil
}

// StudentReadingHistory são as leituras publicadas do aluno (RF-030).
func (s *Service) StudentReadingHistory(ctx context.Context, actor lessonplan.Actor, studentID string) ([]*lit.ReadingAttempt, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if _, err := s.canSeeStudent(ctx, actor, studentID); err != nil {
		return nil, err
	}
	all, err := s.reading.ListReadingAttempts(ctx, actor.TenantID, ports.ReadingAttemptFilter{StudentID: studentID})
	if err != nil {
		return nil, err
	}
	out := slices.DeleteFunc(all, func(t *lit.ReadingAttempt) bool { return t.Status != lit.ReadingPublished })
	return out, nil
}
