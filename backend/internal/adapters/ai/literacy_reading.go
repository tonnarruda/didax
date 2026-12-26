package ai

import (
	"context"
	"encoding/json"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Diagnóstico da Fluência Leitora. A IA recebe as medidas prontas: ela não ouve
// a gravação nem refaz conta.

func diagnosisSchema() llm.Schema {
	return llm.Schema{
		Properties: map[string]any{
			"level": map[string]any{"type": "string", "enum": []string{string(literacy.LevelPreReader), string(literacy.LevelBeginner),
				string(literacy.LevelDeveloping), string(literacy.LevelFluent), string(literacy.LevelInconclusive), string(literacy.LevelNoReference)}},
			"summary":         strProp(),
			"strengths":       strList(),
			"difficulties":    map[string]any{"type": "array", "items": obj(map[string]any{"text": strProp(), "words": strList()}, "text", "words")},
			"next_steps":      strList(),
			"student_message": strProp(),
		},
		Required:    []string{"level", "summary", "strengths", "difficulties", "next_steps", "student_message"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func readingMarkJSON(k *literacy.ReadingMark) map[string]any {
	if k == nil {
		return nil
	}
	speed := "velocidade_minima"
	if k.Above {
		speed = "velocidade_acima_de"
	}
	return map[string]any{speed: k.WCPM, "precisao_acima_de": k.Accuracy, "em_desenvolvimento_a_partir_de": k.DevelopingFrom(), "fonte": k.Source}
}

// DiagnoseReading classifica a leitura pelos cortes e escreve a análise.
func (c *Engine) DiagnoseReading(ctx context.Context, in ports.ReadingDiagnosisInput) (ports.ReadingDiagnosisOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	m := in.Metrics
	r := map[string]any{"serie_do_aluno": in.Grade, "titulo": in.TextTitle, "serie_do_texto": in.TextGrade, "texto": in.Text, "palavras_do_texto": in.TextWords,
		"palavras_corretas_por_minuto": m.WCPM, "precisao": m.Accuracy, "palavras_corretas": m.Correct, "trocas": m.Substitutions, "omissoes": m.Omissions,
		"acrescimos": m.Insertions, "repeticoes": m.Repetitions, "autocorrecoes": m.SelfCorrections, "segundos": m.DurationSeconds,
		"pausas_longas": m.Prosody.LongMidPauses, "pontuacao_respeitada": m.Prosody.PunctuationPauses}
	if m.Confidence != nil {
		r["confianca"] = m.Confidence.Score
	}
	if m.Prosody.Adjusted {
		r["expressividade_avaliada_pelo_professor"] = m.Prosody.Label
	}
	if in.Profile != "" {
		r["perfil_caed"] = in.Profile
	}
	if in.Comprehension != nil {
		r["compreensao"] = *in.Comprehension
	}
	type deviation struct {
		Kind    string `json:"tipo"`
		Text    string `json:"texto,omitempty"`
		Read    string `json:"lido,omitempty"`
		Dubious bool   `json:"duvidoso,omitempty"`
	}
	devs := []deviation{}
	for _, w := range in.Deviations {
		devs = append(devs, deviation{Kind: string(w.Op), Text: w.Ref, Read: w.Read, Dubious: w.LowRec || w.Accent})
	}
	reading, _ := json.Marshal(r)
	mark, _ := json.Marshal(readingMarkJSON(in.Mark))
	deviations, _ := json.Marshal(devs)
	user := quoteUser("leitura", string(reading)) + "\n\n" + quoteUser("cortes", string(mark)) + "\n\n" + quoteUser("desvios", string(deviations))
	payload, err := c.callTool(ctx, literacyReadingTask, user, "emitir_diagnostico",
		"Emite o diagnóstico da leitura. Use sempre esta ferramenta, uma vez só.", diagnosisSchema())
	if err != nil {
		return ports.ReadingDiagnosisOutput{}, err
	}
	var raw struct {
		Level        string   `json:"level"`
		Summary      string   `json:"summary"`
		Strengths    []string `json:"strengths"`
		Difficulties []struct {
			Text  string   `json:"text"`
			Words []string `json:"words"`
		} `json:"difficulties"`
		NextSteps      []string `json:"next_steps"`
		StudentMessage string   `json:"student_message"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return ports.ReadingDiagnosisOutput{}, lessonplan.AIInvalidOutput("diagnóstico inválido", err)
	}
	model, _, _ := c.settingsFor(literacyReadingTask)
	out := ports.ReadingDiagnosisOutput{Model: string(model), PromptName: literacyReadingTask.name, PromptHash: promptHash(literacyReadingTask),
		DiagnosisText: literacy.DiagnosisText{Level: literacy.ReadingLevel(raw.Level), Summary: raw.Summary, Strengths: raw.Strengths,
			NextSteps: raw.NextSteps, StudentMessage: raw.StudentMessage}}
	for _, d := range raw.Difficulties {
		out.Difficulties = append(out.Difficulties, literacy.DiagnosisPoint{Text: d.Text, Words: d.Words})
	}
	return out, nil
}
