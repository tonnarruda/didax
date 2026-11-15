package backoffice

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// AddUserInput é um usuário cadastrado pela tela, um de cada vez (BO-16).
type AddUserInput struct {
	Role     string
	Name     string
	Email    string
	Username string
	// Classes são IDs de turmas da escola (a tela escolhe da lista).
	Classes []string
}

// AddUser cadastra uma pessoa na escola e emite o convite (BO-16). Passa pelas
// mesmas regras da importação: é uma importação de uma linha.
func (s *Service) AddUser(ctx context.Context, schoolID string, in AddUserInput) (*UserResult, error) {
	// Turmas primeiro: o erro certo é "turma não encontrada", não um efeito colateral.
	var first string
	for i, id := range in.Classes {
		c, err := s.classes.FindClassByID(ctx, schoolID, id)
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				return nil, lessonplan.Invalid("turma não encontrada nesta escola", lessonplan.FieldError{Field: "class_ids", Reason: "invalid"})
			}
			return nil, err
		}
		if i == 0 {
			first = c.Name
		}
	}
	// Aluno sem e-mail nem usuário ganha usuário gerado pelo nome + turma.
	if strings.TrimSpace(in.Email) == "" && strings.TrimSpace(in.Username) == "" && first != "" {
		in.Username = GenerateUsername(in.Name, first)
	}
	rep, err := s.Import(ctx, ImportInput{
		SchoolID:    schoolID,
		Users:       []UserRow{{Line: 1, Role: in.Role, Name: in.Name, Email: in.Email, Username: in.Username, ClassIDs: in.Classes}},
		auditAction: operator.ActionUserAdd,
	})
	if err != nil {
		return nil, err
	}
	if rep.HasErrors() {
		msgs := make([]string, 0, len(rep.Errors))
		for _, e := range rep.Errors {
			msgs = append(msgs, e.Message)
		}
		return nil, lessonplan.Invalid(strings.Join(msgs, "; "))
	}
	u := rep.Users[0]
	if u.Outcome != OutcomeCreated {
		return nil, lessonplan.Conflict("esta pessoa já está cadastrada na escola: gere um convite pela lista de usuários")
	}
	return &u, nil
}
