package ai

import (
	"context"
	"encoding/json"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var (
	_ ports.InterventionAI = (*Engine)(nil)
	_ ports.SkillLinkAI    = (*Engine)(nil)
)

func interventionSchema() llm.Schema {
	return llm.Schema{
		Properties: map[string]any{"objective": strProp(), "strategies": strList(), "activities": strList(), "success_criteria": strProp()},
		Required:   []string{"objective", "strategies", "activities", "success_criteria"}, ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// SuggestIntervention sugere o plano de uma intervenção (Radar 4.1).
func (c *Engine) SuggestIntervention(ctx context.Context, in ports.InterventionBrief) (ports.SuggestedPlan, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	brief, err := json.Marshal(in)
	if err != nil {
		return ports.SuggestedPlan{}, lessonplan.AIInvalidOutput("dados da intervenção inválidos", err)
	}
	payload, err := c.callTool(ctx, interventionPlanTask, quoteUser("dados_do_professor", string(brief)),
		"emitir_intervencao", "Emite o plano da intervenção. Use sempre esta ferramenta.", interventionSchema())
	if err != nil {
		return ports.SuggestedPlan{}, err
	}
	var p intervention.Plan
	if err := json.Unmarshal(payload, &p); err != nil {
		return ports.SuggestedPlan{}, lessonplan.AIInvalidOutput("plano de intervenção inválido", err)
	}
	model, _, _ := c.settingsFor(interventionPlanTask)
	return ports.SuggestedPlan{Plan: p, Model: model, Prompt: promptVersion(interventionPlanTask)}, nil
}

func skillLinkSchema() llm.Schema {
	return llm.Schema{
		Properties: map[string]any{"prerequisites": map[string]any{"type": "array", "items": map[string]any{
			"type": "object", "properties": map[string]any{"code": strProp(), "justification": strProp()},
			"required": []string{"code", "justification"}, "additionalProperties": false,
		}}},
		Required: []string{"prerequisites"}, ExtraFields: map[string]any{"additionalProperties": false},
	}
}

// SuggestSkillLinks sugere pré-requisitos entre as candidatas (Radar 2.2).
func (c *Engine) SuggestSkillLinks(ctx context.Context, in ports.SkillLinkBrief) ([]ports.SuggestedLink, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	brief, err := json.Marshal(in)
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("dados da habilidade inválidos", err)
	}
	payload, err := c.callTool(ctx, skillLinksTask, quoteUser("dados_do_professor", string(brief)),
		"emitir_prerequisitos", "Emite os pré-requisitos da habilidade. Use sempre esta ferramenta.", skillLinkSchema())
	if err != nil {
		return nil, err
	}
	var out struct {
		Prerequisites []struct {
			Code          string `json:"code"`
			Justification string `json:"justification"`
		} `json:"prerequisites"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return nil, lessonplan.AIInvalidOutput("pré-requisitos inválidos", err)
	}
	list := []ports.SuggestedLink{}
	for _, p := range out.Prerequisites {
		list = append(list, ports.SuggestedLink{Requires: p.Code, Justification: p.Justification})
	}
	return list, nil
}

// SuggestIntervention devolve um plano simulado.
func (f *Fake) SuggestIntervention(ctx context.Context, in ports.InterventionBrief) (ports.SuggestedPlan, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.SuggestedPlan{}, err
	}
	code := ""
	if len(in.Skills) > 0 {
		code = in.Skills[0].Code
	}
	return ports.SuggestedPlan{Model: "fake", Prompt: "intervencao-sugestao", Plan: intervention.Plan{
		Objective: "Retomar " + code + " desde a base.", Strategies: []string{"Trabalhar em duplas com material concreto."},
		Activities: []string{"Resolver três situações do dia a dia."}, SuccessCriteria: "Acertar pelo menos 7 de 10 questões da habilidade."}}, nil
}

// SuggestSkillLinks devolve a primeira candidata.
func (f *Fake) SuggestSkillLinks(ctx context.Context, in ports.SkillLinkBrief) ([]ports.SuggestedLink, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return nil, err
	}
	if len(in.Candidates) == 0 {
		return nil, nil
	}
	return []ports.SuggestedLink{{Requires: in.Candidates[0].Code, Justification: "Base para a habilidade."}}, nil
}
