import { useMemo, useState } from 'react'

import { listClasses } from '../../api/classes.js'
import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { interventionClass, interventionErrors } from '../../lib/literacy.js'
import { Banner, Modal, Spinner } from '../ui.jsx'

/**
 * Cadastro de intervenção do Letramento: para um aluno ou para um grupo da
 * mesma turma com a mesma dificuldade. Abre com o aluno de origem marcado e,
 * quando vem de uma correção ou recomendação, com a habilidade, a evidência e
 * a atividade preenchidas (tudo editável). Nada é criado sem o professor
 * confirmar (RN-019).
 */
export default function LiteracyInterventionDialog({ studentId, classId, initial, origin = 'manual', title = 'Nova intervenção', onClose, onSaved }) {
  const classes = useAsync((signal) => listClasses(signal))
  const cls = useMemo(() => interventionClass(classes.data?.items, studentId, classId), [classes.data, studentId, classId])
  const roster = (cls?.students ?? []).filter((s) => !s.anonymized)
  const [chosen, setChosen] = useState(() => new Set(studentId ? [studentId] : []))
  const [rec, setRec] = useState({ competency: '', skill: '', evidence: '', justification: '', activity: '', goal: '', ...initial })
  const [tried, setTried] = useState(false)
  const [saving, setSaving] = useState(false)
  const [failure, setFailure] = useState('')
  const errors = interventionErrors(rec)
  if (tried && chosen.size === 0) errors.students = 'Escolha ao menos um aluno.'

  const toggle = (id) =>
    setChosen((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  const field = (key, label, multiline = false, hint = '') => (
    <label className="field">
      <span className="field__label">{label}</span>
      {multiline ? (
        <textarea className="input" rows={3} value={rec[key] ?? ''} onChange={(e) => setRec({ ...rec, [key]: e.target.value })} />
      ) : (
        <input className="input" value={rec[key] ?? ''} onChange={(e) => setRec({ ...rec, [key]: e.target.value })} />
      )}
      {hint && <span className="field__hint">{hint}</span>}
      {tried && errors[key] && <span className="field__error">{errors[key]}</span>}
    </label>
  )
  const save = async () => {
    setTried(true)
    if (Object.keys(interventionErrors(rec)).length > 0 || chosen.size === 0) return
    setSaving(true)
    setFailure('')
    try {
      await api.createIntervention({ student_ids: [...chosen], origin, recommendation: rec })
      onSaved?.()
    } catch (err) {
      setFailure(err.userMessage || err.message)
      setSaving(false)
    }
  }

  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={save} disabled={saving}>
            {saving ? <Spinner /> : null} Registrar intervenção
          </button>
        </>
      }
    >
      <div className="lit-form">
        {failure && <Banner tone="error">{failure}</Banner>}
        <fieldset className="lit-iv-students">
          <legend className="field__label">
            Alunos{cls ? ` · ${cls.name}` : ''}
            {chosen.size > 1 && <span className="lit-muted"> · {chosen.size} no grupo</span>}
          </legend>
          {classes.loading && !classes.data ? (
            <p className="lit-muted">Carregando a turma…</p>
          ) : !cls ? (
            <p className="lit-muted">Turma não encontrada.</p>
          ) : (
            <>
              <span className="field__hint">Marque quem tem a mesma dificuldade para acompanhar o grupo junto.</span>
              <ul className="lit-iv-students__list">
                {roster.map((s) => (
                  <li key={s.id}>
                    <label className="lit-iv-students__item">
                      <input type="checkbox" checked={chosen.has(s.id)} onChange={() => toggle(s.id)} />
                      {s.name}
                    </label>
                  </li>
                ))}
              </ul>
            </>
          )}
          {tried && errors.students && <span className="field__error">{errors.students}</span>}
        </fieldset>
        {field('skill', 'Habilidade a desenvolver')}
        {rec.evidence ? field('evidence', 'Evidência', true, 'Trecho ou dado que mostra a dificuldade.') : null}
        {field('activity', 'O que vai ser feito', true)}
        {field('goal', 'Objetivo')}
        {field('justification', 'Justificativa', true)}
      </div>
    </Modal>
  )
}
