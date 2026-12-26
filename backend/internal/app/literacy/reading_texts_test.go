package literacy

import (
	"context"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestReadingTextLibrary(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	in := lit.ReadingTextInput{Title: " A canoa ", Content: "O menino pescava no lago.", Grade: "EF6", Difficulty: "media"}
	for name, bad := range map[string]func(*lit.ReadingTextInput){
		"sem título": func(i *lit.ReadingTextInput) { i.Title = " " }, "curto": func(i *lit.ReadingTextInput) { i.Content = "O menino" },
		"dificuldade": func(i *lit.ReadingTextInput) { i.Difficulty = "x" }, "gênero": func(i *lit.ReadingTextInput) { i.Genre = "x" },
		"título longo": func(i *lit.ReadingTextInput) { i.Title = strings.Repeat("é", 201) },
	} {
		x := in
		bad(&x)
		if _, err := f.s.CreateReadingText(ctx, prof, x); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s = %v", name, err)
		}
	}
	tx, err := f.s.CreateReadingText(ctx, prof, in)
	if err != nil || tx.Title != "A canoa" || tx.WordCount != 5 {
		t.Fatalf("criar = %+v %v", tx, err)
	}
	if _, err := f.s.CreateReadingText(ctx, coord, in); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Errorf("coordenação cria = %v", err)
	}

	in.Content = "O menino pescava no lago grande."
	if tx, err = f.s.UpdateReadingText(ctx, prof, tx.ID, in); err != nil || tx.WordCount != 6 {
		t.Fatalf("editar sem uso = %+v %v", tx, err)
	}
	outsider := prof
	outsider.TenantID = "sch_outra"
	for name, c := range map[string]struct {
		actor lessonplan.Actor
		id    string
		code  lessonplan.Code
	}{"outro professor": {prof2, tx.ID, lessonplan.CodeForbidden}, "outra escola": {outsider, tx.ID, lessonplan.CodeNotFound},
		"texto do DIDAX": {prof, "rtx_didax_pipa", lessonplan.CodeForbidden}} {
		if _, err := f.s.UpdateReadingText(ctx, c.actor, c.id, in); lessonplan.CodeOf(err) != c.code {
			t.Errorf("%s edita = %v", name, err)
		}
		if _, err := f.s.ArchiveReadingText(ctx, c.actor, c.id); lessonplan.CodeOf(err) != c.code {
			t.Errorf("%s arquiva = %v", name, err)
		}
	}

	use := lit.ReadingActivityInput{TextID: tx.ID, ClassIDs: []string{"cls_2a"}}
	a, err := f.s.CreateReadingActivity(ctx, prof, use, true)
	if err != nil {
		t.Fatal(err)
	}
	changed := in
	changed.Content = "Outro texto bem diferente do primeiro."
	if _, err := f.s.UpdateReadingText(ctx, prof, tx.ID, changed); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("trocar o conteúdo depois de usado = %v", err)
	}
	in.Difficulty = "dificil"
	if _, err := f.s.UpdateReadingText(ctx, prof, tx.ID, in); err != nil {
		t.Errorf("mudar a dificuldade depois de usado = %v", err)
	}
	if got, _ := f.s.reading.FindReadingActivity(ctx, prof.TenantID, a.ID); got.Text.Difficulty != "media" {
		t.Errorf("a avaliação publicada mudou: %+v", got.Text)
	}

	list := func(archived bool) (n int) {
		l, err := f.s.ListReadingTexts(ctx, prof, ports.ReadingTextFilter{Grade: "EF6", Archived: archived})
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	if _, err := f.s.ArchiveReadingText(ctx, prof, tx.ID); err != nil || list(false) != 0 || list(true) != 1 {
		t.Fatalf("arquivar = %v, ativos %d", err, list(false))
	}
	if _, err := f.s.CreateReadingActivity(ctx, prof, use, true); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Errorf("avaliação com texto arquivado = %v", err)
	}
	if _, err := f.s.UpdateReadingText(ctx, prof, tx.ID, in); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("editar arquivado = %v", err)
	}
	if _, err := f.s.RestoreReadingText(ctx, prof, tx.ID); err != nil || list(false) != 1 {
		t.Errorf("reativar = %v", err)
	}
}
