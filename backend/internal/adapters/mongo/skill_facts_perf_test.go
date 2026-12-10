package mongo_test

import (
	"context"
	"fmt"
	"os"
	"sort"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F2-01: escola do tamanho da piloto (D5: 1.000 alunos; aqui 34 turmas de
// 30 = 1.020). Cada turma tem 12 disciplinas; cada disciplina, 4 bimestres
// com uma prova de 8 questões e um trabalho de 1. Uma questão em cada quatro
// tem duas habilidades. As correções têm respostas e devolutiva, como as
// reais. Mede a leitura dos três recortes do diagnóstico (turma, aluno e
// habilidade na escola) e o espaço dos índices que ela acrescenta.
//
// Na F2-01 (2026-12-04), com os mesmos dados, uma coleção de fatos gravada
// ocupava 159 MB de dados e 33 MB de índices e lia a turma em 56 ms (p95);
// a leitura direta, 5 MB de índices e 25 ms. Por isso a coleção saiu.
func TestSkillFactsPerformancePilotSchool(t *testing.T) {
	if raceEnabled {
		t.Skip("teste de carga: medido sem -race, no passo próprio do CI")
	}
	if testing.Short() {
		t.Skip("teste de carga")
	}
	repo := setup(t)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	const classes, perClass, subjects, periods = 34, 30, 12, 4
	coll := raw.Collection(mongoadapter.CollSubmissions)
	var batch []any
	flush := func() {
		if len(batch) > 0 {
			if _, err := coll.InsertMany(ctx, batch); err != nil {
				t.Fatal(err)
			}
			batch = batch[:0]
		}
	}
	for c := range classes {
		for subj := range subjects {
			for p := range periods {
				for _, items := range []int{8, 1} {
					asm := fmt.Sprintf("asm_%02d_%02d_%d_%d", c, subj, p, items)
					for s := range perClass {
						var scores, answers bson.A
						for i := range items {
							codes := bson.A{fmt.Sprintf("EM13S%02dH%02d", subj, (p*8+i)%20)}
							if i%4 == 3 {
								codes = append(codes, fmt.Sprintf("EM13S%02dH%02d", subj, (p*8+i+1)%20))
							}
							scores = append(scores, bson.M{"item_index": i, "points": float64((c+s+i)%3) / 2, "max": 1.0,
								"source": "answer_key", "question_id": fmt.Sprintf("q_%d", i), "skill_codes": codes})
							answers = append(answers, bson.M{"item_index": i, "text": "resposta do aluno com o tamanho de uma frase comum numa prova"})
						}
						batch = append(batch, bson.M{"_id": fmt.Sprintf("%s_%02d", asm, s), "tenant_id": tenant, "owner_id": "usr_ana",
							"assessment_id": asm, "class_id": fmt.Sprintf("cls_%02d", c), "student_id": fmt.Sprintf("stu_%02d_%02d", c, s),
							"student_name": "Aluno", "status": "graded", "score": 7.0, "item_scores": scores, "answers": answers,
							"feedback":       "Devolutiva automática: objetivas 6/8 certas pelo gabarito (erradas ou em branco: 3, 7). Nota 7,5/10.",
							"detail_version": 1, "created_at": now, "updated_at": now})
						if len(batch) == 5000 {
							flush()
						}
					}
				}
			}
		}
	}
	flush()

	var stats struct {
		Size        int64            `bson:"size"`
		StorageSize int64            `bson:"storageSize"`
		IndexSizes  map[string]int64 `bson:"indexSizes"`
	}
	if err := raw.RunCommand(ctx, bson.D{{Key: "collStats", Value: mongoadapter.CollSubmissions}, {Key: "scale", Value: 1}}).Decode(&stats); err != nil {
		t.Fatal(err)
	}
	mb := func(v int64) string { return fmt.Sprintf("%.1f MB", float64(v)/1e6) }
	var added int64
	for _, name := range []string{"tenant_id_1_class_id_1", "tenant_id_1_student_id_1", "tenant_id_1_item_scores.skill_codes_1"} {
		size, ok := stats.IndexSizes[name]
		if !ok {
			t.Fatalf("índice %s não existe: %v", name, stats.IndexSizes)
		}
		added += size
	}
	t.Logf("correções: %s de dados (%s em disco); índices da F2-01: %s", mb(stats.Size), mb(stats.StorageSize), mb(added))

	for _, tc := range []struct {
		name   string
		filter ports.SkillFactFilter
		want   int
	}{
		// 12 disciplinas × 4 bimestres × (8 + 2 + 1) fatos × 30 alunos.
		{"turma", ports.SkillFactFilter{ClassIDs: []string{"cls_07"}}, 12 * 4 * 11 * 30},
		{"aluno", ports.SkillFactFilter{StudentIDs: []string{"stu_07_11"}}, 12 * 4 * 11},
		{"habilidade na escola", ports.SkillFactFilter{SkillCodes: []string{"EM13S03H05"}}, 0},
	} {
		var took []time.Duration
		var n int
		for range 10 {
			start := time.Now()
			got, err := repo.ListSkillFacts(ctx, tenant, tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			took = append(took, time.Since(start))
			n = len(got)
		}
		sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
		p95 := took[len(took)*95/100]
		t.Logf("%s: %d fatos, p50 %v, p95 %v", tc.name, n, took[len(took)/2].Round(time.Millisecond), p95.Round(time.Millisecond))
		if n == 0 || tc.want > 0 && n != tc.want {
			t.Fatalf("%s: %d fatos, quer %d", tc.name, n, tc.want)
		}
		if p95 > time.Second {
			t.Fatalf("%s: p95 = %v, quer < 1 s", tc.name, p95)
		}
	}
}
