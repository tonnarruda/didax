import { useId, useMemo, useState } from 'react'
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
 * Gerar recuperação (F2-07) dentro de uma intervenção (F2-08). Os alunos vêm
 * marcados; o servidor recalcula o diagnóstico e recusa quem não estiver
 * sinalizado (ou fora da intervenção). A atividade nasce como rascunho e abre
 * no editor para o professor revisar.
 *
 * - Do diagnóstico: `candidates` são os sinalizados na habilidade; com
 *   intervenções em andamento da habilidade (`interventions`), o professor
 *   escolhe entre abrir uma nova ou pôr a atividade numa delas.
 * - Da página da intervenção: `fixedIntervention` já decide; os candidatos
 *   são os alunos dela.
 */
export default function RecoveryDialog({
  skillCodes, description = '', candidates, klass, subject = '', subjects = [], period = '',
  interventions = [], fixedIntervention = null, onClose,
}) {
  const navigate = useNavigate()
  const { href } = useRole()
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const ids = useId()
  // '' abre uma intervenção nova; um id põe a atividade naquela.
  const [target, setTarget] = useState(fixedIntervention?.id ?? '')
  const chosenItv = fixedIntervention ?? interventions.find((it) => it.id === target) ?? null
  // Na intervenção, os candidatos são os alunos dela (com a situação da foto).
  const people = useMemo(() => (chosenItv ? studentsOf(chosenItv, skillCodes) : candidates), [chosenItv, candidates, skillCodes])
  const [chosen, setChosen] = useState(() => people.map((st) => st.student_id))
  const [count, setCount] = useState(RECOVERY_DEFAULT_COUNT)
  const [level, setLevel] = useState(RECOVERY_LEVELS[0].id)
  // Disciplina: a do filtro; sem filtro, a única do professor na turma; com
  // mais de uma, ele escolhe aqui. Na intervenção, a dela.
  const [pickedSubject, setPickedSubject] = useState(subject || (subjects.length === 1 ? subjects[0] : ''))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const pickTarget = (id) => {
    setTarget(id)
    const itv = interventions.find((it) => it.id === id)
    setChosen((itv ? studentsOf(itv, skillCodes) : candidates).map((st) => st.student_id))
  }
  const toggle = (id) => setChosen((list) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]))
  const needsSubject = !chosenItv && !subject && subjects.length > 1
  const ready = chosen.length > 0 && (chosenItv || pickedSubject) && !busy && !aiBlocked

  const submit = async () => {
    if (!ready) return
    setBusy(true)
    setError(null)
    const short = await checkCredits([{ feature: 'recuperacao', units: count }])
    if (short) {
      setError(short)
      setBusy(false)
      return
    }
    try {
      const asm = await generateRecovery(chosenItv
        ? { interventionId: chosenItv.id, skillCodes, studentIds: chosen, count, difficulties: levelOf(level).difficulties }
        : {
            classId: klass.id, subject: pickedSubject, period, skillCodes,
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
      title={`Gerar recuperação · ${skillCodes.join(', ')}`}
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
          <AICost feature="recuperacao" quantity={count} />
          <button type="button" className="btn btn--ai" disabled={!ready} onClick={submit}>
            {busy ? <Spinner /> : <IconSparkles />} {busy ? 'Gerando…' : 'Gerar rascunho'}
          </button>
        </>
      }
    >
      <div className="recovery" data-testid="recovery-dialog">
        {description && <p className="recovery__desc">{description}</p>}
        <p className="recovery__lead">
          A IA monta uma atividade de <strong>{klass.name}</strong> só para os alunos marcados. Ela nasce como
          <strong> rascunho</strong> e <strong>fora da média</strong>: você revisa as questões, decide se conta nota e publica.
        </p>
        {error && <Banner tone="error">{error}</Banner>}

        {fixedIntervention ? (
          <p className="recovery__lead" data-testid="recovery-intervention">A atividade entra na intervenção <strong>{fixedIntervention.title}</strong>.</p>
        ) : (
          <label className="recovery__field" htmlFor={`${ids}-itv`}>
            <span className="recovery__label">Intervenção</span>
            {interventions.length === 0 ? (
              <span className="recovery__hint" data-testid="recovery-intervention">Abre uma intervenção nova com esta atividade, para acompanhar os alunos até concluir.</span>
            ) : (
              <>
                <select id={`${ids}-itv`} className="module-select" value={target} onChange={(e) => pickTarget(e.target.value)} disabled={busy} data-testid="recovery-intervention">
                  <option value="">Abrir uma intervenção nova</option>
                  {interventions.map((it) => <option key={it.id} value={it.id}>Pôr em “{it.title}”</option>)}
                </select>
                <span className="recovery__hint">
                  {chosenItv ? 'Só os alunos dessa intervenção podem receber a atividade.' : 'Já existe intervenção em andamento nesta habilidade; você pode pôr a atividade nela.'}
                </span>
              </>
            )}
          </label>
        )}

        <fieldset className="recovery__field">
          <legend>Alunos ({chosen.length} de {people.length})</legend>
          <ul className="recovery__students" data-testid="recovery-students">
            {people.map((st) => (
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
          {needsSubject && (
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

/**
 * Os alunos da intervenção como candidatos: a situação da foto na primeira
 * das habilidades pedidas.
 */
function studentsOf(itv, skillCodes) {
  const names = Object.fromEntries((itv.students ?? []).map((s) => [s.id, s.name]))
  const rows = []
  for (const id of (itv.students ?? []).map((s) => s.id)) {
    const snap = (itv.baseline?.students ?? []).find((st) => st.student_id === id && skillCodes.includes(st.skill_code))
      ?? (itv.baseline?.students ?? []).find((st) => st.student_id === id)
    rows.push({ student_id: id, student_name: names[id], status: snap?.status, percent: snap?.percent })
  }
  return rows
}
