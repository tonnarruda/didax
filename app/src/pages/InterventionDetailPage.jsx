import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Banner, Spinner } from '../components/ui.jsx'

const STATUS = { active: 'Em andamento', done: 'Concluída', canceled: 'Cancelada' }

export default function InterventionDetailPage({ role }) {
  const { id } = useParams()
  const [item, setItem] = useState(null)
  const [notes, setNotes] = useState('')
  const [assessments, setAssessments] = useState([])
  const [linkId, setLinkId] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const canManage = role !== 'diretor'

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        const data = await request(`/v1/interventions/${id}`)
        if (!cancelled) {
          setItem(data)
          setNotes(data.notes ?? '')
          setError('')
        }
        const list = await request('/v1/assessments').catch(() => ({ items: [] }))
        if (!cancelled) setAssessments(list.items ?? [])
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [id])

  async function save(patch) {
    try {
      const data = await request(`/v1/interventions/${id}`, { method: 'PATCH', body: patch })
      setItem(data)
      setNotes(data.notes ?? '')
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function link() {
    if (!linkId) return
    try {
      await request(`/v1/interventions/${id}/activities`, { method: 'POST', body: { assessment_id: linkId } })
      const data = await request(`/v1/interventions/${id}`)
      setItem(data)
      setLinkId('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function unlink(assessmentId) {
    try {
      await request(`/v1/interventions/${id}/activities/${assessmentId}`, { method: 'DELETE' })
      const data = await request(`/v1/interventions/${id}`)
      setItem(data)
    } catch (err) {
      setError(err.message)
    }
  }

  if (loading && !item) return <p role="status" className="pe-loading"><Spinner /> Carregando a intervenção…</p>
  if (error && !item) {
    return (
      <div className="pe iv">
        <h1>Não foi possível abrir a intervenção</h1>
        <p>{error}</p>
        <Link className="pe-btn pe-btn--secondary" to="/intervencoes">Voltar às intervenções</Link>
      </div>
    )
  }

  const linked = assessments.filter((row) => (item.activity_ids ?? []).includes(row.id))
  const options = assessments.filter((row) => (row.class_ids ?? []).includes(item.class_id) && !(item.activity_ids ?? []).includes(row.id))

  return (
    <div className="pe iv">
      <div className="pl-head">
        <div className="pl-head__text">
          <p className="pl-head__sub"><Link to="/intervencoes">Intervenções</Link></p>
          <h1 className="pl-head__title">{item.title}</h1>
          <p className="pl-head__sub">{STATUS[item.status] ?? item.status} · {(item.skill_codes ?? []).join(', ')}</p>
        </div>
      </div>
      {error ? <Banner tone="error">{error}</Banner> : null}
      <section className="pe-card">
        <h2 className="pe-card__title">Alunos</h2>
        <p>{(item.student_ids ?? []).length} {(item.student_ids ?? []).length === 1 ? 'aluno' : 'alunos'} nesta intervenção.</p>
      </section>
      <section className="pe-card">
        <h2 className="pe-card__title">Atividades</h2>
        {linked.length === 0 ? <p>Nenhuma atividade ligada ainda.</p> : (
          <ul>
            {linked.map((row) => (
              <li key={row.id}>
                <Link to={`/avaliacoes/${row.id}`}>{row.title}</Link>
                {canManage ? (
                  <button type="button" className="pe-btn pe-btn--ghost" onClick={() => unlink(row.id)}>Tirar</button>
                ) : null}
              </li>
            ))}
          </ul>
        )}
        {canManage && item.status === 'active' ? (
          <div className="pl-filters">
            <label className="field">
              <span>Ligar avaliação</span>
              <select value={linkId} onChange={(event) => setLinkId(event.target.value)}>
                <option value="">Escolha a avaliação</option>
                {options.map((row) => <option key={row.id} value={row.id}>{row.title}</option>)}
              </select>
            </label>
            <button type="button" className="pe-btn pe-btn--primary" onClick={link} disabled={!linkId}>Ligar</button>
          </div>
        ) : null}
      </section>
      <section className="pe-card">
        <h2 className="pe-card__title">Anotações</h2>
        <textarea value={notes} onChange={(event) => setNotes(event.target.value)} readOnly={!canManage} rows={5} />
        {canManage ? (
          <div className="iv-head-actions">
            <button type="button" className="pe-btn pe-btn--secondary" onClick={() => save({ notes })}>Salvar anotações</button>
            {item.status === 'active' ? (
              <>
                <button type="button" className="pe-btn pe-btn--primary" onClick={() => save({ status: 'done' })}>Concluir</button>
                <button type="button" className="pe-btn pe-btn--ghost" onClick={() => save({ status: 'canceled' })}>Cancelar</button>
              </>
            ) : null}
          </div>
        ) : null}
      </section>
    </div>
  )
}
