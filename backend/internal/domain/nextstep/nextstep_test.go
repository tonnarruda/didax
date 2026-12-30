package nextstep

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

var (
	now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	all = Resources{Assessments: true, Correction: true, Interventions: true}
	// Tudo pendente ao mesmo tempo, menos "sem avaliação no período".
	busy = Situation{Students: 30, Ungraded: 12, GradedInPeriod: 1, WithoutIntervention: 7, ResultsReady: 1, WithoutActivity: 1}
)

func line(c Choice) string {
	var others, snoozed []string
	for _, k := range c.Others {
		others = append(others, string(k))
	}
	for _, z := range c.Snoozed {
		snoozed = append(snoozed, string(z.Kind))
	}
	return strings.TrimSpace(fmt.Sprintf("%s +[%s] zz[%s]", c.Step, strings.Join(others, " "), strings.Join(snoozed, " ")))
}

func snooze(k Kind, until time.Time) Snooze { return Snooze{Kind: k, Until: until} }

func TestChoose(t *testing.T) {
	later := now.Add(time.Hour)
	quiet := Situation{Students: 30, GradedInPeriod: 1}
	with := func(mod func(*Situation)) Situation {
		s := quiet
		mod(&s)
		return s
	}
	for _, c := range []struct {
		name    string
		s       Situation
		r       Resources
		snoozes []Snooze
		want    string
	}{
		// As seis situações, cada uma sozinha.
		{"1 corrigir", with(func(s *Situation) { s.Ungraded = 12 }), all, nil, "correct +[] zz[]"},
		{"2 intervir", with(func(s *Situation) { s.WithoutIntervention = 7 }), all, nil, "intervene +[] zz[]"},
		{"3 conferir resultado", with(func(s *Situation) { s.ResultsReady = 1 }), all, nil, "check_result +[] zz[]"},
		{"4 criar atividade", with(func(s *Situation) { s.WithoutActivity = 1 }), all, nil, "create_activity +[] zz[]"},
		{"5 avaliar", with(func(s *Situation) { s.GradedInPeriod = 0 }), all, nil, "assess +[] zz[]"},
		{"6 em dia", quiet, all, nil, "clear +[] zz[]"},

		{"várias pendências, na ordem da tabela", busy, all, nil, "correct +[intervene check_result create_activity] zz[]"},
		{"dificuldade antiga e nada corrigido no período", Situation{Students: 30, WithoutIntervention: 2}, all, nil, "intervene +[assess] zz[]"},
		{"entrega do período à espera não pede outra avaliação", Situation{Students: 30, Ungraded: 3, UngradedInPeriod: 3}, all, nil, "correct +[] zz[]"},
		{"entrega de outro período não esconde a falta", Situation{Students: 30, Ungraded: 3}, all, nil, "correct +[assess] zz[]"},
		{"turma sem alunos", Situation{}, all, nil, "clear +[] zz[]"},

		// F03-4: vale a situação seguinte.
		{"sem intervenções", busy, Resources{Assessments: true, Correction: true}, nil, "correct +[] zz[]"},
		{"sem intervenções e sem entrega", with(func(s *Situation) { s.WithoutIntervention, s.ResultsReady, s.WithoutActivity = 7, 1, 1 }),
			Resources{Assessments: true, Correction: true}, nil, "clear +[] zz[]"},
		{"sem correção", busy, Resources{Assessments: true, Interventions: true}, nil, "intervene +[check_result create_activity] zz[]"},
		{"sem correção não pede avaliação", Situation{Students: 30}, Resources{Assessments: true, Interventions: true}, nil, "clear +[] zz[]"},
		{"sem avaliações não pede avaliação", Situation{Students: 30}, Resources{Correction: true, Interventions: true}, nil, "clear +[] zz[]"},

		// F03-5: adiamento.
		{"adiado dá lugar ao seguinte", with(func(s *Situation) { s.WithoutIntervention, s.WithoutActivity = 7, 1 }), all,
			[]Snooze{snooze(Intervene, later)}, "create_activity +[] zz[intervene]"},
		{"só o adiado: não é em dia", with(func(s *Situation) { s.WithoutIntervention = 7 }), all,
			[]Snooze{snooze(Intervene, later)}, "snoozed +[] zz[intervene]"},
		{"adiamento vence", with(func(s *Situation) { s.WithoutIntervention = 7 }), all,
			[]Snooze{snooze(Intervene, now)}, "intervene +[] zz[]"},
		{"adiado que se resolveu não aparece", quiet, all, []Snooze{snooze(Intervene, later)}, "clear +[] zz[]"},
		{"correção nunca fica adiada", busy, all, []Snooze{snooze(Correct, later)}, "correct +[intervene check_result create_activity] zz[]"},
	} {
		if got := line(Choose(c.s, c.r, c.snoozes, now)); got != c.want {
			t.Errorf("%s:\n veio %s\n quer %s", c.name, got, c.want)
		}
	}
}

func TestRankFollowsTable(t *testing.T) {
	order := []Kind{Correct, Intervene, CheckResult, CreateActivity, Assess, Snoozed, Clear}
	for i, k := range order {
		if k.Rank() != i {
			t.Errorf("%s = %d, quer %d", k, k.Rank(), i)
		}
	}
}

func TestNewSnooze(t *testing.T) {
	for _, k := range []Kind{Intervene, CheckResult, CreateActivity, Assess} {
		z, err := NewSnooze("sch_a", "usr_ana", "cls_a", "Ciências", k, now)
		if err != nil || !z.Until.Equal(now.AddDate(0, 0, 7)) {
			t.Errorf("%s: até %v, %v", k, z.Until, err)
		}
	}
	for _, k := range []Kind{Correct, Clear, Snoozed, "", "outro"} {
		if _, err := NewSnooze("sch_a", "usr_ana", "cls_a", "Ciências", k, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%q: quer recusa, veio %v", k, err)
		}
	}
}
