import { useEffect, useState } from 'react'

import { enrollStudents, listStudents, transferEnrollment } from '../api/students.js'
import { useAsync } from '../hooks/useAsync.js'
import { enrollSummary, pickState } from '../lib/enrollment.js'
import NewStudentForm from './NewStudentForm.jsx'
import { PanelError, PanelLoading } from './PanelState.jsx'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import { IconPlus, IconSearch } from './icons/Icons.jsx'
import './Enrollment.css'

// Quantos alunos a busca mostra de uma vez: a escola pode ter centenas, e a
// lista longa no celular esconde o botão de matricular.
const SHOWN = 50

/**
 * "Adicionar alunos" da turma (SPEC-025 UI-03): busca no cadastro da escola
 * com marcação múltipla, cadastro de aluno novo (com o aviso de homônimo) e
 * transferência de quem já está em outra turma do ano.
 */
export default function EnrollStudentsModal({ klass, onClose, onDone }) {
  const [view, setView] = useState('search')
  const [q, setQ] = useState('')
  const [query, setQuery] = useState('')
  const [onlyFree, setOnlyFree] = useState(true)
  const [picked, setPicked] = useState(() => new Map())
  const [busy, setBusy] = useState(null)
  const [feedback, setFeedback] = useState(null)

  // Espera a pessoa parar de digitar antes de buscar.
  useEffect(() => {
    const t = setTimeout(() => setQuery(q.trim()), 250)
    return () => clearTimeout(t)
  }, [q])

  const found = useAsync(
    (signal) => listStudents({ q: query, status: 'active', noClass: onlyFree && !query, year: klass.school_year }, signal),
    { deps: [query, onlyFree, klass.school_year] },
  )
  const items = found.data?.items ?? []
  const shown = items.slice(0, SHOWN)

  const toggle = (s) => setPicked((m) => {
    const next = new Map(m)
    if (next.has(s.id)) next.delete(s.id)
    else next.set(s.id, s)
    return next
  })

  const enroll = async () => {
    setBusy('enroll')
    setFeedback(null)
    try {
      const res = await enrollStudents(klass.id, [...picked.keys()])
      const summary = enrollSummary(res.items)
      if (summary.tone === 'success') {
        onDone(summary)
        return
      }
      setFeedback(summary)
      setPicked(new Map())
      found.reload()
      onDone(null)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(null)
    }
  }

  const transfer = async (s) => {
    setBusy(s.id)
    setFeedback(null)
    try {
      await transferEnrollment(s.enrollment.id, klass.id)
      setFeedback({ tone: 'success', text: `${s.name} saiu de ${s.enrollment.class_name || 'outra turma'} e agora está em ${klass.name}.` })
      found.reload()
      onDone(null)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(null)
    }
  }

  // Cadastrado agora (ou homônimo escolhido): já fica marcado na busca.
  const afterNew = (s) => {
    setPicked((m) => new Map(m).set(s.id, s))
    setView('search')
    setQ(s.name)
    setFeedback({ tone: 'success', text: `Cadastro de ${s.name} pronto e já marcado. Confira e matricule.` })
  }

  const n = picked.size
  return (
    <Modal
      title={view === 'new' ? 'Cadastrar aluno novo' : `Adicionar alunos a ${klass.name}`}
      onClose={() => !busy && onClose()}
      wide
      footer={view === 'search' ? (
        <>
          <button type="button" className="btn btn--ghost" disabled={Boolean(busy)} onClick={onClose}>Fechar</button>
          <button type="button" className="btn btn--primary" disabled={Boolean(busy) || n === 0} onClick={enroll}>
            {busy === 'enroll' ? <Spinner /> : null}
            {n === 0 ? 'Matricular' : `Matricular ${n} ${n === 1 ? 'aluno' : 'alunos'}`}
          </button>
        </>
      ) : null}
    >
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      {view === 'new' ? (
        <NewStudentForm onCreated={afterNew} onPick={afterNew} onCancel={() => setView('search')} submitLabel="Cadastrar e marcar" />
      ) : (
        <div className="enr">
          <div className="enr__tools">
            <div className="enr__search">
              <IconSearch className="enr__search-icon" aria-hidden="true" />
              <input
                className="input enr__search-input"
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Buscar por nome, código ou e-mail"
                aria-label="Buscar no cadastro de alunos"
                autoFocus
              />
            </div>
            <button type="button" className="btn btn--ghost" onClick={() => { setFeedback(null); setView('new') }}>
              <IconPlus /> Cadastrar aluno novo
            </button>
          </div>
          {!query && (
            <label className="module-check enr__free">
              <input type="checkbox" checked={onlyFree} onChange={(e) => setOnlyFree(e.target.checked)} />
              Só alunos sem turma em {klass.school_year}
            </label>
          )}

          {found.loading && <PanelLoading rows={3} />}
          {!found.loading && found.error && <PanelError error={found.error} onRetry={found.reload} />}
          {!found.loading && !found.error && items.length === 0 && (
            <p className="enr__empty">
              {query ? 'Nenhum aluno com essa busca no cadastro da escola.' : onlyFree ? 'Todos os alunos ativos já estão numa turma deste ano.' : 'A escola ainda não tem alunos cadastrados.'}{' '}
              <button type="button" className="banner__inline" onClick={() => setView('new')}>Cadastrar aluno novo</button>
            </p>
          )}

          {!found.loading && !found.error && shown.length > 0 && (
            <ul className="enr__list" aria-label="Alunos do cadastro">
              {shown.map((s) => {
                const st = pickState(s, klass.id)
                const can = st.kind === 'free'
                return (
                  <li key={s.id} className={`enr-row${picked.has(s.id) ? ' enr-row--on' : ''}`}>
                    <label className="enr-row__pick">
                      <input type="checkbox" checked={picked.has(s.id) || st.kind === 'here'} disabled={!can} onChange={() => toggle(s)}
                        aria-label={`Marcar ${s.name}`} />
                      <span className="enr-row__info">
                        <strong>{s.name}</strong>
                        <span>{[s.registration_code && `Código ${s.registration_code}`, st.note].filter(Boolean).join(' · ')}</span>
                      </span>
                    </label>
                    {st.kind === 'elsewhere' && (
                      <button type="button" className="btn btn--ghost enr-row__action" disabled={Boolean(busy)} onClick={() => transfer(s)}>
                        {busy === s.id ? <Spinner /> : null} Transferir para esta turma
                      </button>
                    )}
                  </li>
                )
              })}
            </ul>
          )}
          {items.length > SHOWN && (
            <p className="enr__more">Mostrando {SHOWN} de {items.length}. Busque pelo nome para achar os outros.</p>
          )}
        </div>
      )}
    </Modal>
  )
}
