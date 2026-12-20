import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { Banner } from '../components/ui.jsx'
import { portalEmpty } from '../lib/guardians.js'
import { reportCardRows } from '../lib/reports.js'

export default function GuardianPortalPage() {
  const [portal, setPortal] = useState(null)
  const [card, setCard] = useState(null)
  const [error, setError] = useState('')
  const [studentId, setStudentId] = useState('')

  useEffect(() => {
    request('/v1/guardian/portal')
      .then((data) => {
        setPortal(data)
        const first = data.students?.[0]?.student_id ?? ''
        setStudentId(first)
        setError('')
      })
      .catch((err) => setError(err.message))
  }, [])

  useEffect(() => {
    if (!studentId) {
      setCard(null)
      return
    }
    request(`/v1/guardian/students/${studentId}/boletim`)
      .then(setCard)
      .catch(() => setCard({ year: '', subjects: [] }))
  }, [studentId])

  const students = portal?.students ?? []
  const student = students.find((item) => item.student_id === studentId) ?? students[0]
  const rows = reportCardRows(card)

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Portal dos responsáveis</h1>
          <p className="page-head__subtitle">Boletim, atividades e notas do aluno vinculado.</p>
        </div>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {portal && portalEmpty(students) ? (
        <section className="card module-card">
          <p>Nenhum aluno vinculado à sua conta. Se você é responsável por um aluno, fale com a escola.</p>
        </section>
      ) : null}
      {students.length > 1 ? (
        <div className="pl-filters">
          {students.map((item) => (
            <button key={item.student_id} type="button" className="pe-btn" onClick={() => setStudentId(item.student_id)}>
              {item.student_name}
            </button>
          ))}
        </div>
      ) : null}
      {student ? (
        <>
          <section className="card module-card">
            <h2 className="settings-group__title">{student.student_name}</h2>
            <p>Aqui aparecem o boletim, as atividades e as notas do aluno, como ele mesmo vê.</p>
          </section>
          <section className="card module-card" aria-label="Boletim">
            <h2 className="module-section-title">Boletim {card?.year ?? ''}</h2>
            {rows.length === 0 ? <p>O aluno ainda não está em nenhuma turma deste ano.</p> : (
              <table className="gradebook__table report__table">
                <thead>
                  <tr><th>Disciplina</th><th>Turma</th><th>Nota</th></tr>
                </thead>
                <tbody>
                  {rows.map((row) => (
                    <tr key={`${row.className}|${row.subject}`}>
                      <th>{row.subject}</th>
                      <td>{row.className}</td>
                      <td>{row.grade}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </section>
          <section className="card module-card" aria-label="Atividades">
            <h2 className="module-section-title">Atividades</h2>
            <p>Nenhuma atividade publicada para o aluno.</p>
          </section>
          <section className="card module-card" aria-label="Notas">
            <h2 className="module-section-title">Notas</h2>
            <p>Nenhuma correção concluída ainda.</p>
          </section>
        </>
      ) : null}
    </div>
  )
}
