import { useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import StudentProgressView, { InterventionList } from '../components/literacy/StudentProgressView.jsx'
import '../components/literacy/Literacy.css'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLiteracyManage } from '../hooks/useLiteracyManage.js'
import { useRole } from '../hooks/useRole.jsx'
import { MASTERY_LABELS, PROFILE_OPTIONS, monthLabel, percent, rankWidth } from '../lib/literacy.js'
import './ModulePages.css'

const PROFILE_LABEL = Object.fromEntries(PROFILE_OPTIONS)
const LEVELS = ['inicial', 'em_desenvolvimento', 'adequado', 'avancado']

/**
 * Evolução dos estudantes (SPEC-023 Fase 4, PRD §12.1 e §12.3): as turmas com
 * os indicadores principais, os indicadores coletivos da turma escolhida, os
 * alunos que precisam de acompanhamento e as intervenções. Com `:studentId`,
 * o perfil de aprendizagem do aluno.
 */
export default function LiteracyProgressPage() {
  const { studentId } = useParams()
  const { href } = useRole()
  const { canManage } = useLiteracyManage()
  useDocumentTitle(studentId ? 'Perfil de aprendizagem' : 'Evolução dos estudantes')
  if (studentId) {
    return (
      <div className="module-page">
        <p className="lit-back">
          <Link to={href('/letramento/evolucao')}>← Evolução dos estudantes</Link>
        </p>
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Perfil de aprendizagem</h1>
            <p className="page-head__subtitle">Escrita, leitura e redação ENEM a partir das avaliações publicadas.</p>
          </div>
        </header>
        <StudentProgressView studentId={studentId} canManage={canManage} />
      </div>
    )
  }
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h2 className="lit-section-title">Evolução dos estudantes</h2>
          <p className="page-head__subtitle">Indicadores de leitura, escrita e redação por turma, calculados com as avaliações publicadas.</p>
        </div>
      </header>
      <Overview canManage={canManage} />
    </div>
  )
}

function Overview({ canManage }) {
  const { scopeLabel } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.literacyOverview(signal), { deps: [] })
  // ?turma= abre na turma vinda do painel da coordenação.
  const [params] = useSearchParams()
  const [selected, setSelected] = useState(params.get('turma') ?? '')
  if (loading && !data) return <PanelLoading rows={4} label="Carregando turmas…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const items = data.items ?? []
  if (items.length === 0) return <PanelEmpty message="Nenhuma turma ativa para acompanhar." />
  const current = items.some((c) => c.class_id === selected) ? selected : items[0].class_id
  return (
    <div className="lit-rubrics">
      <section aria-label={`Turmas ${scopeLabel}`}>
        <h2 className="lit-h3">Turmas {scopeLabel}</h2>
        <div className="lit-table-wrap">
          <table className="lit-table lit-table--list">
            <thead>
              <tr>
                <th scope="col">Turma</th>
                <th scope="col">Participação</th>
                <th scope="col">Precisam de acompanhamento</th>
                <th scope="col">Palavras corretas/min</th>
                <th scope="col">Critério mais fraco</th>
              </tr>
            </thead>
            <tbody>
              {items.map((c) => (
                <tr key={c.class_id} aria-selected={c.class_id === current}>
                  <th scope="row">
                    <button type="button" className="lit-link" aria-pressed={c.class_id === current} onClick={() => setSelected(c.class_id)}>
                      {c.name}
                    </button>
                  </th>
                  <td>
                    {c.participating} de {c.students}
                  </td>
                  <td>{c.needs_attention}</td>
                  <td>{c.avg_wcpm ? Math.round(c.avg_wcpm) : '—'}</td>
                  <td>{c.weakest || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
      <ClassIndicators key={current} classId={current} name={items.find((c) => c.class_id === current)?.name} canManage={canManage} />
    </div>
  )
}

function ClassIndicators({ classId, name, canManage }) {
  const { href } = useRole()
  const ind = useAsync((signal) => api.classProgress(classId, signal), { deps: [classId] })
  const inter = useAsync((signal) => api.classInterventions(classId, signal), { deps: [classId] })
  if (ind.loading && !ind.data) return <PanelLoading rows={4} label="Carregando indicadores…" />
  if (ind.error) return <PanelError error={ind.error} onRetry={ind.reload} />
  const d = ind.data
  const leveled = LEVELS.reduce((n, l) => n + (d.level_distribution[l] ?? 0), 0)
  const profiles = Object.entries(d.profile_distribution ?? {})
  const enem = d.enem_avg ?? {}
  return (
    <>
      <h2 className="lit-h3">Indicadores · {name}</h2>
      <div className="lit-metrics" aria-label="Resumo da turma">
        <div className="lit-metric">
          <span className="lit-metric__value">
            {d.participating}/{d.students}
          </span>
          <span className="lit-metric__label">Alunos com avaliação publicada</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{d.reading_avg_wcpm ? Math.round(d.reading_avg_wcpm) : '—'}</span>
          <span className="lit-metric__label">Palavras corretas/min (média)</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{d.reading_avg_wcpm ? percent(d.reading_avg_accuracy) : '—'}</span>
          <span className="lit-metric__label">Precisão na leitura (média)</span>
        </div>
        {enem.total != null && (
          <div className="lit-metric">
            <span className="lit-metric__value">{Math.round(enem.total)}</span>
            <span className="lit-metric__label">Redação ENEM (média estimada)</span>
          </div>
        )}
      </div>
      {d.participating === 0 && (
        <PanelEmpty message="Nenhuma correção ou leitura publicada nesta turma ainda. Os indicadores aparecem conforme as avaliações forem publicadas." />
      )}
      {d.criteria.length > 0 && (
        <section aria-label="Escrita por critério">
          <h2 className="lit-h3">Escrita por critério · mais difícil primeiro</h2>
          <ul className="lit-bars lit-bars--wide">
            {d.criteria.map((c) => (
              <li key={c.key}>
                <span className="lit-bars__label" title={c.name}>
                  {c.name}
                </span>
                <span className="lit-bars__track">
                  <span className={`lit-bars__fill lit-bars__fill--${c.level}`} style={{ width: `${rankWidth(c.avg_rank)}%` }} />
                </span>
                <span className="lit-bars__value">{MASTERY_LABELS[c.level] ?? c.level}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {leveled > 0 && (
        <section aria-label="Distribuição de níveis">
          <h2 className="lit-h3">Nível na última produção</h2>
          <ul className="lit-bars lit-bars--wide">
            {LEVELS.map((l) => (
              <li key={l}>
                <span className="lit-bars__label">{MASTERY_LABELS[l]}</span>
                <span className="lit-bars__track">
                  <span className={`lit-bars__fill lit-bars__fill--${l}`} style={{ width: `${((d.level_distribution[l] ?? 0) / leveled) * 100}%` }} />
                </span>
                <span className="lit-bars__value">{d.level_distribution[l] ?? 0}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {profiles.length > 0 && (
        <section aria-label="Perfis de leitor">
          <h2 className="lit-h3">Perfis de leitor (escala CAEd, 2º ano)</h2>
          <ul className="lit-list">
            {profiles.map(([p, n]) => (
              <li key={p}>
                {PROFILE_LABEL[p] ?? p}: {n}
              </li>
            ))}
          </ul>
        </section>
      )}
      {d.monthly.length > 0 && (
        <section aria-label="Evolução mensal">
          <h2 className="lit-h3">Evolução no tempo</h2>
          <div className="lit-table-wrap">
            <table className="lit-table">
              <thead>
                <tr>
                  <th scope="col">Mês</th>
                  <th scope="col">Produções</th>
                  <th scope="col">Nota média</th>
                  <th scope="col">Leituras</th>
                  <th scope="col">Palavras corretas/min</th>
                </tr>
              </thead>
              <tbody>
                {d.monthly.map((m) => (
                  <tr key={m.month}>
                    <th scope="row">{monthLabel(m.month)}</th>
                    <td>{m.productions}</td>
                    <td>{m.productions ? m.avg_score.toLocaleString('pt-BR', { maximumFractionDigits: 1 }) : '—'}</td>
                    <td>{m.readings}</td>
                    <td>{m.readings ? Math.round(m.avg_wcpm) : '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
      <section aria-label="Precisam de acompanhamento">
        <h2 className="lit-h3">Precisam de acompanhamento</h2>
        {d.needs_attention.length === 0 ? (
          <PanelEmpty message="Nenhum aluno sinalizado pelas avaliações publicadas." />
        ) : (
          <ul className="lit-attention">
            {d.needs_attention.map((a) => (
              <li key={a.student_id}>
                <Link to={href(`/letramento/evolucao/alunos/${a.student_id}`)}>{a.name || a.student_id}</Link>
                <p className="lit-attention__reasons">{a.reasons.join(' · ')}</p>
              </li>
            ))}
          </ul>
        )}
      </section>
      {inter.error ? (
        <PanelError error={inter.error} onRetry={inter.reload} />
      ) : (
        inter.data && <InterventionList items={inter.data.items} canManage={canManage} onChange={inter.reload} showStudent studentHref={(id) => href(`/letramento/evolucao/alunos/${id}`)} />
      )}
    </>
  )
}
