package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// StatementFile é o PDF do extrato pronto para baixar.
type StatementFile struct {
	Filename string
	Body     []byte
}

// SchoolStatementPDF gera o PDF do extrato do mês (CR-13), o mesmo conteúdo
// da prévia na tela, para o operador baixar e enviar à escola.
func (s *Service) SchoolStatementPDF(ctx context.Context, schoolID, period string) (*StatementFile, error) {
	sc, st, err := s.SchoolStatement(ctx, schoolID, period)
	if err != nil {
		return nil, err
	}
	body, err := RenderStatementPDF(sc, st, s.clock.Now()).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF do extrato", err)
	}
	return &StatementFile{Filename: "extrato-creditos-ia-" + sc.ID + "-" + st.Period + ".pdf", Body: body}, nil
}

// Rótulos que a escola lê (os mesmos da tela, frontend/src/backoffice).
var (
	statementFeatureLabel = map[usage.Feature]string{
		usage.FeaturePlanGenerate: "Gerar plano de aula", usage.FeaturePlanTransform: "Revisar plano com IA",
		usage.FeaturePlanAnnual: "Gerar plano anual", usage.FeaturePlanSequence: "Gerar aulas da unidade",
		usage.FeaturePlanClarify: "Perguntas antes de gerar o plano", usage.FeatureQuestions: "Banco de questões",
		usage.FeatureAssessment: "Gerar prova", usage.FeatureMaterial: "Material didático",
		usage.FeatureRecovery: "Recuperação pelo diagnóstico", usage.FeatureScanGrade: "Correção por scan",
		usage.FeatureOpenGrade: "Correção de discursivas", usage.FeatureOpenGradeBatch: "Correção de discursivas por questão", usage.FeatureTranscription: "Leitura das respostas discursivas no papel", usage.FeatureFeedback: "Feedback de correção",
		usage.FeatureChat: "Chat do Tuco", usage.FeatureQuiz: "Gerar quiz", usage.FeatureQuizEdit: "Editar quiz com IA",
		usage.FeatureLiteracyPrompt: "Letramento: gerar proposta", usage.FeatureLiteracyTranscribe: "Letramento: transcrever manuscrito",
		usage.FeatureLiteracyEvaluate: "Letramento: corrigir produção",
		usage.FeatureLiteracyEnem:     "Letramento: corrigir redação ENEM",
		usage.FeatureUnknown:          "Origem desconhecida",
	}
	// A observação do operador não entra: pode ser anotação interna do Didax.
	statementGrantLabel = map[credits.Reason]string{
		"pacote_vendido": "Pacote de créditos contratado", "cortesia": "Créditos de cortesia",
		"piloto": "Créditos do piloto", "compensacao": "Créditos de compensação",
	}
	statementRoleLabel = map[string]string{
		"administrador": "Administrador", "diretor": "Diretor", "coordenador": "Coordenador",
		"professor": "Professor", "aluno": "Aluno",
	}
	statementMonths = []string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho",
		"agosto", "setembro", "outubro", "novembro", "dezembro"}
)

// statementZone é o fuso da escola para agrupar por dia e datar o documento.
var statementZone = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

func featureLabel(f usage.Feature) string {
	if l, ok := statementFeatureLabel[f]; ok {
		return l
	}
	return string(f)
}

// monthLong: "2026-12" → "dezembro de 2026".
func monthLong(period string) string {
	y, m, ok := strings.Cut(period, "-")
	n, err := strconv.Atoi(m)
	if !ok || err != nil || n < 1 || n > 12 {
		return period
	}
	return statementMonths[n-1] + " de " + y
}

// thousands: 12345 → "12.345".
func thousands(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if neg {
		return "−" + s
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func shareLabel(n, total int) string {
	if total <= 0 || n <= 0 {
		return "0%"
	}
	return fmt.Sprintf("%d%%", (n*100+total/2)/total)
}

func formatCNPJ(c string) string {
	if len(c) != 14 {
		return c
	}
	return c[:2] + "." + c[2:5] + "." + c[5:8] + "/" + c[8:12] + "-" + c[12:]
}

// statementLine é uma linha das movimentações para a escola.
type statementLine struct {
	day     string // AAAA-MM-DD, no fuso de Brasília
	what    string // funcionalidade, ou o rótulo do pacote/ajuste
	who     string // pessoa; vazio em pacote e ajuste (são da escola)
	uses    int
	credits int // + entra (liberação), − sai (uso, ajuste)
}

// statementDay é um dia das movimentações, com o total do dia.
type statementDay struct {
	day     string
	uses    int
	credits int
	lines   []statementLine
}

var statementWeekdays = [...]string{"dom.", "seg.", "ter.", "qua.", "qui.", "sex.", "sáb."}

// dayWithWeekday: "2026-12-03" → "qui., 03/12". Mesma regra de statement.js.
func dayWithWeekday(day string) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return statementWeekdays[t.Weekday()] + ", " + t.Format("02/01")
}

// statementLines agrupa os usos da mesma pessoa, funcionalidade e dia numa
// linha, com as devoluções descontadas; liberações e ajustes ficam à parte.
// Uso todo devolvido (falha da IA) não é consumo e some. Mesma regra de
// statement.js.
func statementLines(st appcredits.Statement) []statementLine {
	var out []*statementLine
	groups := map[string]*statementLine{}
	for _, e := range st.Entries {
		day := e.At.In(statementZone).Format("2006-01-02")
		switch e.Kind {
		case credits.KindDebit, credits.KindOverage, credits.KindRefund:
			key := day + "|" + e.UserID + "|" + string(e.Feature)
			l := groups[key]
			if l == nil {
				who := st.Names[e.UserID]
				if who == "" {
					who = "Pessoa removida"
				}
				l = &statementLine{day: day, what: featureLabel(e.Feature), who: who}
				groups[key] = l
				out = append(out, l)
			}
			if e.Kind == credits.KindRefund {
				l.credits += e.Credits
			} else {
				l.uses++
				l.credits -= e.Credits
			}
		case credits.KindGrant:
			label := statementGrantLabel[e.Reason]
			if label == "" {
				label = "Pacote de créditos"
			}
			out = append(out, &statementLine{day: day, what: label, credits: e.Credits})
		case credits.KindAdjust:
			out = append(out, &statementLine{day: day, what: "Ajuste nos pacotes", credits: -e.Credits})
		}
	}
	lines := make([]statementLine, 0, len(out))
	for _, l := range out {
		if l.who != "" && l.credits == 0 {
			continue
		}
		lines = append(lines, *l)
	}
	return lines
}

// statementDays agrupa as linhas por dia, na ordem em que chegam, com o total
// do dia. Dentro do dia: pacotes e ajustes da escola primeiro, depois por
// pessoa e funcionalidade. Mesma regra de linesByDay (statement.js).
func statementDays(lines []statementLine) []statementDay {
	var out []statementDay
	idx := map[string]int{}
	for _, l := range lines {
		i, ok := idx[l.day]
		if !ok {
			i = len(out)
			idx[l.day] = i
			out = append(out, statementDay{day: l.day})
		}
		out[i].lines = append(out[i].lines, l)
		out[i].uses += l.uses
		out[i].credits += l.credits
	}
	coll := collate.New(language.BrazilianPortuguese)
	for i := range out {
		sort.SliceStable(out[i].lines, func(a, b int) bool {
			la, lb := out[i].lines[a], out[i].lines[b]
			if (la.who == "") != (lb.who == "") {
				return la.who == ""
			}
			if c := coll.CompareString(la.who, lb.who); c != 0 {
				return c < 0
			}
			return coll.CompareString(la.what, lb.what) < 0
		})
	}
	return out
}

// signed: "+500", "−10", "0".
func signed(n int) string {
	switch {
	case n > 0:
		return "+" + thousands(n)
	case n < 0:
		return "−" + thousands(-n)
	}
	return "0"
}

// RenderStatementPDF desenha o extrato. Exposto para o teste conferir o texto
// desenhado contra o extrato da API.
func RenderStatementPDF(sc *school.School, st appcredits.Statement, now time.Time) *pdfdoc.Doc {
	month := monthLong(st.Period)
	d := pdfdoc.New(pdfdoc.Options{Title: "Extrato de créditos de IA · " + sc.Name + " · " + month})
	navy, muted := pdfdoc.Ptr(pdfdoc.Navy), pdfdoc.Ptr(pdfdoc.Muted)
	emitted := now.In(statementZone).Format("02/01/2006 15:04")

	d.Logo(8, 3)
	status := "Mês fechado"
	if st.Current {
		status = "Mês em andamento · valores até " + emitted
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Extrato de créditos de IA · " + month, Size: 16, Style: pdfdoc.Bold, Color: navy},
		pdfdoc.Para{Text: status, Size: 9, Color: muted, Before: 1},
		pdfdoc.Rule{Color: pdfdoc.Violet, Thickness: 0.8, Before: 3, After: 4},
	}})

	var who []string
	for _, v := range []string{sc.LegalName, cnpjLabel(sc.CNPJ), placeOf(sc)} {
		if strings.TrimSpace(v) != "" {
			who = append(who, v)
		}
	}
	school := []pdfdoc.Item{pdfdoc.Para{Text: sc.Name, Size: 13, Style: pdfdoc.Bold, Color: navy}}
	if len(who) > 0 {
		school = append(school, pdfdoc.Para{Text: strings.Join(who, " · "), Size: 9, Color: muted, Before: 1})
	}
	d.Add(pdfdoc.Block{Items: school, After: 5})

	left := max(st.Allowance-st.FromAllowance, 0)
	leftLabel := "Sobraram da franquia"
	if st.Current {
		leftLabel = "Restam da franquia"
	}
	granted := "—"
	if st.Granted > 0 {
		granted = "+" + thousands(st.Granted)
	}
	summary := pdfdoc.Table{Size: 10, Columns: []pdfdoc.TableColumn{
		{Label: "Franquia do mês", Right: true}, {Label: "Créditos usados", Right: true},
		{Label: leftLabel, Right: true}, {Label: "Pacotes no mês", Right: true},
	}, Rows: [][]string{{thousands(st.Allowance), thousands(st.Used), thousands(left), granted}}}
	var notes []string
	if st.Uses > 0 {
		notes = append(notes, fmt.Sprintf("%s %s", thousands(st.Uses), plural(st.Uses, "uso", "usos")))
	} else {
		notes = append(notes, "nenhum uso")
	}
	if st.FromPackages > 0 || st.Overage > 0 {
		var src []string
		if st.FromAllowance > 0 {
			src = append(src, thousands(st.FromAllowance)+" da franquia")
		}
		if st.FromPackages > 0 {
			src = append(src, thousands(st.FromPackages)+" de pacotes")
		}
		if st.Overage > 0 {
			src = append(src, thousands(st.Overage)+" além do saldo")
		}
		notes = append(notes, "usados: "+strings.Join(src, ", "))
	}
	if st.Adjusted > 0 {
		notes = append(notes, "ajuste de −"+thousands(st.Adjusted)+" nos pacotes")
	}
	notes = append(notes, "a franquia não acumula para o mês seguinte")
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Resumo do mês", Size: 11, Style: pdfdoc.Bold, Color: navy, Before: 1},
		pdfdoc.Space(1.5), summary,
		pdfdoc.Para{Text: strings.Join(notes, " · "), Size: 8.5, Color: muted, Before: 2},
	}, Keep: true, After: 6})

	lines := statementLines(st)
	if st.Uses == 0 && len(lines) == 0 {
		d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{
			Text: "Nenhum uso de IA e nenhuma movimentação em " + month + ".", Size: 10, Color: muted}}})
	} else {
		if len(st.ByUser) > 0 {
			t := pdfdoc.Table{Wrap: true, Columns: []pdfdoc.TableColumn{
				{Label: "Pessoa", Weight: 4}, {Label: "Perfil", Weight: 1.6}, {Label: "Usos", Right: true},
				{Label: "Créditos", Right: true}, {Label: "Do total", Right: true},
			}}
			for _, u := range st.ByUser {
				name := u.Name
				if name == "" {
					name = "Pessoa removida"
				}
				t.Rows = append(t.Rows, []string{name, statementRoleLabel[u.Role], thousands(u.Uses), thousands(u.Credits), shareLabel(u.Credits, st.Used)})
			}
			statementSection(d, "Uso por pessoa", t)
		}
		if len(st.ByFeature) > 0 {
			t := pdfdoc.Table{Wrap: true, Columns: []pdfdoc.TableColumn{
				{Label: "Funcionalidade", Weight: 5.6}, {Label: "Usos", Right: true},
				{Label: "Créditos", Right: true}, {Label: "Do total", Right: true},
			}}
			for _, f := range st.ByFeature {
				t.Rows = append(t.Rows, []string{featureLabel(f.Feature), thousands(f.Uses), thousands(f.Credits), shareLabel(f.Credits, st.Used)})
			}
			statementSection(d, "Uso por funcionalidade", t)
		}
		if len(lines) > 0 {
			t := pdfdoc.Table{Wrap: true, Columns: []pdfdoc.TableColumn{
				{Label: "Descrição", Weight: 4.2}, {Label: "Pessoa", Weight: 3.6},
				{Label: "Usos", Weight: 0.8, Right: true}, {Label: "Créditos", Weight: 1.1, Right: true},
			}}
			for _, g := range statementDays(lines) {
				uses := ""
				if g.uses > 0 {
					uses = thousands(g.uses)
				}
				t.Rows = append(t.Rows, []string{dayWithWeekday(g.day), "", uses, signed(g.credits)})
				t.Group = append(t.Group, true)
				for _, l := range g.lines {
					what, who, n := l.what, l.who, ""
					if l.uses > 0 {
						n = thousands(l.uses)
					} else if l.who != "" {
						what += " · devolução"
					}
					if who == "" {
						who = "—"
					}
					t.Rows = append(t.Rows, []string{what, who, n, signed(l.credits)})
					t.Group = append(t.Group, false)
				}
			}
			d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
				pdfdoc.Para{Text: "Movimentações", Size: 11, Style: pdfdoc.Bold, Color: navy},
				pdfdoc.Para{Text: "Agrupadas por dia, com o total do dia. Usos da mesma pessoa na mesma funcionalidade no mesmo dia aparecem juntos; devoluções por falha da IA já estão descontadas.", Size: 8.5, Color: muted, Before: 1},
				pdfdoc.Space(1.5),
			}, Keep: true})
			d.Add(pdfdoc.Block{Items: []pdfdoc.Item{t}, After: 6})
		}
	}
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{pdfdoc.Para{
		Text: "Valores em créditos de IA do Didax. Emitido em " + emitted + ".", Size: 8.5, Color: muted}}})
	return d
}

// statementSection: título e tabela juntos, sem partir entre páginas (são
// curtas: uma linha por pessoa ou funcionalidade).
func statementSection(d *pdfdoc.Doc, title string, t pdfdoc.Table) {
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: title, Size: 11, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)},
		pdfdoc.Space(1.5), t,
	}, Keep: true, After: 6})
}

func cnpjLabel(c string) string {
	if strings.TrimSpace(c) == "" {
		return ""
	}
	return "CNPJ " + formatCNPJ(c)
}

func placeOf(sc *school.School) string {
	var p []string
	for _, v := range []string{sc.Address.City, sc.Address.UF} {
		if strings.TrimSpace(v) != "" {
			p = append(p, v)
		}
	}
	return strings.Join(p, "/")
}
