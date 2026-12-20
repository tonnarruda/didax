import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty, StatusTag, statusTone } from '../components/ListPage.jsx'
import { IconClasses, IconPlus, IconSearch } from '../components/icons/Icons.jsx'
import { Banner, Field, Menu, Modal, Spinner } from '../components/ui.jsx'
import { canOrganize, classStatusLabel } from '../lib/campus.js'

export default function ClassesPage({ role, support }) {
  const navigate = useNavigate()
  const [items, setItems] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [name, setName] = useState('')
  const [grade, setGrade] = useState('')
  const [creating, setCreating] = useState(false)
  const [q, setQ] = useState('')
  const organize = canOrganize(role, support)
  const student = role === 'aluno' && !support
  const admin = support || role === 'administrador'

  async function load() {
    setLoading(true)
    try {
      const data = await request('/v1/classes')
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
    async function loadClasses() {
      setLoading(true)
      try {
        const data = await request('/v1/classes')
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
    loadClasses()
    return () => { cancelled = true }
  }, [])

  async function create(event) {
    event.preventDefault()
    try {
      await request('/v1/classes', { method: 'POST', body: { name, grade } })
      setName('')
      setGrade('')
      setCreating(false)
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  const needle = q.trim().toLocaleLowerCase('pt-BR')
  const shown = needle
    ? items.filter((item) => [item.name, item.grade, ...(item.teachers ?? []).map((teacher) => teacher.subject)].some((value) => String(value ?? '').toLocaleLowerCase('pt-BR').includes(needle)))
    : items

  return (
    <div className="pe pl ct">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">{student ? (items.length > 1 ? 'Minhas turmas' : 'Minha turma') : 'Turmas'}</h1>
          <p className="pl-head__sub">
            {student
              ? 'Sua turma e as disciplinas que você cursa.'
              : organize ? 'Monte as turmas da escola: professores por disciplina e alunos.'
                : role === 'diretor' ? 'Consulte as turmas da escola.' : 'As turmas em que você dá aula.'}
          </p>
        </div>
        {organize || admin ? (
          <div className="pe-head__actions">
            {organize ? (
              <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}>
                <IconPlus /> Nova turma
              </button>
            ) : null}
            {admin ? (
              <Menu label="Mais ações das turmas" items={[{ label: 'Virada do ano', onSelect: () => navigate('/turmas/virada') }]} />
            ) : null}
          </div>
        ) : null}
      </div>

      {!student ? (
        <div className="pl-tools">
          <div className="pl-search">
            <IconSearch className="pl-search__icon" />
            <input className="pe-input pl-search__input" type="search" placeholder="Buscar por turma, disciplina ou série" aria-label="Buscar turmas" value={q} onChange={(e) => setQ(e.target.value)} />
          </div>
        </div>
      ) : null}

      {error ? <Banner tone="error">{error}</Banner> : null}
      {loading ? <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando turmas…</p> : null}

      {!loading && shown.length === 0 ? (
        <ListEmpty
          icon={IconClasses}
          title={needle ? 'Nenhuma turma com essa busca' : student ? 'Você ainda não está em nenhuma turma' : 'Nenhuma turma na escola ainda'}
          text={needle ? 'Tente outro termo.' : student ? 'Quando a escola colocar você numa turma, ela aparece aqui.' : 'Crie a primeira turma, vincule os professores de cada disciplina e matricule os alunos.'}
          action={!needle && organize ? <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}><IconPlus /> Criar a primeira turma</button> : null}
        />
      ) : null}

      {!loading && shown.length > 0 ? (
        <ul className="pl-grid">
          {shown.map((item) => {
            const subjects = [...new Set((item.teachers ?? []).map((teacher) => teacher.subject).filter(Boolean))]
            return (
              <li key={item.id} className={`plan-card${student ? ' ct-student' : ''}`}>
                <div className="plan-card__top">
                  <h2 className="plan-card__h">
                    <Link className="plan-card__link" to={`/turmas/${item.id}`}>
                      <span className="plan-card__title">{item.name}</span>
                    </Link>
                  </h2>
                  {item.status && item.status !== 'active' ? <StatusTag tone={statusTone(item.status)}>{classStatusLabel(item.status)}</StatusTag> : null}
                </div>
                <p className="plan-card__meta">{[subjects.join(', '), item.grade].filter(Boolean).join(' · ') || 'Sem disciplina e série'}</p>
                {student && subjects.length > 0 ? <p className="plan-card__date">{subjects.join(', ')}</p> : null}
              </li>
            )
          })}
        </ul>
      ) : null}

      {creating ? (
        <Modal
          title="Nova turma"
          onClose={() => setCreating(false)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setCreating(false)}>Cancelar</button>
              <button type="submit" form="create-class-form" className="btn btn--primary" disabled={!name.trim()}>Criar turma</button>
            </>
          )}
        >
          <form id="create-class-form" className="ct-form" onSubmit={create}>
            <Field id="class-name" label="Nome da turma" value={name} onChange={(e) => setName(e.target.value)} required />
            <Field id="class-grade" label="Série" value={grade} onChange={(e) => setGrade(e.target.value)} />
          </form>
        </Modal>
      ) : null}
    </div>
  )
}
