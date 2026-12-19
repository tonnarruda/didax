import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { listStudents } from '../api/students.js'
import NewStudentForm from '../components/NewStudentForm.jsx'
import Pagination from '../components/Pagination.jsx'
import { Banner, FilterSelect, Modal, Spinner } from '../components/ui.jsx'
import { IconChevronRight, IconPlus, IconSearch, IconStudents } from '../components/icons/Icons.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { accessInfo } from '../lib/studentAccess.js'
import './ModulePages.css'
import './ClassesPages.css'
import './PlansListPage.css'
import './StudentsPage.css'

const STATUS_OPTIONS = [
  { value: 'active', label: 'Ativos' },
  { value: 'inactive', label: 'Inativos' },
]

/**
 * Cadastro de alunos da escola (SPEC-025 UI-04): administração, direção e
 * coordenação. O aluno é um registro único; a matrícula é feita na turma.
 * Layout da lista de turmas (ClassesListPage): cabeçalho, busca e filtros
 * numa linha, e as linhas no padrão da lista de alunos da turma.
 */
export default function StudentsPage() {
  const { href, scoped } = useRole()
  const [q, setQ] = useState('')
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('active')
  const [classId, setClassId] = useState('')
  const [noClass, setNoClass] = useState(false)
  const [creating, setCreating] = useState(false)
  const [feedback, setFeedback] = useState(null)

  useEffect(() => {
    const t = setTimeout(() => setQuery(q.trim()), 250)
    return () => clearTimeout(t)
  }, [q])

  const { data, error, loading, reload } = useAsync(
    (signal) => listStudents({ q: query, status, classId, noClass }, signal),
    { deps: [query, status, classId, noClass] },
  )
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const items = data?.items ?? []
  const pager = usePagination(items, `${query}|${status}|${classId}|${noClass}`)
  const filtered = Boolean(query || classId || noClass || status !== 'active')
  const forbidden = error?.status === 403

  return (
    <div className="pe pl ct st">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Alunos</h1>
          <p className="pl-head__sub">
            Cadastro único dos alunos da escola. A matrícula é feita na turma{scoped ? '; você altera os alunos das suas turmas e os sem turma' : ''}.
          </p>
        </div>
        {!forbidden && (
          <div className="pe-head__actions">
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}>
              <IconPlus /> Cadastrar aluno
            </button>
          </div>
        )}
      </div>

      {!forbidden && (
        <div className="pl-tools">
          <div className="pl-search">
            <IconSearch className="pl-search__icon" />
            <input className="pe-input pl-search__input" type="search" placeholder="Buscar por nome, código ou e-mail"
              aria-label="Buscar alunos" value={q} onChange={(e) => setQ(e.target.value)} />
          </div>
          <div className="pl-filters">
            <FilterSelect label="Situação" value={status} options={STATUS_OPTIONS} onChange={setStatus} />
            <FilterSelect
              label="Turma"
              value={classId}
              options={(classes.data?.items ?? []).map((c) => ({ value: c.id, label: c.name }))}
              onChange={(v) => { setClassId(v); if (v) setNoClass(false) }}
            />
            <button type="button" className="filter__trigger pl-fav" aria-pressed={noClass}
              onClick={() => { setNoClass((v) => !v); setClassId('') }}>
              Sem turma
            </button>
          </div>
        </div>
      )}

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {loading && (
        <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando alunos…</p>
      )}
      {!loading && error && (
        <Banner tone="error">
          {forbidden ? 'O cadastro de alunos é da administração, da direção e da coordenação.' : (error.userMessage || 'Não foi possível carregar os alunos.')}{' '}
          {!forbidden && <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>}
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconStudents className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{filtered ? 'Nenhum aluno com esses filtros' : 'Nenhum aluno cadastrado ainda'}</h2>
            <p className="pl-empty__desc">
              {filtered ? 'Mude a busca ou os filtros.' : 'Cadastre os alunos aqui ou direto na turma, em “Adicionar alunos”.'}
            </p>
          </div>
          {!filtered && (
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}>
              <IconPlus /> Cadastrar o primeiro aluno
            </button>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          <p className="st-count">{items.length} {items.length === 1 ? 'aluno' : 'alunos'}</p>
          <ul className="student-list">
            {pager.items.map((s) => {
              const access = accessInfo(s.access)
              return (
                <li key={s.id} className="student-list__row st-row">
                  <span className="student-list__avatar" aria-hidden="true">{s.name.slice(0, 1).toUpperCase()}</span>
                  <span className="student-list__info">
                    <Link className="st-row__link" to={href(`/alunos/${s.id}`)}><strong>{s.name}</strong></Link>
                    <span>{[s.registration_code && `Código ${s.registration_code}`, s.email].filter(Boolean).join(' · ') || 'Sem código nem e-mail'}</span>
                  </span>
                  <span className="student-list__access-wrap">
                    <span className={`student-list__access student-list__access--${s.enrollment ? 'muted' : 'warn'}`}>
                      {s.enrollment?.class_name ?? 'Sem turma'}
                    </span>
                    {s.status === 'inactive' && <span className="student-list__access student-list__access--muted">Inativo</span>}
                    {s.status !== 'inactive' && access.label && (
                      <span className={`student-list__access student-list__access--${access.tone}`}>{access.label}</span>
                    )}
                  </span>
                  <IconChevronRight className="st-row__chevron" aria-hidden="true" />
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['aluno', 'alunos']} label="Paginação dos alunos" />
        </>
      )}

      {creating && (
        <Modal title="Cadastrar aluno" onClose={() => setCreating(false)}>
          <NewStudentForm
            onCancel={() => setCreating(false)}
            onCreated={(s) => {
              setCreating(false)
              setFeedback({ tone: 'success', text: `Cadastro de ${s.name} criado. Para matricular, abra a ficha ou a turma.` })
              reload()
            }}
            onPick={() => {
              setCreating(false)
              setFeedback({ tone: 'info', text: 'Cadastro não repetido: use o aluno que já existe.' })
            }}
          />
        </Modal>
      )}
    </div>
  )
}
