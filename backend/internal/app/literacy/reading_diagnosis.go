package literacy

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Diagnóstico da leitura (Fluência Leitora): roda na fila depois da medição e a
// cada correção do professor que mude as medidas.

// diagnose grava a leitura com o diagnóstico aberto e o põe na fila.
func (s *Service) diagnose(ctx context.Context, t *lit.ReadingAttempt, a *lit.ReadingActivity) error {
	now := s.clock.Now()
	needsAI := t.StartDiagnosis(s.ids.NewID("rdg"), a, now)
	if needsAI && s.ai == nil {
		t.FailDiagnosis(t.Diagnosis.ID, now)
		needsAI = false
	}
	if err := s.reading.UpdateReadingAttempt(ctx, t); err != nil || !needsAI {
		return err
	}
	id := t.Diagnosis.ID
	j := lit.NewJob(s.ids.NewID("ljb"), t.TenantID, lit.JobDiagnose, t.ID, id, lit.JobKey(lit.JobDiagnose, id), s.ids.NewID("trc"), now)
	j.ChargedTo, j.Feature = a.AuthorID, string(usage.FeatureLiteracyReading)
	if _, _, err := s.jobs.EnqueueLiteracyJob(ctx, j); err != nil {
		// A medida já está gravada: sem fila, o professor pede de novo na tela.
		t.FailDiagnosis(id, now)
		return s.reading.UpdateReadingAttempt(ctx, t)
	}
	s.Wake()
	return nil
}

func diagnosisInput(t *lit.ReadingAttempt, a *lit.ReadingActivity) ports.ReadingDiagnosisInput {
	tx, _ := t.PartResult(lit.PartText)
	in := ports.ReadingDiagnosisInput{Grade: t.Grade.Label(), TextTitle: a.Text.Title, TextGrade: a.Text.Grade.Label(), Text: a.Text.Content,
		TextWords: len(lit.TokenizeReference(a.Text.Content)), Profile: t.Profile, Metrics: *tx.Metrics, Comprehension: t.ComprehensionScore()}
	if mark, ok := lit.MarkFor(t.Grade); ok {
		in.Mark = &mark
	}
	if tx.Adjusted {
		return in // as contagens foram digitadas: as palavras não as explicam
	}
	al := tx.Alignment(a)
	for len(al) > 0 && al[len(al)-1].Op == lit.OpOmission { // parou ali: não é omissão
		al = al[:len(al)-1]
	}
	for _, w := range al {
		if w.Op != lit.OpCorrect || w.Accent {
			in.Deviations = append(in.Deviations, w)
		}
	}
	return in
}

// runDiagnose chama a IA (tarefa da fila). A leitura é relida depois da
// resposta: o professor pode ter corrigido palavras nesse meio-tempo.
func (s *Service) runDiagnose(ctx context.Context, j *lit.Job) error {
	load := func() (*lit.ReadingAttempt, error) {
		return s.reading.FindReadingAttempt(ctx, j.TenantID, j.SubmissionID)
	}
	t, err := load()
	if err != nil {
		return err
	}
	if !t.AwaitsDiagnosis(j.VersionID) {
		return nil
	}
	a, err := s.reading.FindReadingActivity(ctx, j.TenantID, t.ActivityID)
	if err != nil {
		return err
	}
	if s.ai == nil {
		return lessonplan.AIUnavailable(nil)
	}
	aictx := usage.WithOrigin(ctx, usage.Origin{TenantID: j.TenantID, UserID: j.ChargedTo, Feature: usage.FeatureLiteracyReading})
	out, err := s.ai.DiagnoseReading(aictx, diagnosisInput(t, a))
	if err != nil {
		return err
	}
	if t, err = load(); err != nil {
		return err
	}
	if !t.AwaitsDiagnosis(j.VersionID) {
		return nil
	}
	if err := t.ApplyDiagnosis(j.VersionID, a, out.DiagnosisText, s.clock.Now()); err != nil {
		return err
	}
	t.Diagnosis.Model, t.Diagnosis.PromptName, t.Diagnosis.PromptHash = out.Model, out.PromptName, out.PromptHash
	return s.reading.UpdateReadingAttempt(ctx, t)
}

func (s *Service) diagnosisFailed(ctx context.Context, j *lit.Job) {
	if t, err := s.reading.FindReadingAttempt(ctx, j.TenantID, j.SubmissionID); err == nil && t.FailDiagnosis(j.VersionID, s.clock.Now()) {
		_ = s.reading.UpdateReadingAttempt(ctx, t)
	}
}

// DiagnoseReading pede o diagnóstico de novo: o que falhou ou uma leitura
// medida antes de ele existir.
func (s *Service) DiagnoseReading(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingAttempt, error) {
	t, a, err := s.readingForTeacher(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	if t.Status != lit.ReadingCompleted && t.Status != lit.ReadingPublished {
		return nil, lessonplan.Conflict("a leitura ainda não foi medida")
	}
	if t.Diagnosis != nil && t.Diagnosis.Status != lit.DiagnosisFailed {
		return nil, lessonplan.Conflict("esta leitura já tem diagnóstico")
	}
	return t, s.diagnose(ctx, t, a)
}

// SetReadingLevel grava a categoria decidida pelo professor.
func (s *Service) SetReadingLevel(ctx context.Context, actor lessonplan.Actor, id string, level lit.ReadingLevel, reason string) (*lit.ReadingAttempt, error) {
	return s.reviewReading(ctx, actor, id, func(t *lit.ReadingAttempt, _ *lit.ReadingActivity) error {
		return t.SetReadingLevel(s.ids.NewID("rdg"), level, actor.UserID, reason, s.clock.Now())
	})
}
