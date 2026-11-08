import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import { createClass, deleteClass, listClasses, listPeople } from '../api/classes.js'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import ConfirmDialog from '../components/ConfirmDialog.jsx'
import ProfessorsDialog from '../components/ProfessorsDialog.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { IconClasses, IconPlus, IconTrash } from '../components/icons/Icons.jsx'
import './ClassesPages.css'

const EMPTY_FORM = { name: '', grade: '', subject: '', ownerId: '' }

/**
 * Turmas. A coordenação cria e exclui (turma é cadastro da escola, SPEC-017);
 * o professor vê as turmas em que é responsável; o aluno, as em que está.
 */
export default function ClassesListPage() {
  const navigate = useNavigate()
  const { isCoordinator, isStudent, href } = useRole()
  const canManage = isCoordinator
  const { data, error, loading, reload } = useAsync((signal) => listClasses(signal))
  const [feedback, setFeedback] = useState(null)
  const [creating, setCreating] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form, setForm] = useState(EMPTY_FORM)
  const [professors, setProfessors] = useState(null)
  const [toDelete, setToDelete] = useState(null)
  const [managingProfessors, setManagingProfessors] = useState(false)

  const items = data?.items ?? []

  // Professores servem ao formulário e ao nome do responsável no cartão.
  useEffect(() => {
    if (!canManage) return undefined
    const controller = new AbortController()
    listPeople('professor', controller.signal)
      .then(setProfessors)
      .catch(() => setProfessors([]))
    return () => controller.abort()
  }, [canManage])

  const reloadProfessors = () =>
    listPeople('professor')
      .then(setProfessors)
      .catch(() => {})

  const ownerName = (id) => professors?.find((p) => p.id === id)?.name

  const submitCreate = async (e) => {
    e.preventDefault()
    setBusy(true)
    try {
      const created = await createClass(form)
      setCreating(false)
      setForm(EMPTY_FORM)
      navigate(href(`/turmas/${created.id}`))
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const confirmDelete = async () => {
    setBusy(true)
    try {
      await deleteClass(toDelete.id)
      setFeedback({ tone: 'success', text: 'Turma excluída.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
      setToDelete(null)
    }
  }

  const subtitle = canManage
    ? 'Crie as turmas da escola, defina o professor responsável e matricule os alunos.'
    : isStudent
      ? 'As turmas em que você está matriculado.'
      : 'As turmas em que você é o professor responsável.'

  const emptyMessage = canManage
    ? 'Nenhuma turma na escola ainda. Crie a primeira e escolha o professor responsável.'
    : isStudent
      ? 'Você ainda não está em nenhuma turma.'
      : 'Você ainda não é responsável por nenhuma turma. As turmas são criadas pela coordenação da escola.'

  return (
    <div className="page">
      <div className="page__main">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Turmas</h1>
            <p className="page-head__subtitle">{subtitle}</p>
          </div>
          {canManage && (
            <div className="page-head__actions">
              <button type="button" className="btn btn--ghost" onClick={() => setManagingProfessors(true)}>
                Professores
              </button>
              <button type="button" className="btn btn--primary" onClick={() => setCreating(true)}>
                <IconPlus /> Nova turma
              </button>
            </div>
          )}
        </header>

        {feedback && (
          <Banner
            tone={feedback.tone}
            onClose={() => setFeedback(null)}
            autoCloseMs={feedback.tone === 'success' ? 4000 : undefined}
          >
            {feedback.text}
          </Banner>
        )}

        {loading && (
          <section className="card" style={{ padding: 24 }}>
            <PanelLoading rows={4} label="Carregando turmas" />
          </section>
        )}

        {!loading && error && (
          <section className="card" style={{ padding: 24 }}>
            <PanelError error={error} onRetry={reload} />
          </section>
        )}

        {!loading && !error && items.length === 0 && (
          <section className="card classes-empty">
            <PanelEmpty
              message={emptyMessage}
              actionLabel={canManage ? 'Criar turma' : undefined}
              onAction={canManage ? () => setCreating(true) : undefined}
            />
          </section>
        )}

        {!loading && !error && items.length > 0 && (
          <ul className="classes-grid">
            {items.map((c) => (
              <li key={c.id} className="card class-card">
                <Link to={href(`/turmas/${c.id}`)} className="class-card__link">
                  <span className="class-card__icon" aria-hidden="true">
                    <IconClasses />
                  </span>
                  <span className="class-card__body">
                    <strong className="class-card__name">{c.name}</strong>
                    <span className="class-card__meta">
                      {[c.subject, c.grade].filter(Boolean).join(' • ') || 'Sem disciplina/série'}
                    </span>
                    {canManage && ownerName(c.owner_id) && (
                      <span className="class-card__owner">Professor: {ownerName(c.owner_id)}</span>
                    )}
                    <span className="class-card__count">
                      {c.students?.length ?? 0} {(c.students?.length ?? 0) === 1 ? 'aluno' : 'alunos'}
                    </span>
                  </span>
                </Link>
                {canManage && (
                  <button
                    type="button"
                    className="class-card__delete"
                    aria-label={`Excluir ${c.name}`}
                    onClick={() => setToDelete(c)}
                  >
                    <IconTrash />
                  </button>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>

      {canManage && creating && (
        <Modal
          title="Nova turma"
          onClose={() => !busy && setCreating(false)}
          footer={
            <>
              <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setCreating(false)}>
                Cancelar
              </button>
              <button
                type="submit"
                form="create-class-form"
                className="btn btn--primary"
                disabled={busy || !form.name.trim() || !form.ownerId}
              >
                {busy ? <Spinner /> : null}
                Criar
              </button>
            </>
          }
        >
          <form id="create-class-form" className="classes-form" onSubmit={submitCreate}>
            <Field label="Nome da turma" htmlFor="class-name">
              <input
                id="class-name"
                className="input"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                placeholder="Ex.: 9º A"
                required
                autoFocus
              />
            </Field>
            <Field label="Professor responsável" htmlFor="class-owner">
              <select
                id="class-owner"
                className="select"
                value={form.ownerId}
                onChange={(e) => setForm((f) => ({ ...f, ownerId: e.target.value }))}
                required
              >
                <option value="">{professors === null ? 'Carregando…' : 'Selecione'}</option>
                {(professors ?? []).map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                  </option>
                ))}
              </select>
            </Field>
            {professors?.length === 0 && (
              <p className="class-empty__text">
                Nenhum professor cadastrado na escola.{' '}
                <button
                  type="button"
                  className="link-button"
                  onClick={() => {
                    setCreating(false)
                    setManagingProfessors(true)
                  }}
                >
                  Convidar professor
                </button>
              </p>
            )}
            <Field label="Série" htmlFor="class-grade" hint="Opcional">
              <input
                id="class-grade"
                className="input"
                value={form.grade}
                onChange={(e) => setForm((f) => ({ ...f, grade: e.target.value }))}
                placeholder="Ex.: 9º ano"
              />
            </Field>
            <Field label="Disciplina" htmlFor="class-subject" hint="Opcional">
              <input
                id="class-subject"
                className="input"
                value={form.subject}
                onChange={(e) => setForm((f) => ({ ...f, subject: e.target.value }))}
                placeholder="Ex.: Matemática"
              />
            </Field>
          </form>
        </Modal>
      )}

      {canManage && managingProfessors && (
        <ProfessorsDialog
          professors={professors ?? []}
          onClose={() => setManagingProfessors(false)}
          onChanged={reloadProfessors}
        />
      )}

      {toDelete && (
        <ConfirmDialog
          title="Excluir turma"
          message={
            (toDelete.students?.length ?? 0) > 0
              ? `A turma “${toDelete.name}” tem alunos. Remova os alunos antes de excluir.`
              : `Excluir a turma “${toDelete.name}”? Esta ação não pode ser desfeita.`
          }
          confirmLabel="Excluir"
          danger
          busy={busy}
          onConfirm={confirmDelete}
          onCancel={() => setToDelete(null)}
        />
      )}
    </div>
  )
}
