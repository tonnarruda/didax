// Package gradebook calcula o boletim: média e frequência por aluno, turma e
// período (SPEC-017 BL-04, BL-06, BL-12).
package gradebook

import (
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// AssessmentInfo resume uma avaliação do período.
type AssessmentInfo struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Kind    assessment.Kind   `json:"kind"`
	Counts  bool              `json:"counts_for_grade"`
	Weight  float64           `json:"weight"`
	Graded  int               `json:"graded"`
	Pending int               `json:"pending"`
	Status  assessment.Status `json:"status"`
}

// StudentRow é a linha de um aluno.
type StudentRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Average é nula sem nenhuma nota que conte para a média.
	Average *float64 `json:"average"`
	Graded  int      `json:"graded"`
	// Attendance (%) é nula sem chamada registrada para o aluno no período.
	Attendance    *float64 `json:"attendance"`
	Present       int      `json:"present"`
	Sessions      int      `json:"sessions"`
	BelowGrade    bool     `json:"below_grade"`
	LowAttendance bool     `json:"low_attendance"`
	// Items é a nota do aluno em cada avaliação do período (nula sem correção).
	Items []StudentItem `json:"items"`
}

// StudentItem é a nota do aluno numa avaliação.
type StudentItem struct {
	AssessmentID string          `json:"assessment_id"`
	Title        string          `json:"title"`
	Kind         assessment.Kind `json:"kind"`
	Counts       bool            `json:"counts_for_grade"`
	Weight       float64         `json:"weight"`
	Score        *float64        `json:"score"`
}

// Result é o boletim de uma turma em um período.
type Result struct {
	ClassID       string           `json:"class_id"`
	ClassName     string           `json:"class_name"`
	Subject       string           `json:"subject"`
	Period        PeriodInfo       `json:"period"`
	MinGrade      float64          `json:"min_grade"`
	MinAttendance float64          `json:"min_attendance"`
	Assessments   []AssessmentInfo `json:"assessments"`
	Students      []StudentRow     `json:"students"`
	// Pending é o total de envios ainda sem correção nas avaliações que contam.
	Pending       int `json:"pending"`
	SessionsTotal int `json:"sessions_total"`
	// Closure é o estado de fechamento (preenchido pelo serviço).
	Closure *ClosureInfo `json:"closure"`
	// Subjects são as disciplinas que o ator pode escolher na tela (F1-02).
	Subjects []string `json:"subjects"`
	// Unassigned são as avaliações do período cuja disciplina não deu para
	// saber (SubjectOf): ficam fora da média até o professor corrigir.
	Unassigned []UnassignedAssessment `json:"unassigned"`
}

// UnassignedAssessment é uma avaliação sem disciplina reconhecida na turma.
type UnassignedAssessment struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Subject string `json:"subject"`
}

// PeriodInfo identifica o período.
type PeriodInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// Input reúne o que o cálculo precisa, já filtrado pela turma.
type Input struct {
	Class       *classroom.Class
	Term        *term.Term
	Period      term.Period
	Assessments []*assessment.Assessment // da turma e do período
	Submissions []*correction.Submission // da turma
	Sessions    []*attendance.AttendanceSession
}

// Weight é o peso da avaliação na média: a soma dos pontos das questões.
func Weight(a *assessment.Assessment) float64 {
	var w float64
	for _, it := range a.Items {
		if it.Points > 0 {
			w += it.Points
		}
	}
	if w <= 0 {
		return 1
	}
	return w
}

// Compute calcula o boletim. A média é ponderada pelos pontos de cada
// avaliação, só com notas corrigidas de avaliações que contam para a média;
// avaliação sem envio do aluno fica fora (BL-04).
func Compute(in Input) Result {
	out := Result{
		ClassID: in.Class.ID, ClassName: in.Class.Name, Subject: in.Class.SubjectLabel(),
		Period:   PeriodInfo{ID: in.Period.ID, Name: in.Period.Name, Start: in.Period.Start, End: in.Period.End},
		MinGrade: in.Term.MinGrade, MinAttendance: in.Term.MinAttendance,
		Assessments: []AssessmentInfo{}, Students: []StudentRow{}, Subjects: []string{}, Unassigned: []UnassignedAssessment{},
	}
	asms := append([]*assessment.Assessment(nil), in.Assessments...)
	sort.SliceStable(asms, func(i, j int) bool { return asms[i].CreatedAt.Before(asms[j].CreatedAt) })
	// Monta a lista inteira antes de apontar para os itens: ponteiro tirado
	// durante o append fica velho quando o slice realoca.
	weights := map[string]float64{}
	for _, a := range asms {
		ai := AssessmentInfo{ID: a.ID, Title: a.Title, Kind: a.Kind.Effective(), Counts: a.CountsTowardGrade(), Weight: Weight(a), Status: a.Status}
		out.Assessments = append(out.Assessments, ai)
		weights[a.ID] = ai.Weight
	}
	info := make(map[string]*AssessmentInfo, len(out.Assessments))
	for i := range out.Assessments {
		info[out.Assessments[i].ID] = &out.Assessments[i]
	}

	type acc struct {
		sum, w float64
		n      int
	}
	grades := map[string]*acc{}
	scores := map[string]map[string]float64{} // aluno → avaliação → nota
	for _, sub := range in.Submissions {
		ai, ok := info[sub.AssessmentID]
		if !ok {
			continue
		}
		if sub.Status != correction.StatusGraded || sub.Score == nil {
			ai.Pending++
			if ai.Counts {
				out.Pending++
			}
			continue
		}
		ai.Graded++
		if scores[sub.StudentID] == nil {
			scores[sub.StudentID] = map[string]float64{}
		}
		scores[sub.StudentID][sub.AssessmentID] = *sub.Score
		if !ai.Counts {
			continue
		}
		g := grades[sub.StudentID]
		if g == nil {
			g = &acc{}
			grades[sub.StudentID] = g
		}
		g.sum += *sub.Score * weights[sub.AssessmentID]
		g.w += weights[sub.AssessmentID]
		g.n++
	}

	type att struct{ present, total int }
	freq := map[string]*att{}
	for _, s := range in.Sessions {
		if !in.Period.Contains(s.Date) {
			continue
		}
		out.SessionsTotal++
		for _, m := range s.Marks {
			f := freq[m.StudentID]
			if f == nil {
				f = &att{}
				freq[m.StudentID] = f
			}
			f.total++
			if m.Present {
				f.present++
			}
		}
	}

	byID := make(map[string]*assessment.Assessment, len(asms))
	for _, a := range asms {
		byID[a.ID] = a
	}
	for _, st := range in.Class.Students {
		row := StudentRow{ID: st.ID, Name: st.Name, Items: []StudentItem{}}
		for _, a := range out.Assessments {
			// Atividade direcionada a outros alunos (F2-06) não aparece no
			// boletim de quem não a recebeu: seria um "—" de algo que ele
			// nunca teve. A média já ignorava (sem envio, BL-04).
			if !byID[a.ID].VisibleTo(st.ID) {
				continue
			}
			item := StudentItem{AssessmentID: a.ID, Title: a.Title, Kind: a.Kind, Counts: a.Counts, Weight: a.Weight}
			if v, ok := scores[st.ID][a.ID]; ok {
				item.Score = &v
			}
			row.Items = append(row.Items, item)
		}
		if g := grades[st.ID]; g != nil && g.w > 0 {
			avg := round1(g.sum / g.w)
			row.Average, row.Graded = &avg, g.n
			row.BelowGrade = avg < in.Term.MinGrade
		}
		if f := freq[st.ID]; f != nil && f.total > 0 {
			pct := round1(float64(f.present) * 100 / float64(f.total))
			row.Attendance, row.Present, row.Sessions = &pct, f.present, f.total
			row.LowAttendance = pct < in.Term.MinAttendance
		}
		out.Students = append(out.Students, row)
	}
	sort.SliceStable(out.Students, func(i, j int) bool { return out.Students[i].Name < out.Students[j].Name })
	return out
}

func round1(v float64) float64 {
	if v < 0 {
		return -round1(-v)
	}
	// A folga absorve o erro do ponto flutuante: 6,45 vira 6,449999… e
	// arredondava para 6,4.
	return float64(int64(v*10+0.5+1e-6)) / 10
}
