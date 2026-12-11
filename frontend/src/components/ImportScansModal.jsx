import { useEffect, useState } from 'react'

import { getClass } from '../api/classes.js'
import AICost from './AICost.jsx'
import { Spinner, Modal } from './ui.jsx'
import './ImportScansModal.css'

const ACCEPT = 'image/jpeg,image/png,image/webp,application/pdf,.jpg,.jpeg,.png,.webp,.pdf'

/**
 * Modal em 3 passos: prova/turma → arquivos → mapear alunos → importar.
 */
export default function ImportScansModal({
  assessments = [],
  classes = [],
  busy = false,
  onClose,
  onSubmit,
}) {
  const [step, setStep] = useState(0)
  const [assessmentId, setAssessmentId] = useState('')
  const [classId, setClassId] = useState('')
  const [rows, setRows] = useState([])
  const [students, setStudents] = useState([])
  const [studentsLoading, setStudentsLoading] = useState(false)
  const [error, setError] = useState(null)

  const assessment = assessments.find((item) => item.id === assessmentId)
  const classOptions = (assessment?.class_ids?.length
    ? classes.filter((item) => assessment.class_ids.includes(item.id))
    : classes)

  useEffect(() => {
    if (!classId) {
      setStudents([])
      return undefined
    }
    const ctrl = new AbortController()
    setStudentsLoading(true)
    getClass(classId, ctrl.signal)
      .then((cls) => {
        // Atividade direcionada (F2-06): só quem a recebeu tem prova a importar.
        const targets = assessment?.student_ids ?? []
        const all = cls.students ?? []
        setStudents(targets.length ? all.filter((st) => targets.includes(st.id)) : all)
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        setStudents([])
        setError(err.userMessage || err.message)
      })
      .finally(() => setStudentsLoading(false))
    return () => ctrl.abort()
  }, [classId, assessment?.student_ids])

  const addFiles = (fileList) => {
    const next = [...rows]
    for (const file of Array.from(fileList || [])) {
      next.push({
        key: `${file.name}-${file.size}-${file.lastModified}-${Math.random()}`,
        file,
        studentId: '',
        studentName: '',
      })
    }
    setRows(next)
  }

  const setStudent = (key, studentId) => {
    const student = students.find((item) => item.id === studentId)
    setRows((current) => current.map((row) => (
      row.key === key
        ? { ...row, studentId, studentName: student?.name || '' }
        : row
    )))
  }

  const canContinueStep0 = assessmentId && classId
  const canContinueStep1 = rows.length > 0
  const canSubmit = rows.length > 0 && rows.every((row) => row.studentId)

  const submit = async () => {
    setError(null)
    try {
      await onSubmit({
        assessmentId,
        classId,
        files: rows.map((row) => ({
          file: row.file,
          studentId: row.studentId,
          studentName: row.studentName,
        })),
      })
    } catch (err) {
      setError(err.userMessage || err.message)
    }
  }

  return (
    <Modal
      wide
      title="Importar provas"
      onClose={onClose}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" disabled={busy} onClick={onClose}>
            Cancelar
          </button>
          {step > 0 && (
            <button className="btn btn--ghost" type="button" disabled={busy} onClick={() => setStep((s) => s - 1)}>
              Voltar
            </button>
          )}
          {step < 2 && (
            <button
              className="btn btn--primary"
              type="button"
              disabled={busy || (step === 0 ? !canContinueStep0 : !canContinueStep1)}
              onClick={() => setStep((s) => s + 1)}
            >
              Continuar
            </button>
          )}
          {/* Cobrança por bloco de folhas no mês: o total depende do bloco já aberto, então mostra a regra por folha. */}
          {step === 2 && <AICost feature="correcao_scan" />}
          {step === 2 && (
            <button className="btn btn--primary" type="button" disabled={busy || !canSubmit} onClick={submit}>
              {busy ? <Spinner /> : null} Corrigir com IA
            </button>
          )}
        </>
      )}
    >
      <div className="import-scans">
        <ol className="import-scans__steps" aria-label="Etapas">
          <li className={step === 0 ? 'is-active' : ''}>1. Prova</li>
          <li className={step === 1 ? 'is-active' : ''}>2. Arquivos</li>
          <li className={step === 2 ? 'is-active' : ''}>3. Alunos</li>
        </ol>

        {error && <p className="import-scans__error" role="alert">{error}</p>}

        {step === 0 && (
          <div className="import-scans__form">
            <label className="import-scans__field">
              <span>Avaliação</span>
              <select
                className="module-select"
                value={assessmentId}
                onChange={(e) => {
                  setAssessmentId(e.target.value)
                  setClassId('')
                  setRows([])
                }}
              >
                <option value="">Selecione…</option>
                {assessments.map((item) => (
                  <option key={item.id} value={item.id}>{item.title}</option>
                ))}
              </select>
            </label>
            <label className="import-scans__field">
              <span>Turma</span>
              <select
                className="module-select"
                value={classId}
                onChange={(e) => {
                  setClassId(e.target.value)
                  setRows((current) => current.map((row) => ({ ...row, studentId: '', studentName: '' })))
                }}
                disabled={!assessmentId}
              >
                <option value="">Selecione…</option>
                {classOptions.map((item) => (
                  <option key={item.id} value={item.id}>{item.name}</option>
                ))}
              </select>
            </label>
          </div>
        )}

        {step === 1 && (
          <div className="import-scans__upload">
            <label className="import-scans__drop">
              <input
                type="file"
                accept={ACCEPT}
                multiple
                onChange={(e) => {
                  addFiles(e.target.files)
                  e.target.value = ''
                }}
              />
              <strong>Arraste fotos ou PDFs</strong>
              <span>ou clique para selecionar vários arquivos</span>
            </label>
            {rows.length > 0 && (
              <ul className="import-scans__files">
                {rows.map((row) => (
                  <li key={row.key}>
                    <span>{row.file.name}</span>
                    <button
                      type="button"
                      className="btn btn--ghost"
                      onClick={() => setRows((current) => current.filter((item) => item.key !== row.key))}
                    >
                      Remover
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}

        {step === 2 && (
          <div className="import-scans__map">
            {studentsLoading && <p className="module-list__meta">Carregando alunos…</p>}
            {!studentsLoading && students.length === 0 && (
              <p className="module-list__meta">Nenhum aluno nesta turma. Cadastre alunos antes de importar.</p>
            )}
            <ul className="import-scans__map-list">
              {rows.map((row) => (
                <li key={row.key}>
                  <div>
                    <strong>{row.file.name}</strong>
                    <span className="module-list__meta">{Math.round(row.file.size / 1024)} KB</span>
                  </div>
                  <select
                    className="module-select"
                    aria-label={`Aluno de ${row.file.name}`}
                    value={row.studentId}
                    onChange={(e) => setStudent(row.key, e.target.value)}
                  >
                    <option value="">Associar aluno…</option>
                    {students.map((student) => (
                      <option key={student.id} value={student.id}>{student.name}</option>
                    ))}
                  </select>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>
    </Modal>
  )
}
