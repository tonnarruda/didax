package errs

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestConstructorsSetKind(t *testing.T) {
	cases := []struct {
		err  *Error
		kind Kind
	}{
		{NewBadRequest("x"), BadRequest},
		{NewInvalid("code", ReasonInvalid), Invalid},
		{NewUnauthenticated("x"), Unauthenticated},
		{NewForbidden("x"), Forbidden},
		{NewNotFound("x"), NotFound},
		{NewConflict("x"), Conflict},
		{NewPaymentRequired("x"), PaymentRequired},
		{NewRateLimited("x", time.Minute), RateLimited},
		{New(Internal, "x"), Internal},
	}
	for _, c := range cases {
		if c.err.Kind != c.kind {
			t.Errorf("%v: Kind = %v, quero %v", c.err, c.err.Kind, c.kind)
		}
		if KindOf(c.err) != c.kind {
			t.Errorf("KindOf(%v) = %v, quero %v", c.err, KindOf(c.err), c.kind)
		}
	}
}

func TestNewInvalidCarriesField(t *testing.T) {
	e := NewInvalid("code", ReasonNotAllowed)
	if len(e.Details) != 1 || e.Details[0] != (FieldError{"code", "not_allowed"}) {
		t.Fatalf("Details = %+v", e.Details)
	}
}

func TestKindOfUnknownErrorIsInternal(t *testing.T) {
	if k := KindOf(errors.New("driver caiu")); k != Internal {
		t.Fatalf("KindOf(erro comum) = %v, quero Internal", k)
	}
	if k := KindOf(nil); k != Internal {
		t.Fatalf("KindOf(nil) = %v, quero Internal", k)
	}
	if Is(nil, Internal) {
		t.Fatal("Is(nil, Internal) deveria ser false")
	}
}

func TestKindSurvivesWrapping(t *testing.T) {
	base := NewConflict("série duplicada")
	wrapped := fmt.Errorf("upsert: %w", base)
	if !Is(wrapped, Conflict) {
		t.Fatalf("KindOf(embrulhado) = %v", KindOf(wrapped))
	}
	e, ok := As(wrapped)
	if !ok || e != base {
		t.Fatal("As não devolveu o *Error original")
	}
}

func TestWrapKeepsCause(t *testing.T) {
	cause := errors.New("E11000 duplicate key")
	e := Wrap(Conflict, "código já existe", cause)
	if !errors.Is(e, cause) {
		t.Fatal("errors.Is não alcança a causa")
	}
	if got, want := e.Error(), "Conflict: código já existe: E11000 duplicate key"; got != want {
		t.Fatalf("Error() = %q, quero %q", got, want)
	}
}

func TestErrorString(t *testing.T) {
	e := &Error{Kind: Invalid, Details: []FieldError{{"name", "required"}, {"code", "invalid"}}}
	if got, want := e.Error(), "Invalid [name: required] [code: invalid]"; got != want {
		t.Fatalf("Error() = %q, quero %q", got, want)
	}
	if got := Kind(99).String(); got != "Kind(99)" {
		t.Fatalf("Kind(99).String() = %q", got)
	}
}

func TestFields(t *testing.T) {
	var f Fields
	if !f.Empty() || f.Err() != nil {
		t.Fatal("Fields zero deveria estar vazio e sem erro")
	}

	if !f.Check(true, "name", ReasonRequired) {
		t.Fatal("Check(true) deveria devolver true")
	}
	if f.Check(false, "name", ReasonRequired) {
		t.Fatal("Check(false) deveria devolver false")
	}
	f.Add("sortOrder", ReasonOutOfRange)

	err := f.Err()
	e, ok := As(err)
	if !ok || e.Kind != Invalid {
		t.Fatalf("Err() = %v, quero Invalid", err)
	}
	want := []FieldError{{"name", "required"}, {"sortOrder", "out_of_range"}}
	if len(e.Details) != len(want) {
		t.Fatalf("Details = %+v", e.Details)
	}
	for i := range want {
		if e.Details[i] != want[i] {
			t.Fatalf("Details[%d] = %+v, quero %+v", i, e.Details[i], want[i])
		}
	}

	// O erro devolvido não muda se o acumulador continuar sendo usado.
	f.Add("depois", ReasonInvalid)
	if len(e.Details) != 2 {
		t.Fatal("Err() compartilha a lista interna do acumulador")
	}
}

// SPEC-002 BR-23.
func TestNewRateLimitedCarriesRetryAfter(t *testing.T) {
	e := NewRateLimited("conta bloqueada", 15*time.Minute)
	if e.Kind != RateLimited || e.RetryAfter != 15*time.Minute || e.Message != "conta bloqueada" {
		t.Fatalf("erro = %+v", e)
	}
	wrapped := fmt.Errorf("login: %w", e)
	got, ok := As(wrapped)
	if !ok || got.RetryAfter != 15*time.Minute || !Is(wrapped, RateLimited) {
		t.Fatalf("o prazo se perdeu ao embrulhar: %+v", got)
	}
	if RateLimited.String() != "RateLimited" {
		t.Fatalf("String = %q", RateLimited.String())
	}
}
