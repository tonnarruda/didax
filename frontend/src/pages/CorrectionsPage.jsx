import { useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { listClasses } from '../api/classes.js'
import * as corrections from '../api/corrections.js'
import ImportScansModal from '../components/ImportScansModal.jsx'
import ScanSheetsModal from '../components/ScanSheetsModal.jsx'
import Pagination from '../components/Pagination.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconCorrections, IconDownload, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, FilterSelect, Modal, Spinner } from '../components/ui.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { scoreLabel } from '../lib/format.js'
import { itemMax, legacyOpenTotal, openPointsFromScores, openPointsPayload, pointsLabel, previewScore, scoresByIndex, sourceLabel } from '../lib/itemScores.js'
import { distinctMessages } from '../lib/scanBatches.js'
import './ModulePages.css'
import './CorrectionsPage.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './AssessmentsListPage.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'
import { answerLabel, trueFalseLabel } from '../lib/answerLabel.js'

const STATUS_TABS = [
  { id: 'todas', label: 'Todas', status: '' },
  { id: 'pendentes', label: 'Pendentes', status: 'pending' },
  { id: 'corrigidas', label: 'Corrigidas', status: 'graded' },
]

function answerText(answer) {
  return (answer?.text ?? answer?.Text ?? '').trim()
}

function answerIndex(answer) {
  return answer?.item_index ?? answer?.ItemIndex ?? 0
}

function answersByIndex(answers = []) {
  const map = {}
  for (const answer of answers) {
    map[answerIndex(answer)] = answerText(answer)
  }
  return map
}

function indexById(items = []) {
  const map = {}
  for (const item of items) {
    map[item.id] = item
  }
  return map
}

export default function CorrectionsPage() {
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const { readOnly, isStudent, href } = useRole()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  // Filtros na URL. ?avaliacao= também é como o lote de folhas com QR chega
  // aqui já filtrando a avaliação.
  const filters = {
    assessment_id: params.get('avaliacao') ?? '',
    class_id: params.get('turma') ?? '',
    status: STATUS_TABS.find((t) => t.id === params.get('situacao'))?.status ?? '',
  }
  const tab = STATUS_TABS.find((t) => t.status === filters.status)?.id ?? 'todas'
  const setParam = (key) => (value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }
  const [sheetsOpen, setSheetsOpen] = useState(false)
  const [selected, setSelected] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const [importOpen, setImportOpen] = useState(false)
  const [importBusy, setImportBusy] = useState(false)
  const { data, error, loading, reload } = useAsync(
    (signal) => corrections.list(filters, signal),
    { deps: [filters.assessment_id, filters.class_id, filters.status] },
  )
  const { data: classesData } = useAsync((signal) => listClasses(signal))
  const { data: assessmentsData } = useAsync((signal) => assessments.list({ status: 'published' }, signal))

  const classById = useMemo(() => indexById(classesData?.items), [classesData])
  const assessmentById = useMemo(() => indexById(assessmentsData?.items), [assessmentsData])

  const labelAssessment = (id) => assessmentById[id]?.title || id
  const filteredAsm = assessmentById[filters.assessment_id]
  const byQuestionAsm = filteredAsm?.items?.some((it) => it.type === 'open') ? filteredAsm : null
  const labelClass = (id) => classById[id]?.name || id

  const openGrade = async (submission) => {
    setSelected({
      submission,
      assessment: null,
      assessmentLoading: true,
      assessmentError: null,
      score: submission.score ?? '',
      feedback: submission.feedback ?? '',
      busy: false,
      aiBusy: false,
      error: null,
      itemScores: [],
      openPoints: {},
    })
    try {
      // A submissão aberta traz item_scores (nota de cada questão); a da
      // lista não.
      const [assessment, fresh] = await Promise.all([
        isStudent ? corrections.getExam(submission.id) : assessments.get(submission.assessment_id),
        corrections.get(submission.id),
      ])
      setSelected((value) => (value && value.submission.id === submission.id
        ? {
          ...value,
          assessment,
          assessmentLoading: false,
          submission: fresh,
          itemScores: fresh.item_scores ?? [],
          openPoints: openPointsFromScores(assessment?.items, fresh.item_scores),
        }
        : value))
    } catch (err) {
      setSelected((value) => (value && value.submission.id === submission.id
        ? {
          ...value,
          assessmentLoading: false,
          assessmentError: err.userMessage || err.message,
        }
        : value))
    }
  }

  const grade = async (event) => {
    event.preventDefault()
    if (readOnly) return
    const items = selected.assessment?.items ?? []
    // Com a prova carregada, o professor dá os pontos de cada discursiva e a
    // nota é a soma (o servidor recalcula). Sem a prova, nota total digitada.
    let body = { score: Number(selected.score), feedback: selected.feedback }
    if (items.length > 0) {
      const preview = previewScore(items, selected.itemScores, selected.openPoints)
      if (preview.missing.length) {
        const list = preview.missing.map((i) => i + 1).join(', ')
        setSelected((value) => ({ ...value, error: `Dê os pontos da(s) questão(ões) ${list}, entre 0 e o valor de cada uma.` }))
        return
      }
      body = { feedback: selected.feedback, open_points: openPointsPayload(items, selected.openPoints) }
    }
    setSelected((value) => ({ ...value, busy: true, error: null }))
    try {
      await corrections.grade(selected.submission.id, body)
      setSelected(null)
      setFeedback({ tone: 'success', text: 'Correção salva.' })
      await reload()
    } catch (err) {
      setSelected((value) => ({ ...value, busy: false, error: err.userMessage || err.message }))
    }
  }

  const suggestFeedback = async () => {
    if (readOnly) return
    setSelected((value) => ({ ...value, aiBusy: true, error: null }))
    // Sem crédito para a ação, não chama a IA.
    const short = await checkCredits([{ feature: 'feedback' }])
    if (short) {
      setSelected((value) => ({ ...value, aiBusy: false, error: short }))
      return
    }
    try {
      const result = await corrections.suggestFeedback(selected.submission.id)
      setSelected((value) => ({ ...value, feedback: result.feedback, aiBusy: false }))
    } catch (err) {
      setSelected((value) => ({ ...value, aiBusy: false, error: err.userMessage || err.message }))
    }
  }

  // usesAI: a prova tem discursiva para a IA pontuar; só objetivas não cobram.
  const autoGrade = async (usesAI) => {
    if (readOnly) return
    setSelected((value) => ({ ...value, busy: true, error: null }))
    if (usesAI === true) {
      const short = await checkCredits([{ feature: 'correcao_aberta' }])
      if (short) {
        setSelected((value) => ({ ...value, busy: false, error: short }))
        return
      }
    }
    try {
      const graded = await corrections.autoGrade(selected.submission.id)
      setSelected((value) => ({
        ...value,
        busy: false,
        submission: graded,
        score: graded.score ?? '',
        feedback: graded.feedback ?? '',
        itemScores: graded.item_scores ?? [],
        openPoints: openPointsFromScores(value.assessment?.items, graded.item_scores),
      }))
      // Pendente = prova com discursiva: a IA sugeriu os pontos e o professor
      // revisa antes de salvar.
      setFeedback(
        graded.status === 'pending'
          ? {
              tone: 'info',
              text: `Nota sugerida ${scoreLabel(graded.score)}/10: objetivas pelo gabarito e discursivas pela IA. Revise e salve para concluir.`,
            }
          : { tone: 'success', text: `Corrigido pelo gabarito: nota ${scoreLabel(graded.score)}/10.` },
      )
      await reload()
    } catch (err) {
      setSelected((value) => ({ ...value, busy: false, error: err.userMessage || err.message }))
    }
  }

  const runImport = async (payload) => {
    // Cobra por arquivo: confere o lote inteiro antes de mandar para a IA. O
    // modal mostra a mensagem do erro.
    setImportBusy(true)
    const short = await checkCredits([{ feature: 'correcao_scan', units: payload.files.length }])
    if (short) {
      setImportBusy(false)
      throw new Error(short)
    }
    try {
      const result = await corrections.importScans(payload)
      const ok = result.items?.length ?? 0
      const fail = result.errors?.length ?? 0
      setImportOpen(false)
      // Prova com discursiva volta pendente: a nota da IA é sugestão até o
      // professor revisar e salvar (QA IA-PROFESSOR A-32).
      const pending = (result.items ?? []).filter((it) => it.status !== 'graded').length
      if (ok && !fail && pending) {
        setFeedback({
          tone: 'info',
          text: `${ok} prova(s) importada(s). A nota das discursivas é sugestão da IA: abra cada prova pendente, revise os pontos e salve a correção.`,
        })
      } else if (ok && !fail) {
        setFeedback({ tone: 'success', text: `${ok} prova(s) importada(s) e corrigida(s).` })
      } else if (ok && fail) {
        setFeedback({
          tone: 'info',
          text: `${ok} importada(s); ${fail} com erro: ${distinctMessages(result.errors).join('; ')}`,
        })
      } else {
        setFeedback({
          tone: 'error',
          text: result.errors?.[0]?.message || 'Nenhuma prova foi importada.',
        })
      }
    } finally {
      setImportBusy(false)
      // Mesmo com falha, o servidor pode ter gravado parte das provas.
      reload()
    }
  }

  const items = data?.items ?? []
  const pager = usePagination(items, `${filters.assessment_id}|${filters.class_id}|${filters.status}`)
  const filtered = Boolean(filters.assessment_id || filters.class_id)
  const assessmentOptions = (assessmentsData?.items ?? []).map((a) => ({ value: a.id, label: a.title }))
  // A avaliação que veio pelo link (?avaliacao=) entra na lista mesmo se não
  // estiver entre as publicadas carregadas.
  if (filters.assessment_id && !assessmentOptions.some((o) => o.value === filters.assessment_id)) {
    assessmentOptions.unshift({ value: filters.assessment_id, label: labelAssessment(filters.assessment_id) })
  }
  const classOptions = (classesData?.items ?? []).map((c) => ({ value: c.id, label: [c.name, c.subject].filter(Boolean).join(' · ') }))
  const tabLabel = (t) => (isStudent ? { todas: 'Todas', pendentes: 'Aguardando correção', corrigidas: 'Corrigidas' }[t.id] : t.label)

  return (
    <div className="pe pl co">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">{isStudent ? 'Minhas notas' : 'Correções'}</h1>
          <p className="pl-head__sub">
            {isStudent
              ? 'Veja suas provas enviadas e as devolutivas do professor.'
              : readOnly
                ? 'Consulte as correções e devolutivas da escola.'
                : 'Revise as provas dos alunos, dê as notas e envie as devolutivas.'}
          </p>
        </div>
        {!readOnly && !isStudent && (
          <div className="al-create co-create">
            {/* Prova impressa: a folha com QR é o caminho padrão, sem IA; a foto
                com IA fica para a prova aplicada sem folha (PRD
                correcao-impressa-sem-ia, RN-P1-06). */}
            <button className="pe-btn pe-btn--primary" type="button" onClick={() => setSheetsOpen(true)}>
              <IconDownload /> Corrigir provas impressas
            </button>
            <span className="co-create__alt">
              Prova aplicada sem folha?{' '}
              <button className="co-create__link" type="button" onClick={() => setImportOpen(true)} disabled={aiBlocked}>
                Importar fotos
              </button>
              <AICost feature="correcao_scan" />
            </span>
          </div>
        )}
      </div>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {!isStudent && (
        <div className="pl-tools co-tools">
          <div className="pl-filters">
            <FilterSelect label="Avaliação" value={filters.assessment_id} options={assessmentOptions} onChange={setParam('avaliacao')} />
            <FilterSelect label="Turma" value={filters.class_id} options={classOptions} onChange={setParam('turma')} />
          </div>
        </div>
      )}

      {/* Correção por questão (PRD correcao-discursiva-por-questao, P3): com a
          avaliação filtrada e discursiva na prova, a turma inteira questão a
          questão, com a IA e o cache da escola. A coordenação vê o resumo. */}
      {!isStudent && byQuestionAsm && (
        <section className="co-byq" aria-label="Corrigir por questão">
          <div className="co-byq__text">
            <strong>{readOnly ? 'Respostas por questão' : 'Corrigir as discursivas por questão'}</strong>
            <span>
              {readOnly
                ? 'Veja os grupos de respostas iguais de cada discursiva e as notas da turma.'
                : 'A IA corrige cada discursiva para a turma inteira, respostas iguais viram um grupo e você revisa uma vez por grupo. O que já foi corrigido na escola não custa crédito.'}
            </span>
          </div>
          <button
            type="button"
            className={`pe-btn ${readOnly ? 'pe-btn--secondary' : 'pe-btn--primary'}`}
            onClick={() => navigate(href(`/correcoes/por-questao?avaliacao=${encodeURIComponent(byQuestionAsm.id)}${filters.class_id ? `&turma=${encodeURIComponent(filters.class_id)}` : ''}`))}
          >
            {readOnly ? 'Ver por questão' : 'Corrigir por questão'}
          </button>
        </section>
      )}

      <div className="pl-tabs-row">
        <Tabs
          tabs={STATUS_TABS.map((t) => ({ id: t.id, label: tabLabel(t), count: t.id === tab && !loading ? items.length : undefined }))}
          active={tab}
          onChange={(id) => setParam('situacao')(id === 'todas' ? '' : id)}
          idPrefix="correcoes"
          label="Filtrar por situação"
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando correções…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as correções.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconCorrections className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">
              {filtered ? 'Nenhuma prova com esses filtros'
                : tab === 'pendentes' ? (isStudent ? 'Nenhuma prova aguardando correção' : 'Nenhuma prova para corrigir')
                  : isStudent ? 'Você ainda não enviou provas' : 'Nenhuma prova enviada ainda'}
            </h2>
            <p className="pl-empty__desc">
              {filtered ? 'Troque a avaliação ou a turma, ou limpe os filtros.'
                : isStudent ? 'Quando você enviar uma prova, ela aparece aqui com a nota e a devolutiva do professor.'
                  : tab === 'pendentes' ? 'Tudo corrigido por enquanto.'
                    : 'As provas que os alunos enviarem aparecem aqui. Provas impressas entram por Corrigir provas impressas, com a folha de respostas, sem IA.'}
            </p>
          </div>
          {filtered && (
            <button type="button" className="pe-btn pe-btn--secondary" onClick={() => setParams(new URLSearchParams(), { replace: true })}>Limpar filtros</button>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          <ul className="pl-grid">
            {pager.items.map((item) => {
              const examTitle = labelAssessment(item.assessment_id)
              const className = labelClass(item.class_id)
              const graded = item.status === 'graded'
              const action = isStudent
                ? (graded ? 'Ver prova corrigida' : 'Ver envio')
                : readOnly ? 'Ver prova' : graded ? 'Revisar' : 'Corrigir'
              const n = item.answers.length
              const meta = isStudent
                ? [className]
                : [examTitle, className, `${n} ${n === 1 ? 'resposta' : 'respostas'}`, item.origin === 'import' ? 'Importada' : '']
              return (
                <li className="plan-card" key={item.id}>
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      {/* O botão cobre o cartão inteiro (::after), como o link dos outros cartões. */}
                      <button type="button" className="plan-card__link co-open" onClick={() => openGrade(item)} aria-label={`${action}: ${isStudent ? examTitle : item.student_name}`}>
                        <span className="plan-card__title">{isStudent ? examTitle : item.student_name}</span>
                      </button>
                    </h2>
                    <Tag tone={graded ? 'positive' : 'warning'}>{graded ? 'Corrigida' : 'Pendente'}</Tag>
                  </div>
                  <p className="plan-card__meta">{meta.filter(Boolean).join(' · ')}</p>
                  <div className="plan-card__foot">
                    <p className="co-score">{graded && item.score != null
                        ? `Nota ${scoreLabel(item.score)}/10`
                        : graded
                          ? 'Sem nota'
                          : item.score != null && !isStudent
                            ? `Nota sugerida ${scoreLabel(item.score)}/10`
                            : 'Sem nota ainda'}</p>
                    <span className={`co-action${graded ? '' : ' co-action--todo'}`} aria-hidden="true">{action}</span>
                  </div>
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={isStudent ? ['prova', 'provas'] : ['prova', 'provas']} label="Paginação das correções" />
        </>
      )}

      {selected && (
        <CorrectionModal
          selected={selected}
          readOnly={readOnly}
          isStudent={isStudent}
          onClose={() => !selected.busy && !selected.aiBusy && setSelected(null)}
          onChange={(patch) => setSelected((value) => ({ ...value, ...patch }))}
          onGrade={grade}
          onSuggest={suggestFeedback}
          onAutoGrade={autoGrade}
        />
      )}
      {sheetsOpen && (
        <ScanSheetsModal
          assessments={assessmentsData?.items ?? []}
          initialAssessmentId={filters.assessment_id}
          onClose={() => setSheetsOpen(false)}
          onDone={(batchId) => navigate(href(`/correcoes/lotes/${batchId}`))}
        />
      )}
      {importOpen && (
        <ImportScansModal
          assessments={assessmentsData?.items ?? []}
          classes={classesData?.items ?? []}
          busy={importBusy}
          onClose={() => !importBusy && setImportOpen(false)}
          onSubmit={runImport}
        />
      )}
    </div>
  )
}


/** Valor de uma questão: campo para o professor (discursiva) ou texto. */
function ItemScoreRow({ item, index, score, editable, value, invalid, disabled, onChange, isStudent, graded, answered }) {
  const max = itemMax(item)
  const points = score?.points
  const id = `item-points-${index}`
  const tone = points === null || points === undefined ? '' : points >= max ? ' is-full' : points <= 0 ? ' is-zero' : ' is-partial'
  return (
    <div className={`correction-item-score${editable ? '' : tone}`}>
      {editable ? (
        <label className="correction-item-score__edit" htmlFor={id}>
          <span>Pontos da questão {index + 1}</span>
          <span className="correction-item-score__field">
          <input
            id={id}
            className={`module-input correction-item-score__input${invalid ? ' is-invalid' : ''}`}
            type="number"
            inputMode="decimal"
            min="0"
            max={max}
            step="0.05"
            value={value}
            onChange={(e) => onChange(e.target.value)}
            disabled={disabled}
            aria-invalid={invalid || undefined}
          />
          <span>de {pointsLabel(max)}</span>
          </span>
          {(!answered || score?.source === 'sheet' || (score?.source === 'ai' && String(score.points) === String(value))) && (
            <span className="correction-item-score__source">{sourceLabel(score, { answered, graded })}</span>
          )}
        </label>
      ) : (
        <p className="correction-item-score__value">
          <strong>{points === null || points === undefined ? 'Sem nota individual' : `${pointsLabel(points)} de ${pointsLabel(max)} ${max === 1 ? 'ponto' : 'pontos'}`}</strong>
          {points !== null && points !== undefined && sourceLabel(score, { isStudent, graded, answered }) && (
            <span className="correction-item-score__source">{sourceLabel(score, { isStudent, graded, answered })}</span>
          )}
        </p>
      )}
      {score?.comment && <p className="correction-item-score__comment">{score.comment}</p>}
    </div>
  )
}

function CorrectionModal({ selected, readOnly, isStudent, onClose, onChange, onGrade, onSuggest, onAutoGrade }) {
  const aiBlocked = useAIBlocked()
  const byIndex = answersByIndex(selected.submission.answers)
  const examItems = selected.assessment?.items ?? []
  const totalWeight = examItems.reduce((sum, item) => sum + (Number(item.points) || 0), 0)
  const title = selected.assessment?.title
    ? `${selected.assessment.title} — ${selected.submission.student_name}`
    : `Correção de ${selected.submission.student_name}`
  const showCorrectedReview = !isStudent || selected.submission.status === 'graded'
  // A API decide quando "Corrigir pelo gabarito" não se aplica e manda o motivo.
  const autoGradeBlocked = !readOnly && !isStudent ? selected.submission.auto_grade_block || null : null
  // Discursiva respondida vai para a IA e cobra créditos; em branco, não.
  const autoGradeUsesAI = examItems.some((item, i) => item.type === 'open' && Boolean(byIndex[i]))
  // Nota por questão (item_scores do servidor). O professor dá os pontos de
  // cada discursiva e a nota é a soma; o aluno vê o valor de cada questão.
  const hasItems = examItems.length > 0
  const scoreIdx = scoresByIndex(selected.itemScores)
  const editingPoints = hasItems && !readOnly && !isStudent
  const preview = editingPoints ? previewScore(examItems, selected.itemScores, selected.openPoints) : null
  const legacy = legacyOpenTotal(selected.submission.score, examItems, selected.itemScores)
  const earnedTotal = (selected.itemScores ?? []).reduce((sum, it) => sum + (it.points ?? 0), 0)
  const setOpenPoint = (index, value) => onChange({ openPoints: { ...selected.openPoints, [index]: value } })

  return (
    <Modal
      title={title}
      onClose={onClose}
      wide
      footer={(
        <>
          <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy} onClick={onClose}>
            {readOnly || isStudent ? 'Fechar' : 'Cancelar'}
          </button>
          {!readOnly && !isStudent && (
            <>
              {autoGradeUsesAI && !autoGradeBlocked && <AICost feature="correcao_aberta" />}
              <button
                className="btn btn--ghost"
                type="button"
                disabled={selected.busy || selected.aiBusy || selected.assessmentLoading || Boolean(autoGradeBlocked) || (autoGradeUsesAI && aiBlocked)}
                title={autoGradeBlocked ?? (autoGradeUsesAI ? 'Objetivas pelo gabarito; discursivas pontuadas pela IA comparando com o gabarito' : undefined)}
                onClick={() => onAutoGrade(autoGradeUsesAI)}
              >
                {selected.busy ? <Spinner /> : null} Corrigir pelo gabarito
              </button>
              <button className="btn btn--primary" type="submit" form="grade-form" disabled={selected.busy || selected.aiBusy || (!hasItems && selected.score === '')}>
                {selected.busy ? <Spinner /> : null} Salvar correção
              </button>
            </>
          )}
        </>
      )}
    >
      <div className="module-form">
        {isStudent && selected.submission.status === 'graded' && (
          <div className="correction-score-banner">
            <strong>Nota: {scoreLabel(selected.submission.score ?? selected.score)}/10</strong>
            {hasItems && selected.itemScores?.length > 0 && !legacy && (
              <p className="correction-score-banner__sum">
                {pointsLabel(earnedTotal)} de {pointsLabel(examItems.reduce((sum, item) => sum + itemMax(item), 0))} pontos. Veja o valor de cada questão abaixo.
              </p>
            )}
            {legacy && (
              <p className="correction-score-banner__sum">
                Discursivas: {pointsLabel(legacy.earned)} de {pointsLabel(legacy.max)} pontos no total. Esta correção é anterior à nota por questão.
              </p>
            )}
            {selected.submission.feedback || selected.feedback ? (
              <p>{selected.submission.feedback || selected.feedback}</p>
            ) : null}
          </div>
        )}
        {isStudent && selected.submission.status !== 'graded' && (
          <Banner tone="info">Sua prova ainda está aguardando correção. A nota e o gabarito aparecerão quando o professor corrigir.</Banner>
        )}
        {selected.submission.origin === 'import' && (
          <div className="correction-import-banner">
            <span className="event-kind">Importada</span>
            {(selected.submission.attachments ?? []).map((att) => (
              <button
                key={att.index}
                type="button"
                className="btn btn--ghost"
                onClick={() => {
                  corrections.openAttachment(selected.submission.id, att.index).catch((err) => {
                    onChange({ error: err.message || 'Não foi possível abrir o scan.' })
                  })
                }}
              >
                Ver scan{att.name ? `: ${att.name}` : ''}
              </button>
            ))}
          </div>
        )}
        {selected.assessmentLoading && <PanelLoading rows={4} label="Carregando prova" />}
        {selected.assessmentError && (
          <Banner tone="error">{selected.assessmentError}</Banner>
        )}

        {!selected.assessmentLoading && examItems.length > 0 && (
          <section>
            <h3 className="module-section-title">{!showCorrectedReview ? 'Prova completa' : selected.submission.status === 'graded' ? 'Prova corrigida' : 'Correção para revisar'}</h3>
            <p className="module-list__meta">
              Pesos das questões: {totalWeight} • Nota final na escala 0–10
            </p>
            <div className="qcard-list">
              {examItems.map((item, index) => {
                const studentAnswer = byIndex[index] ?? ''
                const key = String(item.answer ?? '').trim().toLowerCase().replace(/\s+/g, ' ')
                const studentRaw = String(studentAnswer).trim().toLowerCase().replace(/\s+/g, ' ')
                const cut = studentRaw.search(/\s*\((?:errado|correto|gabarito)\b/i)
                const student = cut > 0 ? studentRaw.slice(0, cut).trim() : studentRaw
                const markedWrong = /\(\s*errado\b/i.test(studentRaw)
                const markedRight = /\(\s*correto\b/i.test(studentRaw)
                const tfMatch = item.type === 'true_false' && (
                  (['true', 'verdadeiro', 'v'].includes(key) && ['true', 'verdadeiro', 'v'].includes(student))
                  || (['false', 'falso', 'f'].includes(key) && ['false', 'falso', 'f'].includes(student))
                )
                const matchesKey = Boolean(student) && Boolean(key) && (student === key || tfMatch)
                let isWrong = Boolean(student) && (markedWrong || (!markedRight && Boolean(key) && !matchesKey))
                let isRight = Boolean(student) && !isWrong && (markedRight || matchesKey)
                // Discursiva: o texto do aluno nunca é igual ao gabarito, então a
                // cor vem da nota dada (cheia = certa, zero = errada, parcial =
                // neutra). Antes toda discursiva ficava vermelha, mesmo com nota
                // cheia (QA IA-PROFESSOR A-27).
                // Prova impressa lida pela folha: a discursiva fica no caderno de
                // papel, não no Didax. Não é "sem resposta" nem "em branco".
                const onPaper = item.type === 'open' && !student && selected.submission.origin === 'import'
                if (item.type === 'open') {
                  const sc = scoreIdx[index]
                  const pts = Number(sc?.points)
                  const max = Number(sc?.max)
                  const graded = sc && Number.isFinite(pts) && Number.isFinite(max) && max > 0
                  isRight = Boolean(student) && graded && pts >= max
                  isWrong = Boolean(student) && graded && pts <= 0
                }
                return (
                  <div key={index} className="correction-question">
                    <QuestionCard
                      question={showCorrectedReview ? item : { ...item, answer: '' }}
                      index={index}
                      mode={showCorrectedReview ? 'review' : 'take'}
                      value={studentAnswer}
                      disabled
                      defaultGabaritoOpen={showCorrectedReview}
                      showPoints
                      studentTagLabel={isStudent ? 'sua resposta' : 'resposta do aluno'}
                    />
                    {showCorrectedReview && !isStudent && (
                      <div className={`correction-student-answer${isWrong ? ' is-wrong' : isRight ? ' is-right' : ''}`}>
                        <strong>Resposta do aluno</strong>
                        <p>{answerLabel(studentAnswer, item.type) || (onPaper ? 'Respondida no caderno da prova impressa' : 'Sem resposta')}</p>
                      </div>
                    )}
                    {showCorrectedReview && (
                      <ItemScoreRow
                        item={item}
                        index={index}
                        score={scoreIdx[index]}
                        editable={editingPoints && item.type === 'open'}
                        value={selected.openPoints?.[index] ?? ''}
                        invalid={Boolean(preview?.missing.includes(index)) && (selected.openPoints?.[index] ?? '') !== ''}
                        disabled={selected.busy || selected.aiBusy}
                        onChange={(v) => setOpenPoint(index, v)}
                        isStudent={isStudent}
                        graded={selected.submission.status === 'graded'}
                        answered={Boolean(studentAnswer) || onPaper}
                      />
                    )}
                  </div>
                )
              })}
            </div>
          </section>
        )}

        {!selected.assessmentLoading && examItems.length === 0 && (
          <section>
            <h3 className="module-section-title">Respostas</h3>
            <ol className="module-form">
              {selected.submission.answers.map((answer, index) => (
                <li key={`${answerIndex(answer)}-${index}`}>
                  <strong>Questão {answerIndex(answer) + 1}</strong>
                  <p className="module-list__meta">{trueFalseLabel(answerText(answer)) || 'Sem resposta'}</p>
                </li>
              ))}
            </ol>
          </section>
        )}

        {autoGradeBlocked && <Banner tone="info">{autoGradeBlocked}</Banner>}
        {selected.error && <Banner tone="error">{selected.error}</Banner>}

        {(selected.submission.status === 'graded' || (!readOnly && !isStudent)) && !isStudent && (
          <form id="grade-form" className="module-form" onSubmit={onGrade}>
            {hasItems ? (
              <div className="correction-total" aria-live="polite">
                <span className="correction-total__label">Nota (0–10)</span>
                {readOnly || !preview ? (
                  <strong>{scoreLabel(selected.submission.score)}</strong>
                ) : preview.score === null ? (
                  <span className="correction-total__pending">
                    Dê os pontos da(s) questão(ões) {preview.missing.map((i) => i + 1).join(', ')} para calcular a nota.
                  </span>
                ) : (
                  <>
                    <strong>{scoreLabel(preview.score)}</strong>
                    <span className="correction-total__sum">soma de {pointsLabel(preview.earned)} de {pointsLabel(preview.total)} pontos</span>
                  </>
                )}
              </div>
            ) : (
            <Field label="Nota (0–10)" htmlFor="correction-score">
              <input
                id="correction-score"
                className="module-input"
                type="number"
                min="0"
                max="10"
                step="0.1"
                value={selected.score}
                onChange={(e) => onChange({ score: e.target.value })}
                required
                readOnly={readOnly}
                disabled={readOnly}
              />
            </Field>
            )}
            <Field label="Devolutiva" htmlFor="correction-feedback">
              <textarea
                id="correction-feedback"
                className="module-textarea"
                rows="7"
                value={selected.feedback}
                onChange={(e) => onChange({ feedback: e.target.value })}
                readOnly={readOnly}
                disabled={readOnly}
              />
            </Field>
            {!readOnly && (
              <div className="ai-cost-row">
                <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy || aiBlocked} onClick={onSuggest}>
                  {selected.aiBusy ? <Spinner /> : <IconSparkles />} Sugerir devolutiva com IA
                </button>
                <AICost feature="feedback" />
              </div>
            )}
          </form>
        )}
      </div>
    </Modal>
  )
}
