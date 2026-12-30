import { useEffect } from 'react'
import { Link } from 'react-router-dom'

import { getAnalytics } from '../api/analytics.js'
import Sparkline from './Sparkline.jsx'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { analysisCards, defaultClassId } from '../lib/classAnalysis.js'
import './ClassAnalysis.css'

/**
 * "Análise da turma", aba de Relatórios do professor: quatro cartões de uma turma
 * (desempenho, atenção, conteúdo com mais erro, evolução). Lê o mesmo
 * GET /v1/analytics do painel de indicadores, filtrado pela turma; abre na
 * turma com mais alunos com nota no período, com seletor no título.
 */
export default function ClassAnalysis({ classId = '', onClass }) {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync(
    (signal) => getAnalytics({ classId }, signal),
    { deps: [classId] },
  )

  const classes = data?.options?.classes ?? []
  // Sem turma escolhida, o primeiro pedido traz as turmas; abre na que tem
  // mais alunos com nota no período (a primeira da lista pode estar vazia).
  const first = !classId && classes.length > 0 ? defaultClassId(data) : ''
  useEffect(() => {
    if (first) onClass(first)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [first])
  const current = classes.find((c) => c.id === classId)
  const reportsPath = href(classId ? `/relatorios?turma=${encodeURIComponent(classId)}` : '/relatorios')
  const waitingFirstClass = !classId && classes.length > 0

  return (
    <section className="card class-analysis" aria-label="Análise da turma" data-testid="class-analysis">
      <header className="panel-head class-analysis__head">
        <h2 className="panel-head__title class-analysis__title">
          Análise da turma
          {classes.length > 1 ? (
            <select
              className="class-analysis__select"
              aria-label="Turma"
              value={classId}
              onChange={(e) => onClass(e.target.value)}
            >
              {classes.map((c) => <option key={c.id} value={c.id}>{c.label}</option>)}
            </select>
          ) : current && ` ${current.label}`}
        </h2>
        <Link className="panel-head__link" to={reportsPath}>Ver relatório completo</Link>
      </header>

      {(loading || waitingFirstClass) && !data && <PanelLoading rows={2} label="Calculando a análise" />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && !error && classes.length === 0 && <PanelEmpty message="Você ainda não tem turmas com avaliações." />}
      {data && !error && classes.length > 0 && (
        <div className={`class-analysis__grid${loading ? ' class-analysis__grid--loading' : ''}`} aria-busy={loading}>
          {analysisCards(data).map((c) => (
            <Link key={c.id} to={reportsPath} className="stat" data-card={c.id}>
              <span className="stat__label">{c.label}</span>
              <span className="stat__row">
                <span
                  className={[
                    'stat__value',
                    c.small ? 'stat__value--sm' : '',
                    c.alert ? 'stat__value--negative' : '',
                  ].filter(Boolean).join(' ')}
                  title={c.small ? c.value : undefined}
                >
                  {c.value}
                </span>
                {c.serie && <Sparkline serie={c.serie} tone={c.tone === 'negative' ? 'negative' : 'positive'} />}
              </span>
              <span className="stat__foot">{c.foot}</span>
            </Link>
          ))}
        </div>
      )}
    </section>
  )
}
