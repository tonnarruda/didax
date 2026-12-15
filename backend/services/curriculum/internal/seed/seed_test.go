package seed

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/curriculum/internal/domain"
	"github.com/tonnarruda/didax/backend/services/curriculum/internal/store"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

// --- dados embutidos (unidade) ------------------------------------------------------

// BR-17, BR-21: os arquivos reais carregam e batem com os números da spec.
func TestLoadEmbeddedData(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.GradeLevels) != 17 || len(d.Subjects) != 15 || len(d.Matrix) != 122 || len(d.Skills) != 1580 {
		t.Fatalf("séries=%d disciplinas=%d matriz=%d habilidades=%d, quero 17/15/122/1580",
			len(d.GradeLevels), len(d.Subjects), len(d.Matrix), len(d.Skills))
	}
	multi, targets, stages := 0, 0, map[string]int{}
	for _, s := range d.Skills {
		targets += len(s.Targets)
		if len(s.Targets) > 1 {
			multi++
		}
		stages[s.Raw.Stage]++
	}
	if multi != 606 || targets != 3707 {
		t.Fatalf("com mais de um alvo=%d, alvos=%d; quero 606 e 3707", multi, targets)
	}
	if stages["EI"] != 93 || stages["EF"] != 1304 || stages["EM"] != 183 {
		t.Fatalf("por etapa = %v", stages)
	}

	names := map[string]string{}
	for _, s := range d.Subjects {
		names[s.Code] = s.Name
	}
	if names["POR"] != "Língua Portuguesa" || names["ER"] != "Ensino Religioso" || names["EI"] != "Educação Infantil" {
		t.Fatalf("nomes = %v", names)
	}
}

// D-05: obrigatoriedade e cargas da matriz.
func TestLoadEmbeddedMatrix(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]domain.MatrixInput{}
	perGrade := map[string]int{}
	for _, m := range d.Matrix {
		by[m.GradeLevelCode+"/"+m.SubjectCode] = m
		perGrade[m.GradeLevelCode]++
	}
	for pair, mandatory := range map[string]bool{
		"EI_BER/EI": true, "EF1_03/POR": true, "EF1_03/ING": false, "EF1_03/ER": false,
		"EF2_07/ING": true, "EF2_07/ER": false, "EM_02/FIS": true,
	} {
		m, ok := by[pair]
		if !ok || m.IsMandatory != mandatory {
			t.Errorf("%s: presente=%v obrigatória=%v, quero obrigatória=%v", pair, ok, m.IsMandatory, mandatory)
		}
	}
	for _, absent := range []string{"EF1_03/FIS", "EM_01/ER", "EM_01/CIE", "EI_BER/POR", "EF2_06/EI"} {
		if _, ok := by[absent]; ok {
			t.Errorf("%s não deveria estar na matriz", absent)
		}
	}
	for g, want := range map[string]int{"EI_INF5": 1, "EF1_01": 9, "EF2_09": 9, "EM_03": 12} {
		if perGrade[g] != want {
			t.Errorf("%s: %d disciplinas, quero %d", g, perGrade[g], want)
		}
	}
	if by["EI_MAT2/EI"].WeeklyLessonsDefault != 0 {
		t.Error("EI deveria ter weeklyLessonsDefault 0")
	}
}

// Monta um fs de teste a partir dos arquivos reais, trocando um deles.
func fsWith(t *testing.T, name, content string) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{}
	for _, f := range []string{FileGradeLevels, FileSubjects, FileMatrix} {
		b, err := embedded.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m[f] = &fstest.MapFile{Data: b}
	}
	m[FileBncc] = &fstest.MapFile{Data: []byte(`[
		{"code":"EF06LP01","stage":"EF","years":"06","component":"LP","description":"x"},
		{"code":"EI03CG01","stage":"EI","age_group":"03","field":"CG","description":"y"}
	]`)}
	if name != "" {
		m[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return m
}

func TestLoadFSSmallValid(t *testing.T) {
	d, err := LoadFS(fsWith(t, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Skills) != 2 || len(d.Skills[1].Targets) != 5 {
		t.Fatalf("habilidades = %+v", d.Skills)
	}
}

// Dado inválido aborta com mensagem que nomeia arquivo e item (BR-22: integridade, não silêncio).
func TestLoadFSRejectsBadData(t *testing.T) {
	cases := []struct {
		name, file, content string
		want                []string
	}{
		{"série fora da lista", FileGradeLevels,
			`[{"code":"EF1_10","name":"x","educationStage":"EF1","sortOrder":1}]`,
			[]string{"série EF1_10", "série EI_BER ausente"}},
		{"série repetida", FileGradeLevels,
			strings.Replace(readEmbedded(t, FileGradeLevels), `"EI_MAT1"`, `"EI_BER"`, 1),
			[]string{"série EI_BER repetida", "série EI_MAT1 ausente"}},
		{"campo desconhecido", FileSubjects, `[{"code":"MAT","nome":"x"}]`, []string{"unknown field"}},
		{"disciplina sem nome", FileSubjects,
			strings.Replace(readEmbedded(t, FileSubjects), `"Matemática"`, `" "`, 1),
			[]string{"disciplina MAT", "name: required"}},
		{"matriz com par repetido", FileMatrix,
			`{"groups":[{"gradeLevelCodes":["EF1_01","EF1_01"],"subjects":[{"code":"MAT","isMandatory":true,"weeklyLessonsDefault":5}]}]}`,
			[]string{"par EF1_01/MAT repetido"}},
		{"matriz com carga fora do limite", FileMatrix,
			`{"groups":[{"gradeLevelCodes":["EF1_01"],"subjects":[{"code":"MAT","isMandatory":true,"weeklyLessonsDefault":21}]}]}`,
			[]string{"par EF1_01/MAT", "weeklyLessonsDefault"}},
		{"bncc com componente desconhecido", FileBncc,
			`[{"code":"EF06ZZ01","stage":"EF","years":"06","component":"ZZ","description":"x"}]`,
			[]string{"EF06ZZ01", "componente"}},
		{"bncc repetida", FileBncc,
			`[{"code":"EF06LP01","stage":"EF","years":"06","component":"LP","description":"x"},{"code":"EF06LP01","stage":"EF","years":"06","component":"LP","description":"x"}]`,
			[]string{"habilidade EF06LP01 repetida"}},
		{"bncc sem descrição", FileBncc,
			`[{"code":"EF06LP01","stage":"EF","years":"06","component":"LP","description":" "}]`,
			[]string{"habilidade EF06LP01", "description: required"}},
		{"arquivo mal formado", FileMatrix, `{`, []string{FileMatrix}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := LoadFS(fsWith(t, c.file, c.content))
			if err == nil {
				t.Fatal("quero erro")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("erro sem %q:\n%v", w, err)
				}
			}
			if len(d.Skills) != 0 || len(d.GradeLevels) != 0 {
				t.Error("com erro, Data deveria vir vazio")
			}
		})
	}
}

// BR-22: alvo para série ou disciplina fora dos arquivos.
func TestLoadFSTargetOutsideCatalog(t *testing.T) {
	m := fsWith(t, FileSubjects, strings.Replace(readEmbedded(t, FileSubjects), `{"code": "ER",  "name": "Ensino Religioso"},`, "", 1))
	_, err := LoadFS(m)
	if err == nil || !strings.Contains(err.Error(), "disciplina ER ausente") {
		t.Fatalf("erro = %v", err)
	}
	m = fsWith(t, FileBncc, `[{"code":"EF01ER01","stage":"EF","years":"01","component":"ER","description":"x"}]`)
	m[FileSubjects] = &fstest.MapFile{Data: []byte(strings.Replace(readEmbedded(t, FileSubjects), `{"code": "ER",  "name": "Ensino Religioso"},`, "", 1))}
	_, err = LoadFS(m)
	if err == nil || !strings.Contains(err.Error(), "EF01ER01") || !strings.Contains(err.Error(), "BR-22") {
		t.Fatalf("erro = %v", err)
	}
}

func TestLoadFSMissingFile(t *testing.T) {
	m := fsWith(t, "", "")
	delete(m, FileBncc)
	if _, err := LoadFS(m); err == nil || !strings.Contains(err.Error(), FileBncc) {
		t.Fatalf("erro = %v", err)
	}
}

func readEmbedded(t *testing.T, name string) string {
	t.Helper()
	b, err := embedded.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// --- integração ------------------------------------------------------------------------

func newStore(t *testing.T) (*store.Repo, func() map[string]int64) {
	t.Helper()
	db := mongotest.Database(t)
	r := store.New(db)
	if err := r.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return r, func() map[string]int64 {
		c, err := r.Counts(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
}

// AC-01: banco vazio, seed 3 vezes → contagens da spec, iguais após a 1ª e a 3ª.
func TestIntegrationAC01SeedIsIdempotent(t *testing.T) {
	r, counts := newStore(t)
	ctx := context.Background()
	clock := sys.NewFixedClock(t0)

	first, err := Run(ctx, r, clock)
	if err != nil {
		t.Fatal(err)
	}
	if first != (Result{GradeLevels: 17, Subjects: 15, GradeSubjects: 122, BnccSkills: 1580}) {
		t.Fatalf("1ª execução inseriu %+v", first)
	}
	after1 := counts()
	for i := 2; i <= 3; i++ {
		clock.Advance(time.Hour)
		res, err := Run(ctx, r, clock)
		if err != nil {
			t.Fatal(err)
		}
		if res != (Result{}) {
			t.Fatalf("%dª execução inseriu %+v, quero nada", i, res)
		}
	}
	after3 := counts()
	want := map[string]int64{store.CollGradeLevels: 17, store.CollSubjects: 15, store.CollGradeSubjects: 122, store.CollBnccSkills: 1580}
	for coll, n := range want {
		if after1[coll] != n || after3[coll] != n {
			t.Errorf("%s: após 1ª=%d, após 3ª=%d, quero %d", coll, after1[coll], after3[coll], n)
		}
	}
	// Datas da 1ª execução preservadas.
	g, _ := r.GradeLevelByCode(ctx, "EF2_06")
	if !g.CreatedAt.Equal(t0) || !g.UpdatedAt.Equal(t0) {
		t.Fatalf("seed alterou datas: %+v", g)
	}
}

// AC-02: inativação feita no backoffice sobrevive a um novo seed.
func TestIntegrationAC02SeedKeepsBackofficeChanges(t *testing.T) {
	r, _ := newStore(t)
	ctx := context.Background()
	if _, err := Run(ctx, r, sys.NewFixedClock(t0)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.UpsertSubject(ctx, "ING", domain.SubjectInput{Name: "Língua Inglesa", IsActive: false}, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(ctx, r, sys.NewFixedClock(t0.Add(2*time.Hour))); err != nil {
		t.Fatal(err)
	}
	ing, _ := r.SubjectByCode(ctx, "ING")
	if ing.IsActive || ing.Name != "Língua Inglesa" {
		t.Fatalf("seed desfez a alteração do backoffice: %+v", ing)
	}
}

// AC-16: a collection legada bncc_skills fica intacta (BR-16).
func TestIntegrationAC16LegacyCollectionUntouched(t *testing.T) {
	db := mongotest.Database(t)
	ctx := context.Background()
	legacy := db.Collection("bncc_skills")
	original := bson.M{"code": "EF06MA01", "description": "legado", "marcador": 42}
	if _, err := legacy.InsertOne(ctx, original); err != nil {
		t.Fatal(err)
	}
	r := store.New(db)
	if err := r.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(ctx, r, sys.NewFixedClock(t0)); err != nil {
		t.Fatal(err)
	}
	n, _ := legacy.CountDocuments(ctx, bson.M{})
	var got bson.M
	if err := legacy.FindOne(ctx, bson.M{}).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if n != 1 || got["description"] != "legado" || got["marcador"] != int32(42) {
		t.Fatalf("legado alterado: n=%d doc=%v", n, got)
	}
}

// Dado inválido não escreve nada: o erro de dados vem antes da primeira escrita.
func TestIntegrationInvalidDataWritesNothing(t *testing.T) {
	r, counts := newStore(t)
	bad := fsWith(t, FileBncc, `[{"code":"EF06ZZ01","stage":"EF","years":"06","component":"ZZ","description":"x"}]`)
	res, err := RunFS(context.Background(), r, sys.NewFixedClock(t0), bad)
	if err == nil || !strings.Contains(err.Error(), "EF06ZZ01") {
		t.Fatalf("erro = %v", err)
	}
	if res != (Result{}) {
		t.Fatalf("resultado = %+v", res)
	}
	for coll, n := range counts() {
		if n != 0 {
			t.Errorf("%s tem %d documentos: o seed gravou antes de validar", coll, n)
		}
	}
}

// Conteúdo gravado: os pares que AC-04, AC-05 e AC-19 vão consultar pela API.
func TestIntegrationSeededSkillsByPair(t *testing.T) {
	r, _ := newStore(t)
	ctx := context.Background()
	if _, err := Run(ctx, r, sys.NewFixedClock(t0)); err != nil {
		t.Fatal(err)
	}
	ids := func(gradeCode, subjectCode string) (string, string) {
		g, err := r.GradeLevelByCode(ctx, gradeCode)
		if err != nil {
			t.Fatal(err)
		}
		s, err := r.SubjectByCode(ctx, subjectCode)
		if err != nil {
			t.Fatal(err)
		}
		return g.ID, s.ID
	}
	cases := []struct {
		grade, subject string
		has, hasNot    []string
	}{
		{"EF2_07", "POR", []string{"EF07LP01", "EF67LP01", "EF69LP01"}, []string{"EF06LP01", "EF07MA01"}}, // AC-04
		{"EM_02", "FIS", []string{"EM13CNT101"}, []string{"EM13CHS101"}},                                  // AC-05
		{"EF2_07", "ER", []string{"EF07ER01"}, []string{"EF06ER01"}},                                      // AC-19
		{"EM_01", "POR", []string{"EM13LP01", "EM13LGG101"}, []string{"EM13MAT101"}},                      // POR no EM: LP + LGG
	}
	for _, c := range cases {
		g, s := ids(c.grade, c.subject)
		skills, err := r.ListBnccSkills(ctx, g, s)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, sk := range skills {
			got[sk.Code] = true
		}
		for _, h := range c.has {
			if !got[h] {
				t.Errorf("%s/%s sem %s", c.grade, c.subject, h)
			}
		}
		for _, h := range c.hasNot {
			if got[h] {
				t.Errorf("%s/%s não deveria ter %s", c.grade, c.subject, h)
			}
		}
	}
	// EI: os 93 objetivos valem para cada série da etapa, com grupo etário gravado.
	g, s := ids("EI_INF5", "EI")
	skills, _ := r.ListBnccSkills(ctx, g, s)
	groups := map[string]int{}
	for _, sk := range skills {
		groups[sk.AgeGroup]++
	}
	if len(skills) != 93 || groups["01"] != 29 || groups["02"] != 32 || groups["03"] != 32 {
		t.Fatalf("EI_INF5/EI: %d habilidades, grupos %v", len(skills), groups)
	}
	ei5, _ := r.GradeLevelByCode(ctx, "EI_INF5")
	if ei5.AgeGroup != "03" {
		t.Fatalf("EI_INF5 com grupo %q", ei5.AgeGroup)
	}
}
