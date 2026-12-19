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

// SPEC-023 D-07: a flag da Produção Textual respeita o contrato.
func TestLiteracyWritingRespectsContract(t *testing.T) {
	cases := []struct {
		name    string
		modules []Module
		on      bool
		wantErr bool
		wantOn  bool
	}{
		{"com Letramento, liga", WithFluency([]Module{}), true, false, true},
		{"sem Letramento, não liga", []Module{}, true, true, false},
		{"escola antiga (nil = todos os módulos), liga", nil, true, false, true},
		{"desligar sem Letramento é aceito", []Module{}, false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &School{Modules: c.modules}
			err := s.SetLiteracyWriting(c.on)
			if (err != nil) != c.wantErr {
				t.Fatalf("erro = %v, quer erro = %v", err, c.wantErr)
			}
			if s.LiteracyWritingOn() != c.wantOn {
				t.Fatalf("LiteracyWritingOn = %v, quer %v", s.LiteracyWritingOn(), c.wantOn)
			}
		})
	}
}

// Módulo tirado do contrato com a flag ligada: a Produção Textual some junto.
func TestLiteracyWritingFollowsModuleRemoval(t *testing.T) {
	s := &School{Modules: WithFluency([]Module{})}
	if err := s.SetLiteracyWriting(true); err != nil {
		t.Fatal(err)
	}
	s.Modules = []Module{}
	if s.LiteracyWritingOn() {
		t.Fatal("sem o módulo, a Produção Textual não pode valer, mesmo com a flag ligada")
	}
}
