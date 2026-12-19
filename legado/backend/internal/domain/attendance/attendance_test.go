package attendance_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestNew(t *testing.T) {
	cases := []struct {
		name  string
		date  string
		marks []attendance.Mark
		code  lessonplan.Code
	}{
		{name: "válido", date: "2026-07-30", marks: []attendance.Mark{{StudentID: "stu_1", Present: true}}},
		{name: "data inválida", date: "30/07/2026", code: lessonplan.CodeValidation},
		{name: "aluno obrigatório", date: "2026-07-30", marks: []attendance.Mark{{Present: true}}, code: lessonplan.CodeValidation},
		{name: "aluno duplicado", date: "2026-07-30", marks: []attendance.Mark{{StudentID: "stu_1"}, {StudentID: "stu_1"}}, code: lessonplan.CodeValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := attendance.New("att_1", "sch_1", "cls_1", "", "usr_1", tc.date, tc.marks, time.Now())
			if lessonplan.CodeOf(err) != tc.code && !(err == nil && tc.code == "") {
				t.Fatalf("código = %q, erro = %v", lessonplan.CodeOf(err), err)
			}
		})
	}
}
