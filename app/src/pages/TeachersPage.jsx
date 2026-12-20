import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { ListEmpty, ListHead, ListSearch } from '../components/ListPage.jsx'
import { IconPlus, IconTeachers } from '../components/icons/Icons.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { canOrganize, inviteUrl } from '../lib/campus.js'

export default function TeachersPage({ role, support }) {
  const [teachers, setTeachers] = useState([])
  const [coordinators, setCoordinators] = useState([])
  const [classes, setClasses] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [q, setQ] = useState('')
  const [form, setForm] = useState(null)
  const [coordId, setCoordId] = useState('')
  const [classId, setClassId] = useState('')
  const [busy, setBusy] = useState('')
  const [loading, setLoading] = useState(true)
  const manage = canOrganize(role, support)
  const assignCoord = support || role === 'administrador'

  async function load() {
    const list = await request('/v1/school/teachers')
    setTeachers(list.items ?? [])
    if (assignCoord) {
      const coords = await request('/v1/school/coordinators')
      setCoordinators(coords.items ?? [])
      const turmas = await request('/v1/classes')
      setClasses(turmas.items ?? [])
    }
  }

  useEffect(() => {
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        const list = await request('/v1/school/teachers')
        if (cancelled) return
        setTeachers(list.items ?? [])
        if (assignCoord) {
          const coords = await request('/v1/school/coordinators')
          setCoordinators(coords.items ?? [])
          const turmas = await request('/v1/classes')
          if (!cancelled) setClasses(turmas.items ?? [])
        }
        if (!cancelled) setError('')
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [assignCoord])

  async function invite(event) {
    event.preventDefault()
    setBusy('invite')
    try {
      const data = await request('/v1/school/teachers/invites', { method: 'POST', body: { name: form.name, email: form.email } })
      setNotice(`Convite: ${inviteUrl(data.link)}`)
      setForm(null)
      await load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy('')
    }
  }

  async function reissue(id) {
    setBusy(id)
    try {
      const data = await request(`/v1/school/teachers/${id}/invite`, { method: 'POST', body: {} })
      setNotice(`Convite: ${inviteUrl(data.link)}`)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy('')
    }
  }

  async function saveScope(event) {
    event.preventDefault()
    try {
      await request(`/v1/school/coordinators/${coordId}/classes`, { method: 'PUT', body: { class_ids: classId ? [classId] : [] } })
      setNotice('Recorte do coordenador salvo.')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  const needle = q.trim().toLocaleLowerCase('pt-BR')
  const items = teachers.filter((item) => !needle || [item.name, item.email, item.login].some((value) => String(value ?? '').toLocaleLowerCase('pt-BR').includes(needle)))
  const pending = teachers.filter((item) => item.status === 'pending').length

  return (
    <div className="pe pl ct st">
      <ListHead
        title="Professores"
        subtitle="Convide os professores da escola. Quem ainda não criou a senha já pode ser vinculado às disciplinas das turmas."
        action={manage ? (
          <button type="button" className="pe-btn pe-btn--primary" onClick={() => setForm({ name: '', email: '' })}>
            <IconPlus /> Convidar professor
          </button>
        ) : null}
      />
      {teachers.length > 0 ? (
        <div className="pl-tools">
          <ListSearch value={q} onChange={setQ} placeholder="Buscar por nome ou e-mail" label="Buscar professores" />
        </div>
      ) : null}
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner tone="info">{notice}</Banner> : null}
      {loading ? <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando professores…</p> : null}
      {!loading && items.length === 0 ? (
        <ListEmpty
          icon={IconTeachers}
          title={needle ? 'Nenhum professor com essa busca' : 'Nenhum professor na escola ainda'}
          text={needle ? 'Tente outro termo.' : 'Convide o primeiro: ele recebe um link para criar a senha.'}
        />
      ) : null}
      {!loading && items.length > 0 ? (
        <>
          <p className="st-count">
            {items.length} {items.length === 1 ? 'professor' : 'professores'}
            {pending > 0 ? ` · ${pending} com convite pendente` : ''}
          </p>
          <ul className="student-list">
            {items.map((item) => (
              <li key={item.id} className="student-list__row">
                <span className="student-list__avatar" aria-hidden="true">{String(item.name ?? '?').slice(0, 1).toUpperCase()}</span>
                <span className="student-list__info">
                  <strong>{item.name}</strong>
                  <span>{item.email || item.login || ''}</span>
                </span>
                <span className="student-list__access-wrap">
                  <span className={`student-list__access${item.status === 'pending' ? ' student-list__access--warn' : ''}`}>
                    {item.status === 'pending' ? 'Convite pendente' : 'Ativo'}
                  </span>
                  {manage && item.status === 'pending' ? (
                    <button type="button" className="btn btn--ghost student-list__action" disabled={busy === item.id} onClick={() => reissue(item.id)}>
                      {busy === item.id ? <Spinner /> : null} Reenviar convite
                    </button>
                  ) : null}
                </span>
              </li>
            ))}
          </ul>
        </>
      ) : null}
      {assignCoord ? (
        <form className="pe-card" onSubmit={saveScope}>
          <h2>Recorte do coordenador</h2>
          <label className="field" htmlFor="coord-id">
            <span>Coordenador</span>
            <select id="coord-id" value={coordId} onChange={(e) => setCoordId(e.target.value)} required>
              <option value="">Escolha o coordenador</option>
              {coordinators.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
            </select>
          </label>
          <label className="field" htmlFor="coord-class">
            <span>Turma</span>
            <select id="coord-class" value={classId} onChange={(e) => setClassId(e.target.value)}>
              <option value="">Escola inteira</option>
              {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
            </select>
          </label>
          <button type="submit" className="pe-btn pe-btn--primary">Salvar recorte</button>
        </form>
      ) : null}
      {form ? (
        <Modal
          title="Convidar professor"
          onClose={() => !busy && setForm(null)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" disabled={Boolean(busy)} onClick={() => setForm(null)}>Cancelar</button>
              <button type="submit" form="invite-teacher-form" className="btn btn--primary" disabled={Boolean(busy) || form.name.trim().length < 2 || !form.email.includes('@')}>
                {busy === 'invite' ? <Spinner /> : null} Convidar
              </button>
            </>
          )}
        >
          <form id="invite-teacher-form" className="st-form" onSubmit={invite}>
            <Field id="teacher-name" label="Nome completo" value={form.name} onChange={(e) => setForm((current) => ({ ...current, name: e.target.value }))} required />
            <Field id="teacher-email" label="E-mail" type="email" value={form.email} onChange={(e) => setForm((current) => ({ ...current, email: e.target.value }))} required />
          </form>
        </Modal>
      ) : null}
    </div>
  )
}
