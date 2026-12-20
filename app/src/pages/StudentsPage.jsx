import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty } from '../components/ListPage.jsx'
import { IconChevronRight, IconPlus, IconSearch, IconStudents } from '../components/icons/Icons.jsx'
import { Banner, Field, FilterSelect, Modal } from '../components/ui.jsx'
import { canManageStudents } from '../lib/campus.js'

export default function StudentsPage({ role, support }) {
  const [items, setItems] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [creating, setCreating] = useState(false)
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('active')
  const manage = canManageStudents(role, support)

  async function load() {
    setLoading(true)
    try {
      const data = await request('/v1/school/students')
      setItems(data.items ?? [])
      setError('')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    let cancelled = false
    async function loadStudents() {
      setLoading(true)
      try {
        const data = await request('/v1/school/students')
        if (!cancelled) {
          setItems(data.items ?? [])
          setError('')
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    loadStudents()
    return () => { cancelled = true }
  }, [])

  async function create(event) {
    event.preventDefault()
    try {
      await request('/v1/school/students', { method: 'POST', body: { name, email } })
      setName('')
      setEmail('')
      setCreating(false)
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  const needle = q.trim().toLocaleLowerCase('pt-BR')
  const shown = items.filter((item) => {
    if (status === 'active' && item.status === 'inactive') return false
    if (status === 'inactive' && item.status !== 'inactive') return false
    if (needle && !String(item.name ?? '').toLocaleLowerCase('pt-BR').includes(needle) && !String(item.email ?? '').toLocaleLowerCase('pt-BR').includes(needle)) return false
    return true
  })

  return (
    <div className="pe pl ct st">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Alunos</h1>
          <p className="pl-head__sub">O aluno é da escola. A matrícula liga o aluno à turma.</p>
        </div>
        {manage ? <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}><IconPlus /> Novo aluno</button> : null}
      </div>
      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input className="pe-input pl-search__input" type="search" placeholder="Buscar aluno" aria-label="Buscar aluno" value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Situação" value={status} options={[{ value: 'active', label: 'Ativos' }, { value: 'inactive', label: 'Inativos' }]} onChange={setStatus} />
        </div>
      </div>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {loading ? <p role="status" className="pe-loading pl-loading">Carregando alunos…</p> : null}
      {!loading && shown.length === 0 ? (
        <ListEmpty icon={IconStudents} title={needle || status !== 'active' ? 'Nenhum aluno com esses filtros' : 'Nenhum aluno cadastrado ainda'} text="Cadastre os alunos aqui ou direto na turma, em “Adicionar alunos”." action={manage ? <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}><IconPlus /> Cadastrar o primeiro aluno</button> : null} />
      ) : null}
      {!loading && shown.length > 0 ? (
        <>
          <p className="st-count">{shown.length} {shown.length === 1 ? 'aluno' : 'alunos'}</p>
          <ul className="student-list">
            {shown.map((item) => (
              <li key={item.id} className="student-list__row st-row">
                <span className="student-list__avatar" aria-hidden="true">{String(item.name ?? '?').slice(0, 1).toUpperCase()}</span>
                <span className="student-list__info">
                  <Link className="st-row__link" to={`/alunos/${item.id}`}><strong>{item.name}</strong></Link>
                  <span>{item.email || 'Sem e-mail'}</span>
                </span>
                <span className="student-list__access-wrap">
                  {item.status === 'inactive' ? <span className="student-list__access student-list__access--muted">Inativo</span> : <span className="student-list__access">Ativo</span>}
                </span>
                <IconChevronRight className="st-row__chevron" aria-hidden="true" />
              </li>
            ))}
          </ul>
        </>
      ) : null}
      {creating ? (
        <Modal title="Cadastrar aluno" onClose={() => setCreating(false)}>
          <form onSubmit={create}>
            <Field id="student-name" label="Nome do aluno" value={name} onChange={(e) => setName(e.target.value)} required />
            <Field id="student-email" label="E-mail" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
            <button type="submit" className="pe-btn pe-btn--primary">Cadastrar aluno</button>
          </form>
        </Modal>
      ) : null}
    </div>
  )
}
