package lessonplan

import "context"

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
