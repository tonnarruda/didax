package credits

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Tabela de pesos editável (SPEC-018 CR-21).

// weightsCacheTTL é por quanto tempo cada instância da API reaproveita a
// tabela lida. A instância que grava vê a versão nova na hora; as outras, em
// até este tempo. Toda cobrança grava a versão que de fato usou.
const weightsCacheTTL = 30 * time.Second

// maxWeightsNote limita o motivo da mudança.
const maxWeightsNote = 300

// weightsHistoryLimit é quantas versões o histórico devolve.
const weightsHistoryLimit = 50

// WithWeights liga a tabela de pesos gravada pelo backoffice. Sem ela vale a
// tabela do código.
func (s *Service) WithWeights(store ports.CreditWeightsStore) *Service {
	s.weights = store
	return s
}

// CurrentWeights devolve a tabela em vigor: a última gravada ou, sem nenhuma,
// a do código.
func (s *Service) CurrentWeights(ctx context.Context) (credits.WeightTable, error) {
	if s.weights == nil {
		return credits.DefaultTable(), nil
	}
	now := s.clock.Now()
	s.wmu.Lock()
	if s.wcache != nil && now.Sub(s.wloaded) < weightsCacheTTL && !now.Before(s.wloaded) {
		t := *s.wcache
		s.wmu.Unlock()
		return t, nil
	}
	s.wmu.Unlock()
	latest, err := s.weights.LatestCreditWeights(ctx)
	if err != nil {
		return credits.WeightTable{}, err
	}
	t := credits.DefaultTable()
	if latest != nil {
		t = *latest
		// Funcionalidade nova (criada depois da última gravação) herda o peso
		// do código: sem isso, a tabela gravada em produção antes dela faria
		// a cobrança falhar com "sem peso" (ex.: recuperacao, F2-07).
		merged := make(map[usage.Feature]int, len(t.Weights))
		for f, w := range t.Weights {
			merged[f] = w
		}
		for f, w := range credits.Weights() {
			if _, ok := merged[f]; !ok {
				merged[f] = w
			}
		}
		t.Weights = merged
	}
	s.wmu.Lock()
	s.wcache, s.wloaded = &t, now
	s.wmu.Unlock()
	return t, nil
}

// WeightHistory devolve as versões gravadas, a mais recente primeiro, e a
// tabela do código por último (a versão que valia antes da primeira gravação).
func (s *Service) WeightHistory(ctx context.Context) ([]credits.WeightTable, error) {
	out := []credits.WeightTable{}
	if s.weights != nil {
		list, err := s.weights.ListCreditWeights(ctx, weightsHistoryLimit)
		if err != nil {
			return nil, err
		}
		out = append(out, list...)
	}
	return append(out, credits.DefaultTable()), nil
}

// SaveWeightsInput é uma tabela nova vinda do backoffice.
type SaveWeightsInput struct {
	// BaseVersion é a versão que o operador viu ao editar. Se outra foi
	// gravada nesse meio-tempo, a gravação é recusada (409) em vez de
	// desfazer a mudança do colega sem ele saber.
	BaseVersion string
	Weights     map[usage.Feature]int
	Note        string
	OperatorID  string
}

// SaveWeights grava uma versão nova da tabela. Vale na hora nesta instância
// e em até weightsCacheTTL nas outras.
func (s *Service) SaveWeights(ctx context.Context, in SaveWeightsInput) (credits.WeightTable, error) {
	if s.weights == nil {
		return credits.WeightTable{}, lessonplan.Internal("tabela de pesos editável não configurada", nil)
	}
	note := strings.TrimSpace(in.Note)
	if note == "" {
		return credits.WeightTable{}, lessonplan.Invalid("informe o motivo da mudança de pesos",
			lessonplan.FieldError{Field: "note", Reason: "required"})
	}
	if len([]rune(note)) > maxWeightsNote {
		return credits.WeightTable{}, lessonplan.Invalid("motivo muito longo (máx. 300 caracteres)",
			lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	if err := credits.ValidateWeights(in.Weights); err != nil {
		return credits.WeightTable{}, err
	}
	// Lê a vigente sem cache: a trava de versão precisa do estado do banco.
	s.invalidateWeights()
	current, err := s.CurrentWeights(ctx)
	if err != nil {
		return credits.WeightTable{}, err
	}
	if strings.TrimSpace(in.BaseVersion) != current.Version {
		return credits.WeightTable{}, lessonplan.Conflict("a tabela de pesos mudou desde que você abriu a tela (agora está na versão " +
			current.Version + "): recarregue e confira antes de salvar")
	}
	if credits.SameWeights(in.Weights, current.Weights) {
		return credits.WeightTable{}, lessonplan.Invalid("nenhum peso mudou",
			lessonplan.FieldError{Field: "weights", Reason: "unchanged"})
	}
	history, err := s.weights.ListCreditWeights(ctx, 0)
	if err != nil {
		return credits.WeightTable{}, err
	}
	used := []string{credits.WeightsVersion}
	for _, t := range history {
		used = append(used, t.Version)
	}
	now := s.clock.Now()
	t := credits.WeightTable{
		Version: credits.NextVersion(now, used), Weights: copyWeights(in.Weights),
		At: now, OperatorID: in.OperatorID, Note: note,
	}
	if err := s.weights.InsertCreditWeights(ctx, t); err != nil {
		if errors.Is(err, ports.ErrCreditWeightsExists) {
			return credits.WeightTable{}, lessonplan.Conflict("outro operador acabou de salvar a tabela de pesos: recarregue e confira")
		}
		return credits.WeightTable{}, err
	}
	s.invalidateWeights()
	return t, nil
}

func (s *Service) invalidateWeights() {
	s.wmu.Lock()
	s.wcache = nil
	s.wmu.Unlock()
}

func copyWeights(in map[usage.Feature]int) map[usage.Feature]int {
	out := make(map[usage.Feature]int, len(in))
	for f, w := range in {
		out[f] = w
	}
	return out
}

// CodeWeightsOperator marca, no histórico, a versão gravada pela própria API a
// partir da tabela do código (revisão de dez/2026: cobrança por lote e bloco).
const CodeWeightsOperator = "sistema:revisao-2026-12"

// ApplyCodeWeights grava a tabela do código como versão nova da tabela de
// pesos, uma única vez: se a revisão já foi gravada (mesmo marcador) ou se a
// tabela em vigor já é igual à do código, não faz nada. Serve para a tabela
// do código passar a valer em produção, onde a versão gravada no backoffice
// tem precedência. Devolve a versão gravada, ou "".
func (s *Service) ApplyCodeWeights(ctx context.Context, note string) (string, error) {
	if s.weights == nil {
		return "", nil
	}
	history, err := s.weights.ListCreditWeights(ctx, 0)
	if err != nil {
		return "", err
	}
	used := []string{credits.WeightsVersion}
	for _, t := range history {
		if t.OperatorID == CodeWeightsOperator {
			return "", nil
		}
		used = append(used, t.Version)
	}
	s.invalidateWeights()
	current, err := s.CurrentWeights(ctx)
	if err != nil {
		return "", err
	}
	code := credits.Weights()
	if current.Default || credits.SameWeights(current.Weights, code) {
		return "", nil
	}
	now := s.clock.Now()
	t := credits.WeightTable{
		Version: credits.NextVersion(now, used), Weights: code,
		At: now, OperatorID: CodeWeightsOperator, Note: note,
	}
	if err := s.weights.InsertCreditWeights(ctx, t); err != nil {
		if errors.Is(err, ports.ErrCreditWeightsExists) {
			return "", nil
		}
		return "", err
	}
	s.invalidateWeights()
	return t.Version, nil
}
