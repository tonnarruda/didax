import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { downloadReportPDF, getReport } from '../api/analytics.js'
import { listClasses } from '../api/classes.js'
import { getBNCCCoverage } from '../api/reports.js'
import { IconChevronDown, IconDownload, IconReports } from '../components/icons/Icons.jsx'
import { SectionCard, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import ClassAnalysis from '../components/ClassAnalysis.jsx'
import InfoTip from '../components/InfoTip.jsx'
import SmallSample from '../components/SmallSample.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { belowCut, explain } from '../lib/indicatorTerms.js'
import { REPORTS, compareAfterPeriodChange, filtersFor, isReport, refTarget } from '../lib/reports.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './ReportsPage.css'

/**
 * Relatórios (F1-12): os recortes do serviço único de indicadores, com os
 * mesmos filtros e o PDF da mesma tabela (F1-13), e a cobertura BNCC.
 *
 * Organização (2026-12-09), pensando em quem abre para achar um problema e
 * mandar para alguém:
 * - filtros e indicadores uma vez só, no topo: valem para qualquer recorte
 *   (antes o resumo se repetia dentro de cada relatório);
 * - a cobertura BNCC é uma aba, com o período dela (antes ficava embaixo de
 *   todo relatório com um segundo seletor de bimestre, e os dois períodos
 *   se misturavam na leitura);
 * - linhas sem nota no período ficam recolhidas;
 * - no celular a tabela vira lista de cartões (rótulo e valor por linha).
 */

const COVERAGE = { id: 'bncc', label: 'Cobertura BNCC' }
// Só do professor: ficava no início dele até a F-03.
const ANALYSIS = { id: 'analise', label: 'Análise da turma' }
// Recortes em que linha sem nota no período é ruído (turma, disciplina e
// professor sem nenhuma avaliação corrigida).
const COLLAPSE_EMPTY = new Set(['turma', 'disciplina', 'professor'])
const EMPTY_NOUN = { turma: ['turma', 'turmas'], disciplina: ['disciplina', 'disciplinas'], professor: ['professor', 'professores'] }
const NONE_WITH_GRADE = { turma: 'Nenhuma turma com nota', disciplina: 'Nenhuma disciplina com nota', professor: 'Nenhum professor com nota' }
// Em destaque só o número que motivou o alerta, e não a linha inteira.
const ALERT_COLUMNS = new Set(['Média', 'Situação'])

export default function ReportsPage() {
  const { href } = useRole()
  const { user } = useAuth()
  const isTeacher = user?.role === 'professor'
  const [params, setParams] = useSearchParams()
  const raw = params.get('relatorio')
  const coverageTab = raw === COVERAGE.id
  const analysisTab = raw === ANALYSIS.id && isTeacher
  const ownTab = coverageTab || analysisTab
  const kind = isReport(raw) ? raw : 'turma'
  const f = {
    period: params.get('periodo') ?? '', classId: params.get('turma') ?? '', subject: params.get('disciplina') ?? '',
    teacherId: params.get('professor') ?? '', studentId: params.get('aluno') ?? '',
    compare: params.get('comparar') ?? '',
    // Só alunos abaixo da média mínima (filtro da tela: o PDF continua com a lista toda).
    attention: params.get('atencao') === '1',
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
  const { data, error, loading, reload } = useAsync(
    (signal) => (ownTab ? Promise.resolve(null) : getReport(kind, query, signal)),
    { deps: [ownTab, kind, query.period, query.compare, f.classId, f.subject, f.teacherId, f.studentId] },
  )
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
  const tabs = [...REPORTS, COVERAGE, ...(isTeacher ? [ANALYSIS] : [])]
  const activeTab = coverageTab ? COVERAGE.id : analysisTab ? ANALYSIS.id : kind
  const hint = coverageTab
    ? 'Habilidades da BNCC que já apareceram em planos publicados no bimestre.'
    : analysisTab ? 'Média, alunos abaixo da média mínima, conteúdo com mais erro e evolução de uma turma no período atual.' : REPORTS.find((r) => r.id === kind)?.hint

  return (
    <div className="pe pl rp">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Relatórios</h1>
          <p className="pl-head__sub">Desempenho por turma, disciplina, aluno, avaliação e professor, ao longo do ano, e cobertura da BNCC.</p>
        </div>
        {!ownTab && (
          <button type="button" className="pe-btn pe-btn--secondary" onClick={onPdf} disabled={!data || pdf.busy}>
            {pdf.busy ? <Spinner /> : <IconDownload />} {pdf.busy ? 'Gerando PDF…' : 'Baixar PDF'}
          </button>
        )}
      </div>

      {pdf.error && (
        <Banner tone="error" onClose={() => setPdf({ busy: false, error: null })} autoCloseMs={0}>
          {pdf.error.userMessage || 'Não foi possível gerar o PDF.'}{' '}
          <button type="button" className="banner__inline" onClick={onPdf}>Tentar de novo</button>
        </Banner>
      )}

      <div className="pl-tabs-row">
        <Tabs
          tabs={tabs.map((r) => ({ id: r.id, label: r.label }))}
          active={activeTab}
          idPrefix="relatorio"
          label="Relatórios"
          panels={false}
          className="pe-tabs pl-tabs"
          onChange={(id) => set({ relatorio: id === 'turma' ? '' : id, atencao: '', ...(id !== 'avaliacao' ? { aluno: '' } : {}) })}
        />
      </div>
      {hint && <p className="rp-hint">{hint}</p>}

      {analysisTab ? (
        <ClassAnalysis classId={f.classId} onClass={(id) => set({ turma: id })} />
      ) : coverageTab ? (
        <CoverageSection classId={f.classId} onClass={(id) => set({ turma: id })} />
      ) : (
        <>
          <div className="pl-tools rp-filters">
            <div className="pl-filters">
              {kind !== 'evolucao' && (data?.periods ?? []).length > 0 && (
                <FilterSelect
                  label="Período"
                  value={f.period || data?.period?.id || ''}
                  options={data.periods.map((p) => ({ value: p.id, label: p.name }))}
                  onChange={(v) => set({ periodo: v, ...(comparing ? { comparar: compareAfterPeriodChange(v, f.compare) } : {}) })}
                />
              )}
              {kind === 'evolucao' && <span className="rp-static">Ano letivo inteiro</span>}
              {comparing && (data?.compare_options ?? []).length > 0 && (
                <FilterSelect
                  label="Comparar com"
                  value={f.compare || data?.compare?.id || ''}
                  options={data.compare_options.map((p) => ({ value: p.id, label: `Comparar com ${p.name}` }))}
                  onChange={(v) => set({ comparar: v })}
                />
              )}
              {!crossYear && (data?.options?.classes ?? []).length > 0 && (
                <FilterSelect
                  label="Turma"
                  value={f.classId}
                  options={data.options.classes.map((c) => ({ value: c.id, label: c.label }))}
                  onChange={(v) => set({ turma: v })}
                />
              )}
              {(data?.options?.subjects ?? []).length > 0 && (
                <FilterSelect
                  label="Disciplina"
                  value={f.subject}
                  options={data.options.subjects.map((s) => ({ value: s, label: s }))}
                  onChange={(v) => set({ disciplina: v })}
                />
              )}
              {(data?.options?.teachers ?? []).length > 1 && (
                <FilterSelect
                  label="Professor"
                  value={f.teacherId}
                  options={data.options.teachers.map((t) => ({ value: t.id, label: t.label }))}
                  onChange={(v) => set({ professor: v })}
                />
              )}
            </div>
          </div>
          {crossYear && <p className="rp-hint">Entre anos letivos as turmas são outras: compare por série ou disciplina.</p>}

          {f.studentId && (
            <p className="reports-chip" data-testid="student-filter">
              Notas de <strong>{studentName}</strong> por avaliação
              <button type="button" className="reports-chip__close" aria-label="Tirar o filtro de aluno" onClick={() => set({ aluno: '', relatorio: 'aluno' })}>×</button>
            </p>
          )}

          {loading && !data && (
            <p role="status" className="pe-loading pl-loading">
              <Spinner /> Carregando o relatório…
            </p>
          )}
          {error && (
            <Banner tone="error">
              {error.userMessage || 'Não foi possível carregar o relatório.'}{' '}
              <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
            </Banner>
          )}

          {data && !error && (
            <>
              <Summary report={data} onAttention={kind !== 'aluno' && !comparing ? () => set({ relatorio: 'aluno', aluno: '', atencao: '1' }) : null} />
              <SectionCard
                title={data.title}
                className={`rp-card${loading ? ' reports-loading' : ''}`}
                action={<span className="rp-sub">{data.subtitle}</span>}
              >
                <div aria-busy={loading} aria-label={data.title} data-testid={`report-${kind}`}>
                  <ReportTable
                    report={data}
                    kind={kind}
                    href={href}
                    attention={kind === 'aluno' && f.attention}
                    onAttention={(on) => set({ atencao: on ? '1' : '' })}
                    onStudent={(id) => set({ relatorio: 'avaliacao', aluno: id, atencao: '' })}
                  />
                  {data.note && (
                    <details className="rp-note">
                      <summary>
                        <IconChevronDown className="rp-note__chev" aria-hidden="true" /> Como calculamos
                      </summary>
                      <p>{data.note}</p>
                    </details>
                  )}
                </div>
              </SectionCard>
            </>
          )}
        </>
      )}
    </div>
  )
}

/**
 * Indicadores do recorte, uma vez só e acima do relatório. Alunos abaixo da média mínima leva
 * à lista de alunos: é o número que pede ação.
 */
function Summary({ report, onAttention }) {
  return (
    <dl className="rp-kpis">
      {report.summary.map((s) => {
        const attention = onAttention && s.key === 'attention' && String(s.value) !== '0'
        return (
          <div key={s.label} className={`rp-kpi${attention ? ' rp-kpi--alert' : ''}`}>
            <dt>{s.label}<InfoTip label={s.label} text={explain(s.key, { minGrade: report.min_grade })} /></dt>
            <dd>{s.value}</dd>
            {s.base && <span className="rp-kpi__base">{s.base}</span>}
            {s.small_sample && <SmallSample cut={report.small_sample} block />}
            {attention && (
              <button type="button" className="rp-kpi__go" onClick={onAttention}>Ver os alunos</button>
            )}
          </div>
        )
      })}
    </dl>
  )
}

function ReportTable({ report, kind, href, onStudent, attention, onAttention }) {
  const [showEmpty, setShowEmpty] = useState(false)
  const alertCount = report.rows.filter((row) => row.alert).length
  const meanIdx = report.columns.findIndex((c) => c.label === 'Média')
  const isEmptyRow = (row) => COLLAPSE_EMPTY.has(kind) && meanIdx > 0 && String(row.cells[meanIdx]).trim() === '—'
  const filled = report.rows.filter((row) => !isEmptyRow(row))
  const empty = report.rows.filter(isEmptyRow)
  const rows = (showEmpty ? report.rows : filled).filter((row) => !attention || row.alert)
  const noun = EMPTY_NOUN[kind] ?? ['linha', 'linhas']

  if (report.rows.length === 0) {
    return (
      <div className="rp-empty">
        <IconReports className="pl-empty__icon" />
        <p className="rp-empty__title">{report.empty ? 'Sem dados suficientes neste recorte' : 'Nada neste recorte'}</p>
        <p className="rp-empty__desc">
          {report.empty ? 'Nenhum aluno tem nota corrigida com esses filtros. Troque o período ou a turma.' : 'Troque os filtros para ver outro recorte.'}
        </p>
      </div>
    )
  }

  return (
    <>
      {kind === 'aluno' && alertCount > 0 && (
        <div className="rp-seg" role="radiogroup" aria-label="Quais alunos mostrar">
          {[[false, `Todos (${report.rows.length})`], [true, `${belowCut(report.min_grade)} (${alertCount})`]].map(([on, label]) => (
            <button key={label} type="button" role="radio" aria-checked={attention === on} className={`rp-seg__opt${attention === on ? ' is-on' : ''}`} onClick={() => onAttention(on)}>
              {label}
            </button>
          ))}
        </div>
      )}
      {filled.length === 0 && !showEmpty && (
        <div className="rp-empty">
          <IconReports className="pl-empty__icon" />
          <p className="rp-empty__title">{NONE_WITH_GRADE[kind]} neste período</p>
          <p className="rp-empty__desc">As médias aparecem quando houver avaliação corrigida. Troque o período ou confira as correções pendentes.</p>
        </div>
      )}
      {rows.length > 0 && (
        <div className="reports-table__wrap">
          <table className={`reports-table rp-table${report.kind === 'comparativo' ? ' reports-table--compare' : ''}`}>
            <thead>
              <tr>
                {report.columns.map((c) => <th key={c.label} scope="col" className={c.numeric ? 'num' : ''}>{c.label}</th>)}
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.key} className={[row.alert ? 'reports-table__alert' : '', isEmptyRow(row) ? 'rp-row--empty' : ''].filter(Boolean).join(' ')}>
                  {row.cells.map((cell, i) => {
                    const col = report.columns[i]
                    // No comparativo a primeira coluna é o recorte; o nome é a segunda.
                    const small = row.small_sample && i === (report.kind === 'comparativo' ? 1 : 0)
                    const value = i === 0 ? <FirstCell row={row} cell={cell} href={href} onStudent={onStudent} /> : cell
                    const content = small ? <>{value}<SmallSample cut={report.small_sample} /></> : value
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
      {empty.length > 0 && (
        <button type="button" className="rp-more" aria-expanded={showEmpty} onClick={() => setShowEmpty((v) => !v)}>
          {showEmpty
            ? `Esconder ${empty.length === 1 ? noun[0] : noun[1]} sem nota`
            : `${empty.length} ${empty.length === 1 ? `${noun[0]} sem nota` : `${noun[1]} sem nota`} neste período · mostrar`}
        </button>
      )}
    </>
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

function currentBimester() {
  const m = new Date().getMonth() + 1
  if (m >= 2 && m <= 4) return '1'
  if (m >= 5 && m <= 7) return '2'
  if (m >= 8 && m <= 10) return '3'
  return '4'
}

function CoverageSection({ classId, onClass }) {
  const [year, setYear] = useState(() => String(new Date().getFullYear()))
  const [bimester, setBimester] = useState(currentBimester)
  const classes = useAsync((signal) => listClasses(signal))
  const coverage = useAsync(
    (signal) => getBNCCCoverage({ classId, year, bimester }, signal),
    { deps: [classId, year, bimester] },
  )
  const select = (props, children) => (
    <div className="pe-select-wrap">
      <select className="pe-select module-select" {...props}>{children}</select>
      <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
    </div>
  )
  const covered = coverage.data?.covered ?? []
  const planned = coverage.data?.planned ?? []
  return (
    <>
      <div className="rp-coverage-filters">
        {select({ id: 'coverage-year', 'aria-label': 'Ano', value: year, onChange: (e) => setYear(e.target.value) },
          [0, 1].map((offset) => {
            const value = String(new Date().getFullYear() - offset)
            return <option key={value} value={value}>{value}</option>
          }))}
        {select({ id: 'coverage-bimester', 'aria-label': 'Bimestre', value: bimester, onChange: (e) => setBimester(e.target.value) }, (
          <>
            <option value="1">1º bimestre</option>
            <option value="2">2º bimestre</option>
            <option value="3">3º bimestre</option>
            <option value="4">4º bimestre</option>
          </>
        ))}
        {(classes.data?.items ?? []).length > 0 && select({ id: 'coverage-class', 'aria-label': 'Turma', value: classId, onChange: (e) => onClass(e.target.value) }, (
          <>
            <option value="">Todas as turmas</option>
            {classes.data.items.map((c) => <option key={c.id} value={c.id}>{[c.name, c.subject].filter(Boolean).join(' · ')}</option>)}
          </>
        ))}
      </div>

      <SectionCard title="Cobertura BNCC no bimestre" action={covered.length > 0 && <span className="rp-sub">{coverage.data.covered_count} habilidade(s) em {coverage.data.plan_count} plano(s)</span>}>
        {coverage.loading && <p role="status" className="pe-loading"><Spinner /> Carregando a cobertura…</p>}
        {!coverage.loading && coverage.error && (
          <Banner tone="error">
            {coverage.error.userMessage || 'Não foi possível carregar a cobertura.'}{' '}
            <button type="button" className="banner__inline" onClick={coverage.reload}>Tentar de novo</button>
          </Banner>
        )}
        {!coverage.loading && !coverage.error && covered.length === 0 && (
          <div className="rp-empty">
            <p className="rp-empty__title">Nenhuma habilidade coberta em planos publicados neste bimestre.</p>
            <p className="rp-empty__desc">A habilidade conta quando aparece num plano de aula publicado com aula no período.</p>
          </div>
        )}
        {!coverage.loading && !coverage.error && covered.length > 0 && (
          <ul className="rp-skills">
            {covered.map((skill) => (
              <li key={skill.code} className="rp-skill">
                <span className="rp-skill__code">{skill.code}</span>
                <span className="rp-skill__desc">{skill.description || 'Habilidade'}</span>
                <span className="rp-skill__meta">{skill.plan_count} {skill.plan_count === 1 ? 'plano' : 'planos'}</span>
              </li>
            ))}
          </ul>
        )}
      </SectionCard>

      {!coverage.loading && !coverage.error && planned.length > 0 && (
        <SectionCard
          title="Planejado para o período"
          action={<span className="rp-sub">{coverage.data.planned_covered_count} de {coverage.data.planned_count} já em aulas publicadas</span>}
        >
          <ul className="rp-skills" data-testid="coverage-planned">
            {planned.map((skill) => (
              <li key={skill.code} className="rp-skill">
                <span className="rp-skill__code">{skill.code}</span>
                <span className="rp-skill__desc">{skill.description || 'Habilidade'} · {skill.period}</span>
                <Tag tone={skill.covered ? 'positive' : 'warning'}>{skill.covered ? 'Coberta' : 'Pendente'}</Tag>
              </li>
            ))}
          </ul>
        </SectionCard>
      )}
    </>
  )
}
