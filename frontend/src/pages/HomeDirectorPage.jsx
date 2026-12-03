import { Link } from 'react-router-dom'

import { getDirectorHome } from '../api/director.js'
import GreetingPanel from '../components/GreetingPanel.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { scoreLabel } from '../lib/format.js'
import './HomePage.css'
import './HomeCoordinatorPage.css'
import './HomeDirectorPage.css'

const updatedFormat = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })

/**
 * Tela inicial da direção (F1-01): a escola em números, só leitura. Mínima
 * por decisão: só o que o sistema já calcula de um jeito único (o mesmo
 * resumo da tela de Relatórios). Evolução, série e disciplina vêm na F1-11.
 */
export default function HomeDirectorPage() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => getDirectorHome(signal))

  if (loading && !data) {
    return (
      <div className="home home--coordinator">
        <section className="card" style={{ padding: 24 }}>
          <PanelLoading rows={6} label="Carregando a visão da escola" />
        </section>
      </div>
    )
  }
  if (error) {
    return (
      <div className="home home--coordinator">
        <PanelError error={error} onRetry={reload} />
      </div>
    )
  }

  return (
    <div className="home home--coordinator">
      <GreetingPanel actions={[]} subtitle="A escola em números: turmas em andamento, média e alunos que precisam de atenção." />

      <section className="coord-stats" aria-label="Indicadores da escola" data-testid="director-stats">
        <Stat label="Turmas em andamento" value={data.active_classes} sub={data.ended_classes ? `${data.ended_classes} encerrada(s)` : null} to={href('/turmas')} />
        <Stat label="Alunos nas turmas ativas" value={data.students} />
        <Stat label="Média geral" value={data.avg_score == null ? '—' : scoreLabel(data.avg_score)} to={href('/relatorios')} />
        <Stat label="Alunos em atenção" value={data.at_risk} sub={`média abaixo de ${scoreLabel(data.min_grade ?? 6)}`} to={href('/relatorios')} tone={data.at_risk > 0 ? 'warn' : null} />
      </section>

      <section className="card coord-panel" aria-label="Turmas que precisam de atenção">
        <header className="panel-head">
          <h2 className="panel-head__title">Turmas, da que mais precisa de atenção</h2>
          <Link className="panel-head__link" to={href('/relatorios')}>Ver relatórios</Link>
        </header>
        {data.classes.length === 0 ? (
          <PanelEmpty message="Nenhuma turma em andamento." />
        ) : (
          <div className="director-table__wrap">
            <table className="director-table">
              <thead>
                <tr>
                  <th scope="col">Turma</th>
                  <th scope="col">Disciplinas</th>
                  <th scope="col" className="num">Alunos</th>
                  <th scope="col" className="num">Média</th>
                  <th scope="col" className="num">Em atenção</th>
                </tr>
              </thead>
              <tbody>
                {data.classes.map((c) => (
                  <tr key={c.id}>
                    <th scope="row">
                      <Link to={href(`/turmas/${c.id}`)}>{c.name}</Link>
                      {c.grade && <span className="director-table__meta">{c.grade}</span>}
                    </th>
                    <td data-label="Disciplinas">{c.subjects || '—'}</td>
                    <td data-label="Alunos" className="num">{c.students}</td>
                    <td data-label="Média" className={`num${c.avg_score != null && c.avg_score < 6 ? ' director-table__neg' : ''}`}>
                      {c.avg_score == null ? '—' : scoreLabel(c.avg_score)}
                    </td>
                    <td data-label="Em atenção" className={`num${c.at_risk > 0 ? ' director-table__neg' : ''}`}>{c.at_risk}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <p className="director-note">
          Média e alunos em atenção do ano letivo, só com turmas em andamento, calculados como na tela de Relatórios.
          Atualizado em {updatedFormat.format(new Date(data.updated_at))}.
        </p>
      </section>
    </div>
  )
}

function Stat({ label, value, sub, to, tone }) {
  const body = (
    <>
      <span className={`coord-stat__value${tone === 'warn' ? ' director-stat--warn' : ''}`}>{value}</span>
      <span className="coord-stat__label">{label}</span>
      {sub && <span className="director-stat__sub">{sub}</span>}
    </>
  )
  if (to) return <Link className="coord-stat card" to={to}>{body}</Link>
  return <div className="coord-stat card">{body}</div>
}
