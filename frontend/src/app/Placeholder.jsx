import { PanelState } from '../components/ui'

/** Rota ainda sem tela: as próximas tasks da SPEC-005 a substituem. */
export default function Placeholder({ app }) {
  return (
    <main className="placeholder">
      <PanelState kind="empty" title={`${app} em construção`}>
        As telas chegam nas próximas tasks da SPEC-005.
      </PanelState>
    </main>
  )
}
