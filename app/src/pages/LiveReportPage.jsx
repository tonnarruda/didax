import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Banner } from '../components/ui.jsx'
import { scoreRows } from '../lib/quiz.js'

export default function LiveReportPage() {
  const { id, sessionId } = useParams()
  const [report, setReport] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    request(`/v1/live/sessions/${sessionId}/report`).then(setReport).catch((err) => setError(err.message))
  }, [sessionId])

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Relatório da partida</h1>
          <p className="page-head__subtitle">{report ? `${report.players} jogadores` : 'Carregando o relatório…'}</p>
        </div>
        <Link className="pe-btn pe-btn--ghost" to={`/quizzes/${id}/partidas/${sessionId}`}>Voltar ao telão</Link>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      <ul>{scoreRows(report).map((row) => <li key={row.name}>{row.name} · {row.score}</li>)}</ul>
      <a className="pe-btn pe-btn--secondary" href={`/v1/live/sessions/${sessionId}/report.csv`}>Baixar CSV</a>
    </div>
  )
}
