import { useToast } from '@/ui'

/** Identificador de rastreamento com botão de copiar (para buscar no log do servidor). */
export function RequestId({ id }: { id: string }) {
  const toast = useToast()
  if (!id) return <span className="muted">—</span>
  async function copy(e: React.MouseEvent) {
    e.stopPropagation()
    try {
      await navigator.clipboard.writeText(id)
      toast.success('Código da requisição copiado.')
    } catch {
      toast.error('Não foi possível copiar. Selecione o código e copie.')
    }
  }
  return (
    <span className="request-id">
      <code className="mono small request-id__code">{id}</code>
      <button type="button" className="btn btn--ghost btn--sm" onClick={(e) => void copy(e)} aria-label={`Copiar código ${id}`}>
        Copiar
      </button>
    </span>
  )
}
