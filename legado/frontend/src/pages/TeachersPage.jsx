import { useState } from 'react'

import { listSchoolTeachers } from '../api/classes.js'
import { inviteTeacher, reissueTeacherInvite } from '../api/students.js'
import StudentInviteModal from '../components/StudentInviteModal.jsx'
import Pagination from '../components/Pagination.jsx'
import { Banner, Field, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { IconPlus, IconSearch, IconTeachers } from '../components/icons/Icons.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { teacherStatus } from '../lib/enrollment.js'
import './ModulePages.css'
import './ClassesPages.css'
import './PlansListPage.css'
import './StudentsPage.css'

/**
 * Professores da escola (SPEC-025 UI-05, PF-01 a PF-03): administração e
 * coordenação convidam; o convidado aparece pendente até criar a senha e já
 * pode ser vinculado a uma disciplina na turma (PF-04). Mesmo layout da
 * página de alunos.
 */
export default function TeachersPage() {
  const { data, error, loading, reload } = useAsync((signal) => listSchoolTeachers(signal), { deps: [] })
  const [q, setQ] = useState('')
  const [form, setForm] = useState(null)
  const [busy, setBusy] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const [modalFeedback, setModalFeedback] = useState(null)
  const [invite, setInvite] = useState(null)

  const needle = q.trim().toLocaleLowerCase('pt-BR')
  const items = (data?.items ?? []).filter((t) => !needle || [t.name, t.login].some((v) => (v ?? '').toLocaleLowerCase('pt-BR').includes(needle)))
  const pager = usePagination(items, needle)
  const pending = (data?.items ?? []).filter((t) => t.status === 'pending').length
  const forbidden = error?.status === 403

  const submit = async (e) => {
    e.preventDefault()
    setBusy('invite')
    setModalFeedback(null)
    try {
      const res = await inviteTeacher({ name: form.name.trim(), email: form.email.trim() })
      setForm(null)
      setInvite(res)
      reload()
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(null)
    }
  }

  const reissue = async (t) => {
    setBusy(t.id)
    setFeedback(null)
    try {
      setInvite(await reissueTeacherInvite(t.id))
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(null)
    }
  }

  return (
    <div className="pe pl ct st">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Professores</h1>
          <p className="pl-head__sub">
            Convide os professores da escola. Quem ainda não criou a senha já pode ser vinculado às disciplinas das turmas.
          </p>
        </div>
        {!forbidden && (
          <div className="pe-head__actions">
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => { setModalFeedback(null); setForm({ name: '', email: '' }) }}>
              <IconPlus /> Convidar professor
            </button>
          </div>
        )}
      </div>

      {!forbidden && (data?.items?.length ?? 0) > 0 && (
        <div className="pl-tools">
          <div className="pl-search">
            <IconSearch className="pl-search__icon" />
            <input className="pe-input pl-search__input" type="search" placeholder="Buscar por nome ou e-mail"
              aria-label="Buscar professores" value={q} onChange={(e) => setQ(e.target.value)} />
          </div>
        </div>
      )}

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {loading && <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando professores…</p>}
      {!loading && error && (
        <Banner tone="error">
          {forbidden ? 'Os convites de professor são da administração e da coordenação.' : (error.userMessage || 'Não foi possível carregar os professores.')}{' '}
          {!forbidden && <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>}
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconTeachers className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{needle ? 'Nenhum professor com essa busca' : 'Nenhum professor na escola ainda'}</h2>
            <p className="pl-empty__desc">{needle ? 'Tente outro termo.' : 'Convide o primeiro: ele recebe um link para criar a senha.'}</p>
          </div>
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          <p className="st-count">
            {items.length} {items.length === 1 ? 'professor' : 'professores'}
            {pending > 0 ? ` · ${pending} com convite pendente` : ''}
          </p>
          <ul className="student-list">
            {pager.items.map((t) => {
              const st = teacherStatus(t.status)
              return (
                <li key={t.id} className="student-list__row">
                  <span className="student-list__avatar" aria-hidden="true">{t.name.slice(0, 1).toUpperCase()}</span>
                  <span className="student-list__info">
                    <strong>{t.name}</strong>
                    {t.login && <span>{t.login}</span>}
                  </span>
                  {(st.label || st.canReissue) && (
                    <span className="student-list__access-wrap">
                      {st.label && <span className={`student-list__access student-list__access--${st.tone}`}>{st.label}</span>}
                      {st.canReissue && (
                        <button type="button" className="btn btn--ghost student-list__action" disabled={busy === t.id} onClick={() => reissue(t)}>
                          {busy === t.id ? <Spinner /> : null} Reenviar convite
                        </button>
                      )}
                    </span>
                  )}
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['professor', 'professores']} label="Paginação dos professores" />
        </>
      )}

      {form && (
        <Modal
          title="Convidar professor"
          onClose={() => !busy && setForm(null)}
          footer={
            <>
              <button type="button" className="btn btn--ghost" disabled={Boolean(busy)} onClick={() => setForm(null)}>Cancelar</button>
              <button type="submit" form="invite-teacher-form" className="btn btn--primary"
                disabled={Boolean(busy) || form.name.trim().length < 2 || !form.email.includes('@')}>
                {busy === 'invite' ? <Spinner /> : null} Convidar
              </button>
            </>
          }
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="invite-teacher-form" className="st-form" onSubmit={submit}>
            <Field label="Nome completo" htmlFor="teacher-name">
              <input id="teacher-name" className="input" maxLength={120} value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))} required autoFocus />
            </Field>
            <Field label="E-mail" htmlFor="teacher-email" hint="Vira o login do professor. Conta como uma vaga de professor do contrato.">
              <input id="teacher-email" className="input" type="email" value={form.email}
                onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))} required />
            </Field>
          </form>
        </Modal>
      )}

      {invite && <StudentInviteModal invite={invite} who="professor" onClose={() => setInvite(null)} />}
    </div>
  )
}
