package fluency

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestPublishCreatesImmutableVersion(t *testing.T) {
	txt, err := NewText(TextInput{
		ID: "txt_1", TenantID: "sch_a", Grade: 3,
		BNCCCodes: []string{"EF35LP01"}, Body: "O gato subiu na árvore.",
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if txt.WordCount != 5 {
		t.Fatalf("word_count oficial = %d", txt.WordCount)
	}
	v, err := txt.Publish("txt_3ano_v1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if v.TextVersionID != "txt_3ano_v1" || v.Version != 1 || txt.Status != TextPublished {
		t.Fatalf("versão publicada: %+v %+v", txt, v)
	}
	if err := v.MutateBody("outro texto"); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("text_version_id usado não pode mudar: %v", err)
	}
}

func TestNewVersionDoesNotRewritePublishedID(t *testing.T) {
	txt, _ := NewText(TextInput{
		ID: "txt_1", TenantID: "sch_a", Grade: 2,
		BNCCCodes: []string{"EF02LP01"}, Body: "A bola azul.",
	}, time.Now().UTC())
	v1, _ := txt.Publish("txt_2_v1", time.Now().UTC())
	if err := txt.Revise("A bola azul caiu.", []string{"EF02LP01"}); err != nil {
		t.Fatal(err)
	}
	v2, err := txt.Publish("txt_2_v2", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if v1.TextVersionID == v2.TextVersionID || v2.Version != 2 {
		t.Fatalf("nova versão: %+v %+v", v1, v2)
	}
	if v1.Body != "A bola azul." {
		t.Fatal("versão anterior permanece")
	}
}

func TestGradeMustBeFirstToFifth(t *testing.T) {
	_, err := NewText(TextInput{ID: "t", TenantID: "sch_a", Grade: 6, Body: "Oi."}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("6º ano fora do módulo: %v", err)
	}
}

func TestBNCCMustMatchGrade(t *testing.T) {
	_, err := NewText(TextInput{
		ID: "t", TenantID: "sch_a", Grade: 1, BNCCCodes: []string{"EF35LP01"}, Body: "O gato.",
	}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("1º ano não aceita habilidade do 3º ao 5º: %v", err)
	}
	txt, err := NewText(TextInput{
		ID: "t", TenantID: "sch_a", Grade: 1, BNCCCodes: []string{"EF01LP01"}, Body: "O gato.",
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := txt.Revise("A bola.", []string{"EF35LP01"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("revisão também confere o ano: %v", err)
	}
}

func TestNewTextRequiresBNCCAndKeepsTitle(t *testing.T) {
	_, err := NewText(TextInput{ID: "t", TenantID: "sch_a", Grade: 3, Body: "O gato."}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("BNCC obrigatória: %v", err)
	}
	txt, err := NewText(TextInput{
		ID: "t", TenantID: "sch_a", Grade: 3, Title: "O gato",
		BNCCCodes: []string{"EF35LP01"}, Body: "O gato subiu na árvore.",
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if txt.Title != "O gato" {
		t.Fatalf("título = %q", txt.Title)
	}
	ver, err := txt.Publish("txt_3_v1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if ver.Title != "O gato" {
		t.Fatal("versão publicada preserva o título")
	}
}

func TestWordListNormalizesOneWordPerLine(t *testing.T) {
	txt, err := NewText(TextInput{
		ID: "lst_1", TenantID: "sch_a", Grade: 1, Kind: MaterialWords,
		BNCCCodes: []string{"EF01LP01"}, Title: "Palavras do 1º ano",
		Body: "casa, bola\npato  lua",
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if txt.Kind != MaterialWords {
		t.Fatalf("kind = %s", txt.Kind)
	}
	if txt.Body != "casa\nbola\npato\nlua" {
		t.Fatalf("lista normalizada = %q", txt.Body)
	}
	if txt.WordCount != 4 {
		t.Fatalf("word_count = %d", txt.WordCount)
	}
	ver, err := txt.Publish("lst_1_v1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if ver.Kind != MaterialWords || ver.Body != txt.Body {
		t.Fatalf("versão da lista: %+v", ver)
	}
}

func TestWordListRejectsEmpty(t *testing.T) {
	_, err := NewText(TextInput{
		ID: "lst_1", TenantID: "sch_a", Grade: 1, Kind: MaterialWords,
		BNCCCodes: []string{"EF01LP01"}, Body: "  ,  ",
	}, time.Now().UTC())
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("lista vazia deve falhar: %v", err)
	}
}

func TestParseWordListKeepsOrderAndDropsBlanks(t *testing.T) {
	got, err := ParseWordList("Casa\n\n bola;pato")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0] != "Casa" || got[1] != "bola" || got[2] != "pato" {
		t.Fatalf("palavras = %#v", got)
	}
}

func TestFilterBNCCForGradeKeepsOnlyCodesOfTheYear(t *testing.T) {
	got := FilterBNCCForGrade(3, []string{"EF35LP01", "EF01LP01", "ef35lp02", "XX99ZZ99", "EF35LP01"})
	if len(got) != 2 || got[0] != "EF35LP01" || got[1] != "EF35LP02" {
		t.Fatalf("códigos do 3º ano = %#v", got)
	}
	if got := FilterBNCCForGrade(1, []string{"EF12LP01", "EF35LP01"}); len(got) != 1 || got[0] != "EF12LP01" {
		t.Fatalf("códigos do 1º ano = %#v", got)
	}
	if got := FilterBNCCForGrade(6, []string{"EF35LP01"}); len(got) != 0 {
		t.Fatalf("ano fora do módulo = %#v", got)
	}
}
