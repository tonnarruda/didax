import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { useConfirm } from '../components/Confirm.jsx'
import { GRADES, SUBJECTS } from '../components/GenerateExamForm.jsx'
import { IconAssessment, IconPlus, IconSearch, IconSparkles } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Menu, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useClassNames } from '../hooks/useClassNames.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { assessmentKinds, relativeDate } from '../lib/format.js'
import { filterOptions } from '../lib/filterOptions.js'
import { useSeenValues } from '../hooks/useSeenValues.js'
import { assessmentStatus } from '../lib/planStatus.js'
import { targetLabel } from '../lib/targeting.js'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './AssessmentsListPage.css'

/**
 * Lista de Avaliações, no mesmo padrão da lista de Planos de aula (cabeçalho,
 * faixa de filtros, abas de situação e cartões em grade). Os filtros vivem na
 * URL: recarregar ou mandar o link devolve a mesma lista.
 */

const TABS = [
  { id: 'todas', label: 'Todas', status: '' },
  { id: 'rascunhos', label: 'Rascunhos', status: 'draft' },
  { id: 'publicadas', label: 'Publicadas', status: 'published' },
  { id: 'arquivadas', label: 'Arquivadas', status: 'archived' },
]

const KIND_LABEL = Object.fromEntries(assessmentKinds.map((k) => [k.value, k.label]))

/** Habilidades BNCC das questões, sem repetição, na ordem em que aparecem. */
function skillCodes(item) {
  return [...new Set((item.items ?? []).flatMap((q) => q.skill_codes ?? []).filter(Boolean))]
}

export default function AssessmentsListPage() {
  const confirm = useConfirm()
  const { readOnly, href, isStudent, scopeLabel } = useRole()
  const classListLabel = useClassNames()
  const [params, setParams] = useSearchParams()
  const [feedback, setFeedback] = useState(null)
  const [busyId, setBusyId] = useState(null)

  const q = params.get('q') ?? ''
  const subject = params.get('subject') ?? ''
  const grade = params.get('grade') ?? ''
  // Aluno só recebe avaliação publicada: as abas de situação não servem a ele.
  const tabs = isStudent ? [] : TABS
  const tab = tabs.find((t) => t.id === params.get('tab')) ?? TABS[0]
  const filters = { q, subject, grade, status: tab.status }

  const update = (fn) => {
    const next = new URLSearchParams(params)
    fn(next)
    setParams(next, { replace: true })
  }

  const { data, error, loading, reload } = useAsync(
    (signal) => assessments.list(filters, signal),
    { deps: [q, subject, grade, tab.status] },
  )
  const items = data?.items ?? []
  const seenSubjects = useSeenValues(items, 'subject')
  const seenGrades = useSeenValues(items, 'grade')
  const pager = usePagination(items, [q, subject, grade, tab.status].join('|'))
  const filtered = Boolean(q || subject || grade)

  const remove = async (item) => {
    const ok = await confirm({
      title: 'Excluir avaliação?',
      message: <>A avaliação <strong>“{item.title}”</strong> será excluída. Não dá para desfazer.</>,
      confirmLabel: 'Excluir avaliação',
      tone: 'danger',
    })
    if (!ok) return
    setBusyId(item.id)
    try {
      await assessments.remove(item.id)
      setFeedback({ tone: 'success', text: 'Avaliação excluída.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusyId(null)
    }
  }

  const subtitle = isStudent
    ? 'Faça suas provas e acompanhe o envio.'
    : readOnly
      ? `Consulte as avaliações ${scopeLabel}.`
      : 'Gere com o Tuco a partir do tema e da BNCC, ou monte com questões do banco.'

  return (
    <div className="pe pl">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Avaliações</h1>
          <p className="pl-head__sub">{subtitle}</p>
        </div>
        {!readOnly && (
          <div className="al-create">
            <Link className="pe-btn pe-btn--secondary" to={href('/avaliacoes/novo')}>
              <IconPlus /> Montar sem IA
            </Link>
            <Link className="pe-btn pe-btn--primary" to={href('/avaliacoes/novo?gerar=1')}>
              <IconSparkles /> Gerar com IA
            </Link>
          </div>
        )}
      </div>

      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            placeholder="Buscar avaliações"
            aria-label="Buscar avaliações"
            value={q}
            onChange={(e) => update((p) => (e.target.value ? p.set('q', e.target.value) : p.delete('q')))}
          />
        </div>
        <div className="pl-filters">
          <FilterSelect
            label="Disciplina"
            value={subject}
            options={filterOptions(SUBJECTS, seenSubjects)}
            onChange={(v) => update((p) => (v ? p.set('subject', v) : p.delete('subject')))}
          />
          <FilterSelect
            label="Série"
            value={grade}
            options={filterOptions(GRADES, seenGrades)}
            onChange={(v) => update((p) => (v ? p.set('grade', v) : p.delete('grade')))}
          />
        </div>
      </div>

      {tabs.length > 0 && (
        <div className="pl-tabs-row">
          <Tabs
            tabs={tabs.map((t) => ({ id: t.id, label: t.label, count: t.id === tab.id ? items.length : undefined }))}
            active={tab.id}
            onChange={(id) => update((p) => (id === 'todas' ? p.delete('tab') : p.set('tab', id)))}
            idPrefix="situacao-avaliacao"
            label="Filtrar por situação"
            panels={false}
            className="pe-tabs pl-tabs"
          />
        </div>
      )}

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando avaliações…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as avaliações.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>
            Tentar de novo
          </button>
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconAssessment className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">
              {filtered ? 'Nenhuma avaliação com esses filtros' : isStudent ? 'Nenhuma avaliação para fazer' : 'Nenhuma avaliação ainda'}
            </h2>
            <p className="pl-empty__desc">
              {filtered
                ? 'Tente outro termo ou limpe os filtros.'
                : isStudent
                  ? 'Quando o professor publicar uma avaliação para a sua turma, ela aparece aqui.'
                  : 'Conte o tema e a série e o Tuco monta a prova com gabarito e habilidades da BNCC.'}
            </p>
          </div>
          {!filtered && !readOnly && tab.id === 'todas' && (
            <Link className="pe-btn pe-btn--primary" to={href('/avaliacoes/novo?gerar=1')}>
              <IconSparkles /> Gerar a primeira avaliação
            </Link>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          <ul className="pl-grid">
            {pager.items.map((item) => {
              const status = assessmentStatus(item)
              const n = item.items?.length ?? 0
              const codes = skillCodes(item)
              const meta = [
                KIND_LABEL[item.kind] || 'Prova',
                item.subject,
                item.grade,
                classListLabel(item.class_ids),
                // Atividade direcionada (F2-06): o aluno recebe sempre a lista vazia.
                item.student_ids?.length ? `para ${targetLabel(item.student_ids)}` : '',
              ].filter(Boolean)
              return (
                <li key={item.id} className={`plan-card${busyId === item.id ? ' plan-card--busy' : ''}`}>
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      {/* O link cobre o cartão inteiro (::after), mas o leitor de tela lê só o título. */}
                      <Link className="plan-card__link" to={href(`/avaliacoes/${item.id}`)}>
                        <span className="plan-card__title">{item.title}</span>
                      </Link>
                    </h2>
                    {!isStudent && <Tag tone={status.tone}>{status.label}</Tag>}
                  </div>
                  <p className="plan-card__meta">{meta.join(' · ')}</p>
                  {codes.length > 0 && (
                    <ul className="plan-card__codes" aria-label="Habilidades BNCC">
                      {codes.slice(0, 4).map((c) => (
                        <li key={c} className="plan-card__code">
                          {c}
                        </li>
                      ))}
                      {codes.length > 4 && <li className="plan-card__code">+{codes.length - 4}</li>}
                    </ul>
                  )}
                  <div className="plan-card__foot">
                    <p className="plan-card__date">
                      {n} {n === 1 ? 'questão' : 'questões'}
                      {item.updated_at ? ` · Atualizada ${relativeDate(item.updated_at)}` : ''}
                    </p>
                    <div className="plan-card__tools">
                      {item.origin === 'ai' && (
                        <span className="plan-card__ai" title="Gerada com IA" aria-label="Gerada com IA">
                          <IconSparkles />
                        </span>
                      )}
                      {!readOnly && (
                        <Menu
                          label={`Ações de ${item.title}`}
                          items={[{ label: 'Excluir', danger: true, onSelect: () => remove(item) }]}
                        />
                      )}
                    </div>
                  </div>
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['avaliação', 'avaliações']} label="Paginação das avaliações" />
        </>
      )}
    </div>
  )
}
