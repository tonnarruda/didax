package literacy

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func approvedPrompt(t *testing.T, now time.Time) (*WritingPrompt, *Rubric) {
	t.Helper()
	var r *Rubric
	for _, x := range DefaultRubrics(now) {
		if x.RubricID == "rub_didax_ei_narrativo" {
			r = x
		}
	}
	p, err := NewPrompt("pr1", "sch", "usr", validPrompt(), OriginManual, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Approve(r, now); err != nil {
		t.Fatal(err)
	}
	return p, r
}

func TestNewActivity(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	p, r := approvedPrompt(t, now)
	a, err := NewActivity("act1", "sch", "usr", p, r, ActivityInput{ClassIDs: []string{"c1", "c1"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if a.RubricVersion != 1 || len(a.ClassIDs) != 1 || a.Modes[0] != ModeDigital || a.Status != ActivityDraft || a.Prompt.Title != p.Title {
		t.Fatalf("atividade = %+v", a)
	}
	// A cópia é congelada: editar a proposta não muda a atividade.
	p.Title = "Outro"
	if a.Prompt.Title == "Outro" {
		t.Fatal("a cópia da proposta não está congelada")
	}
	draft, _ := NewPrompt("pr2", "sch", "usr", validPrompt(), OriginManual, now)
	due := now.Add(-time.Hour)
	bad := []struct {
		name string
		p    *WritingPrompt
		in   ActivityInput
	}{
		{"proposta em rascunho", draft, ActivityInput{ClassIDs: []string{"c1"}}},
		{"sem turma", p, ActivityInput{}},
		{"modo inválido", p, ActivityInput{ClassIDs: []string{"c1"}, Modes: []Mode{"oral"}}},
		{"reescritas demais", p, ActivityInput{ClassIDs: []string{"c1"}, MaxRewrites: 4}},
		{"prazo antes da abertura", p, ActivityInput{ClassIDs: []string{"c1"}, OpensAt: &now, DueAt: &due}},
	}
	for _, c := range bad {
		if _, err := NewActivity("x", "sch", "usr", c.p, r, c.in, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: erro = %v", c.name, err)
		}
	}
}

func TestActivityVisibilityAndDeadline(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	p, r := approvedPrompt(t, now)
	opens, due := now.Add(time.Hour), now.Add(48*time.Hour)
	a, _ := NewActivity("act1", "sch", "usr", p, r, ActivityInput{ClassIDs: []string{"c1"}, OpensAt: &opens, DueAt: &due}, now)
	if a.VisibleTo("al1", []string{"c1"}, now.Add(2*time.Hour)) {
		t.Fatal("rascunho visível ao aluno")
	}
	_ = a.Publish(now)
	cases := []struct {
		name    string
		student string
		classes []string
		at      time.Time
		want    bool
	}{
		{"antes de abrir", "al1", []string{"c1"}, now, false},
		{"aberta, turma certa", "al1", []string{"c1"}, now.Add(2 * time.Hour), true},
		{"turma errada", "al1", []string{"c2"}, now.Add(2 * time.Hour), false},
	}
	for _, c := range cases {
		if got := a.VisibleTo(c.student, c.classes, c.at); got != c.want {
			t.Errorf("%s: visível = %v", c.name, got)
		}
	}
	a.StudentIDs = []string{"al2"}
	if a.VisibleTo("al1", []string{"c1"}, now.Add(2*time.Hour)) || !a.VisibleTo("al2", []string{"c1"}, now.Add(2*time.Hour)) {
		t.Fatal("direcionamento por aluno")
	}
	if _, err := a.AcceptsSubmission(due.Add(time.Minute)); err == nil {
		t.Fatal("aceitou depois do prazo sem allow_late")
	}
	a.AllowLate = true
	if late, err := a.AcceptsSubmission(due.Add(time.Minute)); err != nil || !late {
		t.Fatalf("atrasado = %v %v", late, err)
	}
	_ = a.Close(now)
	if _, err := a.AcceptsSubmission(now.Add(2 * time.Hour)); err == nil {
		t.Fatal("encerrada aceitou envio")
	}
}
