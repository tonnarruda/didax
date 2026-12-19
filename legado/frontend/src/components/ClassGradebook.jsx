import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { closeGradebook, getGradebook, reopenGradebook } from '../api/classes.js'
import { getTerm } from '../api/terms.js'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { scoreLabel } from '../lib/format.js'
import { byName, percentLabel, situation } from '../lib/gradebook.js'
import { pickSubject, subjectLabel } from '../lib/classSubjects.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { Banner, Modal, Spinner } from './ui.jsx'
import './ClassGradebook.css'

const KIND_LABEL = { prova: 'Prova', trabalho: 'Trabalho', atividade: 'Atividade', simulado: 'Simulado' }

/**
 * Boletim da turma no período (SPEC-017 BL-12): média e frequência ao vivo,
 * calculadas pelo servidor. Ainda sem fechamento (2ª entrega).
 */
export default function ClassGradebook({ classId, subjects = [] }) {
  const { href, readOnly, isCoordinator } = useRole()
  const [confirm, setConfirm] = useState(null) // 'close' | 'reopen'
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const term = useAsync((signal) => getTerm(undefined, signal), { deps: [] })
  const [periodId, setPeriodId] = useState('')
  // Boletim por disciplina (F1-02): fechamento e média de cada uma.
  const [chosenSubject, setChosenSubject] = useState('')
  const subject = pickSubject(subjects, chosenSubject)

  useEffect(() => {
    if (!periodId && term.data) setPeriodId(term.data.current_period_id || term.data.periods[0]?.id || '')
  }, [term.data, periodId])

  const book = useAsync(
    (signal) => (periodId ? getGradebook(classId, periodId, subject, signal) : Promise.resolve(null)),
    { deps: [classId, periodId, subject] },
  )

  async function act() {
    setBusy(true)
    setFeedback(null)
    try {
      const next = confirm === 'close'
        ? await closeGradebook(classId, periodId, subject)
        : await reopenGradebook(classId, periodId, subject, reason.trim())
      book.setData(next)
      setFeedback({ tone: 'success', text: confirm === 'close' ? 'Período fechado. Os alunos já veem a nota.' : 'Período reaberto. O professor pode lançar de novo.' })
      setConfirm(null)
      setReason('')
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      setConfirm(null)
    } finally {
      setBusy(false)
    }
  }

  const data = book.data
  const closed = data?.closure?.status === 'closed'
  const periodName = data?.period?.name ?? ''
  const students = data ? [...data.students].sort(byName) : []
  const counting = data ? data.assessments.filter((a) => a.counts_for_grade) : []
  const outside = data ? data.assessments.filter((a) => !a.counts_for_grade) : []

  return (
    <>
      <header className="class-panel__head">
        <h2 className="class-panel__title">Boletim{book.data?.subject ? ` · ${book.data.subject}` : ''}</h2>
        {subjects.length > 1 && (
          <label className="gradebook__period">
            <span className="sr-only">Disciplina</span>
            <select className="module-select" aria-label="Disciplina do boletim" value={subject} onChange={(e) => setChosenSubject(e.target.value)}>
              {subjects.map((sub) => <option key={sub} value={sub}>{subjectLabel(sub)}</option>)}
            </select>
          </label>
        )}
        {term.data && (
          <label className="gradebook__period">
            <span className="sr-only">Período</span>
            <select className="module-select" value={periodId} onChange={(e) => setPeriodId(e.target.value)}>
              {term.data.periods.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}{p.id === term.data.current_period_id ? ' (atual)' : ''}
                </option>
              ))}
            </select>
          </label>
        )}
      </header>

      {(term.loading || book.loading) && <PanelLoading rows={4} />}
      {term.error && <PanelError error={term.error} onRetry={term.reload} />}
      {book.error && <PanelError error={book.error} onRetry={book.reload} />}

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {data && !book.loading && (
        <>
          <div className={`gradebook__status${closed ? ' gradebook__status--closed' : ''}`}>
            <span>
              {closed ? (
                <>
                  <strong>{periodName} fechado{subjects.length > 1 ? ` em ${subjectLabel(subject)}` : ''}</strong>
                  {data.closure.closed_by_name ? ` por ${data.closure.closed_by_name}` : ''}
                  {data.closure.closed_at ? ` em ${new Date(data.closure.closed_at).toLocaleDateString('pt-BR')}` : ''}.
                  {' '}Notas e chamada deste período não mudam mais; os alunos veem a média abaixo.
                </>
              ) : (
                <>
                  <strong>{periodName} em andamento{subjects.length > 1 ? ` em ${subjectLabel(subject)}` : ''}.</strong> Os alunos só veem a nota depois que o período desta disciplina for fechado.
                </>
              )}
              {data.closure?.reopens?.length > 0 && (
                <span className="gradebook__meta"> Reaberto {data.closure.reopens.length}×; último motivo: “{data.closure.reopens[data.closure.reopens.length - 1].reason}”.</span>
              )}
            </span>
            {!closed && !readOnly && (
              <button type="button" className="btn btn--primary" onClick={() => setConfirm('close')} disabled={data.pending > 0}
                title={data.pending > 0 ? 'Corrija os envios pendentes antes de fechar' : undefined}>
                Fechar período
              </button>
            )}
            {closed && isCoordinator && (
              <button type="button" className="btn btn--ghost" onClick={() => setConfirm('reopen')}>Reabrir período</button>
            )}
          </div>

          <p className="gradebook__rules">
            Média mínima <strong>{scoreLabel(data.min_grade)}</strong> · frequência mínima{' '}
            <strong>{percentLabel(data.min_attendance)}</strong> · {data.sessions_total}{' '}
            {data.sessions_total === 1 ? 'aula com chamada' : 'aulas com chamada'} no período.{' '}
            {closed ? 'Valores do fechamento.' : 'Média em andamento: muda até o fechamento do período.'}
          </p>

          {data.pending > 0 && (
            <p className="gradebook__warn" role="status">
              {data.pending} {data.pending === 1 ? 'envio aguarda' : 'envios aguardam'} correção e ainda não{' '}
              {data.pending === 1 ? 'entra' : 'entram'} na média.{' '}
              <Link to={href('/correcoes')}>Ir para Correções</Link>
            </p>
          )}

          {data.unassigned?.length > 0 && (
            <p className="gradebook__warn" role="status" data-testid="gradebook-unassigned">
              {data.unassigned.length === 1 ? 'Uma avaliação ficou' : `${data.unassigned.length} avaliações ficaram`} fora do boletim porque
              a disciplina dela não é nenhuma desta turma: {data.unassigned.map((a) => `“${a.title}” (${a.subject || 'sem disciplina'})`).join(', ')}.
              Ajuste a disciplina da avaliação para ela entrar.
            </p>
          )}

          {students.length === 0 ? (
            <PanelEmpty message="Nenhum aluno nesta turma." />
          ) : (
            <div className="gradebook__wrap">
              <table className="gradebook__table">
                <thead>
                  <tr>
                    <th scope="col">Aluno</th>
                    <th scope="col" className="num">Média</th>
                    <th scope="col" className="num">Frequência</th>
                    <th scope="col">Situação</th>
                  </tr>
                </thead>
                <tbody>
                  {students.map((s) => {
                    const sit = situation(s)
                    return (
                      <tr key={s.id}>
                        <th scope="row" className="gradebook__name">{s.name}</th>
                        <td data-label="Média" className={`num${s.below_grade ? ' gradebook__neg' : ''}`}>
                          {s.average == null ? '—' : scoreLabel(s.average)}
                          {s.graded > 0 && <span className="gradebook__meta"> · {s.graded} {s.graded === 1 ? 'nota' : 'notas'}</span>}
                        </td>
                        <td data-label="Frequência" className={`num${s.low_attendance ? ' gradebook__neg' : ''}`}>
                          {percentLabel(s.attendance)}
                          {s.sessions > 0 && <span className="gradebook__meta"> · {s.present}/{s.sessions}</span>}
                        </td>
                        <td data-label="Situação">
                          <span className={`gradebook__tag gradebook__tag--${sit.tone}`}>{sit.label}</span>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}

          <section className="gradebook__asms" aria-label="Avaliações do período">
            <h3 className="gradebook__subtitle">Entram na média ({counting.length})</h3>
            {counting.length === 0 ? (
              <p className="gradebook__empty">Nenhuma avaliação publicada que conte para a média neste período.</p>
            ) : (
              <ul className="gradebook__list">
                {counting.map((a) => (
                  <li key={a.id}>
                    <Link to={href(`/avaliacoes/${a.id}`)}>{a.title}</Link>
                    <span className="gradebook__meta">
                      {KIND_LABEL[a.kind] ?? a.kind} · peso {a.weight.toLocaleString('pt-BR')} · {a.graded} corrigidas
                      {a.pending ? ` · ${a.pending} pendentes` : ''}
                    </span>
                  </li>
                ))}
              </ul>
            )}
            {outside.length > 0 && (
              <>
                <h3 className="gradebook__subtitle">Fora da média ({outside.length})</h3>
                <ul className="gradebook__list">
                  {outside.map((a) => (
                    <li key={a.id}>
                      <Link to={href(`/avaliacoes/${a.id}`)}>{a.title}</Link>
                      <span className="gradebook__meta">
                        {KIND_LABEL[a.kind] ?? a.kind} · {a.graded} corrigidas
                      </span>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </section>
        </>
      )}

      {confirm === 'close' && (
        <Modal title={`Fechar ${periodName}?`} onClose={() => !busy && setConfirm(null)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setConfirm(null)} disabled={busy}>Cancelar</button>
              <button type="button" className="btn btn--primary" onClick={act} disabled={busy}>{busy ? <Spinner /> : null} Fechar período</button>
            </>
          )}>
          <p>A média e a frequência de cada aluno ficam gravadas e passam a aparecer no boletim deles.</p>
          <p>Depois de fechar, nesta disciplina, nesta turma e neste período, não dá mais para corrigir notas, lançar chamada nem mudar tipo, período ou questões das avaliações. As outras disciplinas da turma seguem abertas. Só a coordenação reabre.</p>
        </Modal>
      )}
      {confirm === 'reopen' && (
        <Modal title={`Reabrir ${periodName}?`} onClose={() => !busy && setConfirm(null)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setConfirm(null)} disabled={busy}>Cancelar</button>
              <button type="button" className="btn btn--primary" onClick={act} disabled={busy || reason.trim().length < 10}>{busy ? <Spinner /> : null} Reabrir</button>
            </>
          )}>
          <p>Os alunos voltam a ver “em andamento” até o professor fechar de novo. O motivo fica registrado.</p>
          <label className="gradebook__reason">
            <span>Motivo (mínimo de 10 caracteres)</span>
            <textarea className="module-textarea" rows="3" value={reason} onChange={(e) => setReason(e.target.value)} />
          </label>
        </Modal>
      )}
    </>
  )
}
