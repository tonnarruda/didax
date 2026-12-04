package mongo_test

import (
	"context"
	"os"
	"reflect"
	"sort"
	"strconv"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type skillFactRepo interface {
	ports.CorrectionRepository
	ports.SkillFactReader
}

// F2-01: os fatos por habilidade acompanham a correção em todo o ciclo
// (pendente → corrigida → corrigida de novo → reaberta → aluno revinculado),
// e o memrepo (testes de serviço) dá o mesmo resultado que o Mongo.
func TestSkillFactsFollowCorrection(t *testing.T) {
	repos := map[string]func(t *testing.T) skillFactRepo{
		"memrepo": func(*testing.T) skillFactRepo { return memrepo.New() },
		"mongo":   func(t *testing.T) skillFactRepo { return setup(t) },
	}
	for name, open := range repos {
		if name == "mongo" && os.Getenv("MONGO_URI") == "" {
			t.Run(name, func(t *testing.T) { t.Skip("MONGO_URI não definida") })
			continue
		}
		repo := open(t)
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			facts := func(f ports.SkillFactFilter) []string {
				t.Helper()
				got, err := repo.ListSkillFacts(ctx, tenant, f)
				if err != nil {
					t.Fatal(err)
				}
				out := make([]string, 0, len(got))
				for _, v := range got {
					out = append(out, v.StudentID+" "+v.SkillCode+" q"+strconv.Itoa(v.ItemIndex)+" "+ftoa(v.Points)+"/"+ftoa(v.Max))
				}
				sort.Strings(out)
				return out
			}
			expect := func(step string, f ports.SkillFactFilter, want ...string) {
				t.Helper()
				if want == nil {
					want = []string{}
				}
				if got := facts(f); !reflect.DeepEqual(got, want) {
					t.Fatalf("%s:\n veio %q\n quer %q", step, got, want)
				}
			}
			all := ports.SkillFactFilter{}

			s, err := correction.New("sub_f1", tenant, "usr_ana", correction.Input{
				AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Lia",
			}, t0)
			if err != nil {
				t.Fatal(err)
			}
			if err := repo.InsertSubmission(ctx, s); err != nil {
				t.Fatal(err)
			}
			expect("pendente", all)

			grade := func(final bool, items ...correction.ItemScore) {
				t.Helper()
				if err := s.GradeItems(items, "", final, t0); err != nil {
					t.Fatal(err)
				}
				if err := repo.UpdateSubmission(ctx, s); err != nil {
					t.Fatal(err)
				}
			}
			// Sugestão da IA ainda não revisada: não é desempenho do aluno.
			grade(false, correction.ItemScore{ItemIndex: 0, Points: 1, Max: 2, SkillCodes: []string{"EF07MA01"}})
			expect("sugestão da IA", all)

			grade(true,
				correction.ItemScore{ItemIndex: 0, Points: 1, Max: 2, SkillCodes: []string{"EF07MA01", "EF07MA02"}},
				correction.ItemScore{ItemIndex: 1, Points: 0, Max: 1, SkillCodes: []string{"EF07MA01"}},
				correction.ItemScore{ItemIndex: 2, Points: 1, Max: 1})
			expect("corrigida", all, "stu_1 EF07MA01 q0 1/2", "stu_1 EF07MA01 q1 0/1", "stu_1 EF07MA02 q0 1/2")

			// Corrigida de novo: a questão 2 perdeu a habilidade e a 1 mudou de nota.
			grade(true,
				correction.ItemScore{ItemIndex: 0, Points: 2, Max: 2, SkillCodes: []string{"EF07MA01", "EF07MA02"}},
				correction.ItemScore{ItemIndex: 1, Points: 0, Max: 1})
			expect("corrigida de novo", all, "stu_1 EF07MA01 q0 2/2", "stu_1 EF07MA02 q0 2/2")
			expect("filtro por habilidade", ports.SkillFactFilter{SkillCodes: []string{"EF07MA02"}}, "stu_1 EF07MA02 q0 2/2")
			expect("filtro por outra turma", ports.SkillFactFilter{ClassIDs: []string{"cls_2"}})

			// Outra escola não aparece.
			other := *s
			other.ID, other.TenantID = "sub_f2", "sch_outra"
			if err := repo.InsertSubmission(ctx, &other); err != nil {
				t.Fatal(err)
			}
			expect("outra escola", all, "stu_1 EF07MA01 q0 2/2", "stu_1 EF07MA02 q0 2/2")

			if err := repo.RelinkSubmissionsStudent(ctx, tenant, "cls_1", "stu_1", "usr_1"); err != nil {
				t.Fatal(err)
			}
			expect("aluno revinculado", all, "usr_1 EF07MA01 q0 2/2", "usr_1 EF07MA02 q0 2/2")
			s.StudentID = "usr_1"

			// Correção reaberta (volta a pendente): os fatos saem.
			s.Status = correction.StatusPending
			if err := repo.UpdateSubmission(ctx, s); err != nil {
				t.Fatal(err)
			}
			expect("reaberta", all)
		})
	}
}

// A leitura projeta só a nota por questão. O fato lido do banco tem que ser
// igual ao da correção inteira: um campo esquecido na projeção (questão,
// pontos, data) apareceria aqui.
func TestSkillFactsMatchFullSubmission(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	s, err := correction.New("sub_p1", tenant, "usr_ana", correction.Input{
		AssessmentID: "asm_9", ClassID: "cls_9", StudentID: "stu_9", StudentName: "Rui",
		Answers: []correction.Answer{{ItemIndex: 0, Text: "resposta"}, {ItemIndex: 1, Text: "outra"}},
	}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.GradeItems([]correction.ItemScore{
		{ItemIndex: 0, Points: 1, Max: 1, Source: correction.SourceAnswerKey, QuestionID: "q_a", SkillCodes: []string{"EF07MA01"}},
		{ItemIndex: 1, Points: 0.5, Max: 2, Source: correction.SourceTeacher, Comment: "faltou a unidade", QuestionID: "q_b", SkillCodes: []string{"EF07MA01", "EF07MA03"}},
	}, "devolutiva", true, t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSubmission(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := repo.ListSkillFacts(ctx, tenant, ports.SkillFactFilter{AssessmentIDs: []string{"asm_9"}})
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		got[i].GradedAt = got[i].GradedAt.UTC()
	}
	want := correction.SkillFacts(s)
	if len(want) != 3 || !reflect.DeepEqual(got, want) {
		t.Fatalf("fatos lidos do banco:\n %+v\nda correção:\n %+v", got, want)
	}
}

func ftoa(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
