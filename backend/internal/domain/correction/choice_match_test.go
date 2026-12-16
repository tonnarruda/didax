package correction

import "testing"

// QA IA-PROFESSOR A-29: a folha lida pela IA traz "C) 24", "C" ou "24".
func TestAnswersMatchChoices(t *testing.T) {
	choices := []string{"30", "36", "24", "20"}
	for _, got := range []string{"24", "C) 24", "c) 24", "C", "c. 24", " C ) 24 "} {
		if !answersMatchChoices("mcq", "24", got, choices) {
			t.Errorf("%q deveria casar com o gabarito 24", got)
		}
	}
	for _, got := range []string{"B) 36", "B", "A) 24", "36", ""} {
		if answersMatchChoices("mcq", "24", got, choices) {
			t.Errorf("%q não deveria casar com o gabarito 24", got)
		}
	}
	eq := []string{"4x + 3 = 19", "3x + 4 = 19", "3 + x + 4 = 19·x", "x + 3·4 = 19"}
	if !answersMatchChoices("mcq", "3x + 4 = 19", "B) 3x + 4 = 19", eq) {
		t.Error("letra com texto da alternativa certa deveria casar")
	}
}

func TestTrueFalseLabel(t *testing.T) {
	cases := map[string]string{"true": "Verdadeiro", "FALSE": "Falso", "v": "Verdadeiro", "Falso": "Falso", "24": "24"}
	for in, want := range cases {
		if got := TrueFalseLabel(in); got != want {
			t.Errorf("TrueFalseLabel(%q) = %q, quer %q", in, got, want)
		}
	}
}
