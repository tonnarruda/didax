package literacy

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// ListReadingTexts é a biblioteca de leitura (FL-01).
func (s *Service) ListReadingTexts(ctx context.Context, actor lessonplan.Actor, f ports.ReadingTextFilter) ([]*lit.ReadingText, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.reading.ListReadingTexts(ctx, actor.TenantID, f)
}

// UsedReadingTexts diz quais textos já têm avaliação: o conteúdo deles não muda.
func (s *Service) UsedReadingTexts(ctx context.Context, actor lessonplan.Actor) (map[string]bool, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.reading.UsedReadingTexts(ctx, actor.TenantID)
}

// CreateReadingText cria um texto da escola.
func (s *Service) CreateReadingText(ctx context.Context, actor lessonplan.Actor, in lit.ReadingTextInput) (*lit.ReadingText, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := lit.NewReadingText(s.ids.NewID("rtx"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	return t, s.reading.InsertReadingText(ctx, t)
}

// CanChangeReadingText: quem cadastrou ou a administração. O do DIDAX, ninguém.
func CanChangeReadingText(actor lessonplan.Actor, t *lit.ReadingText) bool {
	if t.Global() {
		return false
	}
	switch access.ScopeFor(actor, access.Literacy, access.Manage) {
	case access.Tenant:
		return true
	case access.Own:
		return t.CreatedBy == actor.UserID
	}
	return false
}

func (s *Service) changeReadingText(ctx context.Context, actor lessonplan.Actor, id string, change func(*lit.ReadingText) error) (*lit.ReadingText, error) {
	if err := s.readingReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	t, err := s.reading.FindReadingText(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if !CanChangeReadingText(actor, t) {
		return nil, lessonplan.Forbidden("só quem cadastrou o texto ou a administração pode alterá-lo")
	}
	if err := change(t); err != nil {
		return nil, err
	}
	return t, s.reading.UpdateReadingText(ctx, t)
}

// UpdateReadingText edita um texto da escola.
func (s *Service) UpdateReadingText(ctx context.Context, actor lessonplan.Actor, id string, in lit.ReadingTextInput) (*lit.ReadingText, error) {
	return s.changeReadingText(ctx, actor, id, func(t *lit.ReadingText) error {
		used, err := s.reading.UsedReadingTexts(ctx, actor.TenantID)
		if err != nil {
			return err
		}
		in.SkillCodes = t.SkillCodes // a tela não edita as habilidades
		return t.Update(in, used[t.ID])
	})
}

// ArchiveReadingText tira o texto das próximas avaliações.
func (s *Service) ArchiveReadingText(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingText, error) {
	return s.changeReadingText(ctx, actor, id, func(t *lit.ReadingText) error { t.Archive(s.clock.Now()); return nil })
}

// RestoreReadingText devolve o texto à biblioteca.
func (s *Service) RestoreReadingText(ctx context.Context, actor lessonplan.Actor, id string) (*lit.ReadingText, error) {
	return s.changeReadingText(ctx, actor, id, func(t *lit.ReadingText) error { t.Restore(); return nil })
}
