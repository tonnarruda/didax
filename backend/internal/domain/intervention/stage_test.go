package intervention

import "testing"

func TestStageOf(t *testing.T) {
	draft, sent := ActivityEvidence{ID: "d", Draft: true}, ActivityEvidence{ID: "p"}
	old, done := ActivityEvidence{ID: "o", Before: true}, ActivityEvidence{ID: "r", Before: true, After: true}
	for _, c := range []struct {
		name  string
		acts  []ActivityEvidence
		want  Stage
		draft string
	}{
		{"sem atividade", nil, StageActivity, ""},
		{"só a prova que já estava no diagnóstico", []ActivityEvidence{old}, StageActivity, ""},
		{"só rascunho", []ActivityEvidence{old, draft}, StagePublish, "d"},
		{"publicada, sem nota", []ActivityEvidence{draft, sent}, StageWaiting, ""},
		{"com nota depois", []ActivityEvidence{sent, draft, done}, StageResult, ""},
	} {
		if got, d := StageOf(c.acts); got != c.want || d != c.draft {
			t.Errorf("%s = %s %q, quer %s %q", c.name, got, d, c.want, c.draft)
		}
	}
}
