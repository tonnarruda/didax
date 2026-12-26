package literacy

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/privacy"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// StudentReadings monta as leituras do aluno para a exportação LGPD, com as
// versões anteriores. O áudio não vai no arquivo: a lista diz se ele existe.
func (s *Service) StudentReadings(ctx context.Context, tenantID, studentID string) ([]privacy.ExportLiteracyReading, error) {
	out := []privacy.ExportLiteracyReading{}
	if s.reading == nil {
		return out, nil
	}
	list, err := s.reading.ListReadingAttempts(ctx, tenantID, ports.ReadingAttemptFilter{StudentID: studentID})
	if err != nil {
		return nil, err
	}
	for _, t := range list {
		e := privacy.ExportLiteracyReading{ActivityID: t.ActivityID, Status: string(t.Status), Profile: string(t.Profile), Diagnosis: exportDiagnosis(t.Diagnosis), Score: t.ComprehensionScore(),
			Parts: exportParts(t.Parts), Versions: []privacy.ExportLiteracyReadingState{}, CreatedAt: t.CreatedAt, PublishedAt: t.PublishedAt}
		if a, err := s.reading.FindReadingActivity(ctx, tenantID, t.ActivityID); err == nil {
			e.Title = a.Text.Title
		}
		for _, v := range t.Versions {
			e.Versions = append(e.Versions, privacy.ExportLiteracyReadingState{Number: v.Number, Status: string(v.Status), Diagnosis: exportDiagnosis(v.Diagnosis), Parts: exportParts(v.Parts), ReplacedAt: v.At})
		}
		out = append(out, e)
	}
	return out, nil
}

func exportDiagnosis(d *lit.ReadingDiagnosis) *privacy.ExportReadingDiagnosis {
	if d == nil || d.Status != lit.DiagnosisDone {
		return nil
	}
	out := &privacy.ExportReadingDiagnosis{Level: lit.ReadingLevelLabels[d.Level], Summary: d.Summary, Strengths: d.Strengths, NextSteps: d.NextSteps, StudentMessage: d.StudentMessage}
	for _, p := range d.Difficulties {
		text := p.Text
		if len(p.Words) > 0 {
			text += " (" + strings.Join(p.Words, ", ") + ")"
		}
		out.Difficulties = append(out.Difficulties, text)
	}
	return out
}

func exportParts(parts []lit.ReadingPartResult) []privacy.ExportReadingPart {
	out := []privacy.ExportReadingPart{}
	for _, p := range parts {
		e := privacy.ExportReadingPart{Part: string(p.Part), HasAudio: p.AudioKey != "", Seconds: p.AudioSeconds}
		if p.Analysis != nil {
			e.Transcript = p.Analysis.Transcript
		}
		if e.Transcript == "" { // leitura anterior ao registro da transcrição
			words := make([]string, len(p.Words))
			for i, w := range p.Words {
				words[i] = w.Text
			}
			e.Transcript = strings.Join(words, " ")
		}
		if m := p.Metrics; m != nil {
			w, acc := m.WCPM, m.Accuracy
			e.WCPM, e.Accuracy, e.Prosody = &w, &acc, m.Prosody.Label
		}
		out = append(out, e)
	}
	return out
}

// StudentInterventions monta as intervenções do Letramento para a exportação.
func (s *Service) StudentInterventions(ctx context.Context, tenantID, studentID string) ([]privacy.ExportLiteracyIntervention, error) {
	out := []privacy.ExportLiteracyIntervention{}
	if s.interv == nil {
		return out, nil
	}
	list, err := s.interv.ListLiteracyInterventions(ctx, tenantID, ports.LiteracyInterventionFilter{StudentID: studentID})
	if err != nil {
		return nil, err
	}
	for _, i := range list {
		e := privacy.ExportLiteracyIntervention{ID: i.ID, ClassID: i.ClassID, Skill: i.Skill, Goal: i.Goal, Activity: i.Activity, Status: string(i.Status), CreatedAt: i.CreatedAt}
		if len(i.StudentIDs) == 1 {
			e.Evidence = i.Evidence
		}
		out = append(out, e)
	}
	return out, nil
}
