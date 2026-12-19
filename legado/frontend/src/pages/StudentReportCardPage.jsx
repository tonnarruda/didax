import { useState } from 'react'

import { listClasses } from '../api/classes.js'
import { getReportCard } from '../api/student.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import ReportCardTable from '../components/ReportCardTable.jsx'
import { useAsync } from '../hooks/useAsync.js'
import './ModulePages.css'
import './StudentReportCardPage.css'

/** Boletim do aluno (SPEC-017 BL-09): só mostra nota de período fechado. */
export default function StudentReportCardPage() {
  // Ano letivo (F1-18): depois da virada o aluno tem turma em dois anos, e
  // cada boletim mostra a turma do seu ano. Sem escolha, o ano atual.
  const [year, setYear] = useState('')
  const { data, error, loading, reload } = useAsync((signal) => getReportCard(year || undefined, signal), { deps: [year] })
  const years = useAsync((signal) => listClasses(signal, { year: 'all' }), { deps: [] }).data?.years ?? []

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Boletim {data ? data.year : ''}</h1>
          <p className="page-head__subtitle">
            A nota aparece quando o professor fecha o período. Antes disso, o período fica “em andamento”.
          </p>
        </div>
        {years.length > 1 && (
          <label className="report__year">
            <span>Ano letivo</span>
            <select className="module-select" aria-label="Ano letivo" value={year || String(data?.year ?? '')} onChange={(e) => setYear(e.target.value)}>
              {years.map((y) => <option key={y} value={y}>{y}</option>)}
            </select>
          </label>
        )}
      </header>

      <section className="card module-card">
        {loading && <PanelLoading rows={4} />}
        {error && <PanelError error={error} onRetry={reload} />}
        {data && data.subjects.length === 0 && <PanelEmpty message="Você ainda não está em nenhuma turma." />}
        {data && data.subjects.length > 0 && <ReportCardTable data={data} />}
      </section>

    </div>
  )
}
