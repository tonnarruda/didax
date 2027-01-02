package analytics

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Escola da gestão (F4-05). Hoje: 20/05/2026, 2º bimestre; corte 6,0.
// Toda avaliação tem 2 questões de 5 pontos (peso igual na média).
//
//	7º A (7º ano, Ana Ciências): s1..s5. Questões: EF07CI01, EF07CI02.
//	  P1A (1º bim.): todos 5+5 = 10.
//	  P2A1 (2º bim.): s1 0+0, s2 0+0, s3 0+5, s4 0+5, s5 5+0.
//	  P2A2 (2º bim.): s1 0+0, s2 0+0, s3 0+5, s4 5+0, s5 0+5.
//	  Médias do 2º: 0, 0, 5, 5, 5 → 3,0 (1º: 10,0). Diferença −7,0,
//	  avaliações 1 × 2. Em atenção: 5 de 5.
//	  CI01: s1 5/15, s2 5/15, s3 5/15, s4 10/15, s5 10/15 = 35/75 = 46,7%
//	  → dificuldade (3 q, 3 aval., confiança média). Em dificuldade: s1,
//	  s2, s3 (33%); s4 e s5 em hipótese (66,7%).
//	  CI02: 5+5+15+10+10 = 45/75 = 60% → hipótese. Em dificuldade: s1, s2.
//	  Recorrentes (2+ habilidades em dificuldade): s1, s2.
//	7º B (7º ano, Ana Ciências): t1..t5. Questões EF07CI03.
//	  P1B: todos 10. P2B: t1..t3 10, t4 e t5 5+0 = 5. Médias: 10 → 8,0
//	  (−2,0, avaliações 1 × 1). Em atenção: 2 de 5 (40%).
//	8º A (8º ano, Beto Matemática): u1 0, u2 10 no 2º bim. (M2). Média
//	  5,0, abaixo do corte, amostra pequena (2 alunos); sem 1º bimestre.
//
// Escola no 2º: (0+0+5+5+5 + 10+10+10+5+5 + 0+10) / 12 = 65/12 = 5,4; no
// 1º: 10,0 (10 alunos). Diferença −4,6; avaliações 2 × 4.
func newManagementFixture(t *testing.T) (*Service, *recorder) {
	t.Helper()
	ctx := context.Background()
	mem := memrepo.New()
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	if err := mem.UpsertTerm(ctx, term.Default(tenant, 2026)); err != nil {
		t.Fatal(err)
	}
	class := func(id, name, grade, teacher, subject string, students ...string) {
		c, err := classroom.New(id, tenant, teacher, name, grade, subject, now)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range students {
			c.Students = append(c.Students, classroom.Student{ID: s, Name: "Aluno " + s})
		}
		if err := mem.InsertClass(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	class("cls_7a", "7º A", "7º ano", "usr_ana", "Ciências", "s1", "s2", "s3", "s4", "s5")
	class("cls_7b", "7º B", "7º ano", "usr_ana", "Ciências", "t1", "t2", "t3", "t4", "t5")
	class("cls_8a", "8º A", "8º ano", "usr_beto", "Matemática", "u1", "u2")

	skills := map[string][2]string{}
	asm := func(id, owner, subject, classID, period, k1, k2 string) {
		a := &assessment.Assessment{ID: id, TenantID: tenant, OwnerID: owner, Title: "Avaliação " + id, Subject: subject,
			ClassIDs: []string{classID}, Status: assessment.StatusPublished, Kind: assessment.KindExam, PeriodID: period, CreatedAt: now, UpdatedAt: now,
			Items: []assessment.AssessmentItem{{Prompt: "q", Points: 5, SkillCodes: []string{k1}}, {Prompt: "q", Points: 5, SkillCodes: []string{k2}}}}
		if err := mem.InsertAssessment(ctx, a); err != nil {
			t.Fatal(err)
		}
		skills[id] = [2]string{k1, k2}
	}
	asm("P1A", "usr_ana", "Ciências", "cls_7a", "2026-1", "EF07CI01", "EF07CI02")
	asm("P2A1", "usr_ana", "Ciências", "cls_7a", "2026-2", "EF07CI01", "EF07CI02")
	asm("P2A2", "usr_ana", "Ciências", "cls_7a", "2026-2", "EF07CI01", "EF07CI02")
	asm("P1B", "usr_ana", "Ciências", "cls_7b", "2026-1", "EF07CI03", "EF07CI03")
	asm("P2B", "usr_ana", "Ciências", "cls_7b", "2026-2", "EF07CI03", "EF07CI03")
	asm("M2", "usr_beto", "Matemática", "cls_8a", "2026-2", "EF08MA01", "EF08MA01")

	grade := func(asmID, classID, student string, p1, p2 float64) {
		s := &correction.Submission{ID: "sub_" + asmID + "_" + student, TenantID: tenant, OwnerID: "x", AssessmentID: asmID,
			ClassID: classID, StudentID: student, StudentName: "Aluno " + student, Status: correction.StatusPending, CreatedAt: now, UpdatedAt: now}
		k := skills[asmID]
		items := []correction.ItemScore{
			{ItemIndex: 0, Points: p1, Max: 5, QuestionID: fmt.Sprintf("q_%s_0", asmID), SkillCodes: []string{k[0]}},
			{ItemIndex: 1, Points: p2, Max: 5, QuestionID: fmt.Sprintf("q_%s_1", asmID), SkillCodes: []string{k[1]}},
		}
		if err := s.GradeItems(items, "", true, now); err != nil {
			t.Fatal(err)
		}
		if err := mem.InsertSubmission(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []string{"s1", "s2", "s3", "s4", "s5"} {
		grade("P1A", "cls_7a", s, 5, 5)
	}
	p2a1 := map[string][2]float64{"s1": {0, 0}, "s2": {0, 0}, "s3": {0, 5}, "s4": {0, 5}, "s5": {5, 0}}
	p2a2 := map[string][2]float64{"s1": {0, 0}, "s2": {0, 0}, "s3": {0, 5}, "s4": {5, 0}, "s5": {0, 5}}
	for s, p := range p2a1 {
		grade("P2A1", "cls_7a", s, p[0], p[1])
	}
	for s, p := range p2a2 {
		grade("P2A2", "cls_7a", s, p[0], p[1])
	}
	for _, s := range []string{"t1", "t2", "t3", "t4", "t5"} {
		grade("P1B", "cls_7b", s, 5, 5)
		if s == "t4" || s == "t5" {
			grade("P2B", "cls_7b", s, 5, 0)
		} else {
			grade("P2B", "cls_7b", s, 5, 5)
		}
	}
	grade("M2", "cls_8a", "u1", 0, 0)
	grade("M2", "cls_8a", "u2", 5, 5)

	rec := &recorder{}
	ts := terms.New(mem, mem, &sys.FixedClock{T: now})
	svc := New(mem, mem, mem, ts).WithClock(func() time.Time { return now }).WithSkillFacts(mem).WithAudit(rec)
	return svc, rec
}

type recorder struct{ entries []audit.Entry }

func (r *recorder) Record(_ context.Context, actor lessonplan.Actor, e audit.Entry) {
	e.ActorID = actor.UserID
	r.entries = append(r.entries, e)
}

func management(t *testing.T, svc *Service, actor lessonplan.Actor, period string) *ManagementResult {
	t.Helper()
	r, err := svc.Management(context.Background(), actor, period)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func trendLine(tr Trend) string {
	d := "—"
	if tr.Delta != nil {
		d = fmtScore(tr.Delta)
	}
	return fmt.Sprintf("%s|%s %s %s unequal=%v small=%v", tr.Section, tr.Label, tr.Direction, d, tr.UnequalAssessments, tr.SmallSample)
}

func TestManagementTrends(t *testing.T) {
	svc, _ := newManagementFixture(t)
	r := management(t, svc, director, "")
	if r.Period.ID != "2026-2" || r.Previous == nil || r.Previous.ID != "2026-1" {
		t.Fatalf("período %+v anterior %+v", r.Period, r.Previous)
	}
	var got []string
	for _, tr := range r.Trends {
		got = append(got, trendLine(tr))
	}
	want := []string{
		"Escola|Todas as turmas do recorte queda -4,6 unequal=true small=false",
		"Série|7º ano queda -4,5 unequal=true small=false",
		"Série|8º ano sem_dados — unequal=false small=false",
		"Disciplina|Ciências queda -4,5 unequal=true small=false",
		"Disciplina|Matemática sem_dados — unequal=false small=false",
		"Turma|7º A queda -7,0 unequal=true small=false",
		"Turma|7º B queda -2,0 unequal=false small=false",
		"Turma|8º A sem_dados — unequal=false small=false",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("tendências:\n%s\nquer\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	s := r.Summary
	if fmtScore(s.Average) != "5,4" || fmtScore(s.PreviousAverage) != "10,0" || s.Delta != "−4,6" || s.Attention != 8 || s.Students != 12 ||
		s.Assessments != 4 || s.PreviousAssessments != 2 || s.Classes != 3 || s.ClassesAtRisk != 3 || s.CriticalSkills != 1 {
		t.Fatalf("resumo: %+v (média %s)", s, fmtScore(s.Average))
	}
	// Evidência e link da tendência: os números e o comparativo.
	ta := r.Trends[5]
	ev := evidenceText(ta.Evidence)
	if ev != "Média · 1º bimestre=10,0; Média · 2º bimestre=3,0; Diferença=−7,0; Avaliações=1 → 2; Alunos com nota=5 → 5" {
		t.Fatalf("evidência da 7º A: %s", ev)
	}
	if ta.Link != "/relatorios?relatorio=comparativo&periodo=2026-2&comparar=2026-1&turma=cls_7a" {
		t.Fatalf("link: %s", ta.Link)
	}
	// 1º período: sem anterior, nenhuma tendência com direção.
	first := management(t, svc, director, "2026-1")
	if first.Previous != nil || first.Summary.Delta != "—" {
		t.Fatalf("1º período: anterior %+v", first.Previous)
	}
	for _, tr := range first.Trends {
		if tr.Direction != TrendNone {
			t.Fatalf("tendência sem período anterior: %s", trendLine(tr))
		}
	}
}

func evidenceText(ev []Evidence) string {
	var out []string
	for _, e := range ev {
		out = append(out, e.Label+"="+e.Value)
	}
	return strings.Join(out, "; ")
}

func TestManagementCriticalSkills(t *testing.T) {
	svc, _ := newManagementFixture(t)
	r := management(t, svc, director, "")
	if len(r.CriticalSkills) != 1 || len(r.HypothesisSkills) != 1 {
		t.Fatalf("críticas %+v / hipóteses %+v", r.CriticalSkills, r.HypothesisSkills)
	}
	c := r.CriticalSkills[0]
	if c.SkillCode != "EF07CI01" || pct(c.Percent) != "46,7%" || c.StudentsInDifficulty != 3 || len(c.Classes) != 1 || c.Classes[0].ClassName != "7º A" {
		t.Fatalf("crítica: %+v", c)
	}
	if ev := evidenceText(c.Evidence); ev != "Acerto=46,7% (35 de 75 pontos); Questões=3; Avaliações=3; Alunos avaliados=5; Alunos em dificuldade=3; Confiança=média" {
		t.Fatalf("evidência: %s", ev)
	}
	if c.Link != "/radar/diagnostico?habilidade=EF07CI01&periodo=2026" || !strings.HasPrefix(c.Suggestion, "Sugestão:") {
		t.Fatalf("link %s / sugestão %s", c.Link, c.Suggestion)
	}
	h := r.HypothesisSkills[0]
	if h.SkillCode != "EF07CI02" || pct(h.Percent) != "60%" || h.StudentsInDifficulty != 2 || !strings.Contains(h.Suggestion, "antes de concluir") {
		t.Fatalf("hipótese: %+v", h)
	}
	// Evidência insuficiente (EF08MA01: 2 questões, 1 avaliação) não entra.
	for _, x := range append(r.CriticalSkills, r.HypothesisSkills...) {
		if x.SkillCode == "EF08MA01" || x.SkillCode == "EF07CI03" {
			t.Fatalf("%s não é crítica nem hipótese", x.SkillCode)
		}
	}
}

func riskLine(r Risk) string {
	kinds := []string{}
	for _, s := range r.Signals {
		kinds = append(kinds, s.Kind)
	}
	return r.ClassName + " " + r.Level + " " + strings.Join(kinds, ",")
}

func TestManagementRisks(t *testing.T) {
	svc, _ := newManagementFixture(t)
	r := management(t, svc, director, "")
	var got []string
	for _, x := range r.Risks {
		got = append(got, riskLine(x))
	}
	want := "7º A alto abaixo_media,queda,atencao,recorrente | 7º B alto queda,atencao | 8º A alto abaixo_media,atencao"
	if strings.Join(got, " | ") != want {
		t.Fatalf("riscos:\n %s\nquer\n %s", strings.Join(got, " | "), want)
	}
	a := r.Risks[0]
	if a.Signals[0].Text != "Média 3,0 no 2º bimestre, abaixo da média mínima de 6,0." {
		t.Fatalf("texto: %s", a.Signals[0].Text)
	}
	if !strings.Contains(a.Signals[1].Caveat, "quantidades diferentes de avaliações") || a.Signals[1].Text != "Média caiu 7,0 pontos do 1º bimestre para o 2º bimestre." {
		t.Fatalf("queda: %+v", a.Signals[1])
	}
	if a.Signals[2].Text != "5 de 5 alunos (100%) com média abaixo de 6,0, a média mínima." {
		t.Fatalf("atenção: %s", a.Signals[2].Text)
	}
	if a.Signals[3].Text != "2 alunos com dificuldade em 2 ou mais habilidades em 2026." || a.Signals[3].Link != "/radar/diagnostico?visao=atencao&turma=cls_7a&mostrar=dificuldade" {
		t.Fatalf("recorrente: %+v", a.Signals[3])
	}
	// A 7º B tem quantidades iguais: queda sem o cuidado das avaliações.
	if c := r.Risks[1].Signals[0].Caveat; c != "" {
		t.Fatalf("7º B sem cuidado: %q", c)
	}
	// 8º A: 2 alunos, amostra pequena marcada.
	if c := r.Risks[2].Signals[0].Caveat; !strings.Contains(c, "Amostra pequena: 2 alunos") {
		t.Fatalf("8º A: %q", c)
	}
	for _, x := range r.Risks {
		for _, s := range x.Signals {
			if len(s.Evidence) == 0 || s.Link == "" || !strings.HasPrefix(s.Suggestion, "Sugestão:") {
				t.Fatalf("sinal sem evidência, link ou sugestão: %+v", s)
			}
		}
	}
}

func TestManagementAccessAndScope(t *testing.T) {
	svc, _ := newManagementFixture(t)
	for _, a := range []lessonplan.Actor{ana, {UserID: "s1", Role: lessonplan.RoleStudent, TenantID: tenant}} {
		_, err := svc.Management(context.Background(), a, "")
		var e *lessonplan.Error
		if !errors.As(err, &e) || e.Code != lessonplan.CodeForbidden {
			t.Fatalf("%s: %v", a.Role, err)
		}
	}
	if _, err := svc.Management(context.Background(), director, "2026"); err == nil {
		t.Fatal("ano todo tinha que ser recusado")
	}
	admin := lessonplan.Actor{UserID: "usr_adm", Role: lessonplan.RoleAdmin, TenantID: tenant}
	if r := management(t, svc, admin, ""); len(r.Risks) != 3 {
		t.Fatalf("administração vê a escola: %d", len(r.Risks))
	}
	// Coordenação com recorte só da 7º B: nada da 7º A nem da 8º A.
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: tenant,
		Scope: &lessonplan.ViewScope{Classes: map[string]bool{"cls_7b": true}, Teachers: map[string]bool{"usr_ana": true}}}
	r := management(t, svc, coord, "")
	if len(r.Risks) != 1 || r.Risks[0].ClassName != "7º B" || len(r.CriticalSkills) != 0 || len(r.HypothesisSkills) != 0 || r.Summary.Classes != 1 {
		t.Fatalf("recorte: riscos %+v críticas %+v", r.Risks, r.CriticalSkills)
	}
	for _, tr := range r.Trends {
		if strings.Contains(tr.Label, "7º A") || strings.Contains(tr.Label, "8º") || tr.Label == "Matemática" {
			t.Fatalf("tendência fora do recorte: %s", trendLine(tr))
		}
	}
}

// O relatório executivo desenha os mesmos números da tela e entra no
// histórico da escola.
func TestExecutivePDF(t *testing.T) {
	svc, rec := newManagementFixture(t)
	out, err := svc.ExecutivePDF(context.Background(), director, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Filename != "relatorio-executivo-2026-2.pdf" || len(out.Body) < 1000 {
		t.Fatalf("arquivo %s (%d bytes)", out.Filename, len(out.Body))
	}
	r := management(t, svc, director, "")
	tables := BuildExecutive(r)
	drawn := strings.Join(RenderExecutivePDF(r).Drawn(), "\n")
	for _, rows := range [][][]string{tables.Risks, tables.Skills, tables.Hyp, tables.Trends} {
		for _, row := range rows {
			for _, cell := range row {
				// Célula longa quebra linha: confere as palavras dela.
				for _, w := range strings.Fields(cell) {
					if !strings.Contains(drawn, w) {
						t.Fatalf("célula %q (palavra %q) fora do PDF", cell, w)
					}
				}
			}
		}
	}
	for _, s := range []string{"Habilidades críticas", "Hipóteses de dificuldade", "não substituem a decisão", "EF07CI01", "46,7%"} {
		if !strings.Contains(drawn, s) {
			t.Fatalf("%q fora do PDF", s)
		}
	}
	// Turmas iguais às da tela (resposta da API), com o acerto: a hipótese
	// também lista a turma (achado no navegador: saía "—").
	for i, cs := range append(append([]CriticalSkill{}, r.CriticalSkills...), r.HypothesisSkills...) {
		row := append(append([][]string{}, tables.Skills...), tables.Hyp...)[i]
		var want []string
		for _, c := range cs.Classes {
			want = append(want, c.ClassName+" ("+pct(c.Percent)+")")
		}
		if row[4] != strings.Join(want, ", ") || row[4] == "" || row[4] == "—" {
			t.Fatalf("%s: turmas no PDF %q, na tela %v", cs.SkillCode, row[4], want)
		}
	}
	if tables.Hyp[0][4] != "7º A (60%)" {
		t.Fatalf("hipótese: %q", tables.Hyp[0][4])
	}
	if len(tables.Risks) != 8 || len(tables.Trends) != 5 {
		t.Fatalf("linhas: riscos %d tendências %d", len(tables.Risks), len(tables.Trends))
	}
	if len(rec.entries) != 1 || rec.entries[0].Action != audit.ExecutiveReport || rec.entries[0].Target != "period:2026-2" ||
		strings.Join(rec.entries[0].ClassIDs, ",") != "cls_7a,cls_7b,cls_8a" {
		t.Fatalf("histórico: %+v", rec.entries)
	}
	// Ver a tela não entra no histórico; só gerar o relatório.
	management(t, svc, director, "")
	if len(rec.entries) != 1 {
		t.Fatalf("a tela não é registrada: %d", len(rec.entries))
	}
}

// Fronteiras da tendência: 0,5 ponto ou mais é alta ou queda; menos é
// estável (falsificação: o fixture só tinha quedas grandes, e mexer no corte
// da alta passava).
func TestTrendDirectionBoundaries(t *testing.T) {
	svc := &Service{}
	periods := []PeriodRef{{ID: "2026-1", Name: "1º bimestre"}, {ID: "2026-2", Name: "2º bimestre"}}
	prev := &periods[0]
	for _, c := range []struct {
		before, after float64
		want          string
	}{
		{6.0, 6.5, TrendUp}, {6.0, 6.4, TrendStable}, {6.0, 5.5, TrendDown}, {6.0, 5.6, TrendStable}, {6.0, 6.0, TrendStable},
	} {
		at := func(pid string) (Stats, bool) {
			v := c.before
			if pid == "2026-2" {
				v = c.after
			}
			return Stats{Average: &v, Students: 5, Assessments: 1}, true
		}
		if got := svc.trend("Escola", "all", "x", periods, prev, "2026-2", at).Direction; got != c.want {
			t.Errorf("%.1f → %.1f: %s, quer %s", c.before, c.after, got, c.want)
		}
	}
}
