import { getPacks } from '../api/literacy.js'
import { useAsync } from '../hooks/useAsync.js'
import { NO_PACK_MESSAGE, packsView } from '../lib/literacyPacks.js'
import { PanelError, PanelLoading } from './PanelState.jsx'
import { Chip } from './ui.jsx'
import './literacy/Literacy.css'
import '../pages/ReportsPage.css'

/**
 * Correções do Letramento (pacotes vendidos pela Didax): quantas restam, o
 * próximo vencimento e os pacotes da escola. Só para a gestão; o professor
 * nunca vê saldo. Sem permissão (403), o cartão não aparece.
 */
export default function LiteracyPacksCard() {
  const { data, error, loading, reload } = useAsync((signal) => getPacks(signal))

  if (error?.status === 403) return null
  if (loading && !data) return <section className="card module-card settings-card"><PanelLoading rows={4} /></section>
  if (error) return <section className="card module-card settings-card"><PanelError error={error} onRetry={reload} /></section>
  if (!data) return null

  const view = packsView(data)

  return (
    <section className="card module-card settings-card" aria-labelledby="literacy-packs-title">
      <section className="settings-group" aria-labelledby="literacy-packs-title">
        <h2 id="literacy-packs-title" className="settings-group__title">
          Correções do Letramento
        </h2>
        {view.empty ? (
          <p className="lit-muted" role="status">{NO_PACK_MESSAGE}</p>
        ) : (
          <div className="lit-metrics">
            <div className="lit-metric">
              <span className="lit-metric__value">{view.remaining}</span>
              <span className="lit-metric__label">Restantes para a escola</span>
            </div>
            {view.nextExpiry && (
              <div className="lit-metric" title={view.nextExpiry.text}>
                <span className="lit-metric__value">{view.nextExpiry.date}</span>
                <span className="lit-metric__label">Próximo vencimento ({view.nextExpiry.count})</span>
              </div>
            )}
          </div>
        )}
        <p className="lit-muted">Cada texto de aluno corrigido pela IA usa 1 correção. Gerar tema não usa.</p>
      </section>

      {view.rows.length > 0 && (
        <section className="settings-group" aria-labelledby="literacy-packs-list">
          <h2 id="literacy-packs-list" className="settings-group__title">
            Pacotes
          </h2>
          <div className="reports-table__wrap">
            <table className="reports-table">
              <thead>
                <tr>
                  <th scope="col">Pacote</th>
                  <th scope="col">Usadas</th>
                  <th scope="col">Validade</th>
                  <th scope="col">Situação</th>
                </tr>
              </thead>
              <tbody>
                {view.rows.map((r) => (
                  <tr key={r.id}>
                    <th scope="row">{r.name}</th>
                    <td>{r.usage}</td>
                    <td>{r.validity}</td>
                    <td>
                      <Chip tone={r.status.tone}>{r.status.label}</Chip>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </section>
  )
}
