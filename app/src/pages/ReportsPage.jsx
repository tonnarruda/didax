import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { IconDownload } from '../components/icons/Icons.jsx'
import { SectionCard } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { REPORT_TABS, formatScore, reportTab, summaryRows } from '../lib/reports.js'

export default function ReportsPage() {
  const [params, setParams] = useSearchParams()
  const tab = reportTab(params.get('relatorio'))
  const classId = params.get('turma') ?? ''
  const subject = params.get('disciplina') ?? ''
  const [classes, setClasses] = useState([])
  const [summary, setSummary] = useState(null)
  const [coverage, setCoverage] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [year, setYear] = useState(String(new Date().getFullYear()))
  const [bimester, setBimester] = useState('4')

  const set = (key, value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  useEffect(() => {
    request('/v1/classes').then((data) => setClasses(data.items ?? [])).catch(() => setClasses([]))
  }, [])

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        if (tab.id === 'bncc') {
          const query = new URLSearchParams({ year, bimester })
          if (classId) query.set('class_id', classId)
          const data = await request(`/v1/reports/bncc-coverage?${query}`)
          if (!cancelled) {
            setCoverage(data)
            setError('')
          }
        } else {
          const query = new URLSearchParams()
          if (classId) query.set('class_id', classId)
          if (subject) query.set('subject', subject)
          const data = await request(`/v1/reports/summary?${query}`)
          if (!cancelled) {
            setSummary(data)
            setError('')
          }
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [tab.id, classId, subject, year, bimester])

  const rows = summaryRows(tab.id, summary)
  const graded = rows.reduce((n, row) => n + row.graded, 0)

  async function download() {
    const query = new URLSearchParams()
    if (classId) query.set('class_id', classId)
    if (subject) query.set('subject', subject)
    const response = await fetch(`/v1/reports/summary/export?${query}`, { credentials: 'include' })
    if (!response.ok) return
    const blob = await response.blob()
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'relatorio.txt'
    link.click()
    URL.revokeObjectURL(url)
  }

  return (
    <div className="pe pl rp">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Relatórios</h1>
          <p className="pl-head__sub">Desempenho por turma, disciplina, aluno, avaliação e professor, ao longo do ano, e cobertura da BNCC.</p>
        </div>
        {tab.id !== 'bncc' ? (
          <button type="button" className="pe-btn pe-btn--secondary" onClick={download} disabled={!summary}>
            <IconDownload /> Baixar relatório
          </button>
        ) : null}
      </div>
      <div className="pl-tabs-row">
        <Tabs
          tabs={REPORT_TABS.map((item) => ({ id: item.id, label: item.label }))}
          active={tab.id}
          idPrefix="relatorio"
          label="Relatórios"
          panels={false}
          className="pe-tabs pl-tabs"
          onChange={(id) => set('relatorio', id === 'turma' ? '' : id)}
        />
      </div>
      {tab.hint ? <p className="rp-hint">{tab.hint}</p> : null}

      {tab.id === 'bncc' ? (
        <>
          <div className="rp-coverage-filters">
            <FilterSelect label="Ano" value={year} options={[0, 1].map((offset) => {
              const value = String(new Date().getFullYear() - offset)
              return { value, label: value }
            })} onChange={setYear} />
            <FilterSelect label="Bimestre" value={bimester} options={[
              { value: '1', label: '1º bimestre' },
              { value: '2', label: '2º bimestre' },
              { value: '3', label: '3º bimestre' },
              { value: '4', label: '4º bimestre' },
            ]} onChange={setBimester} />
          </div>
          {loading ? <p role="status" className="pe-loading"><Spinner /> Carregando a cobertura…</p> : null}
          {error ? <Banner tone="error">{error}</Banner> : null}
          {!loading && !error && (coverage?.skills ?? []).length === 0 ? (
            <div className="rp-empty">
              <p className="rp-empty__title">Nenhuma habilidade coberta em planos publicados neste bimestre.</p>
              <p className="rp-empty__desc">A habilidade conta quando aparece num plano de aula publicado.</p>
            </div>
          ) : null}
          {(coverage?.skills ?? []).length > 0 ? (
            <SectionCard title="Cobertura BNCC no bimestre">
              <ul className="rp-skills">
                {coverage.skills.map((skill) => (
                  <li key={skill.code} className="rp-skill">
                    <span className="rp-skill__code">{skill.code}</span>
                    <span className="rp-skill__desc">Habilidade</span>
                    <span className="rp-skill__meta">{skill.plans} {skill.plans === 1 ? 'plano' : 'planos'}</span>
                  </li>
                ))}
              </ul>
            </SectionCard>
          ) : null}
        </>
      ) : (
        <>
          <div className="pl-tools rp-filters">
            <div className="pl-filters">
              {classes.length > 0 ? (
                <FilterSelect
                  label="Turma"
                  value={classId}
                  options={classes.map((item) => ({ value: item.id, label: item.name }))}
                  onChange={(value) => set('turma', value)}
                />
              ) : null}
            </div>
          </div>
          {loading && !summary ? <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando o relatório…</p> : null}
          {error ? <Banner tone="error">{error}</Banner> : null}
          {summary && !error ? (
            <>
              <dl className="rp-kpis">
                <div className="rp-kpi">
                  <dt>Turmas</dt>
                  <dd>{summary.classes?.length ?? 0}</dd>
                </div>
                <div className="rp-kpi">
                  <dt>Correções</dt>
                  <dd>{graded}</dd>
                </div>
                <div className={`rp-kpi${rows.some((row) => row.attention) ? ' rp-kpi--alert' : ''}`}>
                  <dt>Em atenção</dt>
                  <dd>{rows.filter((row) => row.attention).length}</dd>
                </div>
              </dl>
              <SectionCard title={tab.label}>
                {rows.length === 0 || graded === 0 ? (
                  <div className="pl-empty">
                    <div className="pl-empty__text">
                      <h2 className="pl-empty__title">Ainda não há notas neste período</h2>
                      <p className="pl-empty__desc">Os relatórios aparecem quando houver avaliação corrigida.</p>
                    </div>
                  </div>
                ) : (
                  <div className="reports-table__wrap">
                    <table className="reports-table rp-table">
                      <thead>
                        <tr>
                          <th scope="col">{tab.label.replace('Por ', '')}</th>
                          <th scope="col" className="num">Média</th>
                          <th scope="col" className="num">Correções</th>
                        </tr>
                      </thead>
                      <tbody>
                        {rows.map((row) => (
                          <tr key={row.id} className={row.attention ? 'reports-table__alert' : ''}>
                            <th scope="row">{row.name}</th>
                            <td data-label="Média" className="num">{formatScore(row.average)}</td>
                            <td data-label="Correções" className="num">{row.graded}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </SectionCard>
            </>
          ) : null}
        </>
      )}
    </div>
  )
}
