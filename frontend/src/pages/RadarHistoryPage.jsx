import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { getHistory } from '../api/radar.js'
import { IconArrowRight, IconPlus, IconReports } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { DiagCard, QuickAction } from '../components/radar/DiagnosisParts.jsx'
import HistoryChart from '../components/radar/HistoryChart.jsx'
import RadarFilters from '../components/radar/RadarFilters.jsx'
import { Banner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { downloadCSV } from '../lib/csv.js'
import { coverage, historyRows, historySummary, names, reading, shortPeriod } from '../lib/classEvolution.js'
import { score } from '../lib/management.js'
import { canRadar } from '../lib/radar.js'
import { studentsCount } from '../lib/pendingInterventions.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './RadarOverviewPage.css'
import './DiagnosisPage.css'
import './RadarHistoryPage.css'

const ROWS = 10

/**
 * Evolução histórica: quatro números do último período com nota, a média de
 * cada turma período a período e o que fazer com a que está abaixo da mínima.
 * As médias são as dos relatórios. A tela é a mesma para professor, coordenação e
 * direção; muda só o que cada um pode fazer.
 */
export default function RadarHistoryPage() {
  const { user } = useAuth()
  const { href } = useRole()
  useDocumentTitle('Evolução histórica · Radar')
  const role = user?.role ?? 'professor'
  const [params, setParams] = useSearchParams()
  const classId = params.get('turma') ?? ''
  const subject = params.get('disciplina') ?? ''
  const set = (key, v) => setParams((old) => {
    const next = new URLSearchParams(old)
    if (v) next.set(key, v)
    else next.delete(key)
    return next
  }, { replace: true })
  const { data, error, loading, reload } = useAsync((signal) => getHistory({ classId, subject }, signal), { deps: [classId, subject] })
  const s = data && historySummary(data)
  const studentsHref = (id, extra = {}) => href(`/radar/diagnostico?${new URLSearchParams({ visao: 'aluno', turma: id, ...(subject && { disciplina: subject }), ...extra })}`)

  return (
    <div className="pe pl ov">
      <RadarFilters
        classes={{ value: classId, options: (data?.options.classes ?? []).map((c) => ({ value: c.id, label: c.label })), onChange: (v) => set('turma', v) }}
        subject={{ value: subject, options: data?.options.subjects ?? [], onChange: (v) => set('disciplina', v) }}
        exporting={{ disabled: !s, title: 'Baixar as médias em planilha (CSV)', onExport: () => downloadCSV(`evolucao ${data.year} ${subject}`, historyRows(data, s)) }} />

      {error && data && <Banner tone="error">Não foi possível atualizar. <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button></Banner>}
      {!s && (
        <section className="pe-card" data-testid="radar-history">
          {!data && !error && <PanelLoading rows={6} label="Carregando a evolução" />}
          {error && !data && <PanelError error={error} onRetry={reload} />}
          {data && <PanelEmpty message="Ainda não há avaliações corrigidas neste ano. A média de cada turma aparece aqui, período a período." />}
        </section>
      )}
      {s && (
        <div className="ov-body" aria-busy={loading}>
          <Numbers data={data} s={s} />
          <div className="ov-grid">
            <section className="pe-card ov-panel" aria-labelledby="hs-title" data-testid="radar-history">
              <header>
                <h2 className="rd-title" id="hs-title">Evolução por período ({data.year})</h2>
                <p className="rd-muted">Acompanhamento de médias por turma ao longo do ano letivo</p>
              </header>
              <HistoryChart data={data} s={s} />
              <Averages data={data} s={s} />
              <p className="hs-note">Linha tracejada: média mínima da escola ({score(data.min_grade)}). “—” indica período sem nota, não zero.</p>
            </section>
            <Action data={data} s={s} role={role} followed={canRadar(user, 'intervencoes')} href={href} studentsHref={studentsHref} />
          </div>
        </div>
      )}
    </div>
  )
}

function Numbers({ data, s }) {
  const min = score(data.min_grade)
  const cov = coverage(data)
  const n = (k) => `${k} ${k === 1 ? 'turma' : 'turmas'}`
  const with1 = (rows) => (rows.length === 1 ? `${rows[0].name} · ${score(rows[0].average)}` : names(rows))
  return (
    <div className="ov-kpis" data-testid="history-numbers">
      <DiagCard title={`Média geral (${shortPeriod(s.period.name)})`} chip={`Média mínima: ${min}`} value={score(s.average)} testid="history-average"
        tip="Média das médias dos alunos, cada um uma vez. Turma maior pesa mais, como nos relatórios." sub={s.graded.length === 1 ? s.graded[0].name : 'Média combinada das turmas'} />
      <DiagCard title={`Na média (${min})`} tone="info" chip={s.ok.length === 1 && s.graded.length > 1 && s.ok[0].name} value={`${s.ok.length} de ${n(s.graded.length)}`} testid="history-ok"
        sub={s.ok.length === 0 ? 'Nenhuma atingiu a mínima' : with1(s.ok)} />
      <DiagCard title="Abaixo da mínima" tone={s.low.length > 0 ? 'bad' : 'good'} chip={s.low.length > 0 ? 'Crítico' : 'Em dia'} alert={s.low.length > 0} value={s.low.length > 0 ? n(s.low.length) : 'Nenhuma'} testid="history-low"
        sub={s.low.length === 0 ? `Entre as turmas com nota no ${s.period.name}` : with1(s.low)} />
      <DiagCard title="Cobertura de notas" tone={cov.ok ? 'good' : 'warn'} chip={cov.ok ? 'Em dia' : 'Atenção'} value={cov.value} sub={cov.text} testid="history-coverage" />
    </div>
  )
}

function StatusChip({ row }) {
  if (row.average === null) return <span className="diag-pill diag-pill--muted">Sem nota</span>
  return <span className={`diag-pill ${row.low ? 'diag-pill--neg' : 'hs-pill'}`}>{row.low ? 'Abaixo da mínima' : 'Na média'} · {score(row.average)}</span>
}

function Averages({ data, s }) {
  const [all, setAll] = useState(false)
  const rows = all ? s.rows : s.rows.slice(0, ROWS)
  return (
    <>
      <div className="hs-scroll">
        <table className="hs-table">
          <thead>
            <tr><th scope="col">Turma</th>{data.periods.map((p) => <th key={p.id} scope="col">{p.name}</th>)}<th scope="col">Situação</th></tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.id}>
                <th scope="row">{r.name}</th>
                {r.points.map((p) => (
                  <td key={p.period_id} data-label={p.name}>
                    <span>{p.average === null ? '—' : <><b>{score(p.average)}</b> ({studentsCount(p.students)})</>}</span>
                  </td>
                ))}
                <td data-label="Situação"><StatusChip row={r} /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {s.rows.length > ROWS && <button type="button" className="rd-more" aria-expanded={all} onClick={() => setAll((v) => !v)}>{all ? 'Mostrar menos' : `Ver as ${s.rows.length} turmas`}</button>}
    </>
  )
}

function Action({ data, s, role, followed, href, studentsHref }) {
  const min = score(data.min_grade)
  const read = reading(data, s)
  const creates = read.action && followed && (role === 'professor' || role === 'coordenador')
  const room = read.room
  return (
    <section className="pe-card ov-panel" aria-labelledby="hs-action">
      <h2 className="rd-title" id="hs-action">Análise e Ação Recomendada</h2>
      <div className="ov-box hs-box" data-testid="history-compare">
        <div>
          <h3>Comparativo no {s.period.name}</h3>
          <p className="rd-muted">Desempenho em relação à média mínima ({min})</p>
        </div>
        <ul className="hs-bars" style={{ '--hs-min': `${data.min_grade * 10}%` }}>
          {s.drawn.map((r) => (
            <li key={r.id}>
              <span className="hs-bars__name">{r.name}</span><span><b>{score(r.average)}</b> / 10</span>
              <span className="hs-bars__track" aria-hidden="true"><span className={r.low ? 'hs-fill--low' : 'hs-fill--ok'} style={{ width: `${r.average * 10}%` }} /></span>
              <span className={`hs-bars__note${r.low ? ' ov-text--bad' : ''}`}>{r.low ? 'Abaixo da mínima' : r.average > data.min_grade ? 'Acima da média' : 'Na média'}</span>
            </li>
          ))}
        </ul>
        <p className="hs-bars__meta" style={{ '--hs-min': `${data.min_grade * 10}%` }} aria-hidden="true"><span>Média {min}</span></p>
        {s.hidden > 0 && <p className="rd-muted">As {s.drawn.length} menores médias. As outras estão na tabela.</p>}
      </div>
      <QuickAction plain title="Leitura rápida e ação" icon={<IconReports />} text={read.text}>
        {creates && <Link className="pe-btn pe-btn--primary" to={studentsHref(room.id, { criar: '1' })}><IconPlus /> Criar plano de intervenção ({room.name})</Link>}
        {read.action && followed && !creates && (
          <Link className="pe-btn pe-btn--secondary" to={href(`/radar/intervencoes/sem-intervencao?turma=${encodeURIComponent(room.id)}`)}>Ver alunos sem intervenção ({room.name})</Link>
        )}
        {room && <Link className="dg-quick__link" to={followed ? studentsHref(room.id) : href(`/turmas/${encodeURIComponent(room.id)}`)}>{followed ? `Ver detalhes dos alunos: ${room.name}` : `Ver a turma: ${room.name}`} <IconArrowRight /></Link>}
      </QuickAction>
    </section>
  )
}
