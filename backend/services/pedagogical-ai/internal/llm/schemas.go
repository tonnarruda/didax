package llm

import (
	"encoding/json"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
)

// Nomes das ferramentas (os da main).
const (
	toolPlan    = "emitir_plano_de_aula"
	toolAnnual  = "emitir_plano_anual"
	toolClarify = "emitir_perguntas"
)

// Os esquemas são os da main, em snake_case: os prompts citam esses nomes
// (teacher_script, student_action). additionalProperties: false é exigido pela
// ferramenta estrita e vai em ExtraFields, porque o tipo do SDK não tem o campo.

var strs = map[string]any{"type": "array", "items": map[string]any{"type": "string"}}

func refSchema(desc string) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"code":        map[string]any{"type": "string", "description": desc},
			"description": map[string]any{"type": "string"},
		},
		"required":             []string{"code", "description"},
		"additionalProperties": false,
	}
}

func planSchema() anthropic.ToolInputSchemaParam {
	refs := map[string]any{"type": "array", "items": refSchema("Código BNCC, ex.: EF09MA05")}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":        map[string]any{"type": "string", "description": "Título do plano de aula"},
			"summary":      map[string]any{"type": "string", "description": "Resumo em uma frase do que foi produzido ou alterado"},
			"objectives":   strs,
			"competencies": refs,
			"skills":       refs,
			"syllabus":     map[string]any{"type": "string"},
			"methodology":  map[string]any{"type": "string"},
			"stages": map[string]any{"type": "array", "items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name":             map[string]any{"type": "string"},
					"duration_minutes": map[string]any{"type": "integer"},
					"description":      map[string]any{"type": "string", "description": "O que acontece na etapa, em 1 a 3 frases"},
					"teacher_script":   map[string]any{"type": "string", "description": "O que o professor diz ou pergunta, com as falas entre aspas"},
					"student_action":   map[string]any{"type": "string", "description": "O que os alunos fazem nesta etapa"},
					"skills":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Códigos BNCC trabalhados nesta etapa, entre os do plano"},
				},
				"required":             []string{"name", "duration_minutes", "description", "teacher_script", "student_action", "skills"},
				"additionalProperties": false,
			}},
			"resources":  strs,
			"assessment": strs,
			"activities": map[string]any{"type": "array", "items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":            map[string]any{"type": "string"},
					"description":      map[string]any{"type": "string"},
					"duration_minutes": map[string]any{"type": "integer"},
				},
				"required":             []string{"title", "description", "duration_minutes"},
				"additionalProperties": false,
			}},
			"homework": map[string]any{"type": "string"},
			"notes":    map[string]any{"type": "string"},
		},
		Required: []string{"title", "summary", "objectives", "competencies", "skills", "syllabus", "methodology", "stages",
			"resources", "assessment", "activities", "homework", "notes"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func annualSchema() anthropic.ToolInputSchemaParam {
	ref := refSchema("Código BNCC oficial, ex.: EF05MA03")
	unit := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title":       map[string]any{"type": "string", "description": "Título curto da unidade"},
			"contents":    strs,
			"skills":      map[string]any{"type": "array", "items": ref},
			"lessons":     map[string]any{"type": "integer", "description": "Aulas previstas para a unidade"},
			"methodology": map[string]any{"type": "string"},
		},
		"required":             []string{"title", "contents", "skills", "lessons", "methodology"},
		"additionalProperties": false,
	}
	period := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":       map[string]any{"type": "string", "description": "Nome do período exatamente como no briefing"},
			"units":      map[string]any{"type": "array", "items": unit},
			"assessment": strs,
		},
		"required":             []string{"name", "units", "assessment"},
		"additionalProperties": false,
	}
	return anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"title":        map[string]any{"type": "string"},
			"summary":      map[string]any{"type": "string", "description": "Uma frase sobre como o ano foi organizado"},
			"objectives":   strs,
			"competencies": map[string]any{"type": "array", "items": ref},
			"periods":      map[string]any{"type": "array", "items": period},
			"resources":    strs,
			"notes":        map[string]any{"type": "string"},
		},
		Required:    []string{"title", "summary", "objectives", "competencies", "periods", "resources", "notes"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

func clarifySchema() anthropic.ToolInputSchemaParam {
	q := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"question": map[string]any{"type": "string"},
			"options":  strs,
		},
		"required":             []string{"question", "options"},
		"additionalProperties": false,
	}
	return anthropic.ToolInputSchemaParam{
		Properties:  map[string]any{"questions": map[string]any{"type": "array", "items": q, "description": "De 0 a 3 perguntas"}},
		Required:    []string{"questions"},
		ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// --- leitura da resposta ------------------------------------------------------------------

type refJSON struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type planJSON struct {
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	Objectives   []string  `json:"objectives"`
	Competencies []refJSON `json:"competencies"`
	Skills       []refJSON `json:"skills"`
	Syllabus     string    `json:"syllabus"`
	Methodology  string    `json:"methodology"`
	Stages       []struct {
		Name            string   `json:"name"`
		DurationMinutes int      `json:"duration_minutes"`
		Description     string   `json:"description"`
		TeacherScript   string   `json:"teacher_script"`
		StudentAction   string   `json:"student_action"`
		Skills          []string `json:"skills"`
	} `json:"stages"`
	Resources  []string `json:"resources"`
	Assessment []string `json:"assessment"`
	Activities []struct {
		Title           string `json:"title"`
		Description     string `json:"description"`
		DurationMinutes int    `json:"duration_minutes"`
	} `json:"activities"`
	Homework string `json:"homework"`
	Notes    string `json:"notes"`
}

type annualJSON struct {
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	Objectives   []string  `json:"objectives"`
	Competencies []refJSON `json:"competencies"`
	Periods      []struct {
		Name  string `json:"name"`
		Units []struct {
			Title       string    `json:"title"`
			Contents    []string  `json:"contents"`
			Skills      []refJSON `json:"skills"`
			Lessons     int       `json:"lessons"`
			Methodology string    `json:"methodology"`
		} `json:"units"`
		Assessment []string `json:"assessment"`
	} `json:"periods"`
	Resources []string `json:"resources"`
	Notes     string   `json:"notes"`
}

func refs(in []refJSON) []domain.BNCCRef {
	var out []domain.BNCCRef
	for _, r := range in {
		if code := strings.TrimSpace(r.Code); code != "" {
			out = append(out, domain.BNCCRef{Code: code, Description: strings.TrimSpace(r.Description)})
		}
	}
	return out
}

// decodePlan lê o plano de aula. summary volta à parte (resumo da revisão).
func decodePlan(raw json.RawMessage) (title, summary string, c domain.Content, err error) {
	var p planJSON
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", "", domain.Content{}, err
	}
	c = domain.Content{
		Summary: strings.TrimSpace(p.Summary), Objectives: p.Objectives, Competencies: refs(p.Competencies), Skills: refs(p.Skills),
		Syllabus: p.Syllabus, Methodology: p.Methodology, Resources: p.Resources, Assessment: p.Assessment,
		Homework: p.Homework, Notes: p.Notes,
	}
	for _, s := range p.Stages {
		c.Stages = append(c.Stages, domain.Stage{Name: s.Name, DurationMinutes: s.DurationMinutes, Description: s.Description,
			TeacherScript: s.TeacherScript, StudentAction: s.StudentAction, Skills: s.Skills})
	}
	for _, a := range p.Activities {
		c.Activities = append(c.Activities, domain.Activity{Title: a.Title, Description: a.Description, DurationMinutes: a.DurationMinutes})
	}
	return strings.TrimSpace(p.Title), strings.TrimSpace(p.Summary), c, nil
}

// decodeAnnual lê o plano anual: objetivos, competências, recursos e notas no
// conteúdo; os períodos no anual (a estrutura do ano é imposta depois).
func decodeAnnual(raw json.RawMessage) (title, summary string, c domain.Content, a *domain.Annual, err error) {
	var p annualJSON
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", "", domain.Content{}, nil, err
	}
	c = domain.Content{Summary: strings.TrimSpace(p.Summary), Objectives: p.Objectives, Competencies: refs(p.Competencies),
		Resources: p.Resources, Notes: p.Notes}
	a = &domain.Annual{}
	for _, per := range p.Periods {
		dp := domain.AnnualPeriod{Name: per.Name, Assessment: per.Assessment}
		for _, u := range per.Units {
			dp.Units = append(dp.Units, domain.AnnualUnit{Title: u.Title, Contents: u.Contents, Skills: refs(u.Skills), Lessons: u.Lessons, Methodology: u.Methodology})
		}
		a.Periods = append(a.Periods, dp)
	}
	return strings.TrimSpace(p.Title), strings.TrimSpace(p.Summary), c, a, nil
}

func decodeQuestions(raw json.RawMessage) ([]domain.ClarifyQuestion, error) {
	var p struct {
		Questions []struct {
			Question string   `json:"question"`
			Options  []string `json:"options"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	out := make([]domain.ClarifyQuestion, 0, len(p.Questions))
	for _, q := range p.Questions {
		out = append(out, domain.ClarifyQuestion{Question: q.Question, Options: q.Options})
	}
	return domain.CleanQuestions(out), nil
}
