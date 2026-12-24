import { useEffect, useMemo, useState } from 'react'

import { listSchools, listSchoolUsers } from '../api/admin.js'
import { IconChevronRight } from '../components/icons/Icons.jsx'
import Logo from '../components/Logo.jsx'
import { Banner, Chip, Spinner } from '../components/ui.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { matches, peopleOf, viewOptions } from '../lib/adminSession.js'

/** Carrega uma lista e devolve { items, error, retry }. Sessão vencida vai para onExpired. */
function useList(load, onExpired) {
  const [state, setState] = useState({ items: null, error: '' })
  const [round, setRound] = useState(0)
  useEffect(() => {
    if (!load) return undefined
    const controller = new AbortController()
    setState({ items: null, error: '' })
    load(controller.signal)
      .then((items) => !controller.signal.aborted && setState({ items, error: '' }))
      .catch((err) => {
        if (controller.signal.aborted) return
        if (err?.status === 401) onExpired()
        else setState({ items: null, error: err?.userMessage ?? 'Não foi possível carregar.' })
      })
    return () => controller.abort()
  }, [load, onExpired, round])
  return { ...state, retry: () => setRound((n) => n + 1) }
}

function ListState({ list, empty, children }) {
  if (list.error) {
    return (
      <div className="admin-empty" role="alert">
        <p>{list.error}</p>
        <button type="button" className="btn btn--ghost" onClick={list.retry}>Tentar de novo</button>
      </div>
    )
  }
  if (!list.items) return <div className="admin-empty"><Spinner /></div>
  if (empty) return <p className="admin-empty">{empty}</p>
  return children
}

/** Escolha de escola, visão e pessoa. */
export default function AdminPicker({ operator, notice, onPick, onExpired, onLeave }) {
  useDocumentTitle('Admin')
  const [school, setSchool] = useState(null)

  return (
    <div className="admin-page">
      <header className="admin-head">
        <Logo />
        <div className="admin-head__who">
          <span>{operator?.name}</span>
          <button type="button" className="btn btn--ghost" onClick={onLeave}>Sair</button>
        </div>
      </header>
      <main className="admin-main">
        {notice && <Banner tone="error">{notice}</Banner>}
        {school ? (
          <People key={school.id} school={school} onBack={() => setSchool(null)} onPick={onPick} onExpired={onExpired} />
        ) : (
          <Schools onChoose={setSchool} onExpired={onExpired} />
        )}
      </main>
    </div>
  )
}

function Schools({ onChoose, onExpired }) {
  const [term, setTerm] = useState('')
  const list = useList(listSchools, onExpired)
  const shown = useMemo(
    () => (list.items ?? []).filter((s) => matches(term, s.name, s.cnpj, s.organization_name)).sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { numeric: true })),
    [list.items, term],
  )
  let empty = ''
  if (list.items?.length === 0) empty = 'Nenhuma escola cadastrada. Cadastre a primeira no backoffice.'
  else if (!shown.length) empty = `Nenhuma escola encontrada para "${term}".`

  return (
    <>
      <h1 className="admin-title">Qual escola você quer ver?</h1>
      <input className="admin-search" type="search" aria-label="Buscar escola" placeholder="Buscar por nome ou CNPJ" value={term} onChange={(e) => setTerm(e.target.value)} />
      <ListState list={list} empty={empty}>
        <ul className="admin-list">
          {shown.map((s) => {
            const suspended = s.status !== 'active'
            return (
              <li key={s.id}>
                <button type="button" className="admin-row" disabled={suspended} onClick={() => onChoose(s)}>
                  <span className="admin-row__text">
                    <strong>{s.name}</strong>
                    <span>{suspended ? 'Reative no backoffice para abrir' : s.organization_name}</span>
                  </span>
                  {suspended ? <Chip>Suspensa</Chip> : <IconChevronRight aria-hidden="true" />}
                </button>
              </li>
            )
          })}
        </ul>
      </ListState>
    </>
  )
}

function People({ school, onBack, onPick, onExpired }) {
  const [role, setRole] = useState('')
  const [term, setTerm] = useState('')
  const load = useMemo(() => (signal) => listSchoolUsers(school.id, signal), [school.id])
  const list = useList(load, onExpired)
  const views = viewOptions(list.items ?? [])
  const current = role || views.find((v) => v.count > 0)?.role || ''
  const shown = peopleOf(list.items ?? [], current, term)
  let empty = ''
  if (!current) empty = 'Esta escola ainda não tem ninguém cadastrado. Adicione a direção no backoffice.'
  else if (!shown.length) empty = `Ninguém encontrado para "${term}".`

  return (
    <>
      <button type="button" className="admin-back" onClick={onBack}>← Todas as escolas</button>
      <h1 className="admin-title">{school.name}</h1>
      <p className="admin-lead">Escolha a visão e a pessoa. Você vê e altera o que ela vê e altera.</p>
      {current && (
        <>
          <div className="admin-views" role="group" aria-label="Visão">
            {views.map((v) => (
              <button
                key={v.role}
                type="button"
                aria-pressed={v.role === current}
                disabled={v.count === 0}
                onClick={() => {
                  setRole(v.role)
                  setTerm('')
                }}
              >
                {v.label} <span>{v.count}</span>
              </button>
            ))}
          </div>
          <input className="admin-search" type="search" aria-label="Buscar pessoa" placeholder="Buscar por nome, login ou turma" value={term} onChange={(e) => setTerm(e.target.value)} />
        </>
      )}
      <ListState list={list} empty={empty}>
        <ul className="admin-list">
          {shown.map((u) => (
            <li key={u.id}>
              <button
                type="button"
                className="admin-row"
                onClick={() => onPick({ userId: u.id, name: u.name, role: u.role, schoolId: school.id, schoolName: school.name })}
              >
                <span className="admin-row__text">
                  <strong>{u.name}</strong>
                  <span>{(u.classes ?? []).map((c) => c.name).join(', ') || u.login}</span>
                </span>
                {u.status === 'pending' && <Chip>Convite pendente</Chip>}
                <IconChevronRight aria-hidden="true" />
              </button>
            </li>
          ))}
        </ul>
      </ListState>
    </>
  )
}
