package literacy

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// DIDAX-COM-004: a redação comum e a ENEM usam as mesmas rotas; a rubrica
// decide a parte. Escola só com ENEM não cria tema de produção textual, e a
// só com produção textual não cria tema na matriz ENEM.
func TestWritingPartFollowsRubric(t *testing.T) {
	s, _ := newSvcWithCatalog(t)
	in := func(rubric string) lit.PromptInput {
		p := relatoOK()
		p.RubricID = rubric
		if rubric == EnemRubricID {
			p.Grade, p.Genre = "EM3", lit.GenreDissertativoArg
		}
		return p
	}
	only := func(m school.Module) context.Context {
		return school.WithModules(context.Background(), school.School{Modules: []school.Module{m}})
	}
	disabled := func(err error, want school.Module) bool {
		m, ok := school.DisabledModule(err)
		return ok && m == want
	}

	if _, err := s.CreatePrompt(only(school.ModuleRedacaoEnem), prof, in("rub_didax_ei_narrativo")); !disabled(err, school.ModuleProducaoTextual) {
		t.Fatalf("produção textual numa escola só ENEM = %v", err)
	}
	if _, err := s.CreatePrompt(only(school.ModuleProducaoTextual), prof, in(EnemRubricID)); !disabled(err, school.ModuleRedacaoEnem) {
		t.Fatalf("matriz ENEM numa escola só de produção textual = %v", err)
	}
	if _, err := s.CreatePrompt(only(school.ModuleProducaoTextual), prof, in("rub_didax_ei_narrativo")); err != nil {
		t.Fatalf("produção textual com a parte contratada = %v", err)
	}
	// Tema sem rubrica é produção textual.
	if _, err := s.CreatePrompt(only(school.ModuleRedacaoEnem), prof, in("")); !disabled(err, school.ModuleProducaoTextual) {
		t.Fatalf("tema sem rubrica numa escola só ENEM = %v", err)
	}
	// Contexto sem escola (tarefas, testes antigos) libera.
	if _, err := s.CreatePrompt(context.Background(), prof, in("rub_didax_ei_narrativo")); err != nil {
		t.Fatalf("sem escola no contexto = %v", err)
	}
	if lessonplan.CodeOf(school.ErrModuleDisabled(school.ModuleRedacaoEnem)) == lessonplan.CodeValidation {
		t.Fatal("recurso desligado não pode virar 422")
	}
}

// A parte cobrada sai da tarefa; a tarefa antiga, sem Part, usa o Feature.
func TestJobPart(t *testing.T) {
	cases := []struct {
		job  lit.Job
		want school.Module
	}{
		{lit.Job{Part: "redacao_enem"}, school.ModuleRedacaoEnem},
		{lit.Job{Part: "producao_textual", Feature: string(usage.FeatureLiteracyEnem)}, school.ModuleProducaoTextual},
		{lit.Job{Feature: string(usage.FeatureLiteracyEnem)}, school.ModuleRedacaoEnem},
		{lit.Job{Feature: string(usage.FeatureLiteracyEvaluate)}, school.ModuleProducaoTextual},
	}
	for _, c := range cases {
		if got := jobPart(&c.job); got != c.want {
			t.Errorf("jobPart(%+v) = %s, quer %s", c.job, got, c.want)
		}
	}
}
