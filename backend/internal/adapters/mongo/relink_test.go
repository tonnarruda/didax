package mongo_test

import (
	"context"
	"os"
	"sort"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Paridade memrepo x Mongo dos métodos de vínculo da matrícula (REG-01).
// O serviço é testado com memrepo; produção usa Mongo.
type relinkRepo interface {
	ports.AttendanceRepository
	ports.CorrectionRepository
}

func TestRelinkStudentParity(t *testing.T) {
	repos := map[string]func(t *testing.T) relinkRepo{
		"memrepo": func(*testing.T) relinkRepo { return memrepo.New() },
		"mongo":   func(t *testing.T) relinkRepo { return setup(t) },
	}
	for name, open := range repos {
		if name == "mongo" && os.Getenv("MONGO_URI") == "" {
			t.Run(name, func(t *testing.T) { t.Skip("MONGO_URI não definida") })
			continue
		}
		// setup usa t.Name() como nome do banco; o "/" do subteste é inválido.
		repo := open(t)
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			upsert := func(id, classID, date string, marks ...attendance.Mark) {
				t.Helper()
				s, err := attendance.New(id, tenant, classID, "", "usr_ana", date, marks, t0)
				if err != nil {
					t.Fatal(err)
				}
				if err := repo.UpsertAttendance(ctx, s); err != nil {
					t.Fatal(err)
				}
			}
			// Só o ID antigo: renomeia, mantendo a falta.
			upsert("att_1", "cls_1", "2026-07-28",
				attendance.Mark{StudentID: "stu_m", Present: false}, attendance.Mark{StudentID: "stu_j", Present: false})
			// Os dois IDs: a marcação antiga sai, a nova prevalece.
			upsert("att_2", "cls_1", "2026-07-29",
				attendance.Mark{StudentID: "stu_m", Present: false}, attendance.Mark{StudentID: "usr_m", Present: true})
			// Outra turma com o mesmo ID antigo não muda.
			upsert("att_3", "cls_2", "2026-07-28", attendance.Mark{StudentID: "stu_m", Present: false})

			sub := func(id, classID, studentID string) {
				t.Helper()
				v, err := correction.New(id, tenant, "usr_ana", correction.Input{
					AssessmentID: "asm_1", ClassID: classID, StudentID: studentID, StudentName: "x",
				}, t0)
				if err != nil {
					t.Fatal(err)
				}
				if err := repo.InsertSubmission(ctx, v); err != nil {
					t.Fatal(err)
				}
			}
			sub("sub_m", "cls_1", "stu_m")
			sub("sub_j", "cls_1", "stu_j")
			sub("sub_other", "cls_2", "stu_m")

			for i := 0; i < 2; i++ { // idempotente
				if err := repo.RelinkAttendanceStudent(ctx, tenant, "cls_1", "stu_m", "usr_m", t0); err != nil {
					t.Fatal(err)
				}
				if err := repo.RelinkSubmissionsStudent(ctx, tenant, "cls_1", "stu_m", "usr_m"); err != nil {
					t.Fatal(err)
				}
			}

			marksOf := func(classID, date string) []string {
				t.Helper()
				items, err := repo.ListAttendance(ctx, tenant, classID)
				if err != nil {
					t.Fatal(err)
				}
				for _, s := range items {
					if s.Date != date {
						continue
					}
					out := []string{}
					for _, m := range s.Marks {
						p := "F"
						if m.Present {
							p = "P"
						}
						out = append(out, m.StudentID+":"+p)
					}
					sort.Strings(out)
					return out
				}
				t.Fatalf("sessão %s/%s não encontrada", classID, date)
				return nil
			}
			check := func(got []string, want ...string) {
				t.Helper()
				if len(got) != len(want) {
					t.Fatalf("marcações = %v, quer %v", got, want)
				}
				for i := range want {
					if got[i] != want[i] {
						t.Fatalf("marcações = %v, quer %v", got, want)
					}
				}
			}
			check(marksOf("cls_1", "2026-07-28"), "stu_j:F", "usr_m:F")
			check(marksOf("cls_1", "2026-07-29"), "usr_m:P")
			check(marksOf("cls_2", "2026-07-28"), "stu_m:F")

			for id, want := range map[string]string{"sub_m": "usr_m", "sub_j": "stu_j", "sub_other": "stu_m"} {
				got, err := repo.FindSubmissionByID(ctx, tenant, id)
				if err != nil || got.StudentID != want {
					t.Fatalf("%s: student_id = %v, %v; quer %s", id, got, err, want)
				}
				if !got.UpdatedAt.Equal(t0) {
					t.Fatalf("%s: updated_at mudou para %v", id, got.UpdatedAt)
				}
			}
		})
	}
}
