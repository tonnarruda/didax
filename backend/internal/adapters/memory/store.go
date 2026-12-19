// Package memory guarda escolas, contas e sessões com índice por chave.
package memory

import (
	"context"
	"errors"
	"sort"
	"sync"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// ErrNotFound é o registro inexistente.
var ErrNotFound = errors.New("não encontrado")

// Store é o repositório em memória. Leituras concorrentes não se bloqueiam.
type Store struct {
	mu          sync.RWMutex
	schools     map[string]school.School
	schoolBySlug map[string]string
	users       map[string]identity.User
	userByTenantEmail map[string]string
	operators   map[string]identity.Operator
	operatorByEmail map[string]string
	sessions    map[string]auth.Session
}

// New cria um repositório vazio.
func New() *Store {
	return &Store{
		schools:           map[string]school.School{},
		schoolBySlug:      map[string]string{},
		users:             map[string]identity.User{},
		userByTenantEmail: map[string]string{},
		operators:         map[string]identity.Operator{},
		operatorByEmail:   map[string]string{},
		sessions:          map[string]auth.Session{},
	}
}

// InsertSchool grava a escola e o índice do slug.
func (s *Store) InsertSchool(_ context.Context, value school.School) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.schools[value.ID] = value
	s.schoolBySlug[value.Slug] = value.ID
	return nil
}

// FindSchoolBySlug busca a escola pelo slug em tempo constante.
func (s *Store) FindSchoolBySlug(_ context.Context, slug string) (school.School, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.schoolBySlug[slug]
	if !ok {
		return school.School{}, ErrNotFound
	}
	return s.schools[id], nil
}

// FindSchoolByID busca a escola pelo id.
func (s *Store) FindSchoolByID(_ context.Context, id string) (school.School, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.schools[id]
	if !ok {
		return school.School{}, ErrNotFound
	}
	return value, nil
}

// ListSchools lista as escolas em ordem de nome.
func (s *Store) ListSchools(_ context.Context) ([]school.School, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]school.School, 0, len(s.schools))
	for _, value := range s.schools {
		out = append(out, value)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// InsertUser grava o usuário e o índice tenant+e-mail.
func (s *Store) InsertUser(_ context.Context, value identity.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[value.ID] = value
	s.userByTenantEmail[userKey(value.TenantID, value.Email)] = value.ID
	return nil
}

// FindUserByID busca o usuário pelo id.
func (s *Store) FindUserByID(_ context.Context, id string) (identity.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.users[id]
	if !ok {
		return identity.User{}, ErrNotFound
	}
	return value, nil
}

// FindUserByTenantEmail busca o usuário da escola pelo e-mail.
func (s *Store) FindUserByTenantEmail(_ context.Context, tenantID, email string) (identity.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.userByTenantEmail[userKey(tenantID, email)]
	if !ok {
		return identity.User{}, ErrNotFound
	}
	return s.users[id], nil
}

// InsertOperator grava o operador e o índice do e-mail.
func (s *Store) InsertOperator(_ context.Context, value identity.Operator) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.operators[value.ID] = value
	s.operatorByEmail[value.Email] = value.ID
	return nil
}

// FindOperatorByID busca o operador pelo id.
func (s *Store) FindOperatorByID(_ context.Context, id string) (identity.Operator, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.operators[id]
	if !ok {
		return identity.Operator{}, ErrNotFound
	}
	return value, nil
}

// FindOperatorByEmail busca o operador pelo e-mail.
func (s *Store) FindOperatorByEmail(_ context.Context, email string) (identity.Operator, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.operatorByEmail[email]
	if !ok {
		return identity.Operator{}, ErrNotFound
	}
	return s.operators[id], nil
}

// InsertSession grava a sessão.
func (s *Store) InsertSession(_ context.Context, value auth.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[value.Token] = value
	return nil
}

// FindSession busca a sessão pelo token.
func (s *Store) FindSession(_ context.Context, token string) (auth.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.sessions[token]
	if !ok {
		return auth.Session{}, ErrNotFound
	}
	return value, nil
}

// UpdateSession substitui a sessão.
func (s *Store) UpdateSession(_ context.Context, value auth.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[value.Token]; !ok {
		return ErrNotFound
	}
	s.sessions[value.Token] = value
	return nil
}

// DeleteSession encerra a sessão.
func (s *Store) DeleteSession(_ context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
	return nil
}

func userKey(tenantID, email string) string {
	return tenantID + "\x00" + email
}
