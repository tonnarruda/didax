package httpapi

import (
	"testing"
	"time"
)

func TestAILimiterAllowsUntilMax(t *testing.T) {
	l := newAILimiter(2, time.Minute)

	if !l.Allow("sch_a\x00usr_ana") {
		t.Fatal("1ª chamada deveria passar")
	}
	if !l.Allow("sch_a\x00usr_ana") {
		t.Fatal("2ª chamada deveria passar")
	}
	if l.Allow("sch_a\x00usr_ana") {
		t.Fatal("3ª chamada deveria ser recusada")
	}
}

func TestAILimiterIsolatesTenantAndSubject(t *testing.T) {
	l := newAILimiter(1, time.Minute)

	if !l.Allow("sch_a\x00usr_ana") {
		t.Fatal("ana deveria passar")
	}
	if !l.Allow("sch_a\x00usr_coord") {
		t.Fatal("outro sub no mesmo tenant deveria passar")
	}
	if !l.Allow("sch_b\x00usr_ana") {
		t.Fatal("mesmo sub noutro tenant deveria passar")
	}
	if l.Allow("sch_a\x00usr_ana") {
		t.Fatal("reuso da mesma chave deveria ser recusado")
	}
}

func TestAILimiterNilAllows(t *testing.T) {
	var l *aiLimiter
	if !l.Allow("x") {
		t.Fatal("limiter nil não deve bloquear")
	}
}
