// Redação ENEM (SPEC-023 Fase 2, PRD §7): regras de tela, sem DOM.
import { ENEM_RUBRIC_ID } from './literacy.js'

/** As cinco competências oficiais, na ordem da matriz (PRD §7.3). */
export const ENEM_COMPETENCIES = [
  { key: 'c1', short: 'C1', name: 'Norma padrão' },
  { key: 'c2', short: 'C2', name: 'Tema e repertório' },
  { key: 'c3', short: 'C3', name: 'Argumentação' },
  { key: 'c4', short: 'C4', name: 'Coesão' },
  { key: 'c5', short: 'C5', name: 'Proposta de intervenção' },
]

/** Rótulo curto do modo, para quando a série já aparece ao lado. */
export const ENEM_MODE_SHORT = { formativo: 'Formativa', desenvolvimento: 'Desenvolvimento', simulado: 'Simulado' }

export const DIFFICULTY_LABEL = { facil: 'Fácil', media: 'Média', dificil: 'Difícil' }

export function competencyLabel(key) {
  const c = ENEM_COMPETENCIES.find((x) => x.key === key)
  return c ? `${c.short} · ${c.name}` : String(key ?? '').toUpperCase()
}

/** Atividade corrigida pela matriz ENEM (a proposta ou a atividade trazem a rubrica). */
export function isEnemActivity(a) {
  return a?.rubric_id === ENEM_RUBRIC_ID || a?.prompt?.rubric_id === ENEM_RUBRIC_ID
}

/** Simulado = redação com tempo de prova (PRD §7.6); sem tempo, é redação de treino. */
export function enemActivityKind(a) {
  const min = Number(a?.time_limit_minutes) || 0
  return min > 0 ? { kind: 'simulado', label: `Simulado · ${min} min` } : { kind: 'redacao', label: 'Redação sem tempo' }
}

/** Redações ENEM abertas para o aluno, a de prazo mais próximo primeiro (sem prazo no fim). */
export function openEnemActivities(items = []) {
  const due = (a) => (a.due_at ? new Date(a.due_at).getTime() : Infinity)
  return items.filter((a) => isEnemActivity(a) && a.status === 'published').sort((x, y) => due(x) - due(y))
}

/** Modo de avaliação por série (PRD §7.5), igual ao servidor (EnemModeFor). */
export function enemModeFor(grade) {
  return { EF9: 'formativo', EM1: 'desenvolvimento', EM2: 'desenvolvimento', EM3: 'simulado' }[grade] ?? ''
}

/** Séries de um tema: "9º ano ao 3º ano EM" quando vale para a trilha toda. */
export function gradesRange(grades = [], label = (g) => g) {
  const all = ['EF9', 'EM1', 'EM2', 'EM3']
  if (all.every((g) => grades.includes(g))) return 'Do 9º ano ao 3º ano EM'
  return all.filter((g) => grades.includes(g)).map(label).join(', ')
}

/** Turmas da trilha (9º ano ao 3º EM): o servidor manda `enem_mode` vazio nas outras. */
export function enemClasses(items = []) {
  return items.filter((c) => Boolean(c.enem_mode))
}

/** Valor de uma competência: pontos quando há; senão o número do "Nível N" (9º ano). */
export function competencyValue(point, key) {
  if (!point) return null
  if (point.competency && point.competency[key] != null) return point.competency[key]
  const m = /(\d+)/.exec(point.levels?.[key] ?? '')
  return m ? Number(m[1]) : null
}

/** Diferença entre duas leituras; null quando falta uma delas (RN-014: sem avaliação não é zero). */
export function delta(current, previous) {
  if (current == null || previous == null) return null
  return current - previous
}

export function deltaText(d) {
  if (d == null) return ''
  if (d === 0) return 'igual'
  return d > 0 ? `+${d}` : `−${Math.abs(d)}`
}

export function deltaTone(d) {
  if (d == null || d === 0) return ''
  return d > 0 ? 'up' : 'down'
}

/** Faixa de cor de uma média 0–200 por competência (mesmas cores dos níveis de domínio). */
export function enemBand(v) {
  if (v == null) return ''
  if (v < 60) return 'inicial'
  if (v < 100) return 'em_desenvolvimento'
  if (v < 180) return 'adequado'
  return 'avancado'
}

/** Competências de média mais baixa (empates entram todas); vazio se todas iguais. */
export function weakestKeys(avg = {}) {
  const vals = ENEM_COMPETENCIES.filter((c) => avg[c.key] != null).map((c) => [c.key, avg[c.key]])
  if (!vals.length) return []
  const min = Math.min(...vals.map((v) => v[1]))
  const max = Math.max(...vals.map((v) => v[1]))
  if (min === max) return []
  return vals.filter((v) => v[1] === min).map((v) => v[0])
}

/** "C3 e C5", "C1, C2 e C4". */
export function keysText(keys = []) {
  const s = keys.map((k) => String(k).toUpperCase())
  return s.length < 2 ? (s[0] ?? '') : `${s.slice(0, -1).join(', ')} e ${s.at(-1)}`
}

/** Erros do formulário de tema da escola. */
export function topicErrors(form) {
  const errors = {}
  if (!form.theme?.trim()) errors.theme = 'Informe o tema.'
  if (!form.grades?.length) errors.grades = 'Escolha ao menos uma série.'
  const hasText = form.text?.trim() || (form.texts ?? []).some((t) => t.body?.trim())
  if (hasText && !form.source?.trim()) errors.source = 'Informe a fonte do texto motivador.'
  return errors
}

/** Formulário do tema da escola, vazio ou preenchido pelo rascunho da IA (grades: as pedidas). */
export function topicForm(draft = null, grades = []) {
  const texts = (draft?.motivating_texts ?? []).map((t, i) => ({ title: t.title || `Texto ${i + 1}`, body: t.body ?? '' }))
  return {
    theme: draft?.theme ?? '',
    context: draft?.context ?? '',
    area: draft?.area ?? '',
    grades: draft?.grades?.length ? [...draft.grades] : [...grades],
    difficulty: draft?.difficulty ?? '',
    texts: texts.length ? texts : [{ title: 'Texto 1', body: '' }],
    source: draft?.source ?? '',
  }
}

/** Corpo do POST do tema: só os textos motivadores com conteúdo, cada um com a fonte do tema. */
export function topicBody(form) {
  const source = form.source.trim()
  return {
    theme: form.theme,
    context: form.context,
    area: form.area,
    grades: form.grades,
    difficulty: form.difficulty,
    source,
    motivating_texts: form.texts
      .filter((t) => t.body.trim())
      .map((t, i) => ({ title: t.title.trim() || `Texto ${i + 1}`, body: t.body.trim(), source })),
  }
}

const IN_REVIEW = ['submitted', 'processing', 'awaiting_validation', 'evaluating', 'completed']

/**
 * O que o aluno tem de redação ENEM, a partir das atividades abertas, das redações
 * dele e das correções já publicadas (`publishedActivityIds`). Cada item diz a
 * situação e o rótulo do botão. As que pedem ação vêm primeiro, pelo prazo.
 *   nova · em_andamento · reescrita · tempo_esgotado · aguardando · falhou
 */
export function enemTasks(activities = [], submissions = [], publishedActivityIds = [], now = new Date()) {
  const subOf = new Map(submissions.map((s) => [s.activity_id, s]))
  const published = new Set(publishedActivityIds)
  const out = []
  for (const a of activities) {
    if (!isEnemActivity(a) || published.has(a.id)) continue
    const s = subOf.get(a.id)
    const kind = enemActivityKind(a)
    const limit = Number(a.time_limit_minutes) || 0
    let state
    let action = ''
    let minutesLeft = null
    if (!s) {
      if (a.status !== 'published') continue
      state = 'nova'
      action = kind.kind === 'simulado' ? 'Começar simulado' : 'Escrever redação'
    } else if (s.status === 'draft') {
      if (limit > 0 && s.started_at && !s.rewriting) {
        minutesLeft = Math.max(0, Math.ceil(limit - (now.getTime() - new Date(s.started_at).getTime()) / 60000))
      }
      if (minutesLeft === 0) {
        state = 'tempo_esgotado'
        action = 'Ver redação'
      } else {
        state = s.rewriting ? 'reescrita' : 'em_andamento'
        action = s.rewriting ? 'Continuar reescrita' : 'Continuar'
      }
    } else if (s.status === 'failed') {
      state = 'falhou'
      action = 'Ver redação'
    } else if (IN_REVIEW.includes(s.status)) {
      state = 'aguardando'
    } else continue
    out.push({ activity: a, kind, state, action, minutesLeft })
  }
  const rank = { em_andamento: 0, reescrita: 0, nova: 1, falhou: 2, tempo_esgotado: 3, aguardando: 4 }
  const due = (t) => (t.activity.due_at ? new Date(t.activity.due_at).getTime() : Infinity)
  return out.sort((x, y) => rank[x.state] - rank[y.state] || due(x) - due(y))
}

/** O primeiro item que pede ação do aluno (nova, em andamento, reescrita), ou null. */
export function nextEnemTask(tasks = []) {
  return tasks.find((t) => ['em_andamento', 'reescrita', 'nova'].includes(t.state)) ?? null
}

export const TASK_STATE_LABEL = {
  nova: 'Para fazer',
  em_andamento: 'Em andamento',
  reescrita: 'Reescrita',
  tempo_esgotado: 'Tempo esgotado',
  aguardando: 'Enviada · aguardando correção',
  falhou: 'Problema no envio',
}

/** Largura da barra de uma competência: pontos (0–200) ou nível (0–5, 9º ano). */
export function competencyWidth(value, withScore) {
  if (value == null) return 0
  return Math.max(0, Math.min(100, (value / (withScore ? 200 : 5)) * 100))
}

/**
 * Abas da evolução do aluno: produção textual das aulas, leitura e redação ENEM,
 * separadas. A aba ENEM só aparece na trilha (9º ano ao 3º EM) ou se já houver
 * redação ENEM corrigida.
 */
export function progressTabs({ grade, enemCount = 0 } = {}) {
  const tabs = [
    { id: 'producao', label: 'Produção textual' },
    { id: 'leitura', label: 'Leitura' },
  ]
  if (enemModeFor(grade) || enemCount > 0) tabs.push({ id: 'enem', label: 'Redação ENEM' })
  return tabs
}
