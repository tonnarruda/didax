import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import * as fluency from '../api/fluency.js'
import { IconSparkles } from '../components/icons/Icons.jsx'
import { Banner, Field, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import './FluencyPages.css'
import './ModulePages.css'

const emptyThresholds = {
  pre_reader_accuracy: 70,
  beginner_accuracy_max: 89,
  developing_accuracy_max: 94,
  fluent_accuracy: 95,
  min_complete_sentences: 2,
  critical_omission_rate: 0.3,
  high_syllabification: 0.25,
  low_confidence: 0.6,
  pcpm_goal_by_grade: { 1: 20, 2: 40, 3: 60, 4: 80, 5: 100 },
  min_snr_db: 15,
  error_rules_by_grade: {
    1: { count_repetition: false, count_syllabification: false },
    2: { count_repetition: false, count_syllabification: false },
    3: { count_repetition: false, count_syllabification: false },
    4: { count_repetition: false, count_syllabification: false },
    5: { count_repetition: false, count_syllabification: false },
  },
}

export default function FluencyCuratePage() {
  const { href } = useRole()
  const { user } = useAuth()
  const canCurate = user?.role === 'administrador' || user?.role === 'diretor'
  const canGenerate = user?.role === 'administrador'
  const texts = useAsync((signal) => fluency.listTexts(undefined, signal), { immediate: canCurate })
  const thresholds = useAsync((signal) => fluency.getThresholds(signal), { immediate: canCurate })
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [grade, setGrade] = useState('3')
  const [bncc, setBncc] = useState('EF35LP01')
  const [table, setTable] = useState(emptyThresholds)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [editingId, setEditingId] = useState('')
  const [kind, setKind] = useState('text')
  const [generating, setGenerating] = useState(false)

  useEffect(() => {
    if (thresholds.data?.values) {
      const values = thresholds.data.values
      setTable({
        ...emptyThresholds,
        ...values,
        pcpm_goal_by_grade: { ...emptyThresholds.pcpm_goal_by_grade, ...(values.pcpm_goal_by_grade || {}) },
        min_snr_db: values.min_snr_db || emptyThresholds.min_snr_db,
        error_rules_by_grade: { ...emptyThresholds.error_rules_by_grade, ...(values.error_rules_by_grade || {}) },
      })
    }
  }, [thresholds.data])

  async function publish(e) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      const payload = {
        grade: Number(grade),
        title,
        body,
        kind,
        bncc_codes: bncc.split(',').map((s) => s.trim()).filter(Boolean),
      }
      let id = editingId
      if (id) {
        await fluency.reviseText(id, payload)
      } else {
        const created = await fluency.createText(payload)
        id = created.id
      }
      const current = (texts.data?.items || []).find((t) => t.id === id)
      const nextVersion = (current?.version || 0) + 1
      await fluency.publishText(id, `${id}_v${nextVersion}`)
      setTitle('')
      setBody('')
      setEditingId('')
      setKind('text')
      texts.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  async function generate() {
    setGenerating(true)
    setError(null)
    try {
      const draft = await fluency.generateMaterial({ grade: Number(grade), kind })
      setTitle(draft.title || '')
      setBody(kind === 'words' ? ((draft.words || []).join('\n') || draft.body || '') : (draft.body || ''))
      if (draft.bncc_codes?.length) setBncc(draft.bncc_codes.join(', '))
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setGenerating(false)
    }
  }

  function startEdit(text) {
    setEditingId(text.id)
    setGrade(String(text.grade))
    setTitle(text.title || '')
    setBody(text.body || '')
    setBncc((text.bncc_codes || []).join(', '))
    setKind(text.kind === 'words' ? 'words' : 'text')
  }

  async function publishThresholds(e) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await fluency.publishThresholds({
        ...table,
        pre_reader_accuracy: Number(table.pre_reader_accuracy),
        beginner_accuracy_max: Number(table.beginner_accuracy_max),
        developing_accuracy_max: Number(table.developing_accuracy_max),
        fluent_accuracy: Number(table.fluent_accuracy),
        min_complete_sentences: Number(table.min_complete_sentences),
        critical_omission_rate: Number(table.critical_omission_rate),
        high_syllabification: Number(table.high_syllabification),
        low_confidence: Number(table.low_confidence),
        min_snr_db: Number(table.min_snr_db),
        error_rules_by_grade: {
          1: table.error_rules_by_grade[1] || table.error_rules_by_grade['1'] || emptyThresholds.error_rules_by_grade[1],
          2: table.error_rules_by_grade[2] || table.error_rules_by_grade['2'] || emptyThresholds.error_rules_by_grade[2],
          3: table.error_rules_by_grade[3] || table.error_rules_by_grade['3'] || emptyThresholds.error_rules_by_grade[3],
          4: table.error_rules_by_grade[4] || table.error_rules_by_grade['4'] || emptyThresholds.error_rules_by_grade[4],
          5: table.error_rules_by_grade[5] || table.error_rules_by_grade['5'] || emptyThresholds.error_rules_by_grade[5],
        },
        pcpm_goal_by_grade: {
          1: Number(table.pcpm_goal_by_grade[1] ?? table.pcpm_goal_by_grade['1']),
          2: Number(table.pcpm_goal_by_grade[2] ?? table.pcpm_goal_by_grade['2']),
          3: Number(table.pcpm_goal_by_grade[3] ?? table.pcpm_goal_by_grade['3']),
          4: Number(table.pcpm_goal_by_grade[4] ?? table.pcpm_goal_by_grade['4']),
          5: Number(table.pcpm_goal_by_grade[5] ?? table.pcpm_goal_by_grade['5']),
        },
      })
      thresholds.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  function setRule(gradeKey, field, checked) {
    setTable((prev) => {
      const current = prev.error_rules_by_grade[gradeKey] || prev.error_rules_by_grade[String(gradeKey)] || { count_repetition: false, count_syllabification: false }
      return {
        ...prev,
        error_rules_by_grade: {
          ...prev.error_rules_by_grade,
          [gradeKey]: { ...current, [field]: checked },
        },
      }
    })
  }

  function setGoal(gradeKey, value) {
    setTable((prev) => ({
      ...prev,
      pcpm_goal_by_grade: { ...prev.pcpm_goal_by_grade, [gradeKey]: value },
    }))
  }

  if (!canCurate) {
    return (
      <div className="flu-page">
        <Link to={href('/fluencia')}>← Fluência Leitora</Link>
        <h1>Curadoria de textos</h1>
        <Banner tone="danger">Só a curadoria cria, revisa e publica textos oficiais.</Banner>
      </div>
    )
  }

  return (
    <div className="flu-page">
      <Link to={href('/fluencia')}>← Fluência Leitora</Link>
      <h1>Curadoria de textos</h1>
      <p>Textos e listas de palavras versionados, com BNCC. Versão publicada não muda.</p>
      {error && <Banner tone="danger">{error}</Banner>}
      {texts.loading && <Spinner />}
      <ul>
        {(texts.data?.items || []).map((t) => (
          <li key={t.id}>
            {t.status} · {t.kind === 'words' ? 'lista de palavras' : 'texto'} · {t.grade}º ano · {t.word_count} palavras · {t.title ? `${t.title} — ` : ''}{t.body}
            {' '}
            <button className="pe-btn" type="button" onClick={() => startEdit(t)}>Revisar</button>
          </li>
        ))}
      </ul>
      <form onSubmit={publish} className="flu-card">
        {canGenerate && (
          <button className="pe-btn pe-btn--secondary" type="button" onClick={generate} disabled={generating || busy}>
            <IconSparkles />
            {generating ? 'Gerando…' : 'Gerar com IA'}
          </button>
        )}
        <Field label="Tipo">
          <select className="module-select" value={kind} onChange={(e) => setKind(e.target.value)}>
            <option value="text">Texto</option>
            <option value="words">Lista de palavras</option>
          </select>
        </Field>
        <Field label="Ano">
          <select className="module-select" value={grade} onChange={(e) => setGrade(e.target.value)}>
            {[1, 2, 3, 4, 5].map((n) => <option key={n} value={n}>{n}º ano</option>)}
          </select>
        </Field>
        <Field label="BNCC">
          <input className="module-input" value={bncc} onChange={(e) => setBncc(e.target.value)} />
        </Field>
        <Field label="Título">
          <input className="module-input" value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field label={kind === 'words' ? 'Palavras' : 'Texto'}>
          <textarea
            className="module-textarea"
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder={kind === 'words' ? 'Uma palavra por linha, ou separadas por vírgula' : ''}
            required
          />
        </Field>
        <button className="pe-btn pe-btn--primary" type="submit" disabled={busy}>
          {editingId ? 'Publicar nova versão' : kind === 'words' ? 'Publicar lista' : 'Publicar texto'}
        </button>
      </form>

      <h2>Tabela de limiares</h2>
      <p>Versão publicada {thresholds.data?.version || 0}. A classificação usa a tabela vigente da escola.</p>
      {thresholds.loading && <Spinner />}
      <form onSubmit={publishThresholds} className="flu-card">
        <Field label="Pré-leitor abaixo de (%)">
          <input className="module-input" type="number" value={table.pre_reader_accuracy} onChange={(e) => setTable({ ...table, pre_reader_accuracy: e.target.value })} />
        </Field>
        <Field label="Iniciante até (%)">
          <input className="module-input" type="number" value={table.beginner_accuracy_max} onChange={(e) => setTable({ ...table, beginner_accuracy_max: e.target.value })} />
        </Field>
        <Field label="Em desenvolvimento até (%)">
          <input className="module-input" type="number" value={table.developing_accuracy_max} onChange={(e) => setTable({ ...table, developing_accuracy_max: e.target.value })} />
        </Field>
        <Field label="Fluente a partir de (%)">
          <input className="module-input" type="number" value={table.fluent_accuracy} onChange={(e) => setTable({ ...table, fluent_accuracy: e.target.value })} />
        </Field>
        <Field label="Frases completas mínimas">
          <input className="module-input" type="number" value={table.min_complete_sentences} onChange={(e) => setTable({ ...table, min_complete_sentences: e.target.value })} />
        </Field>
        <Field label="Omissão crítica">
          <input className="module-input" type="number" step="0.01" value={table.critical_omission_rate} onChange={(e) => setTable({ ...table, critical_omission_rate: e.target.value })} />
        </Field>
        <Field label="Silabação alta">
          <input className="module-input" type="number" step="0.01" value={table.high_syllabification} onChange={(e) => setTable({ ...table, high_syllabification: e.target.value })} />
        </Field>
        <Field label="Confiança baixa">
          <input className="module-input" type="number" step="0.01" value={table.low_confidence} onChange={(e) => setTable({ ...table, low_confidence: e.target.value })} />
        </Field>
        <Field label="SNR mínimo (dB)">
          <input className="module-input" type="number" step="0.1" value={table.min_snr_db} onChange={(e) => setTable({ ...table, min_snr_db: e.target.value })} />
        </Field>
        {[1, 2, 3, 4, 5].map((n) => {
          const rules = table.error_rules_by_grade[n] || table.error_rules_by_grade[String(n)] || {}
          return (
            <fieldset key={n} className="flu-card">
              <legend>{n}º ano — erros</legend>
              <label>
                <input type="checkbox" checked={!!rules.count_repetition} onChange={(e) => setRule(n, 'count_repetition', e.target.checked)} />
                Contar repetição
              </label>
              <label>
                <input type="checkbox" checked={!!rules.count_syllabification} onChange={(e) => setRule(n, 'count_syllabification', e.target.checked)} />
                Contar silabação
              </label>
            </fieldset>
          )
        })}
        {[1, 2, 3, 4, 5].map((n) => (
          <Field key={n} label={`Meta PCPM ${n}º ano`}>
            <input className="module-input" type="number" value={table.pcpm_goal_by_grade[n] ?? table.pcpm_goal_by_grade[String(n)] ?? ''} onChange={(e) => setGoal(n, e.target.value)} />
          </Field>
        ))}
        <button className="pe-btn pe-btn--primary" type="submit" disabled={busy}>Publicar limiares</button>
      </form>
    </div>
  )
}
