import { useState } from 'react'
import { Link } from 'react-router-dom'

import { getAnalytics } from '../api/analytics.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { distributionBars, evolutionColumns, kpis, rankGroups, score, sections, updatedLabel } from '../lib/indicators.js'
import { BELOW_MIN, belowCut, explain, isSmallSample, withGrade } from '../lib/indicatorTerms.js'
import InfoTip from './InfoTip.jsx'
import SmallSample from './SmallSample.jsx'
import './IndicatorsDashboard.css'

/**
 * Painel de indicadores (F1-09 professor, F1-10 coordenação, F1-11 direção).
 * Lê GET /v1/analytics; abre no período atual, com seletor para outro
 * período ou o ano todo. As contas são do serviço único (F1-08).
 */
export default function IndicatorsDashboard({ variant = 'teacher', title = 'Indicadores', classId = '', embedded = false }) {
  const { href } = useRole()
  const [period, setPeriod] = useState('')
  const { data, error, loading, reload } = useAsync((signal) => getAnalytics({ period, classId }, signal), { deps: [period, classId] })

  return (
    <section className={embedded ? 'indicators indicators--embedded' : 'card indicators'} aria-label={title} data-testid={`indicators-${variant}`}>
      <header className="indicators__head">
        <div>
          <h2 className="indicators__title">{title}</h2>
          {data && (
            <p className="indicators__meta">
              {data.period.name} · atualizado em {updatedLabel(data.updated_at)}
            </p>
          )}
        </div>
        <div className="indicators__tools">
          <label className="indicators__period">
            <span>Período</span>
            <select className="module-input" value={period || data?.period?.id || ''} onChange={(e) => setPeriod(e.target.value)} disabled={!data}>
              {(data?.periods ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
          </label>
          <Link className="panel-head__link" to={href(classId ? `/relatorios?turma=${encodeURIComponent(classId)}` : '/relatorios')}>Ver relatórios</Link>
        </div>
      </header>

      {loading && !data && <PanelLoading rows={4} label="Calculando indicadores" />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && !error && <Body variant={variant} data={data} href={href} loading={loading} />}
    </section>
  )
}

function Body({ variant, data, href, loading }) {
  return (
    <div className={`indicators__body${loading ? ' indicators__body--loading' : ''}`} aria-busy={loading}>
      <div className="indicators__kpis">
        {kpis(variant, data).map((k) => (
          <div key={k.id} className="indicators__kpi" data-kpi={k.id}>
            <span className={`indicators__kpi-value${k.tone === 'warn' ? ' indicators__neg' : ''}`}>{k.value}</span>
            <span className="indicators__kpi-label">{k.label}<InfoTip label={k.label} text={explain(k.id, { minGrade: data.min_grade })} /></span>
            {k.sub && <span className="indicators__kpi-sub">{k.sub}</span>}
            {k.small && <SmallSample cut={data.small_sample} block />}
          </div>
        ))}
      </div>
      {data.empty ? (
        <PanelEmpty message={`Sem dados suficientes em ${data.period.name.toLowerCase()}: nenhum aluno tem nota corrigida neste recorte.`} />
      ) : (
        <div className={`indicators__grid indicators__grid--${variant}`}>
          {sections(variant).map((s) => <Section key={s} id={s} data={data} href={href} />)}
        </div>
      )}
    </div>
  )
}

function Section({ id, data, href }) {
  switch (id) {
    case 'classes':
      return (
        <GroupTable title="Por turma" first="Turma" groups={rankGroups(data.by_class)} min={data.min_grade} small={data.small_sample}
          link={(g) => href(`/turmas/${g.key}`)} testid="by-class" />
      )
    case 'subjects':
      return <GroupTable title="Por disciplina" first="Disciplina" groups={rankGroups(data.by_subject)} min={data.min_grade} small={data.small_sample} testid="by-subject" />
    case 'grades':
      return <GroupTable title="Por série" first="Série" groups={data.by_grade} min={data.min_grade} small={data.small_sample} testid="by-grade" />
    case 'attention':
      return <AttentionList data={data} href={href} />
    case 'distribution':
      return <Distribution data={data} />
    case 'evolution':
      return <Evolution data={data} />
    case 'difficult':
      return <Difficult data={data} href={href} />
    default:
      return null
  }
}

function GroupTable({ title, first, groups, min, small, link, testid }) {
  return (
    <div className="indicators__block" data-testid={testid}>
      <h3 className="indicators__block-title">{title}</h3>
      {groups.length === 0 ? (
        <p className="indicators__none">Nada neste recorte.</p>
      ) : (
        <div className="indicators__table-wrap">
          <table className="indicators__table">
            <thead>
              <tr>
                <th scope="col">{first}</th>
                <th scope="col" className="num">Com nota</th>
                <th scope="col" className="num">Média</th>
                <th scope="col" className="num">{belowCut(min)}</th>
              </tr>
            </thead>
            <tbody>
              {groups.map((g) => (
                <tr key={g.key}>
                  <th scope="row">{link ? <Link to={link(g)}>{g.label}</Link> : g.label}<SmallSample students={g.students} cut={small} /></th>
                  <td data-label="Com nota" className="num">{g.students}</td>
                  <td data-label="Média" className={`num${g.average != null && g.average < min ? ' indicators__neg' : ''}`}>{score(g.average)}</td>
                  <td data-label={belowCut(min)} className={`num${g.attention > 0 ? ' indicators__neg' : ''}`}>{g.attention}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

function AttentionList({ data, href }) {
  const list = data.attention ?? []
  return (
    <div className="indicators__block" data-testid="attention">
      <h3 className="indicators__block-title">{BELOW_MIN} <span className="indicators__count">{list.length}</span></h3>
      <p className="indicators__hint">De {withGrade(data.overview?.students)}. Média abaixo de {score(data.min_grade)}, a média mínima do ano letivo.</p>
      {list.length === 0 ? (
        <p className="indicators__none">Nenhum aluno abaixo da média mínima.</p>
      ) : (
        <ul className="indicators__list">
          {list.map((s) => (
            <li key={`${s.id}-${s.class_id}`}>
              <span>
                <strong>{s.name || 'Aluno'}</strong>
                <Link className="indicators__sub" to={href(`/turmas/${s.class_id}`)}>{s.class_name}</Link>
              </span>
              <span className="indicators__neg num">{score(s.average)}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function Distribution({ data }) {
  return (
    <div className="indicators__block" data-testid="distribution">
      <h3 className="indicators__block-title">Distribuição das médias</h3>
      <p className="indicators__hint">{withGrade(data.overview?.students)}, pela média de cada um.</p>
      <ul className="indicators__bars">
        {distributionBars(data).map((b) => (
          <li key={b.label}>
            <span className="indicators__bar-label">{b.label}</span>
            <span className="indicators__bar-track"><span className={`indicators__bar${b.below ? ' indicators__bar--neg' : ''}`} style={{ width: `${b.pct}%` }} /></span>
            <span className="indicators__bar-value num">{b.count}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

function Evolution({ data }) {
  const cols = evolutionColumns(data)
  const thin = (data.evolution ?? []).filter((p) => isSmallSample(p.students, data.small_sample))
  return (
    <div className="indicators__block indicators__block--wide" data-testid="evolution">
      <h3 className="indicators__block-title">Evolução da média no ano</h3>
      <div className="indicators__evolution" role="list">
        {cols.map((c) => (
          <div key={c.id} role="listitem" className={`indicators__col${c.current ? ' indicators__col--current' : ''}`}
            aria-label={`${c.name}: ${c.value == null ? 'sem nota' : c.label}`}>
            <span className="indicators__col-value">{c.value == null ? 'sem nota' : c.label}</span>
            <span className="indicators__col-track">
              {c.value != null && <span className={`indicators__col-bar${c.below ? ' indicators__bar--neg' : ''}`} style={{ height: `${c.height}%` }} />}
            </span>
            <span className="indicators__col-name">{c.name}</span>
          </div>
        ))}
      </div>
      <p className="indicators__hint">A evolução mostra sempre o ano inteiro; abaixo de {score(data.min_grade)} em vermelho.{thin.length > 0 && ` Amostra pequena (menos de ${data.small_sample} alunos com nota): ${thin.map((p) => p.name).join(', ')}.`}</p>
    </div>
  )
}

function Difficult({ data, href }) {
  const list = data.difficult ?? []
  return (
    <div className="indicators__block" data-testid="difficult">
      <h3 className="indicators__block-title">Conteúdos difíceis <span className="indicators__count">{list.length}</span></h3>
      <p className="indicators__hint">Avaliações com média abaixo de {score(data.min_grade)}, simulados inclusos.</p>
      {list.length === 0 ? (
        <p className="indicators__none">Nenhuma avaliação abaixo do corte.</p>
      ) : (
        <ul className="indicators__list">
          {list.map((a) => (
            <li key={a.id}>
              <span>
                <Link to={href(`/avaliacoes/${a.id}`)}><strong>{a.title}</strong></Link>
                <span className="indicators__sub">{[a.subject, a.classes.join(', ')].filter(Boolean).join(' · ')}</span>
              </span>
              <span className="indicators__neg num">{score(a.average)}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
