import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { Banner } from '../components/ui.jsx'
import { isAnonymized } from '../lib/guardians.js'

export default function PrivacyPanel() {
  const [catalog, setCatalog] = useState([])
  const [students, setStudents] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  async function load() {
    const [cat, list] = await Promise.all([
      request('/v1/privacy/catalog'),
      request('/v1/school/students'),
    ])
    setCatalog(cat.categories ?? [])
    setStudents(list.items ?? [])
  }

  useEffect(() => {
    load().catch((err) => setError(err.message))
  }, [])

  return (
    <section className="card module-card">
      <h2 className="settings-group__title">Dados de alunos</h2>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}
      <table className="gradebook__table">
        <thead>
          <tr><th>Aluno</th><th>Ações</th></tr>
        </thead>
        <tbody>
          {students.map((item) => (
            <tr key={item.id}>
              <td>{item.name}{isAnonymized(item.name) ? ' · anonimizado' : ''}</td>
              <td>
                <button type="button" className="pe-btn" onClick={async () => {
                  const data = await request(`/v1/privacy/students/${item.id}/export`)
                  setNotice(`Exportado: ${data.name}`)
                }}>Exportar</button>
                <button type="button" className="pe-btn" onClick={async () => {
                  await request(`/v1/privacy/students/${item.id}/anonymize`, { method: 'POST', body: {} })
                  await load()
                }}>Anonimizar</button>
                <button type="button" className="pe-btn" onClick={async () => {
                  await request(`/v1/privacy/students/${item.id}/delete`, { method: 'POST', body: {} })
                  await load()
                }}>Apagar</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <h3 className="settings-group__title">Finalidade e base legal</h3>
      <ul>
        {catalog.map((item) => (
          <li key={item.id}>{item.name}: {item.purpose}</li>
        ))}
      </ul>
    </section>
  )
}
