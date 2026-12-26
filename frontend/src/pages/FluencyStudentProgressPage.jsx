import { useMemo, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import * as fluency from '../api/fluency.js'
import { classRoster } from '../api/students.js'
import { getTerm } from '../api/terms.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Chip, Field } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  compareProgress,
  coverageProfile,
  currentPeriod,
  difficultyBarPercent,
  difficultyProfile,
  filterProgressReadings,
  METRIC_HINT,
  pendingProgressReadings,
  progressChart,
  progressChartAxisLabel,
  progressChartTickIndexes,
  progressCurve,
  prosodyLabel,
  STATE_LABEL,
  TIER_LABEL,
  tierLabel,
} from '../lib/fluency.js'
import './FluencyPages.css'
import './ModulePages.css'
import './PlanEditorPage.css'

function rosterItems(data) {
  return data?.items || data || []
}

function formatDay(value) {
  const day = String(value || '').slice(0, 10)
  if (!day) return ''
  const [year, month, date] = day.split('-')
  return `${date}/${month}/${year}`
}

function formatWhen(value) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return formatDay(value)
  return date.toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function formatPct(value) {
  return `${Number(value || 0).toFixed(1).replace('.', ',')}%`
}

function formatRate(value) {
  return `${(Number(value || 0) * 100).toFixed(1).replace('.', ',')}%`
}

function formatNumber(value) {
  return Number(value || 0).toFixed(1).replace('.', ',')
}

function formatDelta(value, suffix = '') {
  const n = Number(value || 0)
  const sign = n > 0 ? '+' : ''
  return `${sign}${n.toFixed(1).replace('.', ',')}${suffix}`
}

function metricValue(point, metric) {
  if (metric === 'accuracy_pct') return formatPct(point?.accuracy_pct)
  return formatNumber(point?.[metric])
}

function ProgressChart({ curve, metric, kind }) {
  const chart = progressChart(curve, metric)
  const label = metric === 'accuracy_pct' ? 'Precisão' : metric === 'pcpm' ? 'PCPM' : 'PPM'
  const ticks = new Set(progressChartTickIndexes(chart.points.length))
  const summary = chart.points
    .map((point) => `${formatWhen(point.created_at)} ${metricValue({ [metric]: point.value, accuracy_pct: point.value }, metric)}`)
    .join('; ')
  const line = chart.points.map((point) => `${point.x * 100},${(1 - point.y) * 100}`).join(' ')

  if (chart.points.length === 0) {
    return <p className="flu-teach__empty">O gráfico aparece depois da primeira leitura revisada.</p>
  }

  return (
    <figure className="flu-ficha__chart">
      <div className="flu-ficha__plot" role="img" aria-label={`${label} nas leituras revisadas: ${summary}`}>
        <div className="flu-ficha__y" aria-hidden="true">
          <span>{metric === 'accuracy_pct' ? '100%' : formatNumber(chart.ceiling)}</span>
          <span>0</span>
        </div>
        <div className="flu-ficha__frame">
          <div className="flu-ficha__canvas">
            <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
              <line className="flu-ficha__axis" x1="0" y1="0" x2="0" y2="100" />
              <line className="flu-ficha__axis" x1="0" y1="100" x2="100" y2="100" />
              {chart.points.length > 1 && (
                <polyline className="flu-ficha__line" points={line} vectorEffect="non-scaling-stroke" />
              )}
            </svg>
            {chart.points.map((point) => (
              <span
                key={point.id}
                className={`flu-ficha__mark flu-ficha__dot--${point.tier || 'none'}`}
                style={{ '--x': point.x, '--y': point.y }}
              />
            ))}
          </div>
          <div className="flu-ficha__x" aria-hidden="true">
            {chart.points.map((point, index) => (
              ticks.has(index) ? (
                <span
                  key={point.id}
                  className={index === 0 ? 'flu-ficha__x-start' : index === chart.points.length - 1 ? 'flu-ficha__x-end' : ''}
                  style={{ '--x': point.x }}
                >
                  {progressChartAxisLabel(point.created_at, chart.points)}
                </span>
              ) : null
            ))}
          </div>
        </div>
      </div>
      <figcaption className="flu-ficha__caption">
        {kind === 'words' ? 'Lista de palavras' : 'Texto'} · {label}
        {metric !== 'accuracy_pct' ? ` · ${METRIC_HINT[metric]}` : ` · ${METRIC_HINT.accuracy}`}
      </figcaption>
      <ul className="flu-ficha__legend" aria-label="Faixas no gráfico">
        {Object.entries(TIER_LABEL).map(([tier, name]) => (
          <li key={tier}>
            <span className={`flu-ficha__swatch flu-ficha__dot--${tier}`} aria-hidden="true" />
            {name}
          </li>
        ))}
      </ul>
      <ol className="flu-ficha__chart-list">
        {curve.map((point) => (
          <li key={point.id}>
            <span>{formatWhen(point.created_at)}</span>
            <strong>{tierLabel(point.tier)}</strong>
            <span>{metricValue(point, metric)}</span>
          </li>
        ))}
      </ol>
    </figure>
  )
}

export default function FluencyStudentProgressPage() {
  const { studentId } = useParams()
  const [params] = useSearchParams()
  const classId = params.get('turma') || ''
  const { href } = useRole()
  const progress = useAsync(
    (signal) => (classId ? fluency.studentProgress(studentId, classId, signal) : Promise.resolve(null)),
    { deps: [studentId, classId] },
  )
  const classes = useAsync((signal) => listClasses(signal))
  const roster = useAsync(
    (signal) => (classId ? classRoster(classId, signal) : Promise.resolve({ items: [] })),
    { deps: [classId] },
  )
  const term = useAsync((signal) => getTerm('', signal), { deps: [] })
  const [scopeChoice, setScopeChoice] = useState('')
  const [kind, setKind] = useState('text')
  const [lastN, setLastN] = useState(5)
  const [periodId, setPeriodId] = useState('')
  const [metric, setMetric] = useState('accuracy_pct')

  const className = (classes.data?.items || classes.data || []).find((c) => c.id === classId)?.name || ''
  const studentName = rosterItems(roster.data).find((s) => (s.id || s.student_id) === studentId)?.name || 'Aluno'
  useDocumentTitle(studentName === 'Aluno' ? 'Ficha de leitura' : `Ficha de ${studentName}`)

  const periods = term.data?.periods || []
  const today = new Date().toISOString().slice(0, 10)
  const activePeriod = currentPeriod(periods, today)
  const fallbackPeriod = activePeriod || periods[periods.length - 1] || null
  const selectedPeriod = periods.find((p) => p.id === periodId) || fallbackPeriod
  const scope = scopeChoice || (activePeriod ? 'bimestre' : 'ano')
  const readings = useMemo(() => progress.data?.readings || [], [progress.data])
  const scoped = useMemo(
    () => filterProgressReadings(readings, {
      scope,
      period: selectedPeriod,
      windowId: `janela_${term.data?.year || new Date().getFullYear()}`,
      lastN,
      kind,
    }),
    [readings, scope, selectedPeriod, term.data?.year, lastN, kind],
  )
  const curve = progressCurve(scoped, kind)
  const comparison = compareProgress(scoped, kind)
  const profile = difficultyProfile(scoped, kind)
  const coverage = coverageProfile(readings)
  const pending = pendingProgressReadings(readings)
  const latest = curve[curve.length - 1]
  const chartMetric = kind === 'words' ? 'accuracy_pct' : metric
  const back = href(`/fluencia?aba=alunos${classId ? `&turma=${encodeURIComponent(classId)}` : ''}`)

  if (!classId) {
    return (
      <div className="flu-teach flu-ficha">
        <Link className="flu-ficha__back" to={href('/fluencia?aba=alunos')}>← Alunos</Link>
        <PanelEmpty message="Escolha a turma na lista de alunos para abrir a ficha." />
      </div>
    )
  }
  if (progress.loading && !progress.data) return <PanelLoading rows={4} label="Carregando a ficha" />
  if (progress.error) return <PanelError error={progress.error} onRetry={progress.reload} />

  return (
    <div className="flu-teach flu-ficha">
      <Link className="flu-ficha__back" to={back}>← Alunos</Link>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{studentName}</h1>
          <p className="page-head__subtitle">
            {[className, 'Ficha de leitura'].filter(Boolean).join(' · ')}
          </p>
        </div>
      </header>

      {pending.length > 0 && (
        <section className="card flu-teach__card flu-ficha__pending">
          <p className="flu-teach__hint">
            {pending.length === 1 ? 'Há 1 leitura para revisar.' : `Há ${pending.length} leituras para revisar.`}
          </p>
          <Link className="pe-btn pe-btn--primary" to={href(`/fluencia/sessoes/${pending[pending.length - 1].id}`)}>
            Revisar leitura
          </Link>
        </section>
      )}

      <section className="card flu-teach__card">
        <h2 className="flu-teach__heading">Situação atual</h2>
        {!latest && <p className="flu-teach__empty">Ainda não há leitura consolidada neste recorte.</p>}
        {latest && (
          <>
            <p className="flu-teach__tier">{tierLabel(latest.tier)}</p>
            <p className="flu-teach__hint">
              {kind === 'words' ? 'Lista de palavras' : 'Texto'} · {formatWhen(latest.created_at)}
              {latest.prosody_level ? ` · ${prosodyLabel(latest.prosody_level)}` : ''}
            </p>
            <dl className="flu-ficha__now">
              <div>
                <dt>Precisão</dt>
                <dd>{formatPct(latest.accuracy_pct)}</dd>
                <p>{METRIC_HINT.accuracy}</p>
              </div>
              {kind === 'text' && (
                <div>
                  <dt>PPM</dt>
                  <dd>{formatNumber(latest.ppm)}</dd>
                  <p>{METRIC_HINT.ppm}</p>
                </div>
              )}
              {kind === 'text' && (
                <div>
                  <dt>PCPM</dt>
                  <dd>{formatNumber(latest.pcpm)}</dd>
                  <p>{METRIC_HINT.pcpm}</p>
                </div>
              )}
            </dl>
          </>
        )}
      </section>

      <section className="card flu-teach__card">
        <div className="flu-ficha__head">
          <h2 className="flu-teach__heading">Evolução</h2>
          <p className="flu-teach__hint">Só entram leituras já revisadas.</p>
        </div>
        <div className="flu-ficha__filters">
          <Field label="Período" htmlFor="flu-ficha-scope">
            <select id="flu-ficha-scope" className="module-select" value={scope} onChange={(e) => setScopeChoice(e.target.value)}>
              <option value="bimestre">Bimestre</option>
              <option value="ano">Janela do ano</option>
              <option value="ultimas">Últimas leituras</option>
            </select>
          </Field>
          <Field label="O aluno leu" htmlFor="flu-ficha-kind">
            <select id="flu-ficha-kind" className="module-select" value={kind} onChange={(e) => { setKind(e.target.value); setMetric('accuracy_pct') }}>
              <option value="text">Texto</option>
              <option value="words">Palavras</option>
            </select>
          </Field>
          {scope === 'bimestre' && (
            <Field label="Bimestre" htmlFor="flu-ficha-period">
              <select
                id="flu-ficha-period"
                className="module-select"
                value={selectedPeriod?.id || ''}
                onChange={(e) => setPeriodId(e.target.value)}
              >
                {periods.map((period) => (
                  <option key={period.id} value={period.id}>{period.name}</option>
                ))}
              </select>
            </Field>
          )}
          {scope === 'ultimas' && (
            <Field label="Quantidade" htmlFor="flu-ficha-lastn">
              <select id="flu-ficha-lastn" className="module-select" value={lastN} onChange={(e) => setLastN(Number(e.target.value))}>
                <option value={3}>Últimas 3</option>
                <option value={5}>Últimas 5</option>
                <option value={10}>Últimas 10</option>
              </select>
            </Field>
          )}
        </div>
        {kind === 'text' && curve.length > 0 && (
          <div className="flu-ficha__metrics" role="group" aria-label="Métrica do gráfico">
            {[
              ['accuracy_pct', 'Precisão'],
              ['pcpm', 'PCPM'],
              ['ppm', 'PPM'],
            ].map(([value, label]) => (
              <button
                key={value}
                type="button"
                className={`pe-btn${chartMetric === value ? ' pe-btn--primary' : ' pe-btn--secondary'}`}
                aria-pressed={chartMetric === value}
                onClick={() => setMetric(value)}
              >
                {label}
              </button>
            ))}
          </div>
        )}
        <ProgressChart curve={curve} metric={chartMetric} kind={kind} />
        {comparison && (
          <p className="flu-ficha__compare">
            Em relação à leitura anterior: precisão {formatDelta(comparison.accuracyDelta, ' p.p.')}
            {kind === 'text' ? ` · PCPM ${formatDelta(comparison.current.pcpm - comparison.previous.pcpm)}` : ''}
            {` · ${tierLabel(comparison.previous.tier)} → ${tierLabel(comparison.current.tier)}`}
          </p>
        )}
        {!comparison && curve.length === 1 && (
          <p className="flu-teach__hint">A comparação aparece a partir da segunda leitura revisada deste recorte.</p>
        )}
      </section>

      <section className="card flu-teach__card">
        <h2 className="flu-teach__heading">Onde a leitura trava</h2>
        {profile.length === 0 && <p className="flu-teach__empty">O perfil aparece com as leituras revisadas deste recorte.</p>}
        {profile.length > 0 && (
          <ul className="flu-teach__bars">
            {profile.map((row) => (
              <li key={row.key}>
                <span className="flu-teach__bars-label">{row.label}</span>
                <span className="flu-teach__bars-track">
                  <span className="flu-teach__bars-fill flu-ficha__bar" style={{ '--bar': difficultyBarPercent(row.value) }} />
                </span>
                <span className="flu-teach__bars-value">{formatRate(row.value)}</span>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="card flu-teach__card">
        <h2 className="flu-teach__heading">Leituras</h2>
        <p className="flu-teach__hint">
          {coverage.requested} pedidas · {coverage.consolidated} revisadas · {coverage.reviewing} para revisar · {coverage.waiting} aguardando
        </p>
        {readings.length === 0 && <p className="flu-teach__empty">Este aluno ainda não recebeu leitura nesta turma.</p>}
        {readings.length > 0 && (
          <ul className="flu-teach__list">
            {[...readings].reverse().map((row) => (
              <li key={row.id} className="flu-teach__row">
                <div className="flu-teach__main">
                  <strong className="flu-teach__name">
                    {row.assessment_type === 'words' ? 'Palavras' : 'Texto'} · {formatWhen(row.created_at)}
                  </strong>
                  <span className="flu-teach__meta">{STATE_LABEL[row.state] || row.state}</span>
                </div>
                <Chip tone={row.consolidated ? 'teal' : 'neutral'}>
                  {row.consolidated ? tierLabel(row.tier) : (row.tier ? `${tierLabel(row.tier)} · sugerida pela IA` : 'Sem classificação')}
                </Chip>
                {row.state !== 'created' && (
                  <div className="flu-teach__actions">
                    <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.id}`)}>
                      {row.consolidated ? 'Ver leitura' : 'Revisar'}
                    </Link>
                  </div>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}
