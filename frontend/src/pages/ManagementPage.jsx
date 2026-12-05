import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { downloadExecutivePDF, getManagement } from '../api/analytics.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { pct } from '../lib/diagnosis.js'
import { delta, directionInfo, levelInfo, ofTotal, score, signalLabel, trendCaveats, trendSections } from '../lib/management.js'
import './ModulePages.css'
import './ReportsPage.css'
import './DiagnosisPage.css'
import './ManagementPage.css'

/**
 * Gestão (F4-05, PRD §9.5): alertas de risco por turma, habilidades críticas
 * da escola e tendências do período contra o anterior, com a evidência de
 * cada um e o link para os registros. Regras, sem IA; as sugestões são
 * sugestões. O relatório executivo é o PDF da mesma resposta.
 */
export default function ManagementPage() {
  const { href, scopeLabel } = useRole()
  const [params, setParams] = useSearchParams()
  const period = params.get('periodo') ?? ''
  const { data, error, loading, reload } = useAsync((signal) => getManagement(period, signal), { deps: [period] })
  const [pdf, setPdf] = useState({ busy: false, error: null })
  const onPdf = async () => {
    setPdf({ busy: true, error: null })
    try {
      await downloadExecutivePDF(period || data?.period?.id)
      setPdf({ busy: false, error: null })
    } catch (err) {
      setPdf({ busy: false, error: err })
    }
  }
  const setPeriod = (v) => {
    const next = new URLSearchParams(params)
    if (v) next.set('periodo', v)
    else next.delete('periodo')
    setParams(next, { replace: true })
  }

  return (
    <div className="module-page mgmt-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Gestão</h1>
          <p className="page-head__subtitle">Alertas de risco, habilidades críticas e tendências {scopeLabel}, cada um com os números que o sustentam.</p>
        </div>
      </header>

      <div className="module-toolbar reports-filters">
        <label className="reports-filter">
          <span>Período</span>
          <select className="module-select" aria-label="Período" value={period || data?.period?.id || ''} onChange={(e) => setPeriod(e.target.value)} disabled={!data}>
            {(data?.periods ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
        </label>
        <button type="button" className="btn btn--ghost reports-pdf" onClick={onPdf} disabled={!data || pdf.busy}>
          {pdf.busy ? 'Gerando relatório…' : 'Relatório executivo (PDF)'}
        </button>
      </div>
      {pdf.error && <p className="mgmt-error" role="alert">Não foi possível gerar o relatório executivo. Tente de novo.</p>}

      <p className="mgmt-note" data-testid="mgmt-note">{data?.note ?? 'Os alertas e as sugestões saem de regras sobre as notas e o diagnóstico, sem IA.'}</p>

      {!data && !error && <section className="card module-card"><PanelLoading rows={6} label="Calculando os indicadores de gestão" /></section>}
      {error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {data && !error && (
        <div className={loading ? 'reports-loading' : ''} aria-busy={loading}>
          <Summary data={data} />
          <Risks data={data} href={href} />
          <Skills title="Habilidades críticas" testid="mgmt-critical" list={data.critical_skills} href={href} criteria={data.criteria}
            empty="Nenhuma habilidade com dificuldade identificada no ano, com evidência suficiente." />
          <Skills title="Hipóteses de dificuldade" testid="mgmt-hypothesis" list={data.hypothesis_skills} href={href} criteria={data.criteria} hypothesis
            empty="Nenhuma hipótese de dificuldade no ano." />
          <Trends data={data} href={href} />
        </div>
      )}
    </div>
  )
}

function Summary({ data }) {
  const s = data.summary
  const prev = data.previous?.name
  const items = [
    { label: `Média · ${data.period.name}`, value: score(s.average) },
    { label: prev ? `Média · ${prev}` : 'Período anterior', value: prev ? score(s.previous_average) : '—' },
    { label: 'Diferença', value: s.delta },
    { label: 'Alunos em atenção', value: ofTotal(s.attention, s.students, 'aluno', 'alunos') },
    { label: 'Turmas com alerta', value: ofTotal(s.classes_at_risk, s.classes, 'turma', 'turmas') },
    { label: 'Habilidades em dificuldade', value: String(s.critical_skills) },
  ]
  return (
    <section className="card module-card mgmt-summary" aria-label="Resumo" data-testid="mgmt-summary">
      {items.map((it) => (
        <div key={it.label} className="mgmt-stat">
          <span className="mgmt-stat__label">{it.label}</span>
          <strong className="mgmt-stat__value">{it.value}</strong>
        </div>
      ))}
    </section>
  )
}

function EvidenceList({ items }) {
  return (
    <dl className="mgmt-evidence">
      {items.map((e) => (
        <div key={e.label} className="mgmt-evidence__row">
          <dt>{e.label}</dt>
          <dd>{e.value}</dd>
        </div>
      ))}
    </dl>
  )
}

function Risks({ data, href }) {
  return (
    <section className="card module-card mgmt-section" aria-label="Alertas de risco" data-testid="mgmt-risks">
      <h2 className="module-section-title">Alertas de risco pedagógico</h2>
      {data.risks.length === 0 ? (
        <PanelEmpty message={data.empty ? 'Ainda não há notas lançadas neste período.' : 'Nenhuma turma com alerta neste período.'} />
      ) : (
        <ul className="mgmt-risks">
          {data.risks.map((r) => {
            const lv = levelInfo(r.level)
            return (
              <li key={r.class_id} className="mgmt-risk" data-testid={`risk-${r.class_id}`}>
                <div className="mgmt-risk__head">
                  <h3 className="mgmt-risk__class">{r.class_name}</h3>
                  <span className={`diag-pill diag-pill--${lv.tone === 'bad' ? 'neg' : 'warn'}`}>{lv.label}</span>
                </div>
                <ul className="mgmt-signals">
                  {r.signals.map((sg) => (
                    <li key={sg.kind} className="mgmt-signal">
                      <p className="mgmt-signal__kind">{signalLabel(sg.kind)}</p>
                      <p className="mgmt-signal__text">{sg.text}</p>
                      {sg.caveat && <p className="mgmt-caveat">Cuidado: {sg.caveat}</p>}
                      <details className="mgmt-details">
                        <summary>Evidência</summary>
                        <EvidenceList items={sg.evidence} />
                      </details>
                      <p className="mgmt-suggestion">{sg.suggestion} <span className="mgmt-decision">A decisão é da equipe da escola.</span></p>
                      <Link className="mgmt-link" to={href(sg.link)}>Ver os registros</Link>
                    </li>
                  ))}
                </ul>
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}

function Skills({ title, testid, list, href, empty, hypothesis = false, criteria }) {
  return (
    <section className="card module-card mgmt-section" aria-label={title} data-testid={testid}>
      <h2 className="module-section-title">{title}</h2>
      {hypothesis && (
        <p className="mgmt-hint">
          Acerto entre {criteria?.difficulty_below ?? 50}% e {criteria?.hypothesis_below ?? 70}% com evidência suficiente. É hipótese, não conclusão.
        </p>
      )}
      {list.length === 0 ? (
        <PanelEmpty message={empty} />
      ) : (
        <div className="mgmt-table-wrap">
          <table className="diag-table mgmt-table mgmt-table--skills">
            <colgroup>
              <col className="c-skill" /><col className="c-pct" /><col className="c-ev" /><col className="c-classes" /><col className="c-sug" />
            </colgroup>
            <thead>
              <tr>
                <th scope="col">Habilidade</th>
                <th scope="col" className="num">Acerto</th>
                <th scope="col">Evidência</th>
                <th scope="col">Turmas</th>
                <th scope="col">Sugestão</th>
              </tr>
            </thead>
            <tbody>
              {list.map((s) => (
                <tr key={s.skill_code}>
                  <td data-label="Habilidade">
                    <strong>{s.skill_code}</strong>
                    {s.description && <span className="mgmt-desc">{s.description}</span>}
                  </td>
                  <td data-label="Acerto" className="num">
                    <span className={`diag-pill diag-pill--${hypothesis ? 'warn' : 'neg'}`}>{pct(s.percent)}</span>
                  </td>
                  <td data-label="Evidência"><EvidenceList items={s.evidence} /></td>
                  <td data-label="Turmas">{s.classes.length === 0 ? '—' : s.classes.map((c) => `${c.class_name} (${pct(c.percent)})`).join(', ')}</td>
                  <td data-label="Sugestão">
                    <p className="mgmt-suggestion">{s.suggestion}</p>
                    <Link className="mgmt-link" to={href(s.link)}>Ver as questões</Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function Trends({ data, href }) {
  const sections = trendSections(data.trends)
  const prev = data.previous?.name
  return (
    <section className="card module-card mgmt-section" aria-label="Tendências" data-testid="mgmt-trends">
      <h2 className="module-section-title">Tendências</h2>
      <p className="mgmt-hint">
        {prev
          ? `${data.period.name} contra o ${prev.toLowerCase()}. Variação de ${score(data.thresholds.trend_min)} ponto ou mais conta como alta ou queda.`
          : 'Primeiro período do ano: ainda não há período anterior para comparar.'}
      </p>
      <div className="mgmt-table-wrap">
        <table className="diag-table mgmt-table mgmt-table--trends">
          <colgroup>
            <col className="c-sec" /><col className="c-group" /><col className="c-num" /><col className="c-num" /><col className="c-num" /><col className="c-dir" /><col className="c-cav" />
          </colgroup>
          <thead>
            <tr>
              <th scope="col">Recorte</th>
              <th scope="col">Grupo</th>
              <th scope="col" className="num">{prev ?? 'Antes'}</th>
              <th scope="col" className="num">{data.period.name}</th>
              <th scope="col" className="num">Diferença</th>
              <th scope="col">Tendência</th>
              <th scope="col">Cuidado</th>
            </tr>
          </thead>
          <tbody>
            {sections.flatMap(({ section, items }) => items.map((t) => {
              const d = directionInfo(t.direction)
              const n = t.points.length
              const before = n >= 2 ? t.points[n - 2] : null
              const now = t.points[n - 1]
              const caveats = trendCaveats(t)
              return (
                <tr key={`${section}|${t.key}`} data-testid={`trend-${section}-${t.key}`}>
                  <td data-label="Recorte">{section}</td>
                  <td data-label="Grupo">{t.link ? <Link to={href(t.link)}>{t.label}</Link> : t.label}</td>
                  <td data-label={prev ?? 'Antes'} className="num">{before ? score(before.average) : '—'}</td>
                  <td data-label={data.period.name} className="num">{score(now?.average)}</td>
                  <td data-label="Diferença" className="num">{delta(t.delta)}</td>
                  <td data-label="Tendência">
                    <span className={`diag-pill diag-pill--${d.tone === 'bad' ? 'neg' : d.tone === 'good' ? 'ok' : 'muted'}`}>{d.arrow} {d.label}</span>
                  </td>
                  <td data-label="Cuidado" className="mgmt-caveat-cell">{caveats.length ? caveats.join('. ') : '—'}</td>
                </tr>
              )
            }))}
          </tbody>
        </table>
      </div>
    </section>
  )
}
