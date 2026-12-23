// Package correctionpacks cobra a correção do Letramento do pacote de
// correções da escola (DIDAX-COM-002). O professor nunca vê saldo: sem
// pacote válido, a correção espera e a coordenação é avisada.
package correctionpacks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service é o caso de uso dos pacotes de correções.
type Service struct {
	store ports.CorrectionPackStore
	clock sys.Clock
	ids   sys.IDGen
}

// New monta o serviço.
func New(store ports.CorrectionPackStore, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{store: store, clock: clock, ids: ids}
}

// Charge consome uma correção da parte (produção textual ou Redação ENEM)
// do pacote válido que cobre a parte e vence primeiro. A mesma chave nunca
// consome duas vezes. Sem saldo devolve LiteracyNoCorrections.
func (s *Service) Charge(ctx context.Context, tenantID, userID, key string, part school.Module) error {
	if strings.TrimSpace(tenantID) == "" || strings.TrimSpace(key) == "" {
		return lessonplan.Internal("consumo de correção sem escola ou chave", nil)
	}
	if _, err := s.store.FindCorrectionUse(ctx, tenantID, key); err == nil {
		return nil
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return err
	}
	packs, err := s.store.ListCorrectionPacks(ctx, tenantID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	for _, p := range correctionpack.ConsumeOrder(correctionpack.ForPart(packs, part), now) {
		ok, err := s.store.ConsumeCorrectionPack(ctx, tenantID, p.ID, now)
		if err != nil {
			return err
		}
		if !ok {
			continue // outro consumo levou a última correção deste pacote
		}
		err = s.store.InsertCorrectionUse(ctx, correctionpack.Use{Key: key, TenantID: tenantID, PackID: p.ID, UserID: userID, At: now})
		if err == nil {
			return nil
		}
		// Desfaz: a mesma chave entrou em paralelo, ou a gravação falhou.
		_ = s.store.ReturnCorrectionPack(context.WithoutCancel(ctx), tenantID, p.ID)
		if errors.Is(err, ports.ErrCorrectionUseExists) {
			return nil
		}
		return err
	}
	return lessonplan.LiteracyNoCorrections()
}

// Refund devolve a correção da chave (a IA não entregou). Repetir não devolve em dobro.
func (s *Service) Refund(ctx context.Context, tenantID, key string) error {
	u, err := s.store.FindCorrectionUse(ctx, tenantID, key)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil
		}
		return err
	}
	ok, err := s.store.MarkCorrectionUseRefunded(ctx, tenantID, key)
	if err != nil || !ok {
		return err
	}
	return s.store.ReturnCorrectionPack(ctx, tenantID, u.PackID)
}

// Balance é o saldo da escola agora.
func (s *Service) Balance(ctx context.Context, tenantID string) (correctionpack.Balance, error) {
	packs, err := s.store.ListCorrectionPacks(ctx, tenantID)
	if err != nil {
		return correctionpack.Balance{}, err
	}
	return correctionpack.Summarize(packs, s.clock.Now()), nil
}

// Grant lança um pacote do catálogo na escola.
func (s *Service) Grant(ctx context.Context, tenantID string, offer correctionpack.Offer, note, by string) (correctionpack.Pack, error) {
	p, err := correctionpack.NewPack(s.ids.NewID("lpk"), tenantID, offer, note, by, s.clock.Now())
	if err != nil {
		return p, err
	}
	return p, s.store.InsertCorrectionPack(ctx, p)
}

// Uses conta as correções consumidas (sem as devolvidas) em [from, to), por
// escola; tenantID vazio conta todas.
func (s *Service) Uses(ctx context.Context, tenantID string, from, to time.Time) (map[string]int, error) {
	return s.store.CountCorrectionUses(ctx, tenantID, from, to)
}

// BalanceFor é o saldo da parte agora: só os pacotes que a cobrem.
func (s *Service) BalanceFor(ctx context.Context, tenantID string, part school.Module) (correctionpack.Balance, error) {
	packs, err := s.store.ListCorrectionPacks(ctx, tenantID)
	if err != nil {
		return correctionpack.Balance{}, err
	}
	return correctionpack.Summarize(correctionpack.ForPart(packs, part), s.clock.Now()), nil
}

// Available diz se a escola tem ao menos uma correção válida da parte agora.
func (s *Service) Available(ctx context.Context, tenantID string, part school.Module) (bool, error) {
	b, err := s.BalanceFor(ctx, tenantID, part)
	return b.Remaining > 0, err
}

// GrantContract lança a franquia mensal de um contrato (2026-12-23): um
// pacote por mês da vigência, cada um valendo do início do seu mês até o
// fim do contrato (until, exclusivo), para o que sobra acumular.
func (s *Service) GrantContract(ctx context.Context, tenantID, contractID, name string, monthly int, priceCents int64,
	scope []school.Module, months []time.Time, until time.Time, by string) (int, error) {
	now := s.clock.Now()
	n := 0
	for _, m := range months {
		p := correctionpack.Pack{ID: s.ids.NewID("lpk"), TenantID: tenantID, ContractID: contractID,
			Name: fmt.Sprintf("Franquia %s · %s", name, m.Format("01/2006")), Corrections: monthly,
			PriceCents: int64(monthly) * priceCents, Scope: append([]school.Module(nil), scope...),
			StartsAt: m, ExpiresAt: until, Note: "franquia mensal do contrato", CreatedBy: by, CreatedAt: now}
		if err := s.store.InsertCorrectionPack(ctx, p); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// CutContract faz os pacotes do contrato vencerem em at.
func (s *Service) CutContract(ctx context.Context, tenantID, contractID string, at time.Time) (int, error) {
	return s.store.CutContractPacks(ctx, tenantID, contractID, at)
}

// GrantExtra lança correções extras numa escola (2026-12-23): quantidade,
// preço e escopo digitados pela operação, sem catálogo.
func (s *Service) GrantExtra(ctx context.Context, p correctionpack.Pack) (correctionpack.Pack, error) {
	p.ID, p.CreatedAt = s.ids.NewID("lpk"), s.clock.Now()
	if p.StartsAt.IsZero() {
		p.StartsAt = p.CreatedAt
	}
	return p, s.store.InsertCorrectionPack(ctx, p)
}
