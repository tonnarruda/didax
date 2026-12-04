import { useId, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { generateRecovery } from '../api/diagnosis.js'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { RECOVERY_COUNTS, RECOVERY_DEFAULT_COUNT, RECOVERY_LEVELS, candidateLabel, levelOf } from '../lib/recovery.js'
import AICost from './AICost.jsx'
import { IconSparkles } from './icons/Icons.jsx'
import { Banner, Modal, Spinner } from './ui.jsx'
import './RecoveryDialog.css'

/**
 * Gerar recuperação a partir do diagnóstico (F2-07). Os alunos vêm marcados;
 * o servidor recalcula o diagnóstico e recusa quem não estiver sinalizado. A
 * atividade nasce como rascunho e abre no editor para o professor revisar.
 */
export default function RecoveryDialog({ group, candidates, klass, subject, subjects, period, onClose }) {
  const navigate = useNavigate()
  const { href } = useRole()
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const ids = useId()
  const [chosen, setChosen] = useState(() => candidates.map((st) => st.student_id))
  const [count, setCount] = useState(RECOVERY_DEFAULT_COUNT)
  const [level, setLevel] = useState(RECOVERY_LEVELS[0].id)
  // Disciplina: a do filtro; sem filtro, a única do professor na turma; com
  // mais de uma, ele escolhe aqui.
  const [pickedSubject, setPickedSubject] = useState(subject || (subjects.length === 1 ? subjects[0] : ''))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const toggle = (id) => setChosen((list) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]))
  const ready = chosen.length > 0 && pickedSubject && !busy && !aiBlocked

  const submit = async () => {
    if (!ready) return
    setBusy(true)
    setError(null)
    const short = await checkCredits([{ feature: 'recuperacao' }])
    if (short) {
      setError(short)
      setBusy(false)
      return
    }
    try {
      const asm = await generateRecovery({
        classId: klass.id, subject: pickedSubject, period, skillCodes: [group.skill_code],
        studentIds: chosen, count, difficulties: levelOf(level).difficulties,
      })
      navigate(href(`/avaliacoes/${asm.id}`))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Gerar recuperação · ${group.skill_code}`}
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
          <AICost feature="recuperacao" />
          <button type="button" className="btn btn--ai" disabled={!ready} onClick={submit}>
            {busy ? <Spinner /> : <IconSparkles />} {busy ? 'Gerando…' : 'Gerar rascunho'}
          </button>
        </>
      }
    >
      <div className="recovery" data-testid="recovery-dialog">
        {group.description && <p className="recovery__desc">{group.description}</p>}
        <p className="recovery__lead">
          A IA monta uma atividade de <strong>{klass.name}</strong> só para os alunos marcados. Ela nasce como
          <strong> rascunho</strong> e <strong>fora da média</strong>: você revisa as questões, decide se conta nota e publica.
        </p>
        {error && <Banner tone="error">{error}</Banner>}

        <fieldset className="recovery__field">
          <legend>Alunos ({chosen.length} de {candidates.length})</legend>
          <ul className="recovery__students" data-testid="recovery-students">
            {candidates.map((st) => (
              <li key={st.student_id}>
                <label className="module-check">
                  <input type="checkbox" checked={chosen.includes(st.student_id)} onChange={() => toggle(st.student_id)} disabled={busy} />
                  <span>{candidateLabel(st)}</span>
                </label>
              </li>
            ))}
          </ul>
          {chosen.length === 0 && <p className="recovery__warn">Marque pelo menos um aluno.</p>}
        </fieldset>

        <div className="recovery__row">
          {!subject && subjects.length > 1 && (
            <label className="recovery__field" htmlFor={`${ids}-subject`}>
              <span className="recovery__label">Disciplina</span>
              <select id={`${ids}-subject`} className="module-select" value={pickedSubject} onChange={(e) => setPickedSubject(e.target.value)} disabled={busy}>
                <option value="">Escolha</option>
                {subjects.map((s) => <option key={s} value={s}>{s}</option>)}
              </select>
            </label>
          )}
          <label className="recovery__field recovery__field--count" htmlFor={`${ids}-count`}>
            <span className="recovery__label">Questões</span>
            <select id={`${ids}-count`} className="module-select" value={count} onChange={(e) => setCount(Number(e.target.value))} disabled={busy}>
              {RECOVERY_COUNTS.map((n) => <option key={n} value={n}>{n}</option>)}
            </select>
          </label>
          <label className="recovery__field" htmlFor={`${ids}-level`}>
            <span className="recovery__label">Nível</span>
            <select id={`${ids}-level`} className="module-select" value={level} onChange={(e) => setLevel(e.target.value)} disabled={busy}>
              {RECOVERY_LEVELS.map((l) => <option key={l.id} value={l.id}>{l.label}</option>)}
            </select>
            <span className="recovery__hint">{levelOf(level).hint}</span>
          </label>
        </div>
      </div>
    </Modal>
  )
}
