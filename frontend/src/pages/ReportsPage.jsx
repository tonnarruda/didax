import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { downloadReportPDF, getReport } from '../api/analytics.js'
import { getBNCCCoverage } from '../api/reports.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { REPORTS, compareAfterPeriodChange, filtersFor, isReport, refTarget } from '../lib/reports.js'
import './ModulePages.css'
import './ReportsPage.css'

/**
 * Relatórios (F1-12): seis relatórios do serviço único de indicadores, com
 * os mesmos filtros e o PDF da mesma tabela (F1-13). A cobertura BNCC segue
 * abaixo, com os filtros dela.
 */
export default function ReportsPage() {
  const { href } = useRole()
  const [params, setParams] = useSearchParams()
  const kind = isReport(params.get('relatorio')) ? params.get('relatorio') : 'turma'
  const f = {
    period: params.get('periodo') ?? '', classId: params.get('turma') ?? '', subject: params.get('disciplina') ?? '',
    teacherId: params.get('professor') ?? '', studentId: params.get('aluno') ?? '',
    compare: params.get('comparar') ?? '',
  }
  const comparing = kind === 'comparativo'
  const set = (changes) => {
    const next = new URLSearchParams(params)
    for (const [k, v] of Object.entries(changes)) {
      if (v) next.set(k, v)
      else next.delete(k)
    }
    setParams(next, { replace: true })
  }
  const query = filtersFor(kind, f)
  const { data, error, loading, reload } = useAsync((signal) => getReport(kind, query, signal), {
    deps: [kind, query.period, query.compare, f.classId, f.subject, f.teacherId, f.studentId],
  })
  // Entre anos as turmas são outras (F1-18): sem filtro de turma.
  // A API omite same_year quando é falso: ausente também é entre anos.
  const crossYear = comparing && Boolean(data) && !data.same_year
  const [pdf, setPdf] = useState({ busy: false, error: null })
  const onPdf = async () => {
    setPdf({ busy: true, error: null })
    try {
      await downloadReportPDF(kind, query)
      setPdf({ busy: false, error: null })
    } catch (err) {
      setPdf({ busy: false, error: err })
    }
  }
  const studentName = data?.student_name || 'aluno'

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Relatórios</h1>
          <p className="page-head__subtitle">Desempenho por turma, disciplina, aluno, avaliação, professor e período, e cobertura BNCC.</p>
        </div>
      </header>

      <nav className="reports-tabs" role="tablist" aria-label="Relatórios">
        {REPORTS.map((r) => (
          <button key={r.id} type="button" role="tab" aria-selected={kind === r.id}
            className={`reports-tab${kind === r.id ? ' reports-tab--active' : ''}`}
            onClick={() => set({ relatorio: r.id, ...(r.id !== 'avaliacao' ? { aluno: '' } : {}) })}>
            {r.label}
          </button>
        ))}
      </nav>

      <div className="module-toolbar reports-filters">
        <label className="reports-filter">
          <span>Período</span>
          <select className="module-select" value={kind === 'evolucao' ? '' : (f.period || data?.period?.id || '')}
            onChange={(e) => set({ periodo: e.target.value, ...(comparing ? { comparar: compareAfterPeriodChange(e.target.value, f.compare) } : {}) })}
            disabled={!data || kind === 'evolucao'}>
            {kind === 'evolucao' && <option value="">Ano letivo inteiro</option>}
            {kind !== 'evolucao' && (data?.periods ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
        </label>
        {comparing && (
          <label className="reports-filter">
            <span>Comparar com</span>
            <select className="module-select" aria-label="Comparar com" value={f.compare || data?.compare?.id || ''}
              onChange={(e) => set({ comparar: e.target.value })} disabled={!data}>
              {(data?.compare_options ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
          </label>
        )}
        <label className="reports-filter" title={crossYear ? 'Entre anos letivos as turmas são outras: compare por série ou disciplina.' : undefined}>
          <span>Turma</span>
          <select className="module-select" value={crossYear ? '' : f.classId} onChange={(e) => set({ turma: e.target.value })} disabled={!data || crossYear}>
            <option value="">Todas</option>
            {(data?.options?.classes ?? []).map((c) => <option key={c.id} value={c.id}>{c.label}</option>)}
          </select>
        </label>
        <label className="reports-filter">
          <span>Disciplina</span>
          <select className="module-select" value={f.subject} onChange={(e) => set({ disciplina: e.target.value })} disabled={!data}>
            <option value="">Todas</option>
            {(data?.options?.subjects ?? []).map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
        </label>
        {(data?.options?.teachers ?? []).length > 1 && (
          <label className="reports-filter">
            <span>Professor</span>
            <select className="module-select" value={f.teacherId} onChange={(e) => set({ professor: e.target.value })}>
              <option value="">Todos</option>
              {data.options.teachers.map((t) => <option key={t.id} value={t.id}>{t.label}</option>)}
            </select>
          </label>
        )}
        <button type="button" className="btn btn--ghost reports-pdf" onClick={onPdf} disabled={!data || pdf.busy}>
          {pdf.busy ? 'Gerando PDF…' : 'Baixar PDF'}
        </button>
      </div>

      {f.studentId && (
        <p className="reports-chip" data-testid="student-filter">
          Notas de <strong>{studentName}</strong> por avaliação
          <button type="button" className="reports-chip__close" aria-label="Tirar o filtro de aluno" onClick={() => set({ aluno: '', relatorio: 'aluno' })}>×</button>
        </p>
      )}
      {pdf.error && <PanelError error={pdf.error} onRetry={onPdf} />}

      <section className="card module-card" aria-label={data?.title ?? 'Relatório'} data-testid={`report-${kind}`}>
        {loading && !data && <PanelLoading rows={5} />}
        {error && <PanelError error={error} onRetry={reload} />}
        {data && !error && <ReportTable report={data} href={href} onStudent={(id) => set({ relatorio: 'avaliacao', aluno: id })} loading={loading} />}
      </section>

      <CoverageSection classId={f.classId} />
    </div>
  )
}

// Em destaque só o número que motivou o alerta, e não a linha inteira.
const ALERT_COLUMNS = new Set(['Média', 'Situação'])

function ReportTable({ report, href, onStudent, loading }) {
  return (
    <div className={loading ? 'reports-loading' : ''} aria-busy={loading}>
      <header className="reports-head">
        <h2 className="class-panel__title">{report.title}</h2>
        <p className="reports-stat__foot">{report.subtitle}</p>
      </header>
      <dl className="reports-summary">
        {report.summary.map((s) => (
          <div key={s.label}>
            <dt>{s.label}</dt>
            <dd>{s.value}</dd>
          </div>
        ))}
      </dl>
      {report.rows.length === 0 ? (
        <PanelEmpty message={report.empty ? 'Sem dados suficientes neste recorte: nenhum aluno tem nota corrigida.' : 'Nada neste recorte.'} />
      ) : (
        <div className="reports-table__wrap">
          <table className={`reports-table${report.kind === 'comparativo' ? ' reports-table--compare' : ''}`}>
            <thead>
              <tr>
                {report.columns.map((c) => <th key={c.label} scope="col" className={c.numeric ? 'num' : ''}>{c.label}</th>)}
              </tr>
            </thead>
            <tbody>
              {report.rows.map((row) => (
                <tr key={row.key} className={row.alert ? 'reports-table__alert' : ''}>
                  {row.cells.map((cell, i) => {
                    const col = report.columns[i]
                    const content = i === 0 ? <FirstCell row={row} cell={cell} href={href} onStudent={onStudent} /> : cell
                    return i === 0
                      ? <th key={col.label} scope="row">{content}</th>
                      : <td key={col.label} data-label={col.label} className={[col.numeric ? 'num' : '', row.alert && (col.alert || ALERT_COLUMNS.has(col.label)) ? 'reports-table__neg' : ''].filter(Boolean).join(' ')}>{content}</td>
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <p className="reports-note">{report.note}</p>
    </div>
  )
}

function FirstCell({ row, cell, href, onStudent }) {
  const target = refTarget(row.ref)
  if (!target) return cell
  if (target.path) return <Link to={href(target.path)}>{cell}</Link>
  return (
    <button type="button" className="reports-link" onClick={() => onStudent(target.studentId)}>
      {cell}
    </button>
  )
}

function CoverageSection({ classId }) {
  const [year, setYear] = useState(() => String(new Date().getFullYear()))
  const [bimester, setBimester] = useState(() => {
    const m = new Date().getMonth() + 1
    if (m >= 2 && m <= 4) return '1'
    if (m >= 5 && m <= 7) return '2'
    if (m >= 8 && m <= 10) return '3'
    return '4'
  })
  const coverage = useAsync(
    (signal) => getBNCCCoverage({ classId, year, bimester }, signal),
    { deps: [classId, year, bimester] },
  )
  return (
    <section className="card module-card">
      <header className="reports-coverage__head">
        <h2 className="class-panel__title">Cobertura BNCC no bimestre</h2>
        <div className="reports-coverage__filters">
          <select className="module-select" aria-label="Ano" value={year} onChange={(e) => setYear(e.target.value)}>
            {[0, 1].map((offset) => {
              const value = String(new Date().getFullYear() - offset)
              return <option key={value} value={value}>{value}</option>
            })}
          </select>
          <select className="module-select" aria-label="Bimestre" value={bimester} onChange={(e) => setBimester(e.target.value)}>
            <option value="1">1º bimestre</option>
            <option value="2">2º bimestre</option>
            <option value="3">3º bimestre</option>
            <option value="4">4º bimestre</option>
          </select>
        </div>
      </header>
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
  )
}
