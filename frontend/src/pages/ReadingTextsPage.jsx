import { useId, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import { useConfirm } from '../components/Confirm.jsx'
import '../components/literacy/Literacy.css'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip, Field, Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLiteracyManage } from '../hooks/useLiteracyManage.js'
import { useRole } from '../hooks/useRole.jsx'
import { genreLabel, gradeLabel } from '../lib/literacy.js'
import { DIFFICULTY_LABEL, READING_GRADES, countWords, emptyText, genreOptions, hasComparablePair, textProblem, textToForm } from '../lib/readingTexts.js'
import './ModulePages.css'

/**
 * Biblioteca de textos da Fluência Leitora (PRD §5.2): os do DIDAX e os da
 * escola. A dificuldade decide quais leituras o relatório compara.
 */
export default function ReadingTextsPage() {
  const { href } = useRole()
  const { canManage } = useLiteracyManage()
  const [params, setParams] = useSearchParams()
  const [open, setOpen] = useState(null) // texto aberto, ou {} para um novo
  const [notice, setNotice] = useState('')
  const filter = { grade: params.get('serie') ?? '', q: params.get('busca') ?? '', archived: params.get('arquivados') === 'sim' ? 'true' : '' }
  const difficulty = params.get('dificuldade') ?? ''
  const { data, error, loading, reload } = useAsync((signal) => api.listReadingTexts(filter, signal), { deps: [filter.grade, filter.q, filter.archived] })
  useDocumentTitle('Textos de leitura')
  const set = (key, value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }
  const all = data?.items ?? []
  const items = all.filter((t) => !difficulty || t.difficulty === difficulty)
  const done = (message) => {
    setOpen(null)
    setNotice(message)
    reload()
  }
  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={href('/letramento/leitura')}>← Fluência Leitora</Link>
      </p>
      <header className="page-head">
        <div>
          <h2 className="lit-section-title">Textos de leitura</h2>
          <p className="page-head__subtitle">Os textos do DIDAX e os da sua escola, para as avaliações de leitura em voz alta.</p>
        </div>
        {canManage && (
          <button type="button" className="btn btn--primary" onClick={() => setOpen({})}>
            Novo texto
          </button>
        )}
      </header>
      {notice && (
        <Banner tone="success" onClose={() => setNotice('')} autoCloseMs={5000}>
          {notice}
        </Banner>
      )}
      <div className="lit-toolbar">
        <label className="field lit-toolbar__search">
          <span className="field__label">Buscar</span>
          <input className="input" type="search" value={filter.q} onChange={(e) => set('busca', e.target.value)} placeholder="Título ou trecho" />
        </label>
        <Select label="Série" value={filter.grade} onChange={(v) => set('serie', v)} empty="Todas" options={READING_GRADES.map((g) => [g, gradeLabel(g)])} />
        <Select label="Dificuldade" value={difficulty} onChange={(v) => set('dificuldade', v)} empty="Todas" options={Object.entries(DIFFICULTY_LABEL)} />
        <Select label="Situação" value={filter.archived ? 'sim' : ''} onChange={(v) => set('arquivados', v)} empty="Ativos" options={[['sim', 'Arquivados']]} />
      </div>
      {filter.grade && !filter.archived && !filter.q && data && !loading && !hasComparablePair(all) && (
        <p className="lit-muted">
          O {gradeLabel(filter.grade)} ainda não tem dois textos da mesma dificuldade. Sem isso, o relatório só compara início e fim quando o aluno relê o mesmo texto.
        </p>
      )}
      {error ? (
        <PanelError error={error} onRetry={reload} />
      ) : loading && !data ? (
        <PanelLoading rows={3} label="Carregando textos…" />
      ) : !items.length ? (
        <PanelEmpty message={filter.archived ? 'Nenhum texto arquivado.' : filter.q || filter.grade || difficulty ? 'Nenhum texto com esses filtros.' : 'Nenhum texto por enquanto.'} />
      ) : (
        <ul className="lit-rubrics__list">
          {items.map((t) => (
            <li key={t.id}>
              <button type="button" className="lit-card" onClick={() => setOpen(t)}>
                <span className="lit-card__title">{t.title}</span>
                <span className="lit-card__meta">
                  {gradeLabel(t.grade)} · {t.word_count} palavras
                </span>
                <span className="lit-card__chips">
                  <Chip tone="neutral">{DIFFICULTY_LABEL[t.difficulty] ?? 'Sem dificuldade'}</Chip>
                  <Chip tone={t.global ? 'violet' : 'teal'}>{t.global ? 'DIDAX' : 'Da escola'}</Chip>
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
      {open && <TextModal key={open.id ?? 'novo'} text={open.id ? open : null} grade={filter.grade} canManage={canManage} onClose={() => setOpen(null)} onDone={done} />}
    </div>
  )
}

function Select({ label, value, onChange, options, empty, hint }) {
  const id = useId()
  return (
    <Field label={label} hint={hint} htmlFor={id}>
      <select id={id} className="select" value={value} onChange={(e) => onChange(e.target.value)}>
        {empty && <option value="">{empty}</option>}
        {options.map(([v, l]) => (
          <option key={v} value={v}>
            {l}
          </option>
        ))}
      </select>
    </Field>
  )
}

function TextModal({ text, grade, canManage, onClose, onDone }) {
  const confirm = useConfirm()
  const id = useId()
  const [form, setForm] = useState(() => (text ? textToForm(text) : emptyText(grade || undefined)))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const mine = canManage && (!text || text.editable)
  const editing = mine && !text?.archived
  const dirty = editing && JSON.stringify(form) !== JSON.stringify(text ? textToForm(text) : emptyText(grade || undefined))
  const set = (patch) => {
    setForm({ ...form, ...patch })
    setError('')
  }
  const field = (key) => ({ className: 'input', value: form[key], maxLength: 200, onChange: (e) => set({ [key]: e.target.value }) })
  const close = async () => {
    if (busy) return
    if (dirty && !(await confirm({ title: 'Descartar as alterações?', message: 'O que você escreveu neste texto será perdido.', confirmLabel: 'Descartar', tone: 'danger' }))) return
    onClose()
  }
  const run = async (action, message) => {
    setBusy(true)
    setError('')
    try {
      await action()
      onDone(message)
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }
  const save = () => {
    const problem = textProblem(form, { isNew: !text })
    if (problem) return setError(problem)
    return text ? run(() => api.updateReadingText(text.id, form), 'Alterações salvas.') : run(() => api.createReadingText(form), 'Texto cadastrado.')
  }
  const archive = async () => {
    const yes = await confirm({ title: 'Arquivar este texto?', message: 'Ele sai da lista de novas avaliações. As já publicadas e os resultados continuam. Dá para reativar depois.', confirmLabel: 'Arquivar' })
    if (yes) run(() => api.archiveReadingText(text.id), 'Texto arquivado.')
  }
  const words = countWords(form.content)
  return (
    <Modal
      title={!text ? 'Novo texto' : editing ? 'Editar texto' : text.title}
      onClose={close}
      wide
      footer={
        <>
          {text && editing && (
            <button type="button" className="btn btn--ghost" onClick={archive} disabled={busy}>
              Arquivar
            </button>
          )}
          <button type="button" className="btn btn--ghost" onClick={close} disabled={busy}>
            {editing ? 'Cancelar' : 'Fechar'}
          </button>
          {editing && (
            <button type="button" className="btn btn--primary" onClick={save} disabled={busy || (text && !dirty)}>
              {busy ? 'Salvando…' : 'Salvar'}
            </button>
          )}
          {mine && text?.archived && (
            <button type="button" className="btn btn--primary" onClick={() => run(() => api.restoreReadingText(text.id), 'Texto reativado.')} disabled={busy}>
              Reativar
            </button>
          )}
        </>
      }
    >
      <div className="lit-modal-form">
        {error && <Banner tone="error">{error}</Banner>}
        {!editing ? (
          <>
            <p className="lit-muted">
              {[gradeLabel(text.grade), DIFFICULTY_LABEL[text.difficulty] ?? 'Sem dificuldade informada', text.genre && genreLabel(text.genre), `${text.word_count} palavras`].filter(Boolean).join(' · ')}
            </p>
            <p className="lit-text">{text.content}</p>
            {(text.author || text.source) && <p className="lit-muted">{[text.author, text.source].filter(Boolean).join(' · ')}</p>}
          </>
        ) : (
          <>
            <label className="field">
              <span className="field__label">Título</span>
              <input {...field('title')} />
            </label>
            <div className="lit-crit__row">
              <div className="lit-crit__name">
                <Select label="Série" value={form.grade} onChange={(v) => set({ grade: v })} options={[...new Set([...READING_GRADES, form.grade])].map((g) => [g, gradeLabel(g)])} />
              </div>
              <div className="lit-crit__name">
                <Select label="Dificuldade" value={form.difficulty} onChange={(v) => set({ difficulty: v })} empty={text ? 'Não informada' : 'Escolha'} options={Object.entries(DIFFICULTY_LABEL)} hint="Em relação aos outros textos da mesma série. O relatório só compara leituras de mesma dificuldade." />
              </div>
            </div>
            {text?.used ? (
              <div className="field">
                <span className="field__label">Texto</span>
                <p className="lit-text">{form.content}</p>
                <span className="field__hint">Já usado numa avaliação: o conteúdo não pode mudar. Para corrigir, cadastre um texto novo e arquive este. As outras mudanças valem só para as próximas avaliações.</span>
              </div>
            ) : (
              <Field label="Texto" htmlFor={`${id}-texto`} hint={`${words} ${words === 1 ? 'palavra' : 'palavras'}. A gravação vai até 90 segundos; o aluno não precisa chegar ao fim.`}>
                <textarea id={`${id}-texto`} className="textarea" rows={8} value={form.content} onChange={(e) => set({ content: e.target.value })} />
              </Field>
            )}
            <Select label="Gênero (opcional)" value={form.genre} onChange={(v) => set({ genre: v })} empty="Não informado" options={genreOptions(form).map((g) => [g, genreLabel(g)])} />
            <div className="lit-crit__row">
              <label className="field lit-crit__name">
                <span className="field__label">Autor (opcional)</span>
                <input {...field('author')} />
              </label>
              <div className="lit-crit__name">
                <Field label="Fonte (opcional)" htmlFor={`${id}-fonte`} hint="Livro ou site. Confira se a escola pode usar o texto.">
                  <input id={`${id}-fonte`} {...field('source')} />
                </Field>
              </div>
            </div>
          </>
        )}
      </div>
    </Modal>
  )
}
