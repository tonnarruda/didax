import { useState } from 'react'

import { endEnrollment, transferEnrollment } from '../api/students.js'
import { END_REASONS, transferTargets } from '../lib/enrollment.js'
import { Field, Modal, ModalFeedback, Spinner } from './ui.jsx'
import './Enrollment.css'

/**
 * Encerrar a matrícula com motivo (SPEC-025 MT-05). O histórico do aluno na
 * turma (notas, chamada, envios) fica; ele só sai da lista ativa.
 */
export function EndEnrollmentModal({ student, klass, onClose, onDone }) {
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const submit = async () => {
    setBusy(true)
    setFeedback(null)
    try {
      await endEnrollment(student.enrollment_id, reason)
      onDone(`Matrícula de ${student.name} em ${klass.name} encerrada.`)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Encerrar matrícula"
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
          <button type="button" className="btn btn--danger" disabled={busy || !reason} onClick={submit}>
            {busy ? <Spinner /> : null} Encerrar matrícula
          </button>
        </>
      }
    >
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      <p className="enr-lead">
        <strong>{student.name}</strong> sai da lista de {klass.name}. Notas, chamada e envios feitos nesta turma continuam no histórico.
        Para mudar de turma, use “Transferir”.
      </p>
      <fieldset className="enr-reasons">
        <legend className="field__label">Motivo</legend>
        {END_REASONS.map((r) => (
          <label key={r.value} className={`enr-reason${reason === r.value ? ' enr-reason--on' : ''}`}>
            <input type="radio" name="end-reason" value={r.value} checked={reason === r.value} onChange={() => setReason(r.value)} />
            <span className="enr-row__info">
              <strong>{r.label}</strong>
              <span>{r.hint}</span>
            </span>
          </label>
        ))}
      </fieldset>
    </Modal>
  )
}

/**
 * Transferir para outra turma do mesmo ano (SPEC-025 MT-04): a matrícula
 * daqui fecha como "transferido" e abre outra na turma escolhida, com o
 * mesmo aluno e o mesmo acesso.
 */
export function TransferModal({ student, klass, classes, onClose, onDone }) {
  const targets = transferTargets(classes, klass)
  const [to, setTo] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const submit = async () => {
    setBusy(true)
    setFeedback(null)
    try {
      await transferEnrollment(student.enrollment_id, to)
      const name = targets.find((c) => c.id === to)?.name ?? 'a outra turma'
      onDone(`${student.name} agora está em ${name}.`)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Transferir ${student.name}`}
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
          <button type="button" className="btn btn--primary" disabled={busy || !to} onClick={submit}>
            {busy ? <Spinner /> : null} Transferir
          </button>
        </>
      }
    >
      <ModalFeedback feedback={feedback} onDismiss={() => setFeedback(null)} />
      {targets.length === 0 ? (
        <p className="enr-lead">Não há outra turma ativa em {klass.school_year} para onde transferir.</p>
      ) : (
        <>
          <p className="enr-lead">O aluno continua com o mesmo cadastro e o mesmo acesso. O histórico em {klass.name} fica guardado.</p>
          <Field label={`Turma de destino (${klass.school_year})`} htmlFor="transfer-to">
            <select id="transfer-to" className="input" value={to} onChange={(e) => setTo(e.target.value)} autoFocus>
              <option value="">Escolha a turma</option>
              {targets.map((c) => <option key={c.id} value={c.id}>{[c.name, c.grade].filter(Boolean).join(' · ')}</option>)}
            </select>
          </Field>
        </>
      )}
    </Modal>
  )
}
