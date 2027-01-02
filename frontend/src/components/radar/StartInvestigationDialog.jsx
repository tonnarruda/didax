import { useId, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import { listClasses } from '../../api/classes.js'
import { createKit, listKits, startInvestigations } from '../../api/radar.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { kitProgress, startSummary } from '../../lib/radar.js'
import { Banner, Modal, Spinner } from '../ui.jsx'
import '../RecoveryDialog.css'
import './Radar.css'

const same = (a, b) => (a ?? '').trim().toLocaleLowerCase('pt-BR') === (b ?? '').trim().toLocaleLowerCase('pt-BR')
/**
 * Iniciar uma investigação: escolher o conjunto liberado e os alunos. Vem do
 * diagnóstico ou de uma intervenção (turma e alunos já escolhidos) ou de um
 * conjunto (kit), quando a turma se escolhe aqui. Sem conjunto liberado para
 * a habilidade, o caminho é preparar um.
 */
export default function StartInvestigationDialog({ skillCode, description = '', subject = '', klass = null, studentIds = [], kit = null, interventionId = '', onClose, onStarted }) {
  const navigate = useNavigate()
  const { href } = useRole()
  const ids = useId()
  const code = kit?.skill_code ?? skillCode
  const kits = useAsync((signal) => (kit ? Promise.resolve({ items: [kit] }) : listKits({ skill: code }, signal)), { deps: [kit?.id, code] })
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const [kitId, setKitId] = useState(kit?.id ?? '')
  const [classId, setClassId] = useState(klass?.id ?? '')
  const [chosen, setChosen] = useState(studentIds)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const wanted = kit?.subject ?? subject
  const all = (kits.data?.items ?? []).filter((k) => !wanted || same(k.subject, wanted))
  const released = all.filter((k) => k.status === 'released')
  const draft = all.find((k) => k.status !== 'released' && k.can_edit)
  const picked = released.find((k) => k.id === kitId) ?? released[0]
  const options = (classes.data?.items ?? []).filter((c) => (c.my_subjects ?? c.subjects ?? []).some((s) => !wanted || same(s, wanted)))
  const room = (classes.data?.items ?? []).find((c) => c.id === classId)
  const students = (room?.students ?? []).filter((s) => !s.anonymized)
  // Com alunos vindos do diagnóstico, a lista é a deles; do conjunto, a turma inteira.
  const list = studentIds.length > 0 ? students.filter((s) => studentIds.includes(s.id)) : students
  const selected = chosen.filter((id) => list.some((s) => s.id === id))
  const toggle = (id) => setChosen((v) => (v.includes(id) ? v.filter((x) => x !== id) : [...v, id]))

  const run = async (fn) => {
    setBusy(true)
    setError(null)
    try {
      await fn()
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }
  const start = () => run(async () => onStarted(startSummary(await startInvestigations({ kitId: picked.id, classId, studentIds: selected, interventionId }))))
  const prepare = () => run(async () => {
    const k = await createKit({ skillCode: code, subject, grade: room?.grade ?? '' })
    navigate(href(`/radar/investigacoes/questoes/${k.id}`))
  })

  const loading = (kits.loading && !kits.data) || (classes.loading && !classes.data)
  const failed = kits.error || classes.error
  return (
    <Modal
      title={`Investigar · ${code}`}
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>Cancelar</button>
          {picked && (
            <button type="button" className="btn btn--primary" disabled={busy || selected.length === 0} onClick={start}>
              {busy ? <Spinner /> : null} Enviar para {selected.length === 1 ? '1 aluno' : `${selected.length} alunos`}
            </button>
          )}
          {!loading && !failed && !picked && !draft && (
            <button type="button" className="btn btn--primary" disabled={busy || !room} onClick={prepare}>
              {busy ? <Spinner /> : null} Preparar questões
            </button>
          )}
          {!loading && !failed && !picked && draft && (
            <Link className="btn btn--primary" to={href(`/radar/investigacoes/questoes/${draft.id}`)}>Continuar o preparo</Link>
          )}
        </>
      }
    >
      <div className="recovery" data-testid="start-investigation">
        {description && <p className="recovery__desc">{description}</p>}
        {(error || failed) && <Banner tone="error">{error || failed.userMessage || 'Não foi possível carregar.'}</Banner>}
        {loading && <p role="status" className="pe-loading"><Spinner /> Procurando questões prontas…</p>}

        {!loading && !failed && !picked && (
          <p className="recovery__lead">
            {draft
              ? `O conjunto de questões de ${code} ainda não está liberado. ${kitProgress(draft)}.`
              : `Ainda não há questões prontas para investigar ${code}. Você separa do banco ou gera com IA, revisa e libera. O conjunto serve para todas as suas turmas.`}
          </p>
        )}

        {!loading && picked && (
          <>
            <p className="recovery__lead">
              Cada aluno recebe uma <strong>“Atividade para você”</strong> na conta dele, com até 8 questões, uma por vez. Ela não vale nota e o aluno não vê a conclusão. Quem ainda não entra no Didax fica de fora, e você é avisado.
            </p>
            {released.length > 1 && (
              <label className="recovery__field" htmlFor={`${ids}-kit`}>
                <span className="recovery__label">Conjunto de questões</span>
                <select id={`${ids}-kit`} className="module-select" value={picked.id} disabled={busy} onChange={(e) => setKitId(e.target.value)}>
                  {released.map((k) => <option key={k.id} value={k.id}>{[k.owner_name, k.grade, `${k.questions.length} questões`].filter(Boolean).join(' · ')}</option>)}
                </select>
              </label>
            )}
            {!klass && (
              <label className="recovery__field" htmlFor={`${ids}-class`}>
                <span className="recovery__label">Turma</span>
                <select id={`${ids}-class`} className="module-select" value={classId} disabled={busy} onChange={(e) => { setClassId(e.target.value); setChosen([]) }}>
                  <option value="">Escolha a turma</option>
                  {options.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
                </select>
              </label>
            )}
            {classId && (
              <fieldset className="recovery__field">
                <legend>Alunos ({selected.length} de {list.length})</legend>
                {list.length === 0 ? <p className="recovery__warn">Esta turma não tem alunos.</p> : (
                  <ul className="recovery__students">
                    {list.map((s) => (
                      <li key={s.id}>
                        <label className="module-check">
                          <input type="checkbox" checked={chosen.includes(s.id)} disabled={busy} onChange={() => toggle(s.id)} />
                          <span>{s.name}</span>
                        </label>
                      </li>
                    ))}
                  </ul>
                )}
              </fieldset>
            )}
          </>
        )}
      </div>
    </Modal>
  )
}
