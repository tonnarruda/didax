package app

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

func retryAfter(t *testing.T, err error) time.Duration {
	t.Helper()
	if !errs.Is(err, errs.RateLimited) {
		t.Fatalf("erro = %v, quero 429", err)
	}
	e, ok := errs.As(err)
	if !ok {
		t.Fatal("sem *errs.Error")
	}
	return e.RetryAfter
}

func TestRateLimitPerUser(t *testing.T) {
	l := NewRateLimiter()
	for i := 0; i < UserLimit; i++ {
		if err := l.Allow("u1", "s1", t0); err != nil {
			t.Fatalf("ação %d: %v", i+1, err)
		}
	}
	if d := retryAfter(t, l.Allow("u1", "s1", t0.Add(20*time.Second))); d != 40*time.Second {
		t.Fatalf("retry-after = %v", d)
	}
	if err := l.Allow("u2", "s1", t0); err != nil {
		t.Fatalf("outro usuário: %v", err)
	}
	if err := l.Allow("u1", "s1", t0.Add(time.Minute)); err != nil {
		t.Fatalf("janela nova: %v", err)
	}
}

func TestRateLimitPerSchool(t *testing.T) {
	l := NewRateLimiter()
	for i := 0; i < SchoolLimit; i++ {
		if err := l.Allow(newID(), "s1", t0); err != nil {
			t.Fatalf("ação %d: %v", i+1, err)
		}
	}
	if d := retryAfter(t, l.Allow("novo", "s1", t0.Add(10*time.Minute))); d != 50*time.Minute {
		t.Fatalf("retry-after = %v", d)
	}
	// a recusa pela escola não gastou a cota do usuário
	l2 := NewRateLimiter()
	for i := 0; i < SchoolLimit; i++ {
		_ = l2.Allow(newID(), "s2", t0)
	}
	_ = l2.Allow("u", "s2", t0)
	if err := l2.Allow("u", "s3", t0); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < UserLimit-1; i++ {
		if err := l2.Allow("u", "s3", t0); err != nil {
			t.Fatalf("a recusa contou para o usuário: %d %v", i, err)
		}
	}
	if err := l.Allow("x", "s9", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
}
