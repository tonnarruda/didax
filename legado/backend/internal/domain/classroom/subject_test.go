package classroom

import "testing"

func TestSubjectKey(t *testing.T) {
	for _, tc := range []struct{ a, b string }{
		{"Português", "Língua Portuguesa"},
		{"  português ", "PORTUGUES"},
		{"Matemática", "matematica"},
		{"Inglês", "Língua Inglesa"},
	} {
		if SubjectKey(tc.a) != SubjectKey(tc.b) {
			t.Errorf("%q e %q deveriam ser a mesma disciplina", tc.a, tc.b)
		}
	}
	if SubjectKey("Português") == SubjectKey("Matemática") || SubjectKey("") != "" {
		t.Fatal("chaves")
	}
}

func TestTeacherSubjects(t *testing.T) {
	classes := []*Class{
		{Status: StatusActive, Teachers: []Assignment{{TeacherID: "igor", Subject: "Português"}, {TeacherID: "bia", Subject: "Matemática"}}},
		{Status: "closed", Teachers: []Assignment{{TeacherID: "igor", Subject: "História"}}},
	}
	got := TeacherSubjects(classes, "igor")
	if !got["portugues"] || got["historia"] || got["matematica"] {
		t.Fatalf("disciplinas do Igor = %v", got)
	}
}
