import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import { closeInvestigation, getInvestigation } from '../api/radar.js'
import { useConfirm } from '../components/Confirm.jsx'
import { Button, SectionCard, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { DIFFICULTY, LETTERS, conclusionInfo, conclusionText, endReasonText, investigationStatus } from '../lib/radar.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './InterventionsPage.css'

const when = (iso) => new Date(iso).toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })

/**
 * Uma investigação: o que ela concluiu e as respostas que levaram a isso, na
 * ordem. As questões mostram dificuldade e gabarito porque quem decide
 * precisa conferir; o aluno nunca vê esta tela.
 */
export default function InvestigationPage() {
  const { id } = useParams()
  const { href } = useRole()
  const confirm = useConfirm()
  const { data: inv, error, loading, reload, setData } = useAsync((signal) => getInvestigation(id, signal), { deps: [id] })
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  useDocumentTitle(inv ? `Investigação · ${inv.student_name}` : 'Investigação')

  if (loading && !inv) return <div className="pe iv"><p role="status" className="pe-loading"><Spinner /> Carregando a investigação…</p></div>
  if (!inv) {
    return (
      <div className="pe iv">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a investigação</h1>
          <p className="pe-fail__text">{error?.userMessage || 'O link pode estar incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/radar/investigacoes')}>Voltar às investigações</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }
  const close = async () => {
    const ok = await confirm({
      title: 'Encerrar a investigação?',
      message: `${inv.student_name} não recebe mais questões. A conclusão usa só o que já foi respondido e pode ficar inconclusiva.`,
      confirmLabel: 'Encerrar',
      tone: 'danger',
    })
    if (!ok) return
    setBusy(true)
    try {
      setData(await closeInvestigation(id))
      setFeedback({ tone: 'success', text: 'Investigação encerrada.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }
  const st = investigationStatus(inv)
  const done = inv.status === 'done'
  const answers = inv.answers ?? []
  return (
    <div className="pe iv">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/radar/investigacoes')}>Investigações</Link> / <span className="pe-crumbs__here">{inv.student_name}</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="iv-title">{inv.student_name}</h1>
          <div className="pe-head__meta">
            <span>{[inv.class_name, inv.subject, inv.skill_code].filter(Boolean).join(' · ')}</span>
            {!done && <Tag tone={st.tone}>{st.label}</Tag>}
          </div>
          <p className="iv-dates">Iniciada em {when(inv.created_at)} por {inv.started_by_name}{inv.finished_at ? ` · terminada em ${when(inv.finished_at)}` : ''}</p>
        </div>
        <div className="pe-head__actions">
          <Link className="pe-btn pe-btn--secondary" to={href(`/radar/diagnostico?visao=aluno&turma=${encodeURIComponent(inv.class_id)}&aluno=${encodeURIComponent(inv.student_id)}&disciplina=${encodeURIComponent(inv.subject)}`)}>Diagnóstico do aluno</Link>
          {inv.can_close && <Button variant="secondary" disabled={busy} onClick={close}>{busy ? <Spinner /> : null} Encerrar</Button>}
        </div>
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <SectionCard title={done ? 'Conclusão' : 'Em andamento'}>
        <div className="rd-stack" data-testid="investigation-conclusion">
          {done ? (
            <>
              <span><Tag tone={conclusionInfo(inv.conclusion).tone}>{conclusionInfo(inv.conclusion).label}</Tag></span>
              <p className="rd-text">{conclusionText(inv)}</p>
              {inv.prerequisite_description && <p className="rd-muted">{inv.prerequisite_code}: {inv.prerequisite_description}</p>}
              <p className="rd-muted">{endReasonText(inv.end_reason)} A conclusão entra no diagnóstico do aluno, sem mudar o percentual de acerto. Uma prova corrigida depois dela volta a valer mais.</p>
            </>
          ) : (
            <p className="rd-text">{inv.answered === 0 ? 'O aluno ainda não começou. A atividade está na tela inicial dele.' : `${inv.answered} de até ${inv.max} questões respondidas.`}</p>
          )}
          {inv.description && <p className="rd-muted">{inv.skill_code}: {inv.description}</p>}
          {inv.intervention_id && <Link className="rd-link" to={href(`/radar/intervencoes/${inv.intervention_id}`)}>Faz parte de uma intervenção</Link>}
        </div>
      </SectionCard>

      <SectionCard title={`Respostas (${answers.length})`}>
        {answers.length === 0 ? <p className="rd-muted">Nenhuma resposta ainda.</p> : (
          <ol className="rd-rows" data-testid="investigation-answers">
            {answers.map((a, i) => (
              <li key={a.at + i} className="rd-question">
                <div className="rd-question__head">
                  <span className="rd-muted">Questão {i + 1} · {a.skill_code} · {DIFFICULTY[a.difficulty]}</span>
                  <Tag tone={a.correct ? 'positive' : 'negative'}>{a.correct ? 'Acertou' : 'Errou'}</Tag>
                </div>
                <p className="rd-text">{a.prompt}</p>
                <ul className="rd-choices">
                  {a.choices.map((c, k) => (
                    <li key={k} className={k === a.answer ? 'is-key' : k === a.choice ? 'is-wrong' : undefined}>
                      <span>{LETTERS[k]})</span>
                      <span>{c}{k === a.answer ? ' · certa' : ''}{k === a.choice ? ' · resposta do aluno' : ''}</span>
                    </li>
                  ))}
                </ul>
              </li>
            ))}
          </ol>
        )}
      </SectionCard>
    </div>
  )
}
