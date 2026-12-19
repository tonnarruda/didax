package live

import "sync"

// Broker avisa os streams de uma partida que algo mudou (QZ-27). O aviso não
// carrega dado: quem recebe relê o estado e monta a própria visão. Perder um
// aviso não estraga nada, porque cada stream também relê a cada 5 s.
//
// Funciona numa instância só (plano atual do Render). Com mais de uma, o
// aviso fica na instância que recebeu o comando e as outras dependem da
// releitura periódica (SPEC-020, seção 7).
//
// O telão e os celulares têm avisos separados: cada resposta muda a contagem
// do telão, mas não a tela do aluno. Sem a separação, uma pergunta com 200
// jogadores acordaria os 200 streams a cada resposta.
type Broker struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]bool // canal → é do telão
}

// NewBroker cria o broker.
func NewBroker() *Broker {
	return &Broker{subs: map[string]map[chan struct{}]bool{}}
}

// Subscribe devolve um canal que recebe um aviso a cada mudança da partida, e
// a função que encerra a inscrição. host = stream do telão.
func (b *Broker) Subscribe(sessionID string, host bool) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	if b.subs[sessionID] == nil {
		b.subs[sessionID] = map[chan struct{}]bool{}
	}
	b.subs[sessionID][ch] = host
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		delete(b.subs[sessionID], ch)
		if len(b.subs[sessionID]) == 0 {
			delete(b.subs, sessionID)
		}
		b.mu.Unlock()
	}
}

// Publish avisa todos os inscritos da partida (mudança de etapa).
func (b *Broker) Publish(sessionID string) { b.publish(sessionID, false) }

// PublishHost avisa só o telão (resposta recebida, jogador entrou).
func (b *Broker) PublishHost(sessionID string) { b.publish(sessionID, true) }

// publish não bloqueia: se o canal já tem um aviso pendente, o novo se junta
// a ele.
func (b *Broker) publish(sessionID string, hostOnly bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch, host := range b.subs[sessionID] {
		if hostOnly && !host {
			continue
		}
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Subscribers conta os inscritos da partida (testes e diagnóstico).
func (b *Broker) Subscribers(sessionID string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs[sessionID])
}
