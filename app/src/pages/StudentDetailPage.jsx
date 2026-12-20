import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { IconPencil } from '../components/icons/Icons.jsx'
import { Banner, Field, Loading, Menu, Modal } from '../components/ui.jsx'
import { canManageStudents, inviteUrl } from '../lib/campus.js'

export default function StudentDetailPage({ role, support }) {
  const { id } = useParams()
  const [student, setStudent] = useState(null)
  const [classes, setClasses] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [name, setName] = useState('')
  const [toClass, setToClass] = useState('')
  const [editing, setEditing] = useState(false)
  const manage = canManageStudents(role, support)

  async function load() {
    const data = await request(`/v1/school/students/${id}`)
    setStudent(data)
    setName(data.name)
    const list = await request('/v1/classes')
    setClasses(list.items ?? [])
  }

  useEffect(() => {
    let cancelled = false
    async function loadStudent() {
      try {
        const data = await request(`/v1/school/students/${id}`)
        if (cancelled) return
        setStudent(data)
        setName(data.name)
        const list = await request('/v1/classes')
        if (!cancelled) setClasses(list.items ?? [])
        if (!cancelled) setError('')
      } catch (err) {
        if (!cancelled) setError(err.message)
      }
    }
    loadStudent()
    return () => { cancelled = true }
  }, [id])

  async function save(event) {
    event.preventDefault()
    try {
      await request(`/v1/school/students/${id}`, { method: 'PATCH', body: { name } })
      setEditing(false)
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function invite() {
    try {
      const data = await request(`/v1/school/students/${id}/access`, { method: 'POST', body: {} })
      setNotice(`Convite: ${inviteUrl(data.link)}`)
    } catch (err) {
      setError(err.message)
    }
  }

  async function closeStudent() {
    try {
      await request(`/v1/school/students/${id}`, { method: 'PATCH', body: { name, status: 'inactive' } })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function transfer(event) {
    event.preventDefault()
    const active = (student.history ?? []).find((item) => item.status === 'active')
    if (!active) {
      setError('Este aluno não tem matrícula ativa.')
      return
    }
    try {
      await request(`/v1/enrollments/${active.id}/transfer`, { method: 'POST', body: { to_class_id: toClass } })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  if (!student && !error) return <Loading />
  if (!student) return <Banner tone="error">{error}</Banner>
  const inactive = student.status === 'inactive'
  const menu = manage ? [
    { label: 'Convidar aluno', onSelect: invite },
    inactive ? null : { label: 'Inativar aluno', danger: true, onSelect: closeStudent },
  ].filter(Boolean) : []

  return (
    <div className="pe ct ct-detail st">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to="/alunos">Alunos</Link> / <span className="pe-crumbs__here">{student.name}</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="ct-detail__title">{student.name}</h1>
          <div className="pe-head__meta st-detail__meta">
            <span>{[student.registration_code && `Código ${student.registration_code}`, student.email].filter(Boolean).join(' · ') || 'Sem código nem e-mail'}</span>
            {inactive ? <span className="pe-tag pe-tag--neutral">Inativo</span> : null}
          </div>
        </div>
        {manage ? (
          <div className="pe-head__actions">
            <button type="button" className="pe-btn pe-btn--secondary" onClick={() => setEditing(true)}>
              <IconPencil /> Editar ficha
            </button>
            {menu.length > 0 ? <Menu label="Mais ações do aluno" items={menu} /> : null}
          </div>
        ) : null}
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner tone="info">{notice}</Banner> : null}
      <section className="pe-card class-panel">
        <header className="class-panel__head"><h2 className="class-panel__title">Matrículas</h2></header>
        {(student.history ?? []).length === 0 ? <p>Este aluno ainda não tem matrícula.</p> : (
          <ul className="student-list">
            {(student.history ?? []).map((item) => (
              <li key={item.id} className="student-list__row">
                <span className="student-list__info">
                  <strong>{(classes.find((klass) => klass.id === item.class_id)?.name) || 'Turma'}</strong>
                  <span>{item.status === 'active' ? 'Ativa' : 'Encerrada'}</span>
                </span>
              </li>
            ))}
          </ul>
        )}
        {manage ? (
          <form onSubmit={transfer}>
            <label className="field" htmlFor="to-class">
              <span>Transferir para</span>
              <select id="to-class" value={toClass} onChange={(e) => setToClass(e.target.value)} required>
                <option value="">Escolha a turma</option>
                {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
            </label>
            <button type="submit" className="pe-btn pe-btn--primary">Transferir</button>
          </form>
        ) : null}
      </section>
      {editing ? (
        <Modal
          title="Editar ficha"
          onClose={() => setEditing(false)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setEditing(false)}>Cancelar</button>
              <button type="submit" form="edit-student-form" className="btn btn--primary">Salvar ficha</button>
            </>
          )}
        >
          <form id="edit-student-form" onSubmit={save}>
            <Field id="student-edit-name" label="Nome" value={name} onChange={(e) => setName(e.target.value)} required />
          </form>
        </Modal>
      ) : null}
    </div>
  )
}
