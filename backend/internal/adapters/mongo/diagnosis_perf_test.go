package mongo_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// F2-02: o diagnóstico da escola inteira, sem filtro (o que a direção abre
// primeiro), lê todas as correções do ano. Mesma escola do teste da F2-01:
// 1.020 alunos, 12 disciplinas, 4 bimestres, prova de 8 questões e trabalho
// de 1 (97.920 correções, 538.560 fatos).
func TestDiagnosisPerformancePilotSchool(t *testing.T) {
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
	var asms, subs []any
	for c := range classes {
		cid := fmt.Sprintf("cls_%02d", c)
		cls, err := classroom.New(cid, tenant, "usr_t00", fmt.Sprintf("Turma %02d", c), "1º ano EM", "Disc 00", now)
		if err != nil {
			t.Fatal(err)
		}
		for subj := 1; subj < subjects; subj++ {
			if err := cls.Assign(fmt.Sprintf("usr_t%02d", subj), fmt.Sprintf("Disc %02d", subj), now); err != nil {
				t.Fatal(err)
			}
		}
		for s := range perClass {
			cls.Students = append(cls.Students, classroom.Student{ID: fmt.Sprintf("stu_%02d_%02d", c, s), Name: "Aluno"})
		}
		if err := repo.InsertClass(ctx, cls); err != nil {
			t.Fatal(err)
		}
		for subj := range subjects {
			for p := range periods {
				for _, items := range []int{8, 1} {
					asm := fmt.Sprintf("asm_%02d_%02d_%d_%d", c, subj, p, items)
					var asmItems bson.A
					for i := range items {
						asmItems = append(asmItems, bson.M{"prompt": "q", "type": "mcq", "points": 1.0,
							"skill_codes": bson.A{fmt.Sprintf("EM13S%02dH%02d", subj, (p*8+i)%20)}})
					}
					asms = append(asms, bson.M{"_id": asm, "tenant_id": tenant, "owner_id": fmt.Sprintf("usr_t%02d", subj),
						"title": asm, "subject": fmt.Sprintf("Disc %02d", subj), "grade": "1º ano EM", "class_ids": bson.A{cid},
						"status": string(assessment.StatusPublished), "kind": string(assessment.KindExam), "period_id": fmt.Sprintf("2026-%d", p+1),
						"items": asmItems, "created_at": now, "updated_at": now})
					for s := range perClass {
						var scores bson.A
						for i := range items {
							codes := bson.A{fmt.Sprintf("EM13S%02dH%02d", subj, (p*8+i)%20)}
							if i%4 == 3 {
								codes = append(codes, fmt.Sprintf("EM13S%02dH%02d", subj, (p*8+i+1)%20))
							}
							scores = append(scores, bson.M{"item_index": i, "points": float64((c+s+i)%3) / 2, "max": 1.0,
								"source": "answer_key", "question_id": fmt.Sprintf("q_%d", i), "skill_codes": codes})
						}
						subs = append(subs, bson.M{"_id": fmt.Sprintf("%s_%02d", asm, s), "tenant_id": tenant, "owner_id": "usr_t00",
							"assessment_id": asm, "class_id": cid, "student_id": fmt.Sprintf("stu_%02d_%02d", c, s),
							"student_name": "Aluno", "status": "graded", "score": 7.0, "item_scores": scores, "detail_version": 1,
							"created_at": now, "updated_at": now})
					}
				}
			}
		}
	}
	if _, err := raw.Collection(mongoadapter.CollAssessments).InsertMany(ctx, asms); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(subs); i += 5000 {
		if _, err := raw.Collection(mongoadapter.CollSubmissions).InsertMany(ctx, subs[i:min(i+5000, len(subs))]); err != nil {
			t.Fatal(err)
		}
	}
	svc := analytics.New(repo, repo, repo, terms.New(repo, repo, &sys.FixedClock{T: now})).WithSkillFacts(repo)
	director := lessonplan.Actor{UserID: "usr_dir", Name: "Dir.", Role: lessonplan.RoleDirector, TenantID: tenant}
	for _, tc := range []struct {
		name string
		q    analytics.DiagnosisQuery
	}{
		{"escola, ano todo", analytics.DiagnosisQuery{}},
		{"escola, um bimestre", analytics.DiagnosisQuery{Period: "2026-3"}},
		{"turma, ano todo, com alunos", analytics.DiagnosisQuery{ClassID: "cls_07"}},
	} {
		var took []time.Duration
		var facts, skills, size, zipped int
		for range 5 {
			start := time.Now()
			r, err := svc.Diagnose(ctx, director, tc.q)
			if err != nil {
				t.Fatal(err)
			}
			took = append(took, time.Since(start))
			facts, skills = r.FactsConsidered, r.SkillsConsidered
			body, _ := json.Marshal(r)
			size = len(body)
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			_, _ = zw.Write(body)
			_ = zw.Close()
			zipped = buf.Len()
		}
		sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
		worst := took[len(took)-1]
		t.Logf("%s: %d fatos, %d habilidades, resposta de %.1f MB (%.0f KB com gzip); mediana %v, pior %v", tc.name, facts, skills, float64(size)/1e6, float64(zipped)/1e3, took[len(took)/2].Round(time.Millisecond), worst.Round(time.Millisecond))
		if facts == 0 {
			t.Fatalf("%s: nenhum fato", tc.name)
		}
		if worst > 3*time.Second {
			t.Fatalf("%s: pior caso %v, quer < 3 s (meta dos painéis, F1-08)", tc.name, worst)
		}
	}

	// F2-04: a lista de alunos em atenção diagnostica cada aluno sozinho.
	for _, tc := range []struct {
		name string
		q    analytics.AttentionQuery
	}{
		{"atenção, escola, ano todo", analytics.AttentionQuery{}},
		{"atenção, escola, só dificuldade", analytics.AttentionQuery{OnlyDifficulty: true}},
		{"atenção, turma", analytics.AttentionQuery{DiagnosisQuery: analytics.DiagnosisQuery{ClassID: "cls_07"}}},
	} {
		var took []time.Duration
		var groups, flagged, size, zipped int
		for range 5 {
			start := time.Now()
			r, err := svc.Attention(ctx, director, tc.q)
			if err != nil {
				t.Fatal(err)
			}
			took = append(took, time.Since(start))
			groups, flagged = len(r.Groups), len(r.Students)
			body, _ := json.Marshal(r)
			size = len(body)
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			_, _ = zw.Write(body)
			_ = zw.Close()
			zipped = buf.Len()
		}
		sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
		worst := took[len(took)-1]
		t.Logf("%s: %d grupos, %d alunos sinalizados, resposta de %.1f MB (%.0f KB com gzip); mediana %v, pior %v", tc.name, groups, flagged,
			float64(size)/1e6, float64(zipped)/1e3, took[len(took)/2].Round(time.Millisecond), worst.Round(time.Millisecond))
		if worst > 3*time.Second {
			t.Fatalf("%s: pior caso %v, quer < 3 s", tc.name, worst)
		}
	}
}
