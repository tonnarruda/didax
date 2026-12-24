import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { getLetramentoAccess } from '../api/letramento.js'
import * as api from '../api/literacy.js'
import '../components/literacy/Literacy.css'
import PublishActivityModal from '../components/literacy/PublishActivityModal.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import SkillChip from '../components/SkillChip.jsx'
import { Banner, Chip } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLetramentoArea } from '../hooks/useLetramentoArea.js'
import { useRole } from '../hooks/useRole.jsx'
import { useSkillDescriptions } from '../hooks/useSkillDescriptions.js'
import { ownsContent } from '../lib/session.js'
import {
  ENEM_RUBRIC_ID,
  GRADES,
  emptyPromptForm,
  genreLabel,
  genresFor,
  gradeLabel,
  gradeStage,
  promptFormErrors,
  promptPayload,
  promptToForm,
  resolveSuggestion,
} from '../lib/literacy.js'
import './ModulePages.css'

/**
 * Editor de proposta de produção textual (SPEC-023 Entrega C). Rascunho →
 * aprovada (com rubrica escolhida) → publicada como atividade (Entrega D).
 * Quem não é o autor (nem a administração) vê em leitura e pode copiar.
 */
export default function WritingPromptPage() {
  const { id } = useParams()
  const isNew = !id || id === 'nova'
  const navigate = useNavigate()
  const { readOnly } = useRole()
  const { path, enem } = useLetramentoArea()
  const { user } = useAuth()
  const loaded = useAsync((signal) => (isNew ? Promise.resolve(null) : api.getPrompt(id, signal)), { deps: [id] })
  const access = useAsync((signal) => (readOnly ? Promise.resolve(null) : getLetramentoAccess(signal)), { deps: [readOnly] })
  const [form, setForm] = useState(emptyPromptForm)
  const [prompt, setPrompt] = useState(null)
  const [codeInput, setCodeInput] = useState('')
  const [publishing, setPublishing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  useDocumentTitle(isNew ? 'Nova proposta' : prompt?.title || 'Proposta')

  useEffect(() => {
    if (loaded.data) {
      setPrompt(loaded.data)
      setForm(promptToForm(loaded.data))
    }
  }, [loaded.data])
  // Proposta da matriz ENEM mora na seção Redação ENEM.
  useEffect(() => {
    if (prompt?.rubric_id === ENEM_RUBRIC_ID && !enem) navigate(path(`/propostas/${prompt.id}`, 'redacao-enem'), { replace: true })
  }, [prompt, enem, navigate, path])

  const rubrics = useAsync((signal) => api.listRubrics({ grade: form.grade, genre: form.genre }, signal), {
    deps: [form.grade, form.genre],
  })
  const allCodes = [...(form.skill_codes ?? []), ...(form.suggested_skill_codes ?? [])]
  const descriptions = useSkillDescriptions(allCodes)

  if (!isNew && loaded.loading && !prompt) return <PanelLoading rows={6} label="Carregando proposta…" />
  if (!isNew && loaded.error) return <PanelError error={loaded.error} onRetry={loaded.reload} />

  const blocked = Boolean(access.data?.restricted && !access.data.allowed)
  const isOwner = isNew || ownsContent(user, prompt?.author_id) || user?.role === 'administrador'
  const editable = !readOnly && !blocked && isOwner && prompt?.status !== 'archived'
  const errs = promptFormErrors(form)
  const set = (k) => (e) => {
    const value = e.target.type === 'checkbox' ? e.target.checked : e.target.value
    const next = { ...form, [k]: value }
    if (k === 'grade' && !genresFor(gradeStage(next.grade)).includes(next.genre)) next.genre = genresFor(gradeStage(next.grade))[0]
    setForm(next)
  }

  const run = async (fn, ok) => {
    setBusy(true)
    setError('')
    setNotice('')
    try {
      const p = await fn()
      setPrompt(p)
      setForm(promptToForm(p))
      setNotice(ok)
      return p
    } catch (err) {
      setError(err.userMessage || err.message)
      return null
    } finally {
      setBusy(false)
    }
  }

  const save = async () => {
    if (errs.length) return
    if (isNew) {
      const p = await run(() => api.createPrompt(promptPayload(form)), 'Proposta salva como rascunho.')
      if (p) navigate(path(`/propostas/${p.id}`), { replace: true })
      return
    }
    await run(() => api.updatePrompt(prompt.id, { ...promptPayload(form), expected_version: prompt.version }), 'Alterações salvas.')
  }

  const approve = () => run(() => api.approvePrompt(prompt.id), 'Proposta aprovada: já pode ser publicada para as turmas.')
  const archive = () => run(() => api.archivePrompt(prompt.id), 'Proposta arquivada.')
  const copy = async () => {
    const p = await run(() => api.copyPrompt(prompt.id), 'Cópia criada.')
    if (p) navigate(path(`/propostas/${p.id}`))
  }

  const addCode = () => {
    const codes = codeInput.split(/[\s,;]+/).map((c) => c.trim().toUpperCase()).filter(Boolean)
    if (!codes.length) return
    setForm({ ...form, skill_codes: [...new Set([...(form.skill_codes ?? []), ...codes])] })
    setCodeInput('')
  }
  const setText = (i, patch) =>
    setForm({ ...form, motivating_texts: form.motivating_texts.map((t, j) => (j === i ? { ...t, ...patch } : t)) })

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={path(enem ? '?aba=aplicadas' : '?aba=propostas')}>{enem ? '← Redações e simulados' : '← Propostas'}</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{isNew ? 'Nova proposta' : prompt?.title}</h1>
          {prompt && (
            <p className="page-head__subtitle lit-card__chips">
              <Chip tone={prompt.status === 'approved' ? 'teal' : 'neutral'}>
                {{ draft: 'Rascunho', approved: 'Aprovada', archived: 'Arquivada' }[prompt.status]}
              </Chip>
              {prompt.origin === 'ai' && <Chip tone="neutral">Gerada com IA: revise antes de aprovar</Chip>}
            </p>
          )}
        </div>
      </header>
      {notice && (
        <Banner tone="success" onClose={() => setNotice('')}>
          {notice}
        </Banner>
      )}
      {error && (
        <Banner tone="error" onClose={() => setError('')}>
          {error}
        </Banner>
      )}

      <fieldset className="lit-form" disabled={!editable || busy}>
        <label className="field">
          <span className="field__label">Título</span>
          <input className="input" value={form.title} onChange={set('title')} maxLength={160} />
        </label>
        <div className="lit-crit__row">
          <label className="field lit-crit__name">
            <span className="field__label">Série</span>
            <select className="select" value={form.grade} onChange={set('grade')}>
              {GRADES.map((g) => (
                <option key={g} value={g}>
                  {gradeLabel(g)}
                </option>
              ))}
            </select>
          </label>
          <label className="field lit-crit__name">
            <span className="field__label">Gênero</span>
            <select className="select" value={form.genre} onChange={set('genre')}>
              {genresFor(gradeStage(form.grade)).map((g) => (
                <option key={g} value={g}>
                  {genreLabel(g)}
                </option>
              ))}
            </select>
          </label>
        </div>
        <label className="field">
          <span className="field__label">Tema</span>
          <input className="input" value={form.theme} onChange={set('theme')} maxLength={300} />
        </label>
        <label className="field">
          <span className="field__label">Contexto para o aluno</span>
          <textarea className="textarea" rows={3} value={form.description} onChange={set('description')} />
        </label>
        <label className="field">
          <span className="field__label">Objetivo pedagógico</span>
          <textarea className="textarea" rows={2} value={form.goal} onChange={set('goal')} />
        </label>
        <label className="field">
          <span className="field__label">Instruções</span>
          <textarea className="textarea" rows={4} value={form.instructions} onChange={set('instructions')} />
        </label>
        <div className="lit-crit__row">
          <label className="field lit-crit__weight">
            <span className="field__label">Mín. de palavras</span>
            <input className="input" inputMode="numeric" value={form.min_words} onChange={(e) => setForm({ ...form, min_words: e.target.value.replace(/\D/g, '').slice(0, 4) })} />
          </label>
          <label className="field lit-crit__weight">
            <span className="field__label">Máx. de palavras</span>
            <input className="input" inputMode="numeric" value={form.max_words} onChange={(e) => setForm({ ...form, max_words: e.target.value.replace(/\D/g, '').slice(0, 4) })} />
          </label>
        </div>
        <label className="field">
          <span className="field__label">Rubrica de correção</span>
          <select className="select" value={form.rubric_id} onChange={set('rubric_id')}>
            <option value="">Escolha a rubrica</option>
            {(rubrics.data?.items ?? []).map((r) => (
              <option key={r.rubric_id} value={r.rubric_id}>
                {r.name}
                {r.global ? ' (DIDAX)' : ''}
              </option>
            ))}
          </select>
          <span className="field__hint">Só aparecem as rubricas que servem para esta série e este gênero. A versão fica fixa quando a atividade é publicada.</span>
        </label>

        <div className="field">
          <span className="field__label">Habilidades BNCC</span>
          <div className="lit-card__chips">
            {(form.skill_codes ?? []).map((c) => (
              <SkillChip key={c} code={c} description={descriptions[c]}>
                {editable && (
                  <button type="button" className="lit-chip-x" aria-label={`Remover ${c}`} onClick={() => setForm({ ...form, skill_codes: form.skill_codes.filter((x) => x !== c) })}>
                    ×
                  </button>
                )}
              </SkillChip>
            ))}
            {!form.skill_codes?.length && <span className="lit-muted">Nenhuma habilidade vinculada.</span>}
          </div>
          {editable && (
            <div className="lit-crit__row">
              <input className="input lit-crit__name" value={codeInput} onChange={(e) => setCodeInput(e.target.value)} placeholder="Código, ex.: EF05LP26" onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), addCode())} />
              <button type="button" className="btn btn--ghost" onClick={addCode}>
                Vincular
              </button>
            </div>
          )}
        </div>
        {(form.suggested_skill_codes ?? []).length > 0 && (
          <div className="field">
            <span className="field__label">Sugeridas pela IA (aceite só as que fazem sentido)</span>
            <ul className="lit-suggest">
              {form.suggested_skill_codes.map((c) => (
                <li key={c}>
                  <SkillChip code={c} description={descriptions[c]} />
                  <button type="button" className="btn btn--subtle" onClick={() => setForm(resolveSuggestion(form, c, true))}>
                    Aceitar
                  </button>
                  <button type="button" className="btn btn--subtle" onClick={() => setForm(resolveSuggestion(form, c, false))}>
                    Recusar
                  </button>
                </li>
              ))}
            </ul>
          </div>
        )}

        <div className="field">
          <span className="field__label">Textos de apoio</span>
          {form.motivating_texts.map((t, i) => (
            <div key={i} className="lit-crit">
              <input className="input" value={t.title} onChange={(e) => setText(i, { title: e.target.value })} placeholder="Título" />
              <textarea className="textarea" rows={4} value={t.body} onChange={(e) => setText(i, { body: e.target.value })} />
              <input className="input" value={t.source} onChange={(e) => setText(i, { source: e.target.value })} placeholder="Fonte" />
              {editable && (
                <button type="button" className="btn btn--subtle" onClick={() => setForm({ ...form, motivating_texts: form.motivating_texts.filter((_, j) => j !== i) })}>
                  Remover texto
                </button>
              )}
            </div>
          ))}
          {editable && form.motivating_texts.length < 4 && (
            <button type="button" className="btn btn--ghost" onClick={() => setForm({ ...form, motivating_texts: [...form.motivating_texts, { title: '', body: '', source: '' }] })}>
              Adicionar texto de apoio
            </button>
          )}
        </div>
        <label className="lit-check">
          <input type="checkbox" checked={Boolean(form.shared)} onChange={set('shared')} />
          <span>Compartilhar com os professores da escola depois de aprovada</span>
        </label>
      </fieldset>

      {errs.length > 0 && editable && (
        <ul className="lit-errors" aria-live="polite">
          {errs.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
      <div className="lit-actions">
        {editable && (
          <button type="button" className="btn btn--primary" onClick={save} disabled={busy || errs.length > 0}>
            {busy ? 'Salvando…' : 'Salvar'}
          </button>
        )}
        {editable && prompt && prompt.status === 'draft' && (
          <button type="button" className="btn btn--ghost" onClick={approve} disabled={busy}>
            Aprovar proposta
          </button>
        )}
        {prompt && prompt.status === 'approved' && !readOnly && !blocked && (
          <button type="button" className="btn btn--primary" onClick={() => setPublishing(true)} disabled={busy}>
            Publicar para turmas
          </button>
        )}
        {prompt && !readOnly && !blocked && (
          <button type="button" className="btn btn--ghost" onClick={copy} disabled={busy}>
            Copiar para mim
          </button>
        )}
        {editable && prompt && (
          <button type="button" className="btn btn--subtle" onClick={archive} disabled={busy}>
            Arquivar
          </button>
        )}
      </div>
      {publishing && (
        <PublishActivityModal
          prompt={prompt}
          onClose={() => setPublishing(false)}
          onPublished={(a) => {
            setPublishing(false)
            setNotice(a.warnings?.length ? `Publicada. Atenção: ${a.warnings.join(' ')}` : 'Publicada para os alunos.')
          }}
        />
      )}
    </div>
  )
}
