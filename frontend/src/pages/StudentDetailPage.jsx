import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { enrollStudents, getStudent, studentAccessById, updateStudent } from '../api/students.js'
import { useConfirm } from '../components/Confirm.jsx'
import StudentInviteModal from '../components/StudentInviteModal.jsx'
import { Button, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, Field, Menu, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { IconPencil } from '../components/icons/Icons.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { enrollSummary, enrollmentLine } from '../lib/enrollment.js'
import { accessInfo } from '../lib/studentAccess.js'
import './ModulePages.css'
import './ClassesPages.css'
import './PlanEditorPage.css'
import './StudentsPage.css'

/**
 * Ficha do aluno (SPEC-025 UI-04): dados do cadastro, turma do ano, histórico
 * de matrículas, acesso e situação. Inativar encerra a matrícula ativa e
 * suspende o acesso; reativar devolve o acesso (AL-05).
 */
export default function StudentDetailPage() {
  const { id } = useParams()
  const confirm = useConfirm()
  const { href } = useRole()
  const { data: st, error, loading, reload, setData } = useAsync((signal) => getStudent(id, signal), { deps: [id] })
  const [feedback, setFeedback] = useState(null)
  const [modalFeedback, setModalFeedback] = useState(null)
  const [editing, setEditing] = useState(null)
  const [invite, setInvite] = useState(null)
  const [busy, setBusy] = useState(false)
  const [target, setTarget] = useState('')
  const noClass = st && !st.enrollment && st.status !== 'inactive'
  const classes = useAsync((signal) => (noClass ? listClasses(signal) : Promise.resolve(null)), { deps: [noClass] })

  const fail = (err) => setFeedback({ tone: 'error', text: err.userMessage || err.message })

  const save = async (e) => {
    e.preventDefault()
    setBusy(true)
    setModalFeedback(null)
    try {
      await updateStudent(id, { name: editing.name.trim(), registration_code: editing.code.trim(), email: editing.email.trim() })
      setEditing(null)
      setFeedback({ tone: 'success', text: 'Dados do aluno salvos.' })
      reload()
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const setStatus = async (status) => {
    const inactivate = status === 'inactive'
    const ok = await confirm(inactivate
      ? {
          title: `Inativar ${st.name}?`,
          message: <>A matrícula ativa{st.enrollment ? <> em <strong>{st.enrollment.class_name}</strong></> : null} é encerrada como “saiu da escola” e o acesso ao Didax fica suspenso. O histórico continua. Dá para reativar depois.</>,
          confirmLabel: 'Inativar aluno',
          tone: 'danger',
        }
      : { title: `Reativar ${st.name}?`, message: 'O acesso volta a valer. A matrícula numa turma é feita à parte.', confirmLabel: 'Reativar' })
    if (!ok) return
    setBusy(true)
    try {
      await updateStudent(id, { status })
      setFeedback({ tone: 'success', text: inactivate ? `Cadastro de ${st.name} inativado.` : `Cadastro de ${st.name} reativado.` })
      reload()
    } catch (err) {
      fail(err)
    } finally {
      setBusy(false)
    }
  }

  const giveAccess = async () => {
    if (st.access === 'active') {
      const ok = await confirm({
        title: 'Redefinir a senha?',
        message: <><strong>{st.name}</strong> recebe um link novo para criar outra senha. A senha atual vale até o link ser usado.</>,
        confirmLabel: 'Gerar link',
      })
      if (!ok) return
    }
    setBusy(true)
    try {
      setInvite(await studentAccessById(id))
      reload()
    } catch (err) {
      fail(err)
    } finally {
      setBusy(false)
    }
  }

  const enroll = async () => {
    setBusy(true)
    try {
      const res = await enrollStudents(target, [id])
      setFeedback(enrollSummary(res.items))
      setTarget('')
      const fresh = await getStudent(id)
      setData(fresh)
    } catch (err) {
      fail(err)
    } finally {
      setBusy(false)
    }
  }

  if (loading && !st) {
    return <div className="pe ct"><p role="status" className="pe-loading"><Spinner /> Carregando o aluno…</p></div>
  }
  if (error || !st) {
    return (
      <div className="pe ct">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir o aluno</h1>
          <p className="pe-fail__text">{error?.userMessage || 'O link pode estar incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/alunos')}>Voltar aos alunos</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }

  const inactive = st.status === 'inactive'
  const access = accessInfo(st.access)
  const history = st.history ?? []
  const menu = [
    ...(!inactive && access.action ? [{ label: access.action, disabled: busy, onSelect: giveAccess }] : []),
    inactive
      ? { label: 'Reativar aluno', disabled: busy, onSelect: () => setStatus('active') }
      : { label: 'Inativar aluno', danger: true, disabled: busy, onSelect: () => setStatus('inactive') },
  ]
  const openClasses = (classes.data?.items ?? []).filter((c) => (c.status ?? 'active') === 'active')

  return (
    <div className="pe ct ct-detail st">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/alunos')}>Alunos</Link> / <span className="pe-crumbs__here">{st.name}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="ct-detail__title">{st.name}</h1>
          <div className="pe-head__meta st-detail__meta">
            <span>{[st.registration_code && `Código ${st.registration_code}`, st.email].filter(Boolean).join(' · ') || 'Sem código nem e-mail'}</span>
            {inactive && <Tag tone="neutral">Inativo</Tag>}
            {!inactive && access.label && <Tag tone="neutral">{access.label}</Tag>}
          </div>
        </div>
        <div className="pe-head__actions">
          <Button variant="secondary" disabled={busy} onClick={() => {
            setModalFeedback(null)
            setEditing({ name: st.name, code: st.registration_code ?? '', email: st.email ?? '' })
          }}>
            <IconPencil /> Editar dados
          </Button>
          <Menu label="Mais ações do aluno" items={menu} />
        </div>
      </header>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <section className="pe-card class-panel">
        <div className="st-section">
          <header className="class-panel__head">
            <h2 className="class-panel__title">Turma neste ano</h2>
          </header>
          {st.enrollment ? (
            <div className="st-current">
              <span className="st-current__text">
                <strong>{st.enrollment.class_name}</strong>
                <span>{enrollmentLine(st.enrollment)}</span>
              </span>
              <Link className="btn btn--ghost" to={href(`/turmas/${st.enrollment.class_id}`)}>Abrir a turma</Link>
            </div>
          ) : inactive ? (
            <p className="class-empty__text">Aluno inativo: reative para matricular numa turma.</p>
          ) : (
            <div className="st-current">
              <span className="st-current__text">
                <strong>Sem turma</strong>
                <span>Matricule o aluno numa turma ativa. Para trocar de turma depois, use “Transferir” na turma.</span>
              </span>
              <div className="st-enroll">
                <select className="input" aria-label="Turma para matricular" value={target} onChange={(e) => setTarget(e.target.value)}
                  disabled={busy || classes.loading}>
                  <option value="">{classes.loading ? 'Carregando turmas…' : 'Escolha a turma'}</option>
                  {openClasses.map((c) => <option key={c.id} value={c.id}>{[c.name, c.grade].filter(Boolean).join(' · ')}</option>)}
                </select>
                <button type="button" className="btn btn--primary" disabled={busy || !target} onClick={enroll}>
                  {busy ? <Spinner /> : null} Matricular
                </button>
              </div>
            </div>
          )}
        </div>

        <div className="st-section">
          <header className="class-panel__head">
            <h2 className="class-panel__title">Histórico de matrículas</h2>
          </header>
          {history.length === 0 ? (
            <p className="class-empty__text">Nenhuma matrícula ainda.</p>
          ) : (
            <ul className="st-history">
              {history.map((e) => (
                <li key={e.id} className={e.status === 'active' ? 'st-history__active' : undefined}>{enrollmentLine(e)}</li>
              ))}
            </ul>
          )}
        </div>
      </section>

      {editing && (
        <Modal
          title="Editar dados do aluno"
          onClose={() => !busy && setEditing(null)}
          footer={
            <>
              <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setEditing(null)}>Cancelar</button>
              <button type="submit" form="edit-student-form" className="btn btn--primary" disabled={busy || editing.name.trim().length < 2}>
                {busy ? <Spinner /> : null} Salvar
              </button>
            </>
          }
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="edit-student-form" className="st-form" onSubmit={save}>
            <Field label="Nome completo" htmlFor="edit-student-name">
              <input id="edit-student-name" className="input" maxLength={120} value={editing.name}
                onChange={(e) => setEditing((v) => ({ ...v, name: e.target.value }))} required autoFocus />
            </Field>
            <Field label="Código de matrícula" htmlFor="edit-student-code" hint="Opcional. Único na escola.">
              <input id="edit-student-code" className="input" maxLength={40} value={editing.code}
                onChange={(e) => setEditing((v) => ({ ...v, code: e.target.value }))} />
            </Field>
            <Field label="E-mail" htmlFor="edit-student-email" hint="Opcional.">
              <input id="edit-student-email" className="input" type="email" value={editing.email}
                onChange={(e) => setEditing((v) => ({ ...v, email: e.target.value }))} />
            </Field>
          </form>
        </Modal>
      )}

      {invite && <StudentInviteModal invite={invite} onClose={() => setInvite(null)} />}
    </div>
  )
}
