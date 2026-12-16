package ai

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Letramento (SPEC-023): geração de proposta, transcrição de manuscrito e
// correção por rubrica. Cada um com prompt próprio e saída por ferramenta
// estrita; a validação de domínio (evidência literal, níveis da rubrica,
// cálculo da nota) é do serviço, não daqui.

var _ ports.LiteracyAI = (*Claude)(nil)

func promptHash(t taskPrompt) string {
	sum := sha256.Sum256([]byte(t.system))
	return hex.EncodeToString(sum[:8])
}

func strProp() map[string]any { return map[string]any{"type": "string"} }

func strList() map[string]any {
	return map[string]any{"type": "array", "items": strProp()}
}

func obj(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

// ---------------------------------------------------------- proposta ----

func literacyPromptSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":        strProp(),
			"theme":        strProp(),
			"description":  strProp(),
			"goal":         strProp(),
			"instructions": strProp(),
			"min_words":    map[string]any{"type": "integer"},
			"max_words":    map[string]any{"type": "integer"},
			"tipologia":    map[string]any{"type": "string", "enum": []string{"narrar_relatar", "argumentar"}, "description": "argumentar se o aluno precisa defender um pedido ou opinião com razões (carta de solicitação, de reclamação, de leitor, texto de opinião); narrar_relatar se conta, relata ou descreve (carta pessoal, relato, narrativa)"},
			"skill_codes":  strList(),
			"motivating_texts": map[string]any{"type": "array", "items": obj(map[string]any{
				"title": strProp(), "body": strProp(),
			}, "title", "body")},
		},
		Required:    []string{"title", "theme", "description", "goal", "instructions", "min_words", "max_words", "tipologia", "skill_codes", "motivating_texts"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// GenerateWritingPrompt gera o rascunho de uma proposta (PP-10, PP-11).
func (c *Claude) GenerateWritingPrompt(ctx context.Context, in ports.PromptGenerationInput) (ports.GeneratedPrompt, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	allowed := make([]map[string]string, 0, len(in.AllowedSkills))
	for _, o := range in.AllowedSkills {
		allowed = append(allowed, map[string]string{"code": o.Code, "description": o.Description})
	}
	brief, err := json.Marshal(map[string]any{"grade": in.Grade, "stage": in.Stage, "genre": in.Genre, "goal": in.Goal, "theme": in.Theme,
		"skill_codes": in.SkillCodes, "habilidades_permitidas": allowed})
	if err != nil {
		return ports.GeneratedPrompt{}, lessonplan.AIInvalidOutput("briefing de proposta inválido", err)
	}
	user := quoteUser("dados_do_professor", string(brief))
	payload, err := c.callTool(ctx, literacyPromptTask, user,
		"emitir_proposta", "Emite a proposta de produção textual. Use sempre esta ferramenta.", literacyPromptSchema())
	if err != nil {
		return ports.GeneratedPrompt{}, err
	}
	// Sem habilidade da lista (ou só de fora dela): uma nova tentativa com a
	// regra repetida. Persistindo, a proposta sai sem sugestão e o professor
	// vincula (QA IA-PROFESSOR A-38).
	if len(in.AllowedSkills) > 0 && len(in.SkillCodes) == 0 && len(allowedCodes(payload, in.AllowedSkills)) == 0 {
		lessonplan.ReportRetry(ctx)
		retry := user + "\n\nA emissão anterior não trouxe habilidade de `habilidades_permitidas`. Refaça a proposta e, em `skill_codes`, " +
			"ponha de 1 a 2 códigos copiados dessa lista, de habilidades de produção escrita do gênero pedido."
		if again, err := c.callTool(ctx, literacyPromptTask, retry,
			"emitir_proposta", "Emite a proposta de produção textual. Use sempre esta ferramenta.", literacyPromptSchema()); err == nil {
			payload = again
		}
	}
	var out struct {
		Title           string   `json:"title"`
		Theme           string   `json:"theme"`
		Description     string   `json:"description"`
		Goal            string   `json:"goal"`
		Instructions    string   `json:"instructions"`
		MinWords        int      `json:"min_words"`
		MaxWords        int      `json:"max_words"`
		Tipologia       string   `json:"tipologia"`
		SkillCodes      []string `json:"skill_codes"`
		MotivatingTexts []struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		} `json:"motivating_texts"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return ports.GeneratedPrompt{}, lessonplan.AIInvalidOutput("proposta gerada inválida", err)
	}
	codes := out.SkillCodes
	if len(in.AllowedSkills) > 0 {
		codes = keepAllowed(out.SkillCodes, in.AllowedSkills)
	}
	g := ports.GeneratedPrompt{Title: out.Title, Theme: out.Theme, Description: out.Description, Goal: out.Goal,
		Instructions: out.Instructions, MinWords: out.MinWords, MaxWords: out.MaxWords, SkillCodes: codes,
		Argumentative: out.Tipologia == "argumentar"}
	for _, t := range out.MotivatingTexts {
		g.MotivatingTexts = append(g.MotivatingTexts, literacy.MotivatingText{Title: t.Title, Body: t.Body})
	}
	return g, nil
}

// --------------------------------------------------------- tema ENEM ----

func enemTopicSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"theme":      strProp(),
			"context":    strProp(),
			"area":       strProp(),
			"difficulty": map[string]any{"type": "string", "enum": []string{"facil", "media", "dificil"}},
			"motivating_texts": map[string]any{"type": "array", "items": obj(map[string]any{
				"title": strProp(), "body": strProp(),
			}, "title", "body")},
		},
		Required:    []string{"theme", "context", "area", "difficulty", "motivating_texts"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// GenerateEnemTopic gera o rascunho de um tema ENEM para o banco da escola.
func (c *Claude) GenerateEnemTopic(ctx context.Context, in ports.TopicGenerationInput) (ports.GeneratedTopic, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	brief, err := json.Marshal(map[string]any{"grades": in.Grades, "idea": in.Idea, "area": in.Area, "difficulty": in.Difficulty})
	if err != nil {
		return ports.GeneratedTopic{}, lessonplan.AIInvalidOutput("briefing de tema inválido", err)
	}
	payload, err := c.callTool(ctx, literacyEnemTopicTask, quoteUser("dados_do_professor", string(brief)),
		"emitir_tema_enem", "Emite o rascunho do tema de redação ENEM. Use sempre esta ferramenta.", enemTopicSchema())
	if err != nil {
		return ports.GeneratedTopic{}, err
	}
	var out struct {
		Theme           string `json:"theme"`
		Context         string `json:"context"`
		Area            string `json:"area"`
		Difficulty      string `json:"difficulty"`
		MotivatingTexts []struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		} `json:"motivating_texts"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return ports.GeneratedTopic{}, lessonplan.AIInvalidOutput("tema gerado inválido", err)
	}
	g := ports.GeneratedTopic{Theme: out.Theme, Context: out.Context, Area: out.Area, Difficulty: out.Difficulty}
	for _, t := range out.MotivatingTexts {
		g.MotivatingTexts = append(g.MotivatingTexts, literacy.MotivatingText{Title: t.Title, Body: t.Body})
	}
	return g, nil
}

// -------------------------------------------------------- transcrição ----

func transcriptionSchema() anthropic.ToolInputSchemaParam {
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"lines": map[string]any{"type": "array", "items": obj(map[string]any{
				"page": map[string]any{"type": "integer"}, "text": strProp(), "confidence": map[string]any{"type": "number"},
			}, "page", "text", "confidence")},
		},
		Required:    []string{"lines"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// TranscribeHandwriting lê o manuscrito literalmente (MS-11, MS-12). Prompt
// só de transcrição, separado da correção.
func (c *Claude) TranscribeHandwriting(ctx context.Context, pages []ports.HandwritingPage, hints ports.TranscriptionHints) (ports.Transcription, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if len(pages) == 0 {
		return ports.Transcription{}, lessonplan.Invalid("manuscrito sem páginas", lessonplan.FieldError{Field: "pages", Reason: "required"})
	}
	brief, _ := json.Marshal(map[string]string{"title": hints.Title, "grade": hints.Grade, "genre": hints.Genre})
	blocks := []anthropic.ContentBlockParamUnion{anthropic.NewTextBlock(quoteUser("dados_da_atividade", string(brief)) +
		"\n\nAs páginas vêm a seguir, na ordem. Transcreva literalmente.")}
	for _, p := range pages {
		ct := strings.ToLower(strings.TrimSpace(p.MediaType))
		if ct != "image/jpeg" && ct != "image/png" {
			return ports.Transcription{}, lessonplan.Invalid("página precisa ser JPEG ou PNG", lessonplan.FieldError{Field: "pages", Reason: "invalid"})
		}
		blocks = append(blocks, anthropic.NewImageBlockBase64(ct, base64.StdEncoding.EncodeToString(p.Data)))
	}
	payload, err := c.callToolBlocks(ctx, literacyTranscribeTask, blocks, "emitir_transcricao",
		"Emite a transcrição literal, linha por linha. Use sempre esta ferramenta.", transcriptionSchema())
	if err != nil {
		return ports.Transcription{}, err
	}
	var out struct {
		Lines []struct {
			Page       int     `json:"page"`
			Text       string  `json:"text"`
			Confidence float64 `json:"confidence"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return ports.Transcription{}, lessonplan.AIInvalidOutput("transcrição inválida", err)
	}
	model, _, _ := c.settingsFor(literacyTranscribeTask)
	t := ports.Transcription{Model: string(model), PromptName: literacyTranscribeTask.name}
	for _, l := range out.Lines {
		t.Lines = append(t.Lines, ports.TranscriptionLine{Page: l.Page, Text: l.Text, Confidence: l.Confidence})
	}
	return t, nil
}

// ----------------------------------------------------------- correção ----

func evaluationSchema() anthropic.ToolInputSchemaParam {
	evidence := map[string]any{"type": "array", "items": obj(map[string]any{"quote": strProp(), "comment": strProp()}, "quote", "comment")}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"criteria": map[string]any{"type": "array", "items": obj(map[string]any{
				"criterion_key":            strProp(),
				"level_code":               strProp(),
				"evidence":                 evidence,
				"justification":            strProp(),
				"feedback":                 strProp(),
				"confidence":               map[string]any{"type": "number"},
				"insufficient_information": map[string]any{"type": "boolean"},
			}, "criterion_key", "level_code", "evidence", "justification", "feedback", "confidence", "insufficient_information")},
			"strengths":        strList(),
			"difficulties":     strList(),
			"next_steps":       strList(),
			"rewrite_guidance": strProp(),
			"off_topic":        map[string]any{"type": "boolean"},
			"off_genre":        map[string]any{"type": "boolean"},
		},
		Required:    []string{"criteria", "strengths", "difficulties", "next_steps", "rewrite_guidance", "off_topic", "off_genre"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// EvaluateWriting sugere o nível de cada critério com evidências (AV-01..04).
func (c *Claude) EvaluateWriting(ctx context.Context, in ports.EvaluationInput) (ports.EvaluationOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	activity, _ := json.Marshal(map[string]any{"grade": in.Grade, "stage": in.Stage, "genre": in.Genre, "title": in.Title,
		"theme": in.Theme, "instructions": in.Instructions, "motivating_texts": in.MotivatingTexts})
	rubric, _ := json.Marshal(in.Criteria)
	user := quoteUser("dados_da_atividade", string(activity)) + "\n\n" + quoteUser("rubrica", string(rubric)) + "\n\n" +
		quoteUser("texto_do_aluno", in.Text)
	task := literacyEvaluateTask
	if in.ENEM {
		task = literacyEnemTask
	}
	payload, err := c.callTool(ctx, task, user, "emitir_correcao",
		"Emite a correção completa numa única chamada: em `criteria`, um item para cada critério da rubrica, todos de uma vez, com evidências literais. Use sempre esta ferramenta, uma vez só.", evaluationSchema())
	if err != nil {
		return ports.EvaluationOutput{}, err
	}
	out, err := parseEvaluation(payload)
	if err != nil {
		return ports.EvaluationOutput{}, err
	}
	model, _, _ := c.settingsFor(task)
	out.Model, out.PromptName, out.PromptHash = string(model), task.name, promptHash(task)
	return out, nil
}

func parseEvaluation(payload json.RawMessage) (ports.EvaluationOutput, error) {
	var raw struct {
		Criteria []struct {
			CriterionKey string `json:"criterion_key"`
			LevelCode    string `json:"level_code"`
			Evidence     []struct {
				Quote   string `json:"quote"`
				Comment string `json:"comment"`
			} `json:"evidence"`
			Justification           string  `json:"justification"`
			Feedback                string  `json:"feedback"`
			Confidence              float64 `json:"confidence"`
			InsufficientInformation bool    `json:"insufficient_information"`
		} `json:"criteria"`
		Strengths       []string `json:"strengths"`
		Difficulties    []string `json:"difficulties"`
		NextSteps       []string `json:"next_steps"`
		RewriteGuidance string   `json:"rewrite_guidance"`
		OffTopic        bool     `json:"off_topic"`
		OffGenre        bool     `json:"off_genre"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return ports.EvaluationOutput{}, lessonplan.AIInvalidOutput("correção inválida", err)
	}
	out := ports.EvaluationOutput{Strengths: raw.Strengths, Difficulties: raw.Difficulties, NextSteps: raw.NextSteps,
		RewriteGuidance: raw.RewriteGuidance, OffTopic: raw.OffTopic, OffGenre: raw.OffGenre}
	for _, c := range raw.Criteria {
		ce := ports.CriterionEvaluation{CriterionKey: c.CriterionKey, LevelCode: c.LevelCode, Justification: c.Justification,
			Feedback: c.Feedback, Confidence: c.Confidence, InsufficientInformation: c.InsufficientInformation}
		for _, e := range c.Evidence {
			ce.Evidence = append(ce.Evidence, ports.EvidenceQuote{Quote: e.Quote, Comment: e.Comment})
		}
		out.Criteria = append(out.Criteria, ce)
	}
	return out, nil
}

// keepAllowed fica só com os códigos da lista oficial enviada.
func keepAllowed(codes []string, allowed []ports.SkillOption) []string {
	ok := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		ok[strings.ToUpper(o.Code)] = true
	}
	var out []string
	for _, c := range codes {
		if ok[strings.ToUpper(strings.TrimSpace(c))] {
			out = append(out, strings.ToUpper(strings.TrimSpace(c)))
		}
	}
	return out
}

// allowedCodes lê skill_codes de uma emissão e devolve os que estão na lista.
func allowedCodes(payload []byte, allowed []ports.SkillOption) []string {
	var out struct {
		SkillCodes []string `json:"skill_codes"`
	}
	if json.Unmarshal(payload, &out) != nil {
		return nil
	}
	return keepAllowed(out.SkillCodes, allowed)
}
