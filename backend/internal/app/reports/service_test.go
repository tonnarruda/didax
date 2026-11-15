package reports

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type reportRepo struct {
	submissions []*correction.Submission
	assessments []*assessment.Assessment
}

func (r *reportRepo) ListSubmissions(context.Context, string, string, ports.CorrectionFilter) ([]*correction.Submission, error) {
	return r.submissions, nil
}
func (*reportRepo) InsertSubmission(context.Context, *correction.Submission) error { return nil }
func (*reportRepo) UpdateSubmission(context.Context, *correction.Submission) error { return nil }
func (*reportRepo) FindSubmissionByID(context.Context, string, string) (*correction.Submission, error) {
	return nil, nil
}
func (r *reportRepo) ListAssessments(context.Context, string, string, ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	return r.assessments, nil
}
func (*reportRepo) InsertAssessment(context.Context, *assessment.Assessment) error { return nil }
func (*reportRepo) UpdateAssessment(context.Context, *assessment.Assessment) error { return nil }
func (*reportRepo) FindAssessmentByID(context.Context, string, string) (*assessment.Assessment, error) {
	return nil, nil
}
func (*reportRepo) FindAssessmentByIdempotencyKey(context.Context, string, string, string) (*assessment.Assessment, error) {
	return nil, nil
}
func (*reportRepo) DeleteAssessment(context.Context, string, string) error { return nil }
func (*reportRepo) InsertClass(context.Context, *classroom.Class) error    { return nil }
func (*reportRepo) UpdateClass(context.Context, *classroom.Class) error    { return nil }
func (*reportRepo) FindClassByID(context.Context, string, string) (*classroom.Class, error) {
	return nil, nil
}
func (*reportRepo) ListClasses(context.Context, string, string) ([]*classroom.Class, error) {
	return nil, nil
}
func (*reportRepo) DeleteClass(context.Context, string, string) error { return nil }

func TestSummaryCapsEvolutionAndFiltersClass(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, nil)
	corrSvc := corrections.New(repo, &ai.Fake{}, clock, ids, nil, nil, nil)
	svc := New(repo, repo, repo)
	ctx := context.Background()
	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}

	asm, err := assessSvc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova", Subject: "História", Grade: "9º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Explique.", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 11; i++ {
		sub, err := corrSvc.Create(ctx, ana, correction.Input{
			AssessmentID: asm.ID, ClassID: "cls_a", StudentID: "s" + string(rune('a'+i)), StudentName: "A",
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := corrSvc.Grade(ctx, ana, sub.ID, 7, "ok"); err != nil {
			t.Fatal(err)
		}
	}
	other, err := corrSvc.Create(ctx, ana, correction.Input{
		AssessmentID: asm.ID, ClassID: "cls_b", StudentID: "other", StudentName: "B",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := corrSvc.Grade(ctx, ana, other.ID, 9, "ok"); err != nil {
		t.Fatal(err)
	}

	all, err := svc.Summary(ctx, ana, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all.ClassEvolution) != 10 {
		t.Fatalf("ClassEvolution len = %d, quer 10", len(all.ClassEvolution))
	}
	filtered, err := svc.Summary(ctx, ana, "cls_b")
	if err != nil {
		t.Fatal(err)
	}
	if avgOf(filtered.AvgScore) != 9 || len(filtered.ClassEvolution) != 1 {
		t.Fatalf("filtro cls_b = %+v", filtered)
	}
}

func TestSummaryAggregatesGradedSubmissions(t *testing.T) {
	low, high := 5.0, 9.0
	repo := &reportRepo{
		submissions: []*correction.Submission{
			{AssessmentID: "a1", StudentID: "s1", StudentName: "Ana", Score: &low, Status: correction.StatusGraded, UpdatedAt: time.Now()},
			{AssessmentID: "a2", StudentID: "s2", StudentName: "Beto", Score: &high, Status: correction.StatusGraded, UpdatedAt: time.Now().Add(time.Minute)},
		},
		assessments: []*assessment.Assessment{{ID: "a1", Title: "Frações"}, {ID: "a2", Title: "Geometria"}},
	}
	got, err := New(repo, repo, repo).Summary(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "")
	if err != nil {
		t.Fatalf("Summary() erro = %v", err)
	}
	if avgOf(got.AvgScore) != 7 || len(got.AtRiskStudents) != 1 || got.HardTopics[0] != "Frações" {
		t.Fatalf("Summary() = %#v", got)
	}
}

func TestSummaryWithoutGradesHasNullAverage(t *testing.T) {
	// B4: sem nenhuma nota, a média era 0 e a tela mostrava "0,0", como se
	// todos tivessem tirado zero. Pendentes não contam como nota.
	repo := &reportRepo{
		submissions: []*correction.Submission{
			{AssessmentID: "a1", StudentID: "s1", StudentName: "Ana", Status: correction.StatusPending, UpdatedAt: time.Now()},
		},
		assessments: []*assessment.Assessment{{ID: "a1", Title: "Frações"}},
	}
	got, err := New(repo, repo, repo).Summary(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "")
	if err != nil {
		t.Fatalf("Summary() erro = %v", err)
	}
	if got.AvgScore != nil {
		t.Fatalf("AvgScore = %v, quer nulo sem nenhuma nota", *got.AvgScore)
	}
}

func TestCoordinatorSummarySeesTenantGradedSubmissions(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	assessSvc := assessments.New(repo, &ai.Fake{}, clock, ids, nil)
	corrSvc := corrections.New(repo, &ai.Fake{}, clock, ids, nil, nil, nil)
	svc := New(repo, repo, repo)
	ctx := context.Background()

	ana := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_ana", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_bruno", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{TenantID: "sch_a", UserID: "usr_coord", Role: lessonplan.RoleCoordinator}

	aAna, err := assessSvc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova Ana", Subject: "História", Grade: "9º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Explique.", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	aBruno, err := assessSvc.Create(ctx, bruno, assessments.CreateInput{
		Title: "Prova Bruno", Subject: "Matemática", Grade: "5º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Calcule.", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	subAna, err := corrSvc.Create(ctx, ana, correction.Input{AssessmentID: aAna.ID, ClassID: "cls_1", StudentID: "s1", StudentName: "Aluno A"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := corrSvc.Grade(ctx, ana, subAna.ID, 8, "ok"); err != nil {
		t.Fatal(err)
	}
	subBruno, err := corrSvc.Create(ctx, bruno, correction.Input{AssessmentID: aBruno.ID, ClassID: "cls_1", StudentID: "s2", StudentName: "Aluno B"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := corrSvc.Grade(ctx, bruno, subBruno.ID, 6, "ok"); err != nil {
		t.Fatal(err)
	}

	got, err := svc.Summary(ctx, coord, "")
	if err != nil {
		t.Fatalf("Summary(coord): %v", err)
	}
	if avgOf(got.AvgScore) != 7 {
		t.Fatalf("AvgScore = %v, quer 7 (duas notas tenant-wide)", avgOf(got.AvgScore))
	}

	onlyAna, err := svc.Summary(ctx, ana, "")
	if err != nil {
		t.Fatalf("Summary(ana): %v", err)
	}
	if avgOf(onlyAna.AvgScore) != 8 {
		t.Fatalf("AvgScore(ana) = %v, quer 8 (só próprias)", avgOf(onlyAna.AvgScore))
	}
}

// avgOf lê a média, que é nula quando não há nota.
func avgOf(v *float64) float64 {
	if v == nil {
		return -1
	}
	return *v
}

func (r *reportRepo) RelinkSubmissionsStudent(context.Context, string, string, string, string) error {
	return nil
}

func TestSummaryContaAlunoUmaVezEOrdenaPorMedia(t *testing.T) {
	sc := func(v float64) *float64 { return &v }
	t0 := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	sub := func(asm, stu, name string, v float64, min int) *correction.Submission {
		return &correction.Submission{AssessmentID: asm, StudentID: stu, StudentName: name, Score: sc(v),
			Status: correction.StatusGraded, UpdatedAt: t0.Add(time.Duration(min) * time.Minute)}
	}
	repo := &reportRepo{
		submissions: []*correction.Submission{
			// Bia foi mal nas duas: um aluno em risco, não dois.
			sub("diag", "bia", "Bia", 4, 1), sub("simu", "bia", "Bia", 3, 2),
			// Caio: 5 e 8 dão média 6,5, fora do risco apesar de uma nota baixa.
			sub("diag", "caio", "Caio", 5, 3), sub("simu", "caio", "Caio", 8, 4),
			// Duda: média 5,5, em risco mas menos que a Bia.
			sub("diag", "duda", "Duda", 6, 5), sub("simu", "duda", "Duda", 5, 6),
			sub("diag", "eva", "Eva", 10, 7), sub("simu", "eva", "Eva", 2, 8),
			sub("mensal", "eva", "Eva", 9, 9),
		},
		assessments: []*assessment.Assessment{{ID: "diag", Title: "Diagnóstica"}, {ID: "simu", Title: "Simulado"}, {ID: "mensal", Title: "Mensal"}},
	}
	got, err := New(repo, repo, repo).Summary(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "")
	if err != nil {
		t.Fatal(err)
	}
	var nomes []string
	for _, a := range got.AtRiskStudents {
		nomes = append(nomes, a.Name)
	}
	if len(nomes) != 2 || nomes[0] != "Bia" || nomes[1] != "Duda" {
		t.Fatalf("em risco = %v, quer [Bia Duda] (cada aluno uma vez, pior primeiro)", nomes)
	}
	if got.AtRiskStudents[0].Score != 3.5 {
		t.Fatalf("Score da Bia = %v, quer a média 3,5", got.AtRiskStudents[0].Score)
	}
	// Diagnóstica: média 6,25 → não é difícil, mesmo com notas 4 e 5.
	// Simulado: média 4,5 → difícil. Mensal: 9 → não.
	if len(got.HardTopics) != 1 || got.HardTopics[0] != "Simulado" {
		t.Fatalf("difíceis = %v, quer [Simulado]", got.HardTopics)
	}
}

func TestSummarySimuladoForaDaMediaMasNosConteudosDificeis(t *testing.T) {
	sc := func(v float64) *float64 { return &v }
	t0 := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	sub := func(asm, stu string, v float64, min int) *correction.Submission {
		return &correction.Submission{AssessmentID: asm, StudentID: stu, StudentName: stu, Score: sc(v),
			Status: correction.StatusGraded, UpdatedAt: t0.Add(time.Duration(min) * time.Minute)}
	}
	pontua := true
	repo := &reportRepo{
		submissions: []*correction.Submission{
			sub("prova", "bia", 8, 1), sub("simu", "bia", 2, 2),
			sub("prova", "caio", 7, 3), sub("simu", "caio", 3, 4),
			sub("simu_pontuado", "caio", 1, 5),
		},
		assessments: []*assessment.Assessment{
			{ID: "prova", Title: "Prova", Kind: assessment.KindExam},
			{ID: "simu", Title: "Simulado", Kind: assessment.KindMock},
			{ID: "simu_pontuado", Title: "Simulado pontuado", Kind: assessment.KindMock, CountsForGrade: &pontua},
		},
	}
	got, err := New(repo, repo, repo).Summary(context.Background(), lessonplan.Actor{TenantID: "t", UserID: "u", Role: lessonplan.RoleProfessor}, "")
	if err != nil {
		t.Fatal(err)
	}
	// Média só de prova (8, 7) e do simulado pontuado (1): 16/3.
	if avg := avgOf(got.AvgScore); avg < 5.33 || avg > 5.34 {
		t.Fatalf("média = %v, quer 5,33 (simulado comum fora)", avg)
	}
	if len(got.ClassEvolution) != 3 {
		t.Fatalf("evolução = %d pontos, quer 3 (sem o simulado comum)", len(got.ClassEvolution))
	}
	// Bia: só a prova (8) conta → fora do risco, apesar do 2 no simulado.
	// Caio: 7 e 1 → média 4 → em risco.
	if len(got.AtRiskStudents) != 1 || got.AtRiskStudents[0].ID != "caio" {
		t.Fatalf("em risco = %+v, quer só caio", got.AtRiskStudents)
	}
	// O simulado continua apontando conteúdo difícil.
	if len(got.HardTopics) != 2 || got.HardTopics[0] != "Simulado pontuado" || got.HardTopics[1] != "Simulado" {
		t.Fatalf("difíceis = %v", got.HardTopics)
	}
}
