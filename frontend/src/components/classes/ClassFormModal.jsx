import { useEffect, useState } from 'react'

import * as curriculum from '../../api/curriculum.js'
import * as schoolApi from '../../api/school.js'
import { useSession } from '../../app/session.jsx'
import { initialSelection, rowErrors, SHIFTS, subjectErrorsFromDetails, subjectsPayload } from '../../lib/classes.js'
import { describeError, reasonText } from '../../lib/errors.js'
import { shiftLabel } from '../../lib/format.js'
import { Banner, Button, Field, Modal } from '../ui'
import { SubjectsEditor } from './SubjectsEditor.jsx'
import './ClassForm.css'

/**
 * Nova turma (SPEC-005 FR-83; SPEC-003 FR-41): ano letivo (em preparação ou
 * ativo), série, nome, turno e as disciplinas da matriz da série.
 */
export function ClassFormModal({ open, years, teachers, onClose, onCreated }) {
  const s = useSession()
  const openYears = (years ?? []).filter((y) => y.status !== 'CLOSED')
  const activeYear = openYears.find((y) => y.status === 'ACTIVE') ?? openYears[0]
  const [form, setForm] = useState({
    academicYearId: '',
    gradeLevelId: '',
    name: '',
    shift: 'MORNING',
  })
  const [grades, setGrades] = useState([])
  const [rows, setRows] = useState([])
  const [touched, setTouched] = useState(false)
  const [error, setError] = useState(null)
  const [subjectErrors, setSubjectErrors] = useState({})
  const [busy, setBusy] = useState(false)
  const academicYearId = form.academicYearId || activeYear?.id || ''

  useEffect(() => {
    if (!open || grades.length) return undefined
    const ctrl = new AbortController()
    curriculum
      .gradeLevels(s.api, { signal: ctrl.signal })
      .then((r) => setGrades(r.items.filter((g) => g.isActive !== false).sort((a, b) => a.sortOrder - b.sortOrder)))
      .catch((err) => err.code !== 'ABORTED' && setError(describeError(err)))
    return () => ctrl.abort()
  }, [open, grades.length, s.api])

  useEffect(() => {
    if (!form.gradeLevelId) return undefined
    const ctrl = new AbortController()
    setRows([])
    curriculum
      .gradeSubjects(s.api, form.gradeLevelId, { signal: ctrl.signal })
      .then((r) => setRows(initialSelection(r.items)))
      .catch((err) => err.code !== 'ABORTED' && setError(describeError(err)))
    return () => ctrl.abort()
  }, [form.gradeLevelId, s.api])

  const reset = () => {
    setForm({
      academicYearId: '',
      gradeLevelId: '',
      name: '',
      shift: 'MORNING',
    })
    setRows([])
    setTouched(false)
    setError(null)
    setSubjectErrors({})
  }

  const local = {
    academicYearId: academicYearId ? '' : 'Abra um ano letivo antes de criar turmas.',
    gradeLevelId: form.gradeLevelId ? '' : 'Escolha a série.',
    name: form.name.trim() ? (form.name.trim().length > 60 ? 'Use até 60 caracteres.' : '') : 'Dê um nome à turma.',
  }
  const lessons = rowErrors(rows)
  const fields = error?.fields ?? {}

  const submit = async (e) => {
    e.preventDefault()
    setTouched(true)
    if (local.academicYearId || local.gradeLevelId || local.name || Object.keys(lessons).length) return
    const subjects = subjectsPayload(rows)
    setBusy(true)
    setError(null)
    setSubjectErrors({})
    try {
      const created = await schoolApi.createClassGroup(s.api, {
        academicYearId,
        gradeLevelId: form.gradeLevelId,
        name: form.name.trim(),
        shift: form.shift,
        subjects,
      })
      reset()
      onCreated(created)
    } catch (err) {
      const d = describeError(err)
      setError(d)
      setSubjectErrors(subjectErrorsFromDetails(err.details, subjects, reasonText))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      title="Nova turma"
      description="A turma fica no ano letivo escolhido, com as disciplinas da matriz da série."
      size="lg"
      onClose={() => (reset(), onClose())}
      dismissable={!busy}
      footer={
        <>
          <Button onClick={() => (reset(), onClose())} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="class-form" loading={busy}>
            Criar turma
          </Button>
        </>
      }
    >
      <form id="class-form" className="class-form" onSubmit={submit} noValidate>
        {error && error.kind !== 'invalid' && (
          <Banner tone={error.tone} title={error.title}>
            {error.message}
          </Banner>
        )}
        {error?.kind === 'invalid' && !Object.keys(fields).some((f) => !f.startsWith('subjects')) && (
          <Banner tone="danger" title="Confira as disciplinas marcadas." />
        )}
        <div className="class-form__grid">
          <Field
            label="Ano letivo"
            control="select"
            value={academicYearId}
            error={(touched && local.academicYearId) || fields.academicYearId}
            onChange={(e) => setForm({ ...form, academicYearId: e.target.value })}
          >
            {openYears.map((y) => (
              <option key={y.id} value={y.id}>
                {y.year}
                {y.status === 'DRAFT' ? ' (em preparação)' : ' (ativo)'}
              </option>
            ))}
          </Field>
          <Field
            label="Série"
            control="select"
            value={form.gradeLevelId}
            error={(touched && local.gradeLevelId) || fields.gradeLevelId}
            onChange={(e) => setForm({ ...form, gradeLevelId: e.target.value })}
          >
            <option value="">Escolha a série</option>
            {grades.map((g) => (
              <option key={g.id} value={g.id}>
                {g.name}
              </option>
            ))}
          </Field>
          <Field
            label="Nome da turma"
            placeholder="6º A"
            value={form.name}
            error={(touched && local.name) || fields.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
          />
          <Field label="Turno" control="select" value={form.shift} error={fields.shift} onChange={(e) => setForm({ ...form, shift: e.target.value })}>
            {SHIFTS.map((sh) => (
              <option key={sh} value={sh}>
                {shiftLabel[sh]}
              </option>
            ))}
          </Field>
        </div>
        <SubjectsEditor rows={rows} onChange={setRows} teachers={teachers} errors={{ ...(touched ? lessons : {}), ...subjectErrors }} />
      </form>
    </Modal>
  )
}
