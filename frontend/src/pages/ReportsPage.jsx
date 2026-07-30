import { Link } from 'react-router-dom'
import { useState } from 'react'

import { listClasses } from '../api/classes.js'
import { getSummary } from '../api/reports.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import Sparkline from '../components/Sparkline.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'
import './ReportsPage.css'

export default function ReportsPage() {
  const { href } = useRole()
  const [classId, setClassId] = useState('')
  const classes = useAsync((signal) => listClasses(signal))
  const { data, error, loading, reload } = useAsync(
    (signal) => getSummary({ classId }, signal),
    { deps: [classId] },
  )

  const avg = data?.avg_score ?? 0
  const atRisk = data?.at_risk_students ?? []
  const hard = data?.hard_topics ?? []
  const evolution = data?.class_evolution ?? []
  const serie = evolution.map((p) => p.value)

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Relatórios</h1>
          <p className="page-head__subtitle">Desempenho, risco e evolução das turmas.</p>
        </div>
      </header>

      <div className="module-toolbar">
        <select
          className="module-select"
          value={classId}
          onChange={(e) => setClassId(e.target.value)}
          disabled={classes.loading}
        >
          <option value="">Todas as turmas</option>
          {(classes.data?.items ?? []).map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
      </div>

      {loading && (
        <section className="card module-card">
          <PanelLoading rows={4} />
        </section>
      )}
      {!loading && error && (
        <section className="card module-card">
          <PanelError error={error} onRetry={reload} />
        </section>
      )}
      {!loading && !error && (
        <>
          <div className="reports-grid">
            <section className="card module-card reports-stat">
              <span className="reports-stat__label">Média geral</span>
              <strong className="reports-stat__value">{data?.avg_score == null ? '—' : Number(avg).toFixed(1)}</strong>
              <span className="reports-stat__foot">Notas lançadas nas correções</span>
            </section>
            <section className="card module-card reports-stat">
              <span className="reports-stat__label">Alunos em risco</span>
              <strong className="reports-stat__value reports-stat__value--neg">{atRisk.length}</strong>
              <span className="reports-stat__foot">Média abaixo de 6,0</span>
            </section>
            <section className="card module-card reports-stat">
              <span className="reports-stat__label">Evolução</span>
              {serie.length > 1 ? <Sparkline serie={serie} tone="positive" /> : <strong>—</strong>}
              <span className="reports-stat__foot">Médias recentes</span>
            </section>
          </div>

          <section className="card module-card">
            <h2 className="class-panel__title">Conteúdos difíceis</h2>
            {hard.length === 0 ? (
              <PanelEmpty message="Ainda não há temas com notas baixas." />
            ) : (
              <ul className="module-list">
                {hard.map((t) => (
                  <li key={t} className="module-list__row">
                    <span>{t}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="card module-card">
            <h2 className="class-panel__title">Alunos em risco</h2>
            {atRisk.length === 0 ? (
              <PanelEmpty message="Nenhum aluno em risco no momento." />
            ) : (
              <ul className="module-list">
                {atRisk.map((s) => (
                  <li key={s.id} className="module-list__row">
                    <span>
                      <strong>{s.name}</strong>
                      <span className="module-list__meta">Média {s.score.toFixed(1)}</span>
                    </span>
                  </li>
                ))}
              </ul>
            )}
            <p style={{ marginTop: 12 }}>
              <Link to={href('/correcoes')} className="panel-head__link">
                Ir para Correções
              </Link>
            </p>
          </section>
        </>
      )}
    </div>
  )
}
