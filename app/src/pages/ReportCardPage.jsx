import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { Banner, Spinner } from '../components/ui.jsx'
import { reportCardRows } from '../lib/reports.js'

export default function ReportCardPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    request('/v1/aluno/boletim')
      .then((body) => { setData(body); setError('') })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  const rows = reportCardRows(data)

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Boletim {data ? data.year : ''}</h1>
          <p className="page-head__subtitle">
            A nota aparece quando o professor fecha o período. Antes disso, o período fica “em andamento”.
          </p>
        </div>
      </header>
      <section className="card module-card">
        {loading ? <p role="status"><Spinner /> Carregando o boletim…</p> : null}
        {error ? <Banner tone="error">{error}</Banner> : null}
        {data && rows.length === 0 ? <p>Você ainda não está em nenhuma turma.</p> : null}
        {rows.length > 0 ? (
          <div className="gradebook__wrap report">
            <table className="gradebook__table report__table">
              <thead>
                <tr>
                  <th scope="col">Disciplina</th>
                  <th scope="col">Turma</th>
                  <th scope="col" className="num">Nota</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((row) => (
                  <tr key={`${row.className}|${row.subject}`}>
                    <th scope="row">{row.subject}</th>
                    <td>{row.className}</td>
                    <td className={`num${row.status !== 'fechado' ? ' report__open' : ''}`}>{row.grade}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </section>
    </div>
  )
}
