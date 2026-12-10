package school

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestFluencyAccess(t *testing.T) {
	s := &School{}
	if !s.FluencyAllowed("usr_a") {
		t.Fatal("sem limite, todos têm Letramento")
	}
	if err := s.SetFluencyTeachers([]string{"usr_a"}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("escolher sem limite: %v", err)
	}
	if err := s.SetFluencyLimit(2); err != nil {
		t.Fatal(err)
	}
	if s.FluencyAllowed("usr_a") {
		t.Fatal("com limite e sem escolha, ninguém tem")
	}
	if err := s.SetFluencyTeachers([]string{"usr_b", "usr_a", "usr_a", "usr_c"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("3 de 2: %v", err)
	}
	if err := s.SetFluencyTeachers([]string{"usr_b", "usr_a", "usr_a"}); err != nil {
		t.Fatal(err)
	}
	if !s.FluencyAllowed("usr_a") || s.FluencyAllowed("usr_c") || len(s.FluencyTeachers) != 2 {
		t.Fatalf("lista = %v", s.FluencyTeachers)
	}
	// O limite baixa para 1: os dois mantêm o acesso, ninguém entra, e tirar
	// um é aceito mesmo ainda acima... até ficar no limite.
	_ = s.SetFluencyLimit(1)
	if !s.FluencyOverLimit() || !s.FluencyAllowed("usr_b") {
		t.Fatal("baixar o limite não tira o acesso de ninguém")
	}
	if err := s.SetFluencyTeachers([]string{"usr_a", "usr_b", "usr_c"}); err == nil {
		t.Fatal("acima do limite, não entra ninguém")
	}
	_ = s.SetFluencyLimit(2)
	_ = s.SetFluencyTeachers([]string{"usr_a", "usr_b"})
	_ = s.SetFluencyLimit(1)
	if err := s.SetFluencyTeachers([]string{"usr_a", "usr_c"}); err == nil {
		t.Fatal("acima do limite, trocou um professor por outro")
	}
	if err := s.SetFluencyTeachers([]string{"usr_a"}); err != nil || s.FluencyOverLimit() {
		t.Fatalf("tirar um: %v", err)
	}
	if err := s.SetFluencyLimit(-1); err == nil {
		t.Fatal("limite negativo aceito")
	}
}
