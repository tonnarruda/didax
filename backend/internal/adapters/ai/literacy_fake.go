package ai

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// FakeLiteracy controla as respostas simuladas do Letramento nos testes.
type FakeLiteracy struct {
	// Transcription substitui o texto lido do manuscrito (linhas separadas por \n).
	Transcription string
	// TranscriptionConfidence é a confiança de cada linha (zero = 0,95).
	TranscriptionConfidence float64
	// InventQuote faz a correção citar um trecho que não está no texto.
	InventQuote bool
	// Level é o nível escolhido em todos os critérios (vazio = o segundo nível).
	Level string
	// LowConfidence devolve confiança 0,4 em todos os critérios.
	LowConfidence bool
	// SkipCriterion omite o primeiro critério da resposta.
	SkipCriterion   bool
	EvaluateCalls   int
	TranscribeCalls int
	GenerateCalls   int
	TopicCalls      int
	// ReadingLevel troca a categoria que o diagnóstico da leitura devolve.
	ReadingLevel  literacy.ReadingLevel
	DiagnoseCalls int
	LastReading   ports.ReadingDiagnosisInput
}

var _ ports.LiteracyAI = (*Fake)(nil)

// GenerateWritingPrompt devolve uma proposta simulada.
func (f *Fake) GenerateWritingPrompt(ctx context.Context, in ports.PromptGenerationInput) (ports.GeneratedPrompt, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.GeneratedPrompt{}, err
	}
	f.Literacy.GenerateCalls++
	theme := in.Theme
	if theme == "" {
		theme = "O lugar onde eu moro"
	}
	return ports.GeneratedPrompt{
		Title: "Proposta simulada: " + theme, Theme: theme, Description: "Contexto simulado da proposta.",
		Goal: "Objetivo simulado.", Instructions: "1. Leia o texto de apoio.\n2. Escreva o seu texto.",
		MinWords: 80, MaxWords: 150, SkillCodes: append(append([]string{}, in.SkillCodes...), "EF15LP05", "XX99ZZ99"),
		MotivatingTexts: []literacy.MotivatingText{{Title: "Apoio", Body: "Texto de apoio simulado.", Source: "Fulano de Tal, Jornal Real"}},
	}, nil
}

// GenerateEnemTopic devolve um tema simulado.
func (f *Fake) GenerateEnemTopic(ctx context.Context, in ports.TopicGenerationInput) (ports.GeneratedTopic, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.GeneratedTopic{}, err
	}
	f.Literacy.TopicCalls++
	theme := "Desafios para a convivência nas escolas brasileiras"
	if in.Idea != "" {
		theme = "Desafios ligados a " + in.Idea + " no Brasil"
	}
	return ports.GeneratedTopic{Theme: theme, Context: "Contextualização simulada.", Area: in.Area, Difficulty: in.Difficulty,
		MotivatingTexts: []literacy.MotivatingText{{Title: "Texto 1", Body: "Texto motivador simulado."}}}, nil
}

// TranscribeHandwriting devolve a transcrição configurada.
func (f *Fake) TranscribeHandwriting(ctx context.Context, pages []ports.HandwritingPage, _ ports.TranscriptionHints) (ports.Transcription, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.Transcription{}, err
	}
	f.Literacy.TranscribeCalls++
	text := f.Literacy.Transcription
	if text == "" {
		text = "Era uma vez um menino que morava perto do rio.\nEle gostava de pescar com o avô."
	}
	conf := f.Literacy.TranscriptionConfidence
	if conf == 0 {
		conf = 0.95
	}
	t := ports.Transcription{Model: "fake", PromptName: "letramento-transcricao"}
	for _, l := range strings.Split(text, "\n") {
		t.Lines = append(t.Lines, ports.TranscriptionLine{Page: 1, Text: l, Confidence: conf})
	}
	return t, nil
}

// EvaluateWriting escolhe o mesmo nível em todos os critérios e cita o começo
// do texto, literalmente.
func (f *Fake) EvaluateWriting(ctx context.Context, in ports.EvaluationInput) (ports.EvaluationOutput, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.EvaluationOutput{}, err
	}
	f.Literacy.EvaluateCalls++
	quote := firstWords(in.Text, 6)
	if f.Literacy.InventQuote {
		quote = "um trecho que o aluno nunca escreveu"
	}
	conf := 0.9
	if f.Literacy.LowConfidence {
		conf = 0.4
	}
	out := ports.EvaluationOutput{Strengths: []string{"Texto com começo claro."}, Difficulties: []string{"Pontuação irregular."},
		NextSteps: []string{"Revise a pontuação."}, RewriteGuidance: "Divida o texto em parágrafos.", Model: "fake",
		PromptName: "letramento-correcao", PromptHash: "fake"}
	for i, c := range in.Criteria {
		if i == 0 && f.Literacy.SkipCriterion {
			continue
		}
		level := f.Literacy.Level
		if level == "" && len(c.Levels) > 1 {
			level = c.Levels[1].Code
		}
		out.Criteria = append(out.Criteria, ports.CriterionEvaluation{CriterionKey: c.Key, LevelCode: level,
			Evidence: []ports.EvidenceQuote{{Quote: quote, Comment: "Trecho de exemplo."}}, Justification: "Justificativa simulada.",
			Feedback: "Feedback simulado para o critério " + c.Name + ".", Confidence: conf})
	}
	return out, nil
}

// DiagnoseReading classifica pelos cortes recebidos, como o prompt manda.
func (f *Fake) DiagnoseReading(ctx context.Context, in ports.ReadingDiagnosisInput) (ports.ReadingDiagnosisOutput, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.ReadingDiagnosisOutput{}, err
	}
	f.Literacy.DiagnoseCalls++
	f.Literacy.LastReading = in
	m := in.Metrics
	level := f.Literacy.ReadingLevel
	switch {
	case level != "":
	case in.Mark == nil:
		level = literacy.LevelNoReference
	case strings.HasPrefix(string(in.Profile), "pre_leitor"):
		level = literacy.LevelPreReader
	default:
		level = in.Mark.Classify(m.Correct, m.WCPM, m.Accuracy, in.TextWords)
	}
	return ports.ReadingDiagnosisOutput{Model: "fake", PromptName: "letramento-fluencia", PromptHash: "fake", DiagnosisText: literacy.DiagnosisText{
		Level: level, Summary: "Resumo simulado.", Strengths: []string{"Lê palavras frequentes."}, NextSteps: []string{"Releitura em dupla."},
		StudentMessage: "Você leu com atenção. Leia o texto de novo em voz alta."}}, nil
}

func firstWords(s string, n int) string {
	w := strings.Fields(s)
	if len(w) > n {
		w = w[:n]
	}
	return strings.Join(w, " ")
}
