package corrections

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Situação do aluno na tela única de correção (PRD correcao-unificada, 5.2).
const (
	RosterMissing = "missing" // sem entrega
	RosterReview  = "review"  // recebida, com discursiva a revisar
	RosterPending = "pending" // recebida, falta concluir (sem discursiva a revisar)
	RosterGraded  = "graded"  // corrigida
)

// RosterRow é um aluno da turma que recebeu a avaliação.
type RosterRow struct {
	StudentID    string
	StudentName  string
	Status       string
	SubmissionID string
	Score        *float64
	Origin       correction.Origin
	// OpenToReview conta as discursivas respondidas ainda não concluídas.
	OpenToReview int
}

// Roster lista os alunos da turma que receberam a avaliação, com a situação
// da correção de cada um (RF-U02). Só o dono da avaliação, como as outras
// rotas da correção; a coordenação lê no recorte dela.
func (s *Service) Roster(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string) ([]RosterRow, error) {
	b, err := s.loadClass(ctx, actor, assessmentID, classID, false)
	if err != nil {
		return nil, err
	}
	if s.classes == nil {
		return nil, lessonplan.Internal("módulo de turmas indisponível", nil)
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, b.classID)
	if err != nil {
		return nil, err
	}
	bySt := map[string]*correction.Submission{}
	for _, sub := range b.subs {
		bySt[sub.StudentID] = sub
	}
	var rows []RosterRow
	seen := map[string]bool{}
	add := func(id, name string) {
		if seen[id] {
			return
		}
		seen[id] = true
		row := RosterRow{StudentID: id, StudentName: name, Status: RosterMissing}
		if sub, ok := bySt[id]; ok {
			row.SubmissionID, row.Score, row.Origin = sub.ID, sub.Score, sub.Origin
			if sub.StudentName != "" {
				row.StudentName = sub.StudentName
			}
			switch {
			case sub.Status == correction.StatusGraded:
				row.Status = RosterGraded
			default:
				for i, it := range b.asm.Items {
					if it.Type == question.TypeOpen && answerText(sub, i) != "" && !reviewed(sub, i) {
						row.OpenToReview++
					}
				}
				row.Status = RosterPending
				if row.OpenToReview > 0 {
					row.Status = RosterReview
				}
			}
		}
		rows = append(rows, row)
	}
	for _, st := range class.Students {
		if b.asm.VisibleTo(st.ID) {
			add(st.ID, st.Name)
		}
	}
	for id, sub := range bySt {
		add(id, sub.StudentName) // entregou e saiu da turma: continua na lista
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].StudentName < rows[j].StudentName })
	return rows, nil
}
