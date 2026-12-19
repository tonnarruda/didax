// Package settings contém as preferências pessoais do usuário.
package settings

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const defaultLocale = "pt-BR"

var localePattern = regexp.MustCompile(`^[a-z]{2}-[A-Z]{2}$`)

// Settings representa as preferências de um usuário em um tenant.
type Settings struct {
	UserID   string
	TenantID string
	// DisplayName é o nome que o usuário escolheu para aparecer no app. Vazio
	// quer dizer "o nome cadastrado no backoffice": não guardamos cópia dele,
	// para que uma correção no cadastro chegue ao app.
	DisplayName  string
	Locale       string
	QuickActions []string
	NotifyEvents bool
	NotifyGrades bool
	UpdatedAt    time.Time
}

// Patch contém os campos alteráveis das preferências.
type Patch struct {
	DisplayName  *string
	Locale       *string
	QuickActions *[]string
	NotifyEvents *bool
	NotifyGrades *bool
}

// New cria preferências com os valores padrão.
func New(userID, tenantID, displayName string, now time.Time) *Settings {
	return &Settings{
		UserID: userID, TenantID: tenantID, DisplayName: strings.TrimSpace(displayName),
		Locale: defaultLocale, QuickActions: []string{}, NotifyEvents: true,
		NotifyGrades: true, UpdatedAt: now,
	}
}

// Apply valida e aplica uma atualização parcial.
func (s *Settings) Apply(p Patch, now time.Time) error {
	displayName := s.DisplayName
	locale := s.Locale
	actions := append([]string(nil), s.QuickActions...)
	if p.DisplayName != nil {
		displayName = strings.TrimSpace(*p.DisplayName)
	}
	if p.Locale != nil {
		locale = strings.TrimSpace(*p.Locale)
	}
	if p.QuickActions != nil {
		actions = make([]string, len(*p.QuickActions))
		seen := map[string]bool{}
		for i, action := range *p.QuickActions {
			action = strings.TrimSpace(action)
			if action == "" || seen[action] {
				return lessonplan.Invalid("ações rápidas inválidas",
					lessonplan.FieldError{Field: "quick_actions", Reason: "invalid"})
			}
			seen[action] = true
			actions[i] = action
		}
	}
	// Só o nome enviado é validado: o guardado vazio é o padrão (o cadastro).
	if p.DisplayName != nil && (displayName == "" || utf8.RuneCountInString(displayName) > 120) {
		return lessonplan.Invalid("nome de exibição inválido",
			lessonplan.FieldError{Field: "display_name", Reason: "invalid"})
	}
	if !localePattern.MatchString(locale) {
		return lessonplan.Invalid("locale inválido",
			lessonplan.FieldError{Field: "locale", Reason: "invalid"})
	}
	s.DisplayName, s.Locale, s.QuickActions = displayName, locale, actions
	if p.NotifyEvents != nil {
		s.NotifyEvents = *p.NotifyEvents
	}
	if p.NotifyGrades != nil {
		s.NotifyGrades = *p.NotifyGrades
	}
	s.UpdatedAt = now
	return nil
}
