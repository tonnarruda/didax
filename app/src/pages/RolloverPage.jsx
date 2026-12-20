import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { request } from '../api/client.js'
import { Banner, Loading } from '../components/ui.jsx'

export default function RolloverPage() {
  const [preview, setPreview] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  useEffect(() => {
    request('/v1/school/rollover?from_year=2026').then(setPreview).catch((err) => setError(err.message))
  }, [])

  async function run() {
    try {
      await request('/v1/school/rollover', {
        method: 'POST',
        body: {
          from_year: preview.from_year ?? 2026,
          classes: (preview.classes ?? []).map((item) => ({
            class_id: item.class_id,
            name: item.name,
            grade: item.grade,
          })),
          copy_teachers: true,
          copy_students: true,
          end_old: true,
        },
      })
      setNotice('Virada concluída. As turmas do ano seguinte já existem.')
    } catch (err) {
      setError(err.message)
    }
  }

  if (!preview && !error) return <Loading />
  if (!preview) return <Banner tone="error">{error}</Banner>
  const classes = preview.classes ?? []
  const fromYear = preview.from_year ?? 2026
  const toYear = fromYear + 1
  return (
    <div className="module-page rollover">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Virada do ano letivo</h1>
          <p className="page-head__subtitle">
            Crie as turmas de {toYear} a partir das de {fromYear}, com os mesmos professores e coordenadores, e rematricule os alunos. As turmas de {fromYear} continuam consultáveis.
          </p>
        </div>
        <Link className="btn btn--ghost" to="/turmas">Voltar para turmas</Link>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner tone="info">{notice}</Banner> : null}
      {classes.length === 0 ? (
        <section className="card module-card"><p>Nenhuma turma em {fromYear}.</p></section>
      ) : (
        <section className="card module-card">
          <ul className="rollover__list">
            {classes.map((item) => (
              <li key={item.class_id}>{item.name} · {item.grade}</li>
            ))}
          </ul>
          <button type="button" className="pe-btn pe-btn--primary" onClick={run}>Executar virada</button>
        </section>
      )}
    </div>
  )
}
