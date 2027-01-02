package skilllink

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

func link(t *testing.T, a, b string) *Link {
	t.Helper()
	l, err := New(a, b, TypePrerequisite, "precisa", OriginAI, t0)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestOnlyApprovedPrerequisitesCount(t *testing.T) {
	a, b := link(t, "ef06ma03", "EF05MA08"), link(t, "EF06MA03", "EF05MA07")
	if NewGraph([]*Link{a, b}).Dependents("EF05MA08") != 0 {
		t.Fatal("sugestão valeu antes da aprovação")
	}
	if err := a.Review(StatusApproved, TypePrerequisite, "divisão usa multiplicação", "op_1", t0); err != nil {
		t.Fatal(err)
	}
	if err := b.Review(StatusApproved, TypeRelated, "apoio", "op_1", t0); err != nil {
		t.Fatal(err)
	}
	g := NewGraph([]*Link{a, b})
	if len(g.Requires("ef06ma03")) != 1 || g.Dependents("EF05MA08") != 1 || g.Dependents("EF05MA07") != 0 {
		t.Fatalf("%+v", g)
	}
	if a.Version != 2 || a.ReviewedBy != "op_1" || a.ReviewedAt == nil {
		t.Fatalf("revisão sem registro: %+v", a)
	}
	if !g.WouldCycle("EF05MA08", "EF06MA03") || g.WouldCycle("EF05MA08", "EF04MA06") {
		t.Fatal("volta não detectada")
	}
}

func TestLinkValidation(t *testing.T) {
	for _, c := range [][3]string{{"EF06MA03", "EF06MA03", "x"}, {"", "EF06MA03", "x"}, {"EF06MA03", "EF05MA08", " "}} {
		if _, err := New(c[0], c[1], TypePrerequisite, c[2], OriginAI, t0); err == nil {
			t.Fatalf("%v aceito", c)
		}
	}
	l := link(t, "EF06MA03", "EF05MA08")
	if l.Review(StatusApproved, TypePrerequisite, "x", "", t0) == nil || l.Review(StatusSuggested, TypePrerequisite, "x", "op", t0) == nil {
		t.Fatal("revisão sem responsável ou sem decisão aceita")
	}
}
