package live

import (
	"context"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domain "github.com/tonnarruda/didax/backend/internal/domain/live"
)

// snapshotTTL é quanto um retrato da partida serve aos streams. Quando a
// etapa muda, os streams de todos os celulares acordam juntos; com o retrato
// compartilhado, 200 streams fazem uma leitura, não 200. Toda escrita do
// serviço invalida o retrato, então quem escreveu nunca lê o antigo.
const snapshotTTL = 300 * time.Millisecond

// Snapshot é a partida, os jogadores e as respostas da pergunta em curso.
type Snapshot struct {
	Session *domain.Session
	Players []*domain.Player
	Answers []domain.Answer
	at      time.Time
}

type snapshotCache struct {
	mu    sync.Mutex
	items map[string]*Snapshot
	// flight junta leituras simultâneas da mesma partida numa só.
	flight map[string]*sync.WaitGroup
	// gen cresce a cada escrita: a leitura que começou antes dela não é
	// guardada, senão os streams acordados pela escrita leriam o retrato velho.
	gen map[string]uint64
}

func newSnapshotCache() *snapshotCache {
	return &snapshotCache{items: map[string]*Snapshot{}, flight: map[string]*sync.WaitGroup{}, gen: map[string]uint64{}}
}

func (s *Service) invalidate(sessionID string) {
	s.snaps.mu.Lock()
	delete(s.snaps.items, sessionID)
	s.snaps.gen[sessionID]++
	s.snaps.mu.Unlock()
}

// Snapshot lê o retrato da partida (de qualquer escola: quem chama já
// autenticou o jogador ou o professor dela). O relógio é o de parede, não o
// do serviço: o cache é sobre carga, não sobre regra.
func (s *Service) Snapshot(ctx context.Context, sessionID string) (*Snapshot, error) {
	c := s.snaps
	for {
		c.mu.Lock()
		if snap, ok := c.items[sessionID]; ok && time.Since(snap.at) < snapshotTTL {
			c.mu.Unlock()
			return snap, nil
		}
		if wg, ok := c.flight[sessionID]; ok {
			c.mu.Unlock()
			wg.Wait()
			continue
		}
		wg := &sync.WaitGroup{}
		wg.Add(1)
		c.flight[sessionID] = wg
		started := c.gen[sessionID]
		c.mu.Unlock()

		snap, err := s.loadSnapshot(ctx, sessionID)
		c.mu.Lock()
		delete(c.flight, sessionID)
		if err == nil && c.gen[sessionID] == started {
			c.items[sessionID] = snap
		}
		c.mu.Unlock()
		wg.Done()
		return snap, err
	}
}

func (s *Service) loadSnapshot(ctx context.Context, sessionID string) (*Snapshot, error) {
	sess, err := s.repo.FindSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	players, answers, err := s.state(ctx, sess)
	if err != nil {
		return nil, err
	}
	return &Snapshot{Session: sess, Players: players, Answers: answers, at: time.Now()}, nil
}

// HostStreamView monta a visão do telão a partir do retrato. O dono já foi
// conferido no início do stream (Host).
func (s *Service) HostStreamView(ctx context.Context, sessionID string) (domain.HostView, error) {
	snap, err := s.Snapshot(ctx, sessionID)
	if err != nil {
		return domain.HostView{}, err
	}
	return snap.Session.Host(snap.Players, snap.Answers, s.clock.Now()), nil
}

// PlayerStreamView monta a visão de um jogador já autenticado no início do
// stream. Removido durante a partida: 403, e o stream acaba.
func (s *Service) PlayerStreamView(ctx context.Context, sessionID, playerID string) (domain.PlayerView, error) {
	snap, err := s.Snapshot(ctx, sessionID)
	if err != nil {
		return domain.PlayerView{}, err
	}
	for _, p := range snap.Players {
		if p.ID != playerID {
			continue
		}
		if p.Status == domain.PlayerKicked {
			return domain.PlayerView{}, lessonplan.Forbidden("você foi removido desta partida")
		}
		return snap.Session.ForPlayer(p, snap.Players, snap.Answers, s.clock.Now()), nil
	}
	return domain.PlayerView{}, lessonplan.NotFound("partida não encontrada")
}
