package main

import "testing"

func TestEnvFallback(t *testing.T) {
	t.Setenv("DIDAX_TEST_ENV", "")
	if got := env("DIDAX_TEST_ENV", "padrao"); got != "padrao" {
		t.Fatalf("env = %q", got)
	}
	t.Setenv("DIDAX_TEST_ENV", "valor")
	if got := env("DIDAX_TEST_ENV", "padrao"); got != "valor" {
		t.Fatalf("env = %q", got)
	}
}
