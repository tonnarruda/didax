package backoffice

import (
	"context"
	"fmt"
	"strings"

	appletramento "github.com/tonnarruda/didax/backend/internal/app/letramento"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Letramento por professor no backoffice: o limite do contrato (só a equipe
// Didax muda) e a escolha dos professores, que a escola também faz.

func (s *Service) letramentoReady() error {
	if s.letramento == nil {
		return lessonplan.Internal("letramento indisponível", nil)
	}
	return nil
}

// SchoolLetramento é o quadro do Letramento de uma escola.
func (s *Service) SchoolLetramento(ctx context.Context, schoolID string) (*appletramento.View, error) {
	if err := s.letramentoReady(); err != nil {
		return nil, err
	}
	return s.letramento.View(ctx, schoolID)
}

func fluencyLimitLabel(n int) string {
	if n == 0 {
		return "todos os professores"
	}
	return fmt.Sprintf("%d professores", n)
}

// SetSchoolFluencyLimit troca quantos professores têm o Letramento, com
// auditoria. Baixar abaixo dos escolhidos não tira o acesso de ninguém.
func (s *Service) SetSchoolFluencyLimit(ctx context.Context, schoolID string, limit int) (*appletramento.View, error) {
	if err := s.letramentoReady(); err != nil {
		return nil, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	before := sc.FluencyLimit
	if err := sc.SetFluencyLimit(limit); err != nil {
		return nil, err
	}
	if before != limit {
		sc.UpdatedAt = s.clock.Now()
		if err := s.schools.UpdateSchool(ctx, sc); err != nil {
			return nil, err
		}
		detail := fmt.Sprintf("Letramento: %s → %s", fluencyLimitLabel(before), fluencyLimitLabel(limit))
		if err := s.record(ctx, operator.ActionFluencyLimit, sc.ID, sc.ID, detail); err != nil {
			return nil, err
		}
	}
	return s.letramento.View(ctx, schoolID)
}

// SetSchoolLetramentoTeachers escolhe os professores pela equipe Didax.
func (s *Service) SetSchoolLetramentoTeachers(ctx context.Context, schoolID string, ids []string) (*appletramento.View, error) {
	if err := s.letramentoReady(); err != nil {
		return nil, err
	}
	v, before, after, err := s.letramento.SetTeachers(ctx, schoolID, ids)
	if err != nil {
		return nil, err
	}
	if strings.Join(before, "|") != strings.Join(after, "|") {
		detail := "professores com Letramento: " + strings.Join(after, ", ")
		if len(after) == 0 {
			detail = "professores com Letramento: nenhum"
		}
		if err := s.record(ctx, operator.ActionFluencyTeachers, schoolID, schoolID, detail); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// SetSchoolLiteracyWriting liga ou desliga a feature flag do Letramento
// da escola (SPEC-023 D-07), com auditoria. Ligar exige o Letramento
// contratado (school.SetLiteracyWriting).
func (s *Service) SetSchoolLiteracyWriting(ctx context.Context, schoolID string, on bool) (*appletramento.View, error) {
	if err := s.letramentoReady(); err != nil {
		return nil, err
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	before := sc.LiteracyWriting
	if err := sc.SetLiteracyWriting(on); err != nil {
		return nil, err
	}
	if before != on {
		sc.UpdatedAt = s.clock.Now()
		if err := s.schools.UpdateSchool(ctx, sc); err != nil {
			return nil, err
		}
		detail := "Letramento: desligado"
		if on {
			detail = "Letramento: liberado"
		}
		if err := s.record(ctx, operator.ActionLiteracyWriting, sc.ID, sc.ID, detail); err != nil {
			return nil, err
		}
	}
	return s.letramento.View(ctx, schoolID)
}

// LiteracyAgreement é a concordância entre a correção da IA e a publicada
// pelos professores da escola (SPEC-023 OB-03).
func (s *Service) LiteracyAgreement(ctx context.Context, schoolID string) (literacy.AgreementStats, error) {
	if s.litResults == nil {
		return literacy.AgreementStats{}, lessonplan.Internal("correções do Letramento indisponíveis", nil)
	}
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return literacy.AgreementStats{}, err
	}
	list, err := s.litResults.ListLiteracyResults(ctx, schoolID, ports.ResultFilter{Status: literacy.ReviewPublished})
	if err != nil {
		return literacy.AgreementStats{}, err
	}
	return literacy.Agreement(list), nil
}
