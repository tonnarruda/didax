import { useEffect, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'

import { listInvestigations } from '../api/radar.js'
import { investigationStatus } from '../lib/radar.js'
import * as assessments from '../api/assessments.js'
import { getIntervention, linkActivity, unlinkActivity, updateIntervention } from '../api/interventions.js'
import { useConfirm } from '../components/Confirm.jsx'
import { IconChevronDown, IconSparkles } from '../components/icons/Icons.jsx'
import { Button, SectionCard, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import PlanCard from '../components/radar/PlanCard.jsx'
import StartInvestigationDialog from '../components/radar/StartInvestigationDialog.jsx'
import InfoTip from '../components/InfoTip.jsx'
import RecoveryDialog from '../components/RecoveryDialog.jsx'
import { Banner, Menu, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { boardStep, boardTitle } from '../lib/interventionBoard.js'
import { assessmentStatus } from '../lib/planStatus.js'
import {
  activityEvidenceNote, activityProgress, baselineRows, comparisonRows, interventionDates, interventionStatus, nextStep, outcomeInfo,
  resultCount, skillSummaryText, tagTone,
} from '../lib/interventions.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './InterventionsPage.css'

const MAX_NOTES = 2000
// Alunos à vista antes de "mostrar todos": a lista inteira (50) empurrava
// atividades e anotações para o fim da página.
const STUDENTS_FIRST = 8

/**
 * Uma intervenção pedagógica (F2-08), organizada pelo ciclo: alunos →
 * atividade → resultado → conclusão. O topo diz em que etapa ela está e o
 * que fazer agora; os alunos aparecem uma vez só (antes da atividade, a foto
 * de origem; depois, antes, depois e resultado); atividades e anotações, que
 * é onde se trabalha, ficam na coluna ao lado. Quem conduz (can_manage)
 * edita, liga atividades e conclui; os outros acompanham.
 */
export default function InterventionPage() {
  const { id } = useParams()
  const { href } = useRole()
  const { user } = useAuth()
  const confirm = useConfirm()
  const { data, error, loading, reload } = useAsync((signal) => getIntervention(id, signal), { deps: [id] })
  const [it, setIt] = useState(null)
  const [notes, setNotes] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [recovering, setRecovering] = useState(false)
  const [investigating, setInvestigating] = useState('')
  const investigations = useAsync((signal) => listInvestigations({ interventionId: id }, signal), { deps: [id] })
  const [linkId, setLinkId] = useState('')
  const [params, setParams] = useSearchParams()
  useEffect(() => {
    if (data) {
      setIt(data)
      setNotes(data.notes ?? '')
    }
  }, [data])
  const manage = Boolean(it?.can_manage)
  const active = it?.status === 'active'
  // ?atividade=1: veio de "Criar atividade" do início (F-03), e a recuperação
  // já abre. O parâmetro sai da URL para não abrir de novo ao voltar.
  const wantsActivity = params.get('atividade') === '1'
  useEffect(() => {
    if (!it || !wantsActivity) return
    if (manage && active && user?.role === 'professor' && ['activity', 'more'].includes(boardStep(it))) setRecovering(true)
    setParams({}, { replace: true })
  }, [it, wantsActivity, manage, active, user?.role, setParams])
  // Avaliações da turma que podem entrar (do próprio professor; a coordenação, as do recorte).
  const linkable = useAsync(
    (signal) => (manage && active ? assessments.list({}, signal) : Promise.resolve(null)),
    { deps: [manage, active, it?.id] },
  )
  // Só as que trabalham alguma habilidade da intervenção (o servidor exige).
  const options = (linkable.data?.items ?? []).filter((a) => a.class_ids?.includes(it?.class_id) && !a.intervention_id &&
    !(it?.activities ?? []).some((x) => x.id === a.id) && a.status !== 'trashed' &&
    (a.items ?? []).some((q) => (q.skill_codes ?? []).some((c) => it?.skill_codes?.includes(c))))

  if (loading && !it) return <div className="pe iv"><p role="status" className="pe-loading"><Spinner /> Carregando a intervenção…</p></div>
  if (error && !it) {
    return (
      <div className="pe iv">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a intervenção</h1>
          <p className="pe-fail__text">{error.userMessage || 'Ela pode ter sido removida ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/radar/intervencoes')}>Voltar às intervenções</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }
  if (!it) return null

  const run = async (fn, ok) => {
    setBusy(true)
    setFeedback(null)
    try {
      setIt(await fn())
      if (ok) setFeedback({ tone: 'success', text: ok })
      return true
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      return false
    } finally {
      setBusy(false)
    }
  }
  const setStatus = async (status, label) => {
    const ok = await confirm({
      title: `${label} a intervenção?`,
      message: status === 'active'
        ? 'Ela volta para "Em andamento" e pode receber atividades.'
        : 'A foto do diagnóstico, os alunos e as atividades ficam guardados. Dá para reabrir depois.',
      confirmLabel: label,
      tone: status === 'canceled' ? 'danger' : undefined,
    })
    if (ok) run(() => updateIntervention(it.id, { status }), `Intervenção ${interventionStatus(status).label.toLowerCase()}.`)
  }
  const st = interventionStatus(it.status)
  const step = nextStep(it)
  const canRecover = manage && active && user?.role === 'professor'
  const linkAct = () => run(() => linkActivity(it.id, linkId), 'Atividade ligada.').then(() => setLinkId(''))

  return (
    <div className="pe iv">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/radar/intervencoes')}>Intervenções</Link> /{' '}
        <span className="pe-crumbs__here">{(it.skill_codes ?? []).join(', ') || 'Intervenção'}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="iv-title">{boardTitle(it)}</h1>
          <div className="pe-head__meta" data-testid="itv-summary">
            <span>{[it.class_name, it.subject, it.responsible_name, interventionDates(it)].filter(Boolean).join(' · ')}</span>
            <Tag tone={tagTone(st.tone)}><span data-testid="itv-status">{st.label}</span></Tag>
          </div>
        </div>
        {manage && (
          <div className="pe-head__actions">
            {active ? (
              <>
                {step === 'result' && <Button disabled={busy} onClick={() => setStatus('done', 'Concluir')}>Concluir</Button>}
                <Menu label="Mais ações da intervenção" items={[
                  { label: 'Concluir', hidden: step === 'result', onSelect: () => setStatus('done', 'Concluir') },
                  { label: 'Cancelar intervenção', danger: true, onSelect: () => setStatus('canceled', 'Cancelar') },
                ]} />
              </>
            ) : (
              <Button variant="secondary" disabled={busy} onClick={() => setStatus('active', 'Reabrir')}>Reabrir</Button>
            )}
          </div>
        )}
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {!manage && <p className="iv-dates">Você só acompanha esta intervenção.</p>}

      <NextStep it={it} step={step} manage={manage} canRecover={canRecover} busy={busy}
        onRecover={() => setRecovering(true)} options={options} linkId={linkId} setLinkId={setLinkId} onLink={linkAct} linkLoading={linkable.loading} />

      <div className="iv-workspace">
        <div className="iv-main">
          <PlanCard it={it} manage={manage && active} busy={busy}
            onSave={(patch) => run(() => updateIntervention(it.id, patch), 'Plano salvo.')} />
          <Students it={it} />
        </div>

        <aside className="iv-aside" aria-label="Atividades e anotações">
          <SectionCard title={`Atividades (${it.activities.length})`}>
            <div data-testid="itv-activities">
              {it.activities.length === 0 ? (
                <p className="iv-muted">Nenhuma atividade ainda.</p>
              ) : (
                <ul className="iv-acts">
                  {it.activities.map((a) => {
                    const s = assessmentStatus(a)
                    return (
                      <li key={a.id} className="iv-act">
                        <span className="iv-act__name">
                          {a.missing ? 'Atividade removida' : <Link to={href(`/avaliacoes/${a.id}`)}>{a.title}</Link>}
                          {!a.missing && <Tag tone={s.tone}>{s.label}</Tag>}
                        </span>
                        <span className="iv-muted">{activityProgress(a)}</span>
                        {activityEvidenceNote(a) && <span className="iv-muted iv-evidence">{activityEvidenceNote(a)}</span>}
                        {manage && active && (
                          <button type="button" className="iv-unlink" disabled={busy}
                            onClick={() => run(() => unlinkActivity(it.id, a.id), 'Atividade desligada. Ela continua em Avaliações.')}>
                            Desligar
                          </button>
                        )}
                      </li>
                    )
                  })}
                </ul>
              )}
              {manage && active && it.activities.length > 0 && (
                <div className="iv-add">
                  {canRecover && (
                    <Button variant="secondary" disabled={busy} onClick={() => setRecovering(true)} data-testid="itv-recovery-btn">
                      <IconSparkles /> Gerar outra recuperação
                    </Button>
                  )}
                  <LinkPicker options={options} linkId={linkId} setLinkId={setLinkId} onLink={linkAct} busy={busy} loading={linkable.loading} />
                </div>
              )}
            </div>
          </SectionCard>

          <Reassess it={it} list={investigations.data?.items ?? []} canStart={canRecover} busy={busy} href={href} onStart={setInvestigating} />

          <SectionCard title="Anotações">
            {manage ? (
              <div className="iv-notes">
                <textarea className="pe-textarea" rows="3" maxLength={MAX_NOTES} value={notes} onChange={(e) => setNotes(e.target.value)} disabled={busy}
                  aria-label="Anotações da intervenção" placeholder="Ex.: reforço às terças; agrupamento por mesas; retomar em 3 semanas." />
                <p className="iv-muted">Não registre saúde, família ou religião sem necessidade pedagógica.</p>
                <Button variant="secondary" disabled={busy || notes === (it.notes ?? '')}
                  onClick={() => run(() => updateIntervention(it.id, { notes }), 'Anotações salvas.')}>
                  {busy ? <Spinner /> : null} Salvar anotações
                </Button>
              </div>
            ) : (
              <p className="iv-notes__text">{it.notes || 'Sem anotações.'}</p>
            )}
          </SectionCard>
        </aside>
      </div>

      {investigating && (
        <StartInvestigationDialog skillCode={investigating} subject={it.subject} klass={{ id: it.class_id, name: it.class_name }}
          studentIds={(it.students ?? []).map((s) => s.id)} interventionId={it.id} onClose={() => setInvestigating('')}
          onStarted={(res) => { setInvestigating(''); setFeedback(res); investigations.reload(); reload() }} />
      )}
      {recovering && (
        <RecoveryDialog skillCodes={it.skill_codes} candidates={[]} klass={{ id: it.class_id, name: it.class_name }}
          fixedIntervention={it} onClose={() => setRecovering(false)} />
      )}
    </div>
  )
}

/**
 * Reavaliar por investigação: poucas questões para cada aluno, em vez de uma
 * prova para todos. A conclusão entra no "depois" da intervenção.
 */
function Reassess({ it, list, canStart, busy, href, onStart }) {
  if (!canStart && list.length === 0) return null
  return (
    <SectionCard title={list.length > 0 ? `Investigações (${list.length})` : 'Investigações'}>
      {list.length === 0 ? (
        <p className="iv-muted">Outra forma de ver se avançou: até 8 questões para cada aluno, escolhidas pelas respostas dele.</p>
      ) : (
        <ul className="rd-rows" data-testid="itv-investigations">
          {list.map((x) => {
            const st = investigationStatus(x)
            return (
              <li key={x.id} className="rd-row">
                <span className="rd-row__main"><Link to={href(`/radar/investigacoes/${x.id}`)}>{x.student_name}</Link><span>{x.skill_code}</span></span>
                <Tag tone={st.tone}>{st.label}</Tag>
              </li>
            )
          })}
        </ul>
      )}
      {canStart && (
        <div className="rd-actions">
          {it.skill_codes.map((code) => (
            <Button key={code} variant="secondary" disabled={busy} onClick={() => onStart(code)}>
              {it.skill_codes.length > 1 ? `Reavaliar em ${code}` : 'Reavaliar com investigação'}
            </Button>
          ))}
        </div>
      )}
    </SectionCard>
  )
}

/** Ligar uma avaliação da turma que trabalha a habilidade. */
function LinkPicker({ options, linkId, setLinkId, onLink, busy, loading }) {
  return (
    <div className="iv-link">
      <div className="pe-select-wrap">
        <select className="pe-select" aria-label="Avaliação da turma para ligar" value={linkId} onChange={(e) => setLinkId(e.target.value)} disabled={busy || loading}>
          <option value="">{loading ? 'Carregando avaliações…' : options.length ? 'Ligar uma avaliação da turma…' : 'Nenhuma avaliação da turma com esta habilidade'}</option>
          {options.map((a) => <option key={a.id} value={a.id}>{a.title}</option>)}
        </select>
        <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
      </div>
      <Button variant="secondary" disabled={busy || !linkId} onClick={onLink}>Ligar</Button>
    </div>
  )
}

/**
 * O próximo passo do ciclo, no topo: sem atividade, pôr uma em andamento;
 * com atividade, aguardar a correção; com resultado, avaliar e concluir.
 */
function NextStep({ it, step, manage, canRecover, busy, onRecover, options, linkId, setLinkId, onLink, linkLoading }) {
  const steps = [
    { id: 'students', label: `${it.students?.length ?? 0} alunos` },
    { id: 'activity', label: 'Atividade' },
    { id: 'waiting', label: 'Correção' },
    { id: 'result', label: 'Resultado' },
  ]
  // Rascunho (publish) fica na etapa Atividade: ainda falta publicar.
  const order = { activity: 1, publish: 1, waiting: 2, result: 3, closed: 4 }
  const at = order[step] ?? 4
  const results = resultCount(it)
  const stale = (it.activities ?? []).length > 0
  const staleNote = stale ? 'A atividade ligada já tinha sido corrigida antes da abertura e não mede o depois. ' : ''
  const copy = {
    activity: {
      title: stale ? 'Próximo passo: pôr uma atividade nova em andamento' : 'Próximo passo: pôr uma atividade em andamento',
      text: staleNote + (manage
        ? canRecover
          ? 'Gere uma recuperação só para estes alunos ou ligue uma avaliação da turma que trabalhe a habilidade. O resultado vem das atividades corrigidas depois de hoje.'
          : 'Ligue uma avaliação da turma que trabalhe a habilidade, ou peça ao professor para gerar uma recuperação. O resultado vem das atividades corrigidas depois de hoje.'
        : stale ? 'O resultado aparece quando houver atividade corrigida depois da abertura.' : 'A intervenção ainda não tem atividade. O resultado aparece quando houver atividade corrigida.'),
    },
    publish: {
      title: 'Próximo passo: revisar e publicar a atividade',
      text: 'A atividade está em rascunho: nenhum aluno recebeu. Revise as questões e publique para os alunos responderem; depois da correção, o resultado aparece aqui.',
    },
    waiting: {
      title: 'Aguardando a correção da atividade',
      text: 'O resultado aparece quando a atividade for corrigida. Corrija em Correções e volte aqui para ver quem avançou.',
    },
    result: {
      title: `${results} de ${it.students?.length ?? 0} alunos já têm resultado`,
      text: 'Confira abaixo quem atingiu o critério. Quando a intervenção terminar, conclua para registrar o resultado.',
    },
    closed: {
      title: `Intervenção ${interventionStatus(it.status).label.toLowerCase()}`,
      text: it.frozen ? 'O resultado ficou registrado na conclusão e não muda com notas corrigidas depois.' : 'Dá para reabrir se for retomar.',
    },
  }[step]
  return (
    <section className={`pe-card iv-next iv-next--${step}`} aria-label="Próximo passo" data-testid="itv-next">
      <ol className="iv-steps" aria-label="Etapas da intervenção">
        {steps.map((s, i) => (
          <li key={s.id} className={`iv-steps__item${i < at ? ' is-done' : ''}${i === at ? ' is-on' : ''}`} aria-current={i === at ? 'step' : undefined}>
            <span className="iv-steps__dot" aria-hidden="true">{i < at ? '✓' : i + 1}</span>
            {s.label}
          </li>
        ))}
      </ol>
      <div className="iv-next__body">
        <p className="iv-next__title">{copy.title}</p>
        <p className="iv-next__text">{copy.text}</p>
      </div>
      {step === 'activity' && manage && (
        <div className="iv-next__actions">
          {canRecover && (
            <Button disabled={busy} onClick={onRecover} data-testid="itv-recovery-btn">
              <IconSparkles /> Gerar recuperação para estes alunos
            </Button>
          )}
          <LinkPicker options={options} linkId={linkId} setLinkId={setLinkId} onLink={onLink} busy={busy} loading={linkLoading} />
        </div>
      )}
    </section>
  )
}

/**
 * Os alunos, uma vez só. Sem resultado depois da abertura, a situação de
 * origem (a foto que não muda); com resultado, antes, depois e o resultado.
 */
function Students({ it }) {
  const [all, setAll] = useState(false)
  const cmp = it.comparison
  const rows = comparisonRows(it)
  const hasResult = resultCount(it) > 0
  const base = baselineRows(it)
  const crit = it.baseline?.criteria
  const total = hasResult ? rows.length : base.length
  const manySkills = new Set(rows.map((r) => r.skill)).size > 1
  const when = it.compared_at ? new Date(it.compared_at).toLocaleDateString('pt-BR') : ''

  const opened = it.baseline?.diagnosed_at ? new Date(it.baseline.diagnosed_at).toLocaleDateString('pt-BR') : ''
  const help = !hasResult
    ? `Como cada aluno estava quando a intervenção foi aberta${opened ? ` (${opened})` : ''}. Esta foto não muda.`
    : [
      it.frozen ? `Resultado registrado na conclusão (${when}). Notas corrigidas depois não mudam este registro.` : 'Calculado com as atividades da intervenção corrigidas depois da abertura.',
      crit && `Só atinge o critério com pelo menos ${crit.min_questions} questões em ${crit.min_assessments} avaliações depois.`,
    ].filter(Boolean).join(' ')

  return (
    <SectionCard title={<>{hasResult ? 'Antes e depois' : `Alunos (${base.length})`} <InfoTip label="De onde vêm estes números" text={help} /></>}>
      <div data-testid={hasResult ? 'itv-comparison' : 'itv-baseline'}>
        {hasResult ? (
          <>
            {cmp?.skills?.map((s) => (
              <p key={s.skill_code} className="iv-summary" data-testid="itv-skill-summary"><strong>{s.skill_code}</strong> · {skillSummaryText(s)}</p>
            ))}
            <div className="reports-table__wrap">
              <table className="reports-table itv-table iv-table" data-testid="itv-comparison-table">
                <thead>
                  <tr>
                    <th scope="col">Aluno</th>
                    {manySkills && <th scope="col">Habilidade</th>}
                    <th scope="col">Antes</th>
                    <th scope="col">Depois</th>
                    <th scope="col">Resultado</th>
                  </tr>
                </thead>
                <tbody>
                  {(all ? rows : rows.slice(0, STUDENTS_FIRST)).map((r) => {
                    const o = outcomeInfo(r.outcome)
                    return (
                      <tr key={r.key}>
                        <th scope="row">{r.name}</th>
                        {manySkills && <td data-label="Habilidade">{r.skill}</td>}
                        <td data-label="Antes">{r.before}</td>
                        <td data-label="Depois" title={r.afterEvidence || undefined}>
                          {r.after}{r.delta && <span className="iv-muted"> ({r.delta})</span>}
                        </td>
                        <td data-label="Resultado">
                          <Tag tone={tagTone(o.tone)}>{o.label}</Tag>
                          {r.missing && <span className="iv-muted iv-block">{r.missing}</span>}
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </>
        ) : (
            <ul className="iv-rows">
              {(all ? base : base.slice(0, STUDENTS_FIRST)).map((r) => (
                <li key={r.id}>
                  <span className="iv-rows__name">{r.name}</span>
                  <span className="iv-muted">{r.skills.join('; ')}</span>
                </li>
              ))}
            </ul>
        )}
        {total > STUDENTS_FIRST && (
          <button type="button" className="rp-more" aria-expanded={all} onClick={() => setAll((v) => !v)}>
            {all ? 'Mostrar menos' : `Mostrar todos os ${total} alunos`}
          </button>
        )}
      </div>
    </SectionCard>
  )
}
