package lessonplan

import (
	"context"
	"sync"
)

// Progresso da geração (P2.4): o adaptador de IA avisa cada seção do plano
// assim que o modelo começa a escrevê-la, e a rota HTTP repassa ao navegador.
// Sem ouvinte no contexto, nada acontece.

type progressKey struct{}

// ProgressFunc recebe o nome da seção (campo de topo da resposta da IA, ex.:
// "objectives", "stages").
type ProgressFunc func(section string)

// WithProgress registra quem ouve o progresso.
func WithProgress(ctx context.Context, fn ProgressFunc) context.Context {
	return context.WithValue(ctx, progressKey{}, fn)
}

// ReportProgress avisa o ouvinte, se houver.
func ReportProgress(ctx context.Context, section string) {
	if fn, ok := ctx.Value(progressKey{}).(ProgressFunc); ok && fn != nil {
		fn(section)
	}
}

// Progresso por item (questões e provas): o adaptador avisa cada item da
// lista que o modelo terminou de escrever. Sem ouvinte, nada acontece.

type itemProgressKey struct{}

// ItemProgress é um aviso de progresso por item. Done conta os itens já
// escritos na tentativa atual; Retry marca que a IA recomeçou a emissão
// (segunda tentativa após saída inválida) e a contagem voltou a zero.
type ItemProgress struct {
	Done  int
	Retry bool
}

// ItemProgressFunc recebe cada aviso de progresso por item.
type ItemProgressFunc func(ItemProgress)

// WithItemProgress registra quem ouve o progresso por item.
func WithItemProgress(ctx context.Context, fn ItemProgressFunc) context.Context {
	return context.WithValue(ctx, itemProgressKey{}, fn)
}

// ReportItems avisa quantos itens já foram escritos.
func ReportItems(ctx context.Context, done int) {
	if fn, ok := ctx.Value(itemProgressKey{}).(ItemProgressFunc); ok && fn != nil {
		fn(ItemProgress{Done: done})
	}
}

// ReportRetry avisa que a emissão recomeçou do zero.
func ReportRetry(ctx context.Context) {
	if fn, ok := ctx.Value(itemProgressKey{}).(ItemProgressFunc); ok && fn != nil {
		fn(ItemProgress{Retry: true})
	}
}

// SplitItemProgress divide o progresso por item entre n partes geradas em
// paralelo (lotes de questões). Cada contexto devolvido avisa só a sua parte;
// quem ouve o contexto original recebe a soma. O recomeço de uma parte zera
// só a contagem dela: a soma volta um pouco, sem Retry, porque as outras
// partes continuam valendo. Sem ouvinte, devolve n cópias de ctx.
func SplitItemProgress(ctx context.Context, n int) []context.Context {
	out := make([]context.Context, n)
	parent, ok := ctx.Value(itemProgressKey{}).(ItemProgressFunc)
	if !ok || parent == nil {
		for i := range out {
			out[i] = ctx
		}
		return out
	}
	var mu sync.Mutex
	done := make([]int, n)
	for i := range out {
		out[i] = WithItemProgress(ctx, func(p ItemProgress) {
			mu.Lock()
			defer mu.Unlock()
			if p.Retry {
				done[i] = 0
			} else {
				done[i] = max(p.Done, 0)
			}
			sum := 0
			for _, d := range done {
				sum += d
			}
			parent(ItemProgress{Done: sum})
		})
	}
	return out
}

// Início do stream: o adaptador de IA avisa quando chega o primeiro evento da
// resposta. A partir daí o prefixo do prompt já está no cache do provedor e
// pode ser lido por outras chamadas (na Anthropic, o cache fica legível
// quando a primeira resposta começa a chegar, não quando ela termina). Sem
// ouvinte no contexto, nada acontece.

type streamStartKey struct{}

// WithStreamStart registra quem ouve o início do stream. fn pode ser chamada
// mais de uma vez (uma por chamada ao modelo feita com este contexto).
func WithStreamStart(ctx context.Context, fn func()) context.Context {
	return context.WithValue(ctx, streamStartKey{}, fn)
}

// ReportStreamStart avisa o ouvinte, se houver.
func ReportStreamStart(ctx context.Context) {
	if fn, ok := ctx.Value(streamStartKey{}).(func()); ok && fn != nil {
		fn()
	}
}
