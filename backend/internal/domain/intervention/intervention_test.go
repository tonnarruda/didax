package intervention

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

var t0 = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

func snap() *diagnosis.Snapshot {
	return &diagnosis.Snapshot{ClassID: "cls_7a", Subject: "Ciências", Period: "2026", SkillCodes: []string{"EF07CI02", "EF07CI07"},
		Students: []diagnosis.SnapshotStudent{
			{StudentID: "s1", SkillCode: "EF07CI02", Status: diagnosis.StatusDifficulty},
			{StudentID: "s1", SkillCode: "EF07CI07", Status: diagnosis.StatusHypothesis},
			{StudentID: "s2", SkillCode: "EF07CI02", Status: diagnosis.StatusHypothesis},
			{StudentID: "s3", SkillCode: "EF07CI07", Status: diagnosis.StatusDifficulty},
		}}
}

func TestNewKeepsOnlyChosenStudentsInTheBaseline(t *testing.T) {
	it, err := New("itv_1", "sch_a", snap(), []string{"s1", "s2", "s1"}, "  ", "Reforço às terças", "usr_ana", "Prof. Ana", "usr_ana", t0)
	if err != nil {
		t.Fatal(err)
	}
	if it.Status != StatusActive || it.Title != "Intervenção em EF07CI02, EF07CI07" || len(it.StudentIDs) != 2 {
		t.Fatalf("intervenção = %+v", it)
	}
	// A foto fica só com os alunos escolhidos; s3 sai.
	if len(it.Baseline.Students) != 3 || it.Baseline.ClassID != "cls_7a" {
		t.Fatalf("foto = %+v", it.Baseline.Students)
	}
}

func TestNewRefusals(t *testing.T) {
	cases := map[string]func() error{
		"aluno fora da foto": func() error {
			_, err := New("i", "t", snap(), []string{"s9"}, "", "", "u", "U", "u", t0)
			return err
		},
		"sem alunos": func() error {
			_, err := New("i", "t", snap(), nil, "", "", "u", "U", "u", t0)
			return err
		},
		"sem responsável": func() error {
			_, err := New("i", "t", snap(), []string{"s1"}, "", "", "", "", "u", t0)
			return err
		},
		"sem foto": func() error {
			_, err := New("i", "t", nil, []string{"s1"}, "", "", "u", "U", "u", t0)
			return err
		},
		"anotações longas": func() error {
			long := make([]rune, MaxNotes+1)
			for i := range long {
				long[i] = 'a'
			}
			_, err := New("i", "t", snap(), []string{"s1"}, "", string(long), "u", "U", "u", t0)
			return err
		},
	}
	for name, f := range cases {
		if err := f(); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestStatusAndActivities(t *testing.T) {
	it, _ := New("itv_1", "sch_a", snap(), []string{"s1"}, "", "", "u", "U", "u", t0)
	if err := it.AddActivity("asm_1", t0); err != nil {
		t.Fatal(err)
	}
	_ = it.AddActivity("asm_1", t0)
	if len(it.ActivityIDs) != 1 {
		t.Fatalf("atividades = %v", it.ActivityIDs)
	}
	if err := it.SetStatus(StatusDone, t0); err != nil || it.ClosedAt == nil {
		t.Fatalf("concluir: %v %v", err, it.ClosedAt)
	}
	// Fechada: não recebe atividade e não pula para cancelada.
	if err := it.AddActivity("asm_2", t0); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("atividade em intervenção concluída: %v", err)
	}
	if err := it.SetStatus(StatusCanceled, t0); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("concluída → cancelada: %v", err)
	}
	if err := it.SetStatus(StatusActive, t0); err != nil || it.ClosedAt != nil {
		t.Fatalf("reabrir: %v %v", err, it.ClosedAt)
	}
	if !it.RemoveActivity("asm_1", t0) || len(it.ActivityIDs) != 0 {
		t.Fatalf("remover: %v", it.ActivityIDs)
	}
	if err := it.SetStatus("paused", t0); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("situação inválida: %v", err)
	}
}
