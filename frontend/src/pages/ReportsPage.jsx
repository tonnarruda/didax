import { Link } from 'react-router-dom'
import { useState } from 'react'

import { listClasses } from '../api/classes.js'
import { getBNCCCoverage, getSummary } from '../api/reports.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import Sparkline from '../components/Sparkline.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'
import './ReportsPage.css'
import { scoreLabel } from '../lib/format.js'

export default function ReportsPage() {
  const { href } = useRole()
  const [classId, setClassId] = useState('')
  const [year, setYear] = useState(() => String(new Date().getFullYear()))
  const [bimester, setBimester] = useState(() => {
    const m = new Date().getMonth() + 1
    if (m >= 2 && m <= 4) return '1'
    if (m >= 5 && m <= 7) return '2'
    if (m >= 8 && m <= 10) return '3'
    if (m >= 11) return '4'
    return '4'
  })
  const classes = useAsync((signal) => listClasses(signal))
  const { data, error, loading, reload } = useAsync(
    (signal) => getSummary({ classId }, signal),
    { deps: [classId] },
  )
  const coverage = useAsync(
    (signal) => getBNCCCoverage({ classId, year, bimester }, signal),
    { deps: [classId, year, bimester] },
  )

  const atRisk = data?.at_risk_students ?? []
  const hard = data?.hard_topics ?? []
  const evolution = data?.class_evolution ?? []
  const serie = evolution.map((p) => p.value)

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Relatórios</h1>
          <p className="page-head__subtitle">Desempenho, risco e cobertura BNCC das turmas.</p>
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
        <select className="module-select" value={year} onChange={(e) => setYear(e.target.value)}>
          {[0, 1].map((offset) => {
            const value = String(new Date().getFullYear() - offset)
            return (
              <option key={value} value={value}>
                {value}
              </option>
            )
          })}
        </select>
        <select className="module-select" value={bimester} onChange={(e) => setBimester(e.target.value)}>
          <option value="1">1º bimestre</option>
          <option value="2">2º bimestre</option>
          <option value="3">3º bimestre</option>
          <option value="4">4º bimestre</option>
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
              <strong className="reports-stat__value">{scoreLabel(data?.avg_score)}</strong>
              <span className="reports-stat__foot">Notas lançadas nas correções</span>
            </section>
            <section className="card module-card reports-stat">
              <span className="reports-stat__label">Alunos em atenção</span>
              <strong className="reports-stat__value reports-stat__value--neg">{atRisk.length}</strong>
              <span className="reports-stat__foot">Média abaixo de {scoreLabel(data?.min_grade ?? 6)}</span>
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
            <h2 className="class-panel__title">Alunos em atenção</h2>
            {atRisk.length === 0 ? (
              <PanelEmpty message="Nenhum aluno em atenção no momento." />
            ) : (
              <ul className="module-list">
                {atRisk.map((s) => (
                  <li key={s.id} className="module-list__row">
                    <span>
                      <strong>{s.name}</strong>
                      <span className="module-list__meta">Média {scoreLabel(s.score)}</span>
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

          <section className="card module-card">
            <h2 className="class-panel__title">Cobertura BNCC no bimestre</h2>
            {coverage.loading && <PanelLoading rows={3} />}
            {!coverage.loading && coverage.error && <PanelError error={coverage.error} onRetry={coverage.reload} />}
            {!coverage.loading && !coverage.error && (coverage.data?.covered ?? []).length === 0 && (
              <PanelEmpty message="Nenhuma habilidade coberta em planos publicados neste bimestre." />
            )}
            {!coverage.loading && !coverage.error && (coverage.data?.covered ?? []).length > 0 && (
              <>
                <p className="reports-stat__foot">
                  {coverage.data.covered_count} habilidade(s) em {coverage.data.plan_count} plano(s).
                </p>
                <ul className="module-list">
                  {coverage.data.covered.map((skill) => (
                    <li key={skill.code} className="module-list__row">
                      <span>
                        <strong>{skill.code}</strong>
                        <span className="module-list__meta">
                          {skill.description || 'Habilidade'} · {skill.plan_count} plano(s)
                        </span>
                      </span>
                    </li>
                  ))}
                </ul>
              </>
            )}
            {!coverage.loading && !coverage.error && (coverage.data?.planned ?? []).length > 0 && (
              <div className="reports-planned" data-testid="coverage-planned">
                <h3 className="reports-planned__title">Planejado nos planos do ano e de período</h3>
                <p className="reports-stat__foot">
                  {coverage.data.planned_covered_count} de {coverage.data.planned_count} habilidade(s) previstas para o
                  período já apareceram em aulas publicadas.
                </p>
                <ul className="module-list">
                  {coverage.data.planned.map((skill) => (
                    <li key={skill.code} className="module-list__row">
                      <span>
                        <strong>{skill.code}</strong>
                        <span className="module-list__meta">
                          {skill.description || 'Habilidade'} · {skill.period}
                        </span>
                      </span>
                      <span className={`reports-planned__tag${skill.covered ? ' reports-planned__tag--ok' : ''}`}>
                        {skill.covered ? 'Coberta' : 'Pendente'}
                      </span>
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </section>
        </>
      )}
    </div>
  )
}
