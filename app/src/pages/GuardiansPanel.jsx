import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { Banner } from '../components/ui.jsx'
import { canManageGuardians } from '../lib/guardians.js'

export default function GuardiansPanel({ role, support }) {
  const manage = canManageGuardians(role, support)
  const [links, setLinks] = useState([])
  const [students, setStudents] = useState([])
  const [guardianId, setGuardianId] = useState('')
  const [studentId, setStudentId] = useState('')
  const [email, setEmail] = useState('')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')

  async function load() {
    const [linkData, studentData] = await Promise.all([
      request('/v1/guardians/links'),
      request('/v1/school/students'),
    ])
    setLinks(linkData.items ?? [])
    setStudents(studentData.items ?? [])
  }

  useEffect(() => {
    load().catch((err) => setError(err.message))
  }, [])

  return (
    <section className="card module-card">
      <h2 className="settings-group__title">Portal dos responsáveis</h2>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}
      <ul>
        {links.map((item) => (
          <li key={item.id}>
            {item.guardian_id} · {item.student_id} · {item.status}
            {manage && item.status === 'active' ? (
              <button type="button" className="pe-btn" onClick={async () => {
                await request(`/v1/guardians/links/${item.id}/revoke`, { method: 'POST', body: {} })
                await load()
              }}>Revogar</button>
            ) : null}
          </li>
        ))}
      </ul>
      {manage ? (
        <>
          <div className="pl-filters">
            <input value={guardianId} onChange={(event) => setGuardianId(event.target.value)} placeholder="ID do responsável" aria-label="ID do responsável" />
            <select value={studentId} onChange={(event) => setStudentId(event.target.value)} aria-label="Aluno">
              <option value="">Aluno</option>
              {students.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
            </select>
            <button type="button" className="pe-btn pe-btn--primary" onClick={async () => {
              await request('/v1/guardians/links', { method: 'POST', body: { guardian_id: guardianId, student_id: studentId } })
              await load()
            }}>Vincular</button>
          </div>
          <div className="pl-filters">
            <input value={email} onChange={(event) => setEmail(event.target.value)} placeholder="E-mail do responsável" aria-label="E-mail do responsável" />
            <button type="button" className="pe-btn" onClick={async () => {
              const invite = await request('/v1/guardians/invites', { method: 'POST', body: { email, student_id: studentId } })
              setNotice(`Convite: /convite?token=${invite.token}`)
              await load()
            }}>Convidar</button>
          </div>
        </>
      ) : <p>A direção consulta os vínculos. Quem vincula é a administração ou a coordenação.</p>}
    </section>
  )
}
