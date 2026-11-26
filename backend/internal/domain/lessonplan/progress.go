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
