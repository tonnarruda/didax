package literacy

import (
	"context"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// catalogo finge a BNCC com dois códigos reais.
type catalogo struct{}

func (catalogo) SkillDescription(code string) (string, string, bool) {
	code = strings.ToUpper(strings.TrimSpace(code))
	switch code {
	case "EF05LP26", "EF15LP05":
		return code, "habilidade", true
	}
	return "", "", false
}

func newSvcWithCatalog(t *testing.T) (*Service, *ai.Fake) {
	t.Helper()
	repo := memrepo.New()
	f := &ai.Fake{}
	s := New(Deps{Rubrics: repo, Prompts: repo, AI: f, Catalog: catalogo{}, Clock: &sys.FixedClock{T: t0}, IDs: &sys.SeqIDGen{}})
	if err := s.SeedDefaults(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s, f
}

func relato() lit.PromptInput {
	return lit.PromptInput{Title: "Meu bairro", Grade: "EF5", Genre: lit.GenreRelato, RubricID: "rub_didax_ei_narrativo",
		SkillCodes: []string{"EF05LP26", "EF99XX99"}}
}

func relatoOK() lit.PromptInput {
	in := relato()
	in.SkillCodes = []string{"EF05LP26"}
	return in
}

func TestPromptLifecycle(t *testing.T) {
	ctx := context.Background()
	s, _ := newSvcWithCatalog(t)
	if _, err := s.CreatePrompt(ctx, prof, relato()); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código BNCC inexistente digitado pelo professor = %v, quer 422 (F1-15)", err)
	}
	ok := relato()
	ok.SkillCodes = []string{"ef05lp26"}
	p, err := s.CreatePrompt(ctx, prof, ok)
	if err != nil || len(p.SkillCodes) != 1 || p.SkillCodes[0] != "EF05LP26" {
		t.Fatalf("grafia oficial = %v %v", p, err)
	}
	in := relatoOK()
	in.RubricID = ""
	p, err = s.UpdatePrompt(ctx, prof, p.ID, in, p.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApprovePrompt(ctx, prof, p.ID); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("aprovar sem rubrica = %v", err)
	}
	p, err = s.UpdatePrompt(ctx, prof, p.ID, relatoOK(), p.Version)
	if err != nil {
		t.Fatal(err)
	}
	if p, err = s.ApprovePrompt(ctx, prof, p.ID); err != nil || p.Status != lit.PromptApproved {
		t.Fatalf("aprovar = %v", err)
	}
	if _, err := s.UpdatePrompt(ctx, prof, p.ID, relatoOK(), p.Version-1); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("versão velha = %v", err)
	}
	if _, err := s.UpdatePrompt(ctx, prof2, p.ID, relatoOK(), p.Version); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor edita proposta não compartilhada = %v", err)
	}
}

// PP-20: professor vê as próprias e as compartilhadas aprovadas; a
// coordenação vê todas; filtros funcionam; arquivada some.
func TestPromptLibraryVisibility(t *testing.T) {
	ctx := context.Background()
	s, _ := newSvcWithCatalog(t)
	mine, _ := s.CreatePrompt(ctx, prof, relatoOK())
	shared := relatoOK()
	shared.Title, shared.Shared, shared.Genre = "Carta ao prefeito", true, lit.GenreCarta
	other, _ := s.CreatePrompt(ctx, prof2, shared)
	draftShared := relatoOK()
	draftShared.Title, draftShared.Shared = "Rascunho compartilhado", true
	_, _ = s.CreatePrompt(ctx, prof2, draftShared)
	if _, err := s.ApprovePrompt(ctx, prof2, other.ID); err != nil {
		t.Fatal(err)
	}

	titles := func(a lessonplan.Actor, f ports.PromptFilter) map[string]bool {
		list, err := s.ListPrompts(ctx, a, f)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, p := range list {
			out[p.Title] = true
		}
		return out
	}
	got := titles(prof, ports.PromptFilter{})
	if !got["Meu bairro"] || !got["Carta ao prefeito"] || got["Rascunho compartilhado"] || len(got) != 2 {
		t.Fatalf("biblioteca do professor = %v", got)
	}
	if got := titles(coord, ports.PromptFilter{}); len(got) != 3 {
		t.Fatalf("biblioteca da coordenação = %v", got)
	}
	if got := titles(prof, ports.PromptFilter{Genre: lit.GenreCarta, Query: "PREFEITO"}); len(got) != 1 {
		t.Fatalf("filtro = %v", got)
	}
	cp, err := s.CopyPrompt(ctx, prof, other.ID)
	if err != nil || cp.AuthorID != prof.UserID || cp.CopiedFrom != other.ID || cp.Status != lit.PromptDraft {
		t.Fatalf("copiar = %+v %v", cp, err)
	}
	if _, err := s.ArchivePrompt(ctx, prof, mine.ID); err != nil {
		t.Fatal(err)
	}
	if got := titles(prof, ports.PromptFilter{}); got["Meu bairro"] {
		t.Fatal("arquivada continua na biblioteca")
	}
	if _, err := s.ListPrompts(ctx, aluno, ports.PromptFilter{}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("aluno vê biblioteca = %v", err)
	}
}

// PP-10, PP-12: a IA não troca gênero nem série; código inventado some; as
// habilidades da IA entram vinculadas (decisão do Ton, QA IA-PROFESSOR A-38);
// texto de apoio nunca é atribuído a pessoa real.
func TestGeneratePrompt(t *testing.T) {
	ctx := context.Background()
	s, f := newSvcWithCatalog(t)
	p, err := s.GeneratePrompt(ctx, prof, GenerateInput{Grade: "EF5", Genre: lit.GenreRelato, Theme: "A feira", SkillCodes: []string{"EF05LP26"}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Origin != lit.OriginAI || p.Status != lit.PromptDraft || p.Genre != lit.GenreRelato || p.Grade != "EF5" {
		t.Fatalf("proposta gerada = %+v", p)
	}
	if strings.Join(p.SkillCodes, ",") != "EF05LP26,EF15LP05" || len(p.SuggestedSkillCodes) != 0 {
		t.Fatalf("habilidades = %v sugeridas = %v", p.SkillCodes, p.SuggestedSkillCodes)
	}
	if p.MotivatingTexts[0].Source != lit.AIMotivatingSource {
		t.Fatalf("fonte do texto de apoio = %q", p.MotivatingTexts[0].Source)
	}
	if _, err := s.GeneratePrompt(ctx, prof, GenerateInput{Grade: "EF5", Genre: lit.GenreDissertativoArg}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("gênero do EM no 5º ano = %v", err)
	}
	f.Err = lessonplan.AIUnavailable(nil)
	if _, err := s.GeneratePrompt(ctx, prof, GenerateInput{Grade: "EF5", Genre: lit.GenreRelato}); lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("IA fora = %v", err)
	}
	if _, err := s.GeneratePrompt(ctx, coord, GenerateInput{Grade: "EF5", Genre: lit.GenreRelato}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("coordenação gera = %v", err)
	}
}
