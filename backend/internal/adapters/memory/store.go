// Package memory guarda escolas, contas e sessões com índice por chave.
package memory

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/history"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/domain/notice"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// ErrNotFound é o registro inexistente.
var ErrNotFound = errors.New("não encontrado")

// Store é o repositório em memória. Leituras concorrentes não se bloqueiam.
type Store struct {
	mu                   sync.RWMutex
	schools              map[string]school.School
	schoolBySlug         map[string]string
	users                map[string]identity.User
	userByTenantEmail    map[string]string
	userByTenantUsername map[string]string
	operators            map[string]identity.Operator
	operatorByEmail      map[string]string
	sessions             map[string]auth.Session
	invites              map[string]identity.Invite
	classes              map[string]classroom.Class
	students             map[string]student.Student
	enrollments          map[string]student.Enrollment
	terms                map[string]term.Term
	attendance           map[string]attendance.Session
	closures             map[string]gradebook.Closure
	observations         map[string]observation.Observation
	coordScope           map[string][]string
	notices              map[string]notice.Notice
	searchDocs           map[string]search.Doc
	plans                map[string]lessonplan.Plan
	planVersions         map[string]lessonplan.Version
	lessons              map[string]lessonplan.Lesson
	questions            map[string]question.Question
	assessments          map[string]assessment.Assessment
	attempts             map[string]assessment.Attempt
	sheets               map[string]assessment.Sheet
	corrections          map[string]correction.Correction
	scanBatches          map[string]scan.Batch
	scanPages            map[string]scan.Page
	materials            map[string]material.Material
	events               map[string]calevent.Event
	history              map[string]history.Entry
	interventions        map[string]intervention.Intervention
	litRubrics           map[string]literacy.Rubric
	litPrompts           map[string]literacy.Prompt
	litActivities        map[string]literacy.Activity
	litSubs              map[string]literacy.Submission
	litTexts             map[string]literacy.ReadingText
	litReadings          map[string]literacy.ReadingActivity
	litAttempts          map[string]literacy.ReadingAttempt
	litEnem              map[string]literacy.EnemTopic
	litInterventions     map[string]literacy.Intervention
	quizzes              map[string]quiz.Quiz
	quizSessions         map[string]quiz.Session
	guardianLinks        map[string]guardian.Link
}

// New cria um repositório vazio.
func New() *Store {
	return &Store{
		schools:              map[string]school.School{},
		schoolBySlug:         map[string]string{},
		users:                map[string]identity.User{},
		userByTenantEmail:    map[string]string{},
		userByTenantUsername: map[string]string{},
		operators:            map[string]identity.Operator{},
		operatorByEmail:      map[string]string{},
		sessions:             map[string]auth.Session{},
		invites:              map[string]identity.Invite{},
		classes:              map[string]classroom.Class{},
		students:             map[string]student.Student{},
		enrollments:          map[string]student.Enrollment{},
		terms:                map[string]term.Term{},
		attendance:           map[string]attendance.Session{},
		closures:             map[string]gradebook.Closure{},
		observations:         map[string]observation.Observation{},
		coordScope:           map[string][]string{},
		notices:              map[string]notice.Notice{},
		searchDocs:           map[string]search.Doc{},
		plans:                map[string]lessonplan.Plan{},
		planVersions:         map[string]lessonplan.Version{},
		lessons:              map[string]lessonplan.Lesson{},
		questions:            map[string]question.Question{},
		assessments:          map[string]assessment.Assessment{},
		attempts:             map[string]assessment.Attempt{},
		sheets:               map[string]assessment.Sheet{},
		corrections:          map[string]correction.Correction{},
		scanBatches:          map[string]scan.Batch{},
		scanPages:            map[string]scan.Page{},
		materials:            map[string]material.Material{},
		events:               map[string]calevent.Event{},
		history:              map[string]history.Entry{},
		interventions:        map[string]intervention.Intervention{},
		litRubrics:           map[string]literacy.Rubric{},
		litPrompts:           map[string]literacy.Prompt{},
		litActivities:        map[string]literacy.Activity{},
		litSubs:              map[string]literacy.Submission{},
		litTexts:             map[string]literacy.ReadingText{},
		litReadings:          map[string]literacy.ReadingActivity{},
		litAttempts:          map[string]literacy.ReadingAttempt{},
		litEnem:              map[string]literacy.EnemTopic{},
		litInterventions:     map[string]literacy.Intervention{},
		quizzes:              map[string]quiz.Quiz{},
		quizSessions:         map[string]quiz.Session{},
		guardianLinks:        map[string]guardian.Link{},
	}
}

// InsertSchool grava a escola e o índice do slug.
func (s *Store) InsertSchool(_ context.Context, value school.School) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !sys.ValidID(value.ID) {
		return errors.New("id da escola deve ser UUID")
	}
	value.Slug = school.NormalizeSlug(value.Slug)
	if _, exists := s.schoolBySlug[value.Slug]; exists {
		return errors.New("slug duplicado")
	}
	s.schools[value.ID] = value
	s.schoolBySlug[value.Slug] = value.ID
	return nil
}

// FindSchoolBySlug busca a escola pelo slug em tempo constante.
func (s *Store) FindSchoolBySlug(_ context.Context, slug string) (school.School, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.schoolBySlug[school.NormalizeSlug(slug)]
	if !ok {
		return school.School{}, ErrNotFound
	}
	return s.schools[id], nil
}

// UpdateSchool substitui a escola e o índice do slug.
func (s *Store) UpdateSchool(_ context.Context, value school.School) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.schools[value.ID]
	if !ok {
		return ErrNotFound
	}
	value.Slug = school.NormalizeSlug(value.Slug)
	if current.Slug != value.Slug {
		if _, exists := s.schoolBySlug[value.Slug]; exists {
			return errors.New("slug duplicado")
		}
		delete(s.schoolBySlug, current.Slug)
		s.schoolBySlug[value.Slug] = value.ID
	}
	s.schools[value.ID] = value
	return nil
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
	if !sys.ValidID(value.ID) || !sys.ValidID(value.TenantID) {
		return errors.New("id do usuário deve ser UUID")
	}
	value.Email = identity.NormalizeEmail(value.Email)
	value.Username = identity.NormalizeUsername(value.Username)
	if value.Email != "" {
		if _, exists := s.userByTenantEmail[userKey(value.TenantID, value.Email)]; exists {
			return errors.New("e-mail duplicado na escola")
		}
	}
	if value.Username != "" {
		if _, exists := s.userByTenantUsername[userKey(value.TenantID, value.Username)]; exists {
			return errors.New("usuário duplicado na escola")
		}
	}
	s.users[value.ID] = value
	if value.Email != "" {
		s.userByTenantEmail[userKey(value.TenantID, value.Email)] = value.ID
	}
	if value.Username != "" {
		s.userByTenantUsername[userKey(value.TenantID, value.Username)] = value.ID
	}
	return nil
}

// UpdateUser substitui o usuário e os índices de login.
func (s *Store) UpdateUser(_ context.Context, value identity.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.users[value.ID]
	if !ok {
		return ErrNotFound
	}
	value.Email = identity.NormalizeEmail(value.Email)
	value.Username = identity.NormalizeUsername(value.Username)
	if current.Email != "" {
		delete(s.userByTenantEmail, userKey(current.TenantID, current.Email))
	}
	if current.Username != "" {
		delete(s.userByTenantUsername, userKey(current.TenantID, current.Username))
	}
	if value.Email != "" {
		if other, exists := s.userByTenantEmail[userKey(value.TenantID, value.Email)]; exists && other != value.ID {
			return errors.New("e-mail duplicado na escola")
		}
		s.userByTenantEmail[userKey(value.TenantID, value.Email)] = value.ID
	}
	if value.Username != "" {
		if other, exists := s.userByTenantUsername[userKey(value.TenantID, value.Username)]; exists && other != value.ID {
			return errors.New("usuário duplicado na escola")
		}
		s.userByTenantUsername[userKey(value.TenantID, value.Username)] = value.ID
	}
	s.users[value.ID] = value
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

// FindUserInTenant busca o usuário só dentro da escola.
func (s *Store) FindUserInTenant(_ context.Context, tenantID, id string) (identity.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.users[id]
	if !ok || value.TenantID != tenantID {
		return identity.User{}, ErrNotFound
	}
	return value, nil
}

// FindUserByTenantEmail busca o usuário da escola pelo e-mail.
func (s *Store) FindUserByTenantEmail(_ context.Context, tenantID, email string) (identity.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.userByTenantEmail[userKey(tenantID, normalizeEmail(email))]
	if !ok {
		return identity.User{}, ErrNotFound
	}
	return s.users[id], nil
}

// FindUserByTenantLogin busca por e-mail ou usuário dentro da escola.
func (s *Store) FindUserByTenantLogin(_ context.Context, tenantID, login string) (identity.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var id string
	var ok bool
	if identity.IsEmailLogin(login) {
		id, ok = s.userByTenantEmail[userKey(tenantID, identity.NormalizeEmail(login))]
	} else {
		id, ok = s.userByTenantUsername[userKey(tenantID, identity.NormalizeUsername(login))]
	}
	if !ok {
		return identity.User{}, ErrNotFound
	}
	return s.users[id], nil
}

// InsertOperator grava o operador e o índice do e-mail.
func (s *Store) InsertOperator(_ context.Context, value identity.Operator) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !sys.ValidID(value.ID) {
		return errors.New("id do operador deve ser UUID")
	}
	value.Email = normalizeEmail(value.Email)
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
	id, ok := s.operatorByEmail[normalizeEmail(email)]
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

// DeleteSessionsByUser encerra as sessões da pessoa.
func (s *Store) DeleteSessionsByUser(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, sess := range s.sessions {
		if sess.UserID == userID {
			delete(s.sessions, token)
		}
	}
	return nil
}

// InsertInvite grava o convite pelo hash do token.
func (s *Store) InsertInvite(_ context.Context, value identity.Invite) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if value.TokenHash == "" {
		return errors.New("hash do convite obrigatório")
	}
	s.invites[value.TokenHash] = value
	return nil
}

// FindInviteByHash busca o convite pelo hash.
func (s *Store) FindInviteByHash(_ context.Context, tokenHash string) (identity.Invite, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.invites[tokenHash]
	if !ok {
		return identity.Invite{}, ErrNotFound
	}
	return value, nil
}

// UpdateInvite substitui o convite.
func (s *Store) UpdateInvite(_ context.Context, value identity.Invite) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.invites[value.TokenHash]; !ok {
		return ErrNotFound
	}
	s.invites[value.TokenHash] = value
	return nil
}

// RevokeUserInvites invalida convites ainda abertos da pessoa.
func (s *Store) RevokeUserInvites(_ context.Context, userID string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for hash, inv := range s.invites {
		if inv.UserID == userID && inv.UsedAt == nil && inv.RevokedAt == nil {
			stamp := at
			inv.RevokedAt = &stamp
			s.invites[hash] = inv
		}
	}
	return nil
}

func userKey(tenantID, email string) string {
	return tenantID + "\x00" + email
}

func normalizeEmail(email string) string {
	return identity.NormalizeEmail(email)
}
