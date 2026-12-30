import { useState } from 'react'
import { useModules } from '../hooks/useModules.js'
import { Link, useSearchParams } from 'react-router-dom'

import { downloadExecutivePDF, getManagement } from '../api/analytics.js'
import { IconChevronDown, IconDownload } from '../components/icons/Icons.jsx'
import InfoTip from '../components/InfoTip.jsx'
import SmallSample from '../components/SmallSample.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { pct } from '../lib/diagnosis.js'
import { BELOW_MIN, CLASSES_FLAGGED, explain, isSmallSample, withGrade } from '../lib/indicatorTerms.js'
import { attentionByClass, delta, directionInfo, levelInfo, lowEvidence, ofTotal, score, signalLabel, trendCaveats, trendSections } from '../lib/management.js'
import { Module } from '../lib/modules.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './ReportsPage.css'
import './DiagnosisPage.css'
import './ManagementPage.css'

/**
 * Gestão (F4-05, PRD §9.5): responde "o que eu preciso resolver agora?".
 * Regras, sem IA; as sugestões são sugestões e a decisão é da escola.
 *
 * Reorganizada em 2026-12-09 para priorizar e agir: um cartão por turma que
 * pede atenção (antes o mesmo problema aparecia no resumo, no alerta e em
 * cada habilidade crítica), com a ação que leva ao Diagnóstico da turma,
 * onde estão recuperação e intervenção. O que é só para acompanhar
 * (hipóteses, tendências, lista da escola) fica recolhido. Explorar números
 * é dos Relatórios; entender habilidade, do Diagnóstico.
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
    <div className="pe pl mgmt-page mg">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Gestão</h1>
          <p className="pl-head__sub">{CLASSES_FLAGGED} {scopeLabel} neste período, e por onde começar.</p>
        </div>
        <button type="button" className="pe-btn pe-btn--secondary" onClick={onPdf} disabled={!data || pdf.busy}>
          {pdf.busy ? <Spinner /> : <IconDownload />} {pdf.busy ? 'Gerando relatório…' : 'Relatório executivo (PDF)'}
        </button>
      </div>
      {pdf.error && (
        <Banner tone="error" onClose={() => setPdf({ busy: false, error: null })} autoCloseMs={0}>
          Não foi possível gerar o relatório executivo.{' '}
          <button type="button" className="banner__inline" onClick={onPdf}>Tentar de novo</button>
        </Banner>
      )}

      <div className="pl-tools">
        <div className="pl-filters">
          {(data?.periods ?? []).length > 0 && (
            <FilterSelect label="Período" value={period || data?.period?.id || ''}
              options={data.periods.map((p) => ({ value: p.id, label: p.name }))} onChange={setPeriod} />
          )}
        </div>
      </div>

      {!data && !error && <p role="status" className="pe-loading pl-loading"><Spinner /> Calculando os indicadores…</p>}
      {error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível calcular os indicadores.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}
      {data && !error && (
        <div className={`mg-body${loading ? ' reports-loading' : ''}`} aria-busy={loading}>
          <Summary data={data} />
          <Priorities data={data} href={href} />
          <FollowUp data={data} href={href} />
          <details className="rp-note" data-testid="mgmt-note">
            <summary><IconChevronDown className="rp-note__chev" aria-hidden="true" /> Como os alertas são calculados</summary>
            <p>{data.note}</p>
          </details>
        </div>
      )}
    </div>
  )
}

/** Três números, com a comparação dentro do número (não num cartão à parte). */
function Summary({ data }) {
  const s = data.summary
  const prev = data.previous?.name
  const turmas = attentionByClass(data).length
  const compare = prev && s.previous_average != null
    ? `${delta(s.average - s.previous_average)} contra o ${prev.toLowerCase()}`
    : prev ? `sem nota no ${prev.toLowerCase()} para comparar` : 'primeiro período do ano'
  const cut = data.thresholds?.small_sample
  const small = isSmallSample(s.students, cut)
  const items = [
    { id: 'average', small, label: `Média · ${data.period.name}`, value: score(s.average), sub: `${withGrade(s.students)} · ${compare}` },
    { id: 'attention', small, label: BELOW_MIN, value: ofTotal(s.attention, s.students, 'aluno', 'alunos'), sub: `média abaixo de ${score(data.min_grade)}`, alert: s.attention > 0 },
    { id: 'classes_flagged', label: CLASSES_FLAGGED, value: ofTotal(turmas, s.classes, 'turma', 'turmas'), sub: 'pela nota ou por habilidade, com hipóteses', alert: turmas > 0 },
  ]
  return (
    <dl className="rp-kpis mg-kpis" aria-label="Resumo" data-testid="mgmt-summary">
      {items.map((it) => (
        <div key={it.label} className={`rp-kpi${it.alert ? ' rp-kpi--alert' : ''}`}>
          <dt>{it.label}<InfoTip label={it.label} text={explain(it.id, { minGrade: data.min_grade })} /></dt>
          <dd>{it.value}</dd>
          {it.sub && <span className="mg-kpi__sub">{it.sub}</span>}
          {it.small && <SmallSample cut={cut} block />}
        </div>
      ))}
    </dl>
  )
}

const SKILLS_FIRST = 4

function Priorities({ data, href }) {
  const items = attentionByClass(data)
  const thin = lowEvidence(data)
  return (
    <section className="mg-priorities" aria-label={CLASSES_FLAGGED} data-testid="mgmt-risks">
      <h2 className="mg-h2">{CLASSES_FLAGGED}</h2>
      {thin && (
        <div className="pe-notice dg-undecided" role="status">
          <span className="pe-notice__text">
            <strong>Pouca avaliação neste período ({data.summary.assessments}).</strong>{' '}
            As habilidades precisam de pelo menos {data.criteria?.min_assessments ?? 2} avaliações para virar alerta: uma turma sem alerta pode só não ter sido avaliada o bastante.
          </span>
        </div>
      )}
      {items.length === 0 ? (
        <div className="pe-card mg-calm">
          <p className="rp-empty__title">{data.empty ? 'Ainda não há notas neste período' : 'Nenhuma turma com alerta ou dificuldade agora'}</p>
          <p className="rp-empty__desc">
            {data.empty ? 'Os alertas aparecem quando as avaliações forem corrigidas.' : 'Nenhuma turma abaixo da média mínima nem com habilidade em dificuldade confirmada.'}
          </p>
        </div>
      ) : (
        <ul className="mg-cards">
          {items.map((e) => <ClassCard key={e.classId} entry={e} href={href} />)}
        </ul>
      )}
    </section>
  )
}

function ClassCard({ entry, href }) {
  // Diagnóstico é do módulo Gestão (MD-03): sem ele, o atalho some.
  const { hasModule } = useModules()
  const diagnosisOn = hasModule(Module.diagnostico)
  const lv = entry.level ? levelInfo(entry.level) : null
  const shown = entry.critical.slice(0, SKILLS_FIRST)
  const more = entry.critical.length - shown.length
  const evidence = entry.signals.filter((sg) => (sg.evidence ?? []).length > 0)
  return (
    <li className="pe-card mg-card" data-testid={`risk-${entry.classId}`}>
      <div className="mg-card__head">
        <h3 className="mg-card__title">{entry.className}</h3>
        {lv ? (
          <span className={`pe-tag pe-tag--${lv.tone === 'bad' ? 'negative' : 'warning'}`}>{lv.label}</span>
        ) : (
          <span className="pe-tag pe-tag--warning">{entry.critical.length > 0 ? 'Habilidades em dificuldade' : 'Só hipótese de dificuldade'}</span>
        )}
      </div>

      <ul className="mg-facts">
        {entry.signals.map((sg) => (
          <li key={sg.kind}>
            <span className="mg-facts__kind">{signalLabel(sg.kind)}</span>
            {sg.text}
            {sg.caveat && <span className="mg-caveat"> Cuidado: {sg.caveat}</span>}
          </li>
        ))}
        {entry.critical.length > 0 && (
          <li>
            <span className="mg-facts__kind">Habilidades em dificuldade</span>
            {entry.critical.length} {entry.critical.length === 1 ? 'habilidade' : 'habilidades'} abaixo do critério
            <span className="mg-skills">
              {shown.map((s) => (
                <Link key={s.skill_code} className="mg-skill" to={href(s.link)} title={s.description}>
                  {s.skill_code} <span>{pct(s.percent)}</span>
                </Link>
              ))}
              {more > 0 && <span className="mg-skill mg-skill--more">+{more}</span>}
            </span>
          </li>
        )}
        {entry.hypothesis.length > 0 && (
          <li className="mg-facts--soft">
            {entry.hypothesis.length} {entry.hypothesis.length === 1 ? 'habilidade em hipótese' : 'habilidades em hipótese'} (pode ser dificuldade; falta confirmar)
          </li>
        )}
      </ul>

      <div className="mg-card__actions">
        {diagnosisOn && (
          <Link className="pe-btn pe-btn--primary" to={href(`/diagnostico?visao=turma&turma=${encodeURIComponent(entry.classId)}`)}>
            Ver os alunos e agir
          </Link>
        )}
        <Link className="pe-btn pe-btn--ghost" to={href(`/relatorios?turma=${encodeURIComponent(entry.classId)}`)}>
          Notas da turma
        </Link>
      </div>

      {evidence.length > 0 && (
        <details className="mgmt-details mg-why">
          <summary>Por que este alerta</summary>
          {evidence.map((sg) => (
            <div key={sg.kind} className="mg-why__block">
              <p className="mg-why__kind">{signalLabel(sg.kind)}</p>
              <EvidenceList items={sg.evidence} />
            </div>
          ))}
        </details>
      )}
    </li>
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

/** O que é para acompanhar, recolhido: não pede ação agora. */
function FollowUp({ data, href }) {
  const critical = data.critical_skills ?? []
  const hypothesis = data.hypothesis_skills ?? []
  return (
    <section className="mg-follow" aria-label="Acompanhar">
      <h2 className="mg-h2">Acompanhar</h2>
      <details className="pe-card mg-fold" data-testid="mgmt-critical">
        <summary>
          <IconChevronDown className="rp-note__chev" aria-hidden="true" />
          Habilidades em dificuldade na escola <span className="mg-fold__count">{critical.length}</span>
        </summary>
        <SkillList list={critical} cut={data.thresholds?.small_sample} href={href} empty="Nenhuma habilidade com dificuldade identificada no ano, com evidência suficiente." />
      </details>
      <details className="pe-card mg-fold" data-testid="mgmt-hypothesis">
        <summary>
          <IconChevronDown className="rp-note__chev" aria-hidden="true" />
          Hipóteses de dificuldade <span className="mg-fold__count">{hypothesis.length}</span>
        </summary>
        <p className="mgmt-hint">
          Acerto entre {data.criteria?.difficulty_below ?? 50}% e {data.criteria?.hypothesis_below ?? 70}%: pode ser dificuldade, mas ainda é hipótese. Vale mais uma avaliação dessas habilidades.
        </p>
        <SkillList list={hypothesis} cut={data.thresholds?.small_sample} href={href} hypothesis empty="Nenhuma hipótese de dificuldade no ano." />
      </details>
      <Trends data={data} href={href} />
    </section>
  )
}

function SkillList({ list, cut, href, empty, hypothesis = false }) {
  if (list.length === 0) return <p className="rp-empty__desc mg-left">{empty}</p>
  return (
    <ul className="rp-skills">
      {list.map((s) => (
        <li key={s.skill_code} className="rp-skill mg-skillrow">
          <span className="rp-skill__code">{s.skill_code}</span>
          <span className="rp-skill__desc">
            {s.description}
            <span className="mg-skillrow__meta">
              {(s.classes ?? []).map((c) => `${c.class_name} ${pct(c.percent)}`).join(' · ')}
              {s.students_in_difficulty != null && ` · ${s.students_in_difficulty} de ${s.students} alunos em dificuldade`}
              <SmallSample students={s.students} cut={cut} />
            </span>
          </span>
          <span className="mg-skillrow__end">
            <span className={`pe-tag pe-tag--${hypothesis ? 'warning' : 'negative'}`}>{pct(s.percent)}</span>
            <Link className="mgmt-link" to={href(s.link)}>Ver as questões</Link>
          </span>
        </li>
      ))}
    </ul>
  )
}

function Trends({ data, href }) {
  const sections = trendSections(data.trends)
  const prev = data.previous?.name
  // Sem nota no período anterior, toda linha diria "Sem comparação".
  const comparable = (data.trends ?? []).some((t) => t.direction !== 'sem_dados')
  return (
    <details className="pe-card mg-fold" data-testid="mgmt-trends">
      <summary>
        <IconChevronDown className="rp-note__chev" aria-hidden="true" />
        Tendências {prev ? `contra o ${prev.toLowerCase()}` : ''}
      </summary>
      {!comparable ? (
        <p className="rp-empty__desc mg-left">
          {prev ? `Sem notas no ${prev.toLowerCase()} para comparar com o ${data.period.name.toLowerCase()}.` : 'Ainda não há período anterior para comparar.'}
        </p>
      ) : (
        <>
          <p className="mgmt-hint">Variação de {score(data.thresholds.trend_min)} ponto ou mais conta como alta ou queda.</p>
          <div className="mgmt-table-wrap">
            <table className="diag-table mgmt-table mgmt-table--trends">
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
                        <span className={`pe-tag pe-tag--${d.tone === 'bad' ? 'negative' : d.tone === 'good' ? 'positive' : 'neutral'}`}>{d.arrow} {d.label}</span>
                      </td>
                      <td data-label="Cuidado" className="mgmt-caveat-cell">{caveats.length ? caveats.join('. ') : '—'}</td>
                    </tr>
                  )
                }))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </details>
  )
}
