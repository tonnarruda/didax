package observation

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

var (
	now = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	ana = lessonplan.Actor{UserID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
)

func TestNew(t *testing.T) {
	o, err := New("obs_1", "sch_a", "cls_7a", "stu_1", ana, "  Confunde calor com temperatura.  ", " ef07ci02 ", now)
	if err != nil {
		t.Fatal(err)
	}
	if o.Text != "Confunde calor com temperatura." || o.SkillCode != "EF07CI02" || o.AuthorName != "Prof. Ana" || !o.IsAuthor(ana) {
		t.Fatalf("observação = %+v", o)
	}
	for name, tc := range map[string]struct{ class, student, text string }{
		"sem texto":   {"cls_7a", "stu_1", "   "},
		"sem aluno":   {"cls_7a", "", "ok"},
		"sem turma":   {"", "stu_1", "ok"},
		"muito longo": {"cls_7a", "stu_1", strings.Repeat("á", MaxText+1)},
	} {
		if _, err := New("obs_x", "sch_a", tc.class, tc.student, ana, tc.text, "", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: quer validação, veio %v", name, err)
		}
	}
	if _, err := New("obs_y", "sch_a", "cls_7a", "stu_1", ana, strings.Repeat("á", MaxText), "", now); err != nil {
		t.Fatalf("2.000 caracteres (acentuados) cabem: %v", err)
	}
}

func TestEdit(t *testing.T) {
	o, _ := New("obs_1", "sch_a", "cls_7a", "stu_1", ana, "texto", "", now)
	later := now.Add(time.Hour)
	if err := o.Edit("novo texto", "", later); err != nil || o.Text != "novo texto" || !o.UpdatedAt.Equal(later) || !o.CreatedAt.Equal(now) {
		t.Fatalf("edição = %+v, %v", o, err)
	}
	if err := o.Edit("", "", later); err == nil {
		t.Fatal("edição vazia deveria falhar")
	}
	if o.IsAuthor(lessonplan.Actor{UserID: "usr_beto"}) {
		t.Fatal("outro professor não é autor")
	}
}
