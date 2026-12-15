import { PageHeader } from '../components/shell/PageHeader.jsx'
import { PanelState } from '../components/ui'

/** Rota do menu cuja tela chega numa task seguinte da SPEC-005. */
export default function SoonPage({ title, task }) {
  return (
    <>
      <PageHeader title={title} />
      <PanelState kind="empty" title="Em construção">
        Esta tela chega na {task} da SPEC-005.
      </PanelState>
    </>
  )
}

/** Rota que não existe. */
export function NotFoundPage() {
  return (
    <PanelState kind="forbidden" title="Página não encontrada">
      O endereço pode estar errado ou a página mudou de lugar. Use o menu para continuar.
    </PanelState>
  )
}
