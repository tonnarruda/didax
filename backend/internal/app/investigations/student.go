package investigations

import (
	"context"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Activity é o que o aluno recebe: "Atividade para você". Não tem gabarito,
// acerto, habilidade, dificuldade nem conclusão, e o tipo não tem campo para
// isso de propósito.
type Activity struct {
	ID        string    `json:"id"`
	Subject   string    `json:"subject"`
	Teacher   string    `json:"teacher"`
	Status    string    `json:"status"`
	Answered  int       `json:"answered"`
	Max       int       `json:"max"`
	CreatedAt time.Time `json:"created_at"`
	// Question é a questão da vez; nula quando acabou e na lista.
	Question *ActivityQuestion `json:"question,omitempty"`
}

// ActivityQuestion é a questão da vez.
type ActivityQuestion struct {
	ID      string   `json:"id"`
	Number  int      `json:"number"`
	Prompt  string   `json:"prompt"`
	Choices []string `json:"choices"`
}

func toActivity(x *investigation.Investigation, withQuestion bool) Activity {
	a := Activity{ID: x.ID, Subject: x.Subject, Teacher: x.StartedByName, Status: string(x.Status), Answered: len(x.Answers),
		Max: investigation.MaxQuestions, CreatedAt: x.CreatedAt}
	if q := x.Next(); withQuestion && q != nil {
		a.Question = &ActivityQuestion{ID: q.ID, Number: len(x.Answers) + 1, Prompt: q.Prompt, Choices: append([]string{}, q.Choices...)}
	}
	return a
}

func onlyStudent(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !lessonplan.IsStudent(actor) {
		return lessonplan.Forbidden("esta tela é do aluno")
	}
	return nil
}

// MyActivities lista as atividades do aluno que pede.
func (s *Service) MyActivities(ctx context.Context, actor lessonplan.Actor) ([]Activity, error) {
	if err := onlyStudent(actor); err != nil {
		return nil, err
	}
	list, err := s.repo.ListInvestigations(ctx, actor.TenantID, ports.InvestigationFilter{StudentID: actor.UserID})
	if err != nil {
		return nil, err
	}
	out := []Activity{}
	for _, x := range list {
		out = append(out, toActivity(x, false))
	}
	return out, nil
}

// MyActivity devolve a atividade com a questão da vez.
func (s *Service) MyActivity(ctx context.Context, actor lessonplan.Actor, id string) (*Activity, error) {
	x, err := s.mine(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	a := toActivity(x, true)
	return &a, nil
}

func (s *Service) mine(ctx context.Context, actor lessonplan.Actor, id string) (*investigation.Investigation, error) {
	if err := onlyStudent(actor); err != nil {
		return nil, err
	}
	x, err := s.repo.FindInvestigation(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if x.StudentID != actor.UserID {
		return nil, lessonplan.NotFound("atividade não encontrada")
	}
	return x, nil
}

// Respond grava a resposta da questão da vez e devolve a próxima. Mandar de
// novo a mesma questão não muda nada: vale a primeira resposta.
func (s *Service) Respond(ctx context.Context, actor lessonplan.Actor, id, questionID string, choice int) (*Activity, error) {
	x, err := s.change(ctx, func() (*investigation.Investigation, error) { return s.mine(ctx, actor, id) },
		func(x *investigation.Investigation, now time.Time) (bool, error) {
			return x.Respond(strings.TrimSpace(questionID), choice, now)
		})
	if err != nil {
		return nil, err
	}
	a := toActivity(x, true)
	return &a, nil
}
