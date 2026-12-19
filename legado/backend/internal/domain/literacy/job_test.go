package literacy

import (
	"testing"
	"time"
)

// JB-04: falha volta com 30 s, 2 min e morre na terceira.
func TestJobRetries(t *testing.T) {
	now := time.Now()
	j := NewJob("j1", "sch", JobEvaluate, "sub", "v1", JobKey(JobEvaluate, "v1"), "tr", now)
	j.Status, j.Attempts = JobProcessing, 1
	if dead := j.Fail("ia fora", now); dead || j.Status != JobQueued || !j.NotBefore.Equal(now.Add(30*time.Second)) {
		t.Fatalf("1ª falha = %+v", j)
	}
	j.Status, j.Attempts = JobProcessing, 2
	if dead := j.Fail("ia fora", now); dead || !j.NotBefore.Equal(now.Add(2*time.Minute)) {
		t.Fatalf("2ª falha = %+v", j)
	}
	j.Status, j.Attempts = JobProcessing, 3
	if dead := j.Fail("ia fora", now); !dead || j.Status != JobDead {
		t.Fatalf("3ª falha = %+v", j)
	}
	j.Retry(now)
	if j.Status != JobQueued || j.Attempts != 0 {
		t.Fatalf("retry = %+v", j)
	}
	j.Status, j.Attempts = JobProcessing, 1
	j.WaitCredits(now)
	if j.Status != JobWaitingCredits || j.Attempts != 0 || !j.NotBefore.Equal(now.Add(CreditsRetry)) {
		t.Fatalf("sem crédito = %+v", j)
	}
}
