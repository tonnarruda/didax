import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import {
  INTERVENTION_STATUS_LABEL,
  MASTERY_LABELS,
  PROFILE_OPTIONS,
  PROSODY_LABEL,
  gradeLabel,
  interventionErrors,
  nextStatuses,
  openRecommendations,
  percent,
  rankWidth,
  recommendationKey,
} from '../../lib/literacy.js'
import { progressTabs } from '../../lib/enem.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { TabPanel, Tabs } from '../Tabs.jsx'
import { EnemProgressBody } from './EnemProgressView.jsx'
import { Banner, Modal } from '../ui.jsx'

const PROFILE_LABEL = Object.fromEntries(PROFILE_OPTIONS)
const fmtDate = (iso) => new Date(iso).toLocaleDateString('pt-BR')

/**
 * Perfil de aprendizagem (SPEC-023 Fase 4, PRD §8.1–8.4): escrita por critério,
 * leitura, ENEM e, para o professor, dificuldades, recomendações (aceitar,
 * editar ou recusar) e intervenções. O aluno vê só a própria evolução: o
 * servidor não manda recomendações nem intervenções para ele.
 */
export default function StudentProgressView({ studentId = 'me', canManage = false }) {
  const { data, error, loading, reload } = useAsync((signal) => api.studentProgress(studentId, signal), { deps: [studentId] })
  const [params, setParams] = useSearchParams()
  if (loading && !data) return <PanelLoading rows={5} label="Carregando evolução…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const teacher = Array.isArray(data.recommendations)
  const tabs = progressTabs({ grade: data.grade, enemCount: data.enem.length })
  const tab = tabs.some((t) => t.id === params.get('aba')) ? params.get('aba') : tabs[0].id
  const setTab = (id) => setParams(id === tabs[0].id ? {} : { aba: id }, { replace: true })
  return (
    <div className="lit-rubrics">
      {teacher && (
        <p className="lit-muted">
          {data.name || 'Aluno'} · {gradeLabel(data.grade) || data.grade}
        </p>
      )}
      <Tabs tabs={tabs} active={tab} onChange={setTab} idPrefix="evo" label="Evolução por área" />
      <TabPanel idPrefix="evo" id={tab}>
        <div className="lit-rubrics">
          {tab === 'producao' && <WritingTab data={data} teacher={teacher} />}
          {tab === 'leitura' && <ReadingTab points={data.reading} teacher={teacher} />}
          {tab === 'enem' && <EnemTab studentId={studentId} teacher={teacher} />}
        </div>
      </TabPanel>
      {teacher && <TeacherSection data={data} canManage={canManage} onChange={reload} />}
    </div>
  )
}

/* Produção textual das aulas: só as correções com rubrica comum (as da matriz ENEM ficam na aba ENEM). */
function WritingTab({ data, teacher }) {
  if (data.writing.length === 0)
    return (
      <PanelEmpty
        message={
          teacher
            ? 'Nenhuma produção corrigida e publicada para este aluno. Sem avaliação não quer dizer baixo desempenho.'
            : 'Quando o professor publicar a correção de uma produção, a sua evolução na escrita aparece aqui.'
        }
      />
    )
  return (
    <>
      <div className="lit-metrics" aria-label="Resumo da escrita">
        <div className="lit-metric">
          <span className="lit-metric__value">{data.writing_level ? MASTERY_LABELS[data.writing_level] : '—'}</span>
          <span className="lit-metric__label">Nível na última produção</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{data.writing.length}</span>
          <span className="lit-metric__label">Produções corrigidas</span>
        </div>
      </div>
      <WritingSection data={data} />
    </>
  )
}

function ReadingTab({ points, teacher }) {
  if (points.length === 0)
    return (
      <PanelEmpty
        message={
          teacher
            ? 'Nenhuma leitura publicada para este aluno. Sem avaliação não quer dizer baixo desempenho.'
            : 'Quando o professor publicar o resultado de uma leitura em voz alta, a sua evolução aparece aqui.'
        }
      />
    )
  const last = points.at(-1)
  return (
    <>
      <div className="lit-metrics" aria-label="Resumo da leitura">
        <div className="lit-metric">
          <span className="lit-metric__value">{Math.round(last.wcpm)}</span>
          <span className="lit-metric__label">Palavras corretas por minuto (última)</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{percent(last.accuracy)}</span>
          <span className="lit-metric__label">Precisão (última)</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{points.length}</span>
          <span className="lit-metric__label">Leituras publicadas</span>
        </div>
      </div>
      <ReadingSection points={points} />
    </>
  )
}

/* Redação ENEM: o mesmo bloco da Preparação ENEM, com os dados da trilha. */
function EnemTab({ studentId, teacher }) {
  const { data, error, loading, reload } = useAsync((signal) => api.enemProgress(studentId, signal), { deps: [studentId] })
  if (loading && !data) return <PanelLoading rows={4} label="Carregando redação ENEM…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  if (!data.mode && !(data.points ?? []).length) return <PanelEmpty message="A preparação para a redação do ENEM começa no 9º ano." />
  return <EnemProgressBody data={data} student={!teacher} />
}

function WritingSection({ data }) {
  return (
    <section aria-label="Escrita">
      <h2 className="lit-h3">Escrita por critério</h2>
      {data.criteria.length > 0 && (
        <ul className="lit-bars lit-bars--wide" aria-label="Domínio médio por critério">
          {data.criteria.map((c) => (
            <li key={c.key}>
              <span className="lit-bars__label">{c.name}</span>
              <span className="lit-bars__track">
                <span className={`lit-bars__fill lit-bars__fill--${c.level}`} style={{ width: `${rankWidth(c.avg_rank)}%` }} />
              </span>
              <span className="lit-bars__value">
                {MASTERY_LABELS[c.level] ?? c.level}
                {c.count > 1 && <TrendMark trend={c.trend} />}
              </span>
            </li>
          ))}
        </ul>
      )}
      <div className="lit-table-wrap">
        <table className="lit-table">
          <thead>
            <tr>
              <th scope="col">Produção</th>
              <th scope="col">Publicada em</th>
              <th scope="col">Nota</th>
              <th scope="col">Nível</th>
            </tr>
          </thead>
          <tbody>
            {data.writing.map((w) => (
              <tr key={w.result_id}>
                <th scope="row">{w.title || '—'}</th>
                <td>{fmtDate(w.published_at)}</td>
                <td>{w.score.toLocaleString('pt-BR', { maximumFractionDigits: 1 })}</td>
                <td>{MASTERY_LABELS[w.mastery] ?? w.mastery}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}

function TrendMark({ trend }) {
  if (Math.abs(trend) < 0.1) return <span className="lit-trend"> · estável</span>
  return trend > 0 ? <span className="lit-trend lit-trend--up"> · subindo</span> : <span className="lit-trend lit-trend--down"> · caindo</span>
}

function ReadingSection({ points }) {
  return (
    <section aria-label="Leitura">
      <h2 className="lit-h3">Leitura em voz alta</h2>
      <div className="lit-table-wrap">
        <table className="lit-table">
          <thead>
            <tr>
              <th scope="col">Texto</th>
              <th scope="col">Publicada em</th>
              <th scope="col">Palavras corretas/min</th>
              <th scope="col">Precisão</th>
              <th scope="col">Expressividade</th>
              <th scope="col">Perfil</th>
            </tr>
          </thead>
          <tbody>
            {points.map((r) => (
              <tr key={r.attempt_id}>
                <th scope="row">{r.title || '—'}</th>
                <td>{fmtDate(r.published_at)}</td>
                <td>{Math.round(r.wcpm)}</td>
                <td>{percent(r.accuracy)}</td>
                <td>{PROSODY_LABEL[r.prosody] ?? r.prosody ?? '—'}</td>
                <td>{r.profile ? PROFILE_LABEL[r.profile] ?? r.profile : '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}

function TeacherSection({ data, canManage, onChange }) {
  const [dismissed, setDismissed] = useState(() => new Set())
  const [editing, setEditing] = useState(null)
  const [failure, setFailure] = useState('')
  const open = openRecommendations(data.recommendations, data.interventions, dismissed)
  const critName = Object.fromEntries(data.criteria.map((c) => [c.key, c.name]))
  const tagOf = (r) => critName[r.competency] ?? (/^c\d$/.test(r.competency) ? `ENEM ${r.competency.toUpperCase()}` : r.competency)

  const accept = async (rec, origin = 'recomendacao') => {
    setFailure('')
    try {
      await api.createIntervention({ student_id: data.student_id, origin, recommendation: rec })
      setEditing(null)
      onChange()
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }

  return (
    <>
      {failure && <Banner tone="error">{failure}</Banner>}
      {(data.needs_attention.length > 0 || data.difficulties.length > 0) && (
        <section aria-label="Pontos de atenção">
          <h2 className="lit-h3">Pontos de atenção</h2>
          <ul className="lit-list">
            {data.needs_attention.map((d) => (
              <li key={d}>{d}</li>
            ))}
            {data.difficulties.length > 0 && <li>Com mais dificuldade: {data.difficulties.join(', ')}</li>}
          </ul>
        </section>
      )}
      <section aria-label="Recomendações">
        <div className="lit-section-head">
          <h2 className="lit-h3">Recomendações</h2>
          {canManage && (
            <button type="button" className="btn btn--ghost" onClick={() => setEditing({ manual: true, rec: { competency: '', skill: '', evidence: '', justification: '', activity: '', goal: '' } })}>
              Nova intervenção
            </button>
          )}
        </div>
        <p className="lit-ai-note">Sugestões do DIDAX a partir das correções publicadas. Nada é aplicado sem a sua decisão.</p>
        {open.length === 0 ? (
          <PanelEmpty message="Nenhuma recomendação em aberto." />
        ) : (
          <ul className="lit-criteria">
            {open.map((r) => (
              <li key={recommendationKey(r)} className="lit-criteria__item">
                <div className="lit-criteria__head">
                  <strong>{r.skill}</strong>
                  {r.competency && <span className="lit-level">{tagOf(r)}</span>}
                </div>
                <p className="lit-criteria__text">{r.activity}</p>
                {r.evidence && <p className="lit-muted">Evidência: {r.evidence}</p>}
                {r.justification && <p className="lit-muted">Por quê: {r.justification}</p>}
                {r.goal && <p className="lit-muted">Objetivo: {r.goal}</p>}
                {canManage && (
                  <div className="lit-actions lit-actions--tight">
                    <button type="button" className="btn btn--primary" onClick={() => accept(r)}>
                      Aceitar
                    </button>
                    <button type="button" className="btn btn--ghost" onClick={() => setEditing({ manual: false, rec: { ...r } })}>
                      Editar e aceitar
                    </button>
                    <button
                      type="button"
                      className="btn btn--ghost"
                      onClick={() => setDismissed((d) => new Set(d).add(recommendationKey(r)))}
                    >
                      Recusar
                    </button>
                  </div>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>
      <InterventionList items={data.interventions} canManage={canManage} onChange={onChange} />
      {editing && (
        <InterventionModal
          initial={editing.rec}
          title={editing.manual ? 'Nova intervenção' : 'Editar recomendação'}
          onClose={() => setEditing(null)}
          onSave={(rec) => accept(rec, editing.manual ? 'manual' : 'recomendacao')}
        />
      )}
    </>
  )
}

/** Lista de intervenções com a troca de situação (PRD §15.6). */
export function InterventionList({ items, canManage, onChange, showStudent = false, studentHref }) {
  const [failure, setFailure] = useState('')
  const change = async (id, status) => {
    setFailure('')
    try {
      await api.updateIntervention(id, { status })
      onChange()
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }
  return (
    <section aria-label="Intervenções">
      <h2 className="lit-h3">Intervenções</h2>
      {failure && <Banner tone="error">{failure}</Banner>}
      {items.length === 0 ? (
        <PanelEmpty message="Nenhuma intervenção registrada." />
      ) : (
        <div className="lit-table-wrap">
          <table className="lit-table">
            <thead>
              <tr>
                {showStudent && <th scope="col">Aluno</th>}
                <th scope="col">Habilidade</th>
                <th scope="col">Atividade</th>
                <th scope="col">Criada em</th>
                <th scope="col">Situação</th>
              </tr>
            </thead>
            <tbody>
              {items.map((i) => {
                const next = nextStatuses(i.status)
                return (
                  <tr key={i.id}>
                    {showStudent && <td>{studentHref ? <Link to={studentHref(i.student_id)}>{i.student_name || i.student_id}</Link> : i.student_name || i.student_id}</td>}
                    <th scope="row">{i.recommendation.skill}</th>
                    <td>{i.recommendation.activity}</td>
                    <td>{fmtDate(i.created_at)}</td>
                    <td>
                      {canManage && next.length > 0 ? (
                        <select
                          className="input"
                          aria-label={`Situação de ${i.recommendation.skill}`}
                          value={i.status}
                          onChange={(e) => change(i.id, e.target.value)}
                        >
                          {[i.status, ...next].map((s) => (
                            <option key={s} value={s}>
                              {INTERVENTION_STATUS_LABEL[s]}
                            </option>
                          ))}
                        </select>
                      ) : (
                        INTERVENTION_STATUS_LABEL[i.status] ?? i.status
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function InterventionModal({ initial, title, onClose, onSave }) {
  const [rec, setRec] = useState(initial)
  const [tried, setTried] = useState(false)
  const errors = interventionErrors(rec)
  const field = (key, label, multiline = false) => (
    <label className="field">
      <span className="field__label">{label}</span>
      {multiline ? (
        <textarea className="input" rows={3} value={rec[key] ?? ''} onChange={(e) => setRec({ ...rec, [key]: e.target.value })} />
      ) : (
        <input className="input" value={rec[key] ?? ''} onChange={(e) => setRec({ ...rec, [key]: e.target.value })} />
      )}
      {tried && errors[key] && <span className="field__error">{errors[key]}</span>}
    </label>
  )
  const save = () => {
    setTried(true)
    if (Object.keys(errors).length === 0) onSave(rec)
  }
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={save}>
            Registrar intervenção
          </button>
        </>
      }
    >
      <div className="lit-form">
        {field('skill', 'Habilidade')}
        {field('activity', 'Atividade', true)}
        {field('goal', 'Objetivo')}
        {field('justification', 'Justificativa', true)}
      </div>
    </Modal>
  )
}
