/**
 * Letramento (SPEC-023): rótulos e regras puras usados nas telas. Os valores
 * espelham domain/literacy no backend (séries EF1..EM3, etapas e gêneros).
 */

export const STAGES = [
  { value: 'ef_iniciais', label: 'Ensino Fundamental · Anos Iniciais' },
  { value: 'ef_finais', label: 'Ensino Fundamental · Anos Finais' },
  { value: 'em', label: 'Ensino Médio' },
]

export const GRADES = ['EF1', 'EF2', 'EF3', 'EF4', 'EF5', 'EF6', 'EF7', 'EF8', 'EF9', 'EM1', 'EM2', 'EM3']

/** "EF5" → "5º ano"; "EM2" → "2º ano EM". */
export function gradeLabel(g) {
  if (!GRADES.includes(g)) return g || ''
  const n = g.slice(2)
  return g.startsWith('EM') ? `${n}º ano EM` : `${n}º ano`
}

/** Etapa da série. */
export function gradeStage(g) {
  if (!GRADES.includes(g)) return ''
  if (g.startsWith('EM')) return 'em'
  return Number(g.slice(2)) >= 6 ? 'ef_finais' : 'ef_iniciais'
}

export const stageLabel = (s) => STAGES.find((x) => x.value === s)?.label ?? s

export const GENRE_LABELS = {
  narrativa: 'Narrativa',
  relato: 'Relato',
  descricao: 'Descrição',
  carta: 'Bilhete ou carta',
  reconto: 'Reconto',
  noticia: 'Notícia',
  texto_opiniao: 'Texto de opinião',
  artigo_opiniao: 'Artigo de opinião',
  resumo: 'Resumo',
  dissertativo_argumentativo: 'Dissertativo-argumentativo',
}

const INITIAL = ['narrativa', 'relato', 'descricao', 'carta', 'reconto']
const GENRES_BY_STAGE = {
  ef_iniciais: INITIAL,
  ef_finais: [...INITIAL, 'noticia', 'texto_opiniao', 'artigo_opiniao', 'resumo'],
  em: [...INITIAL, 'noticia', 'texto_opiniao', 'artigo_opiniao', 'resumo', 'dissertativo_argumentativo'],
}

/** Gêneros aceitos na etapa (mesma lista fechada do backend, PP-02). */
export const genresFor = (stage) => GENRES_BY_STAGE[stage] ?? []
export const genreLabel = (g) => GENRE_LABELS[g] ?? g

export const MASTERY_LABELS = {
  inicial: 'Inicial',
  em_desenvolvimento: 'Em desenvolvimento',
  adequado: 'Adequado',
  avancado: 'Avançado',
}

/** "1º ao 5º ano" a partir da lista de séries da rubrica; vazia = a etapa toda. */
export function gradesSummary(grades, stage) {
  if (!grades?.length) return stageLabel(stage)
  const sorted = [...grades].sort((a, b) => GRADES.indexOf(a) - GRADES.indexOf(b))
  if (sorted.length === 1) return gradeLabel(sorted[0])
  return `${gradeLabel(sorted[0]).replace(/ ano( EM)?$/, '')} ao ${gradeLabel(sorted[sorted.length - 1])}`
}

/** Critério novo com os quatro níveis padrão (PRD §8.2), para o editor de rubrica. */
export function blankCriterion(n) {
  return {
    key: `criterio_${n}`,
    name: '',
    description: '',
    weight: 1,
    levels: Object.entries(MASTERY_LABELS).map(([code, label], i) => ({ code, label, descriptor: '', points: i })),
  }
}

/** Erros do editor de rubrica antes de enviar (o backend valida de novo). */
export function rubricErrors(r) {
  const errs = []
  if (!r.name?.trim()) errs.push('Dê um nome à rubrica.')
  if (!r.criteria?.length) errs.push('A rubrica precisa de ao menos um critério.')
  r.criteria?.forEach((c, i) => {
    if (!c.name?.trim()) errs.push(`O critério ${i + 1} está sem nome.`)
    if (!(Number(c.weight) > 0)) errs.push(`O peso do critério ${i + 1} precisa ser maior que zero.`)
  })
  return errs
}

/** Formulário vazio do editor de proposta. */
export function emptyPromptForm() {
  return {
    title: '', theme: '', description: '', grade: 'EF5', genre: 'narrativa', goal: '', instructions: '',
    min_words: '', max_words: '', skill_codes: [], suggested_skill_codes: [], rubric_id: '', motivating_texts: [], shared: false,
  }
}

/** Proposta da API → formulário (números viram texto para os inputs). */
export function promptToForm(p) {
  return {
    ...emptyPromptForm(),
    ...p,
    min_words: p.min_words ? String(p.min_words) : '',
    max_words: p.max_words ? String(p.max_words) : '',
  }
}

/** Formulário → corpo do POST/PUT. Códigos BNCC em maiúsculas, sem repetição. */
export function promptPayload(form) {
  const codes = [...new Set((form.skill_codes ?? []).map((c) => c.trim().toUpperCase()).filter(Boolean))]
  return {
    title: form.title.trim(), theme: form.theme.trim(), description: form.description.trim(), grade: form.grade, genre: form.genre,
    goal: form.goal.trim(), instructions: form.instructions.trim(), min_words: Number(form.min_words) || 0,
    max_words: Number(form.max_words) || 0, skill_codes: codes, suggested_skill_codes: form.suggested_skill_codes ?? [],
    rubric_id: form.rubric_id, motivating_texts: (form.motivating_texts ?? []).filter((t) => t.body?.trim()), shared: Boolean(form.shared),
  }
}

/** Erros do editor antes de salvar (o backend valida de novo). */
export function promptFormErrors(form) {
  const errs = []
  if (!form.title.trim()) errs.push('Dê um título à proposta.')
  if (!genresFor(gradeStage(form.grade)).includes(form.genre)) errs.push('Esse gênero não vale para a série escolhida.')
  const min = Number(form.min_words) || 0
  const max = Number(form.max_words) || 0
  if (max && min > max) errs.push('O mínimo de palavras passa do máximo.')
  return errs
}

/** Aceita (move para as escolhidas) ou recusa uma habilidade sugerida pela IA (PP-23). */
export function resolveSuggestion(form, code, accept) {
  const suggested = (form.suggested_skill_codes ?? []).filter((c) => c !== code)
  const chosen = accept && !form.skill_codes.includes(code) ? [...form.skill_codes, code] : form.skill_codes
  return { ...form, suggested_skill_codes: suggested, skill_codes: chosen }
}

/** "2026-12-10T18:30" (input datetime-local, hora local) → ISO com fuso, ou null. */
export function localInputToISO(value) {
  if (!value) return null
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? null : d.toISOString()
}

/** Corpo do POST de atividade a partir do formulário de publicação. */
export function activityPayload(form, promptId) {
  return {
    prompt_id: promptId,
    class_ids: form.class_ids,
    modes: form.modes,
    due_at: localInputToISO(form.due_at),
    allow_late: Boolean(form.allow_late),
    max_rewrites: Number(form.max_rewrites) || 0,
    time_limit_minutes: Number(form.time_limit_minutes) || 0,
    publish: true,
  }
}

/** Erros do formulário de publicação. */
export function activityFormErrors(form, now = new Date()) {
  const errs = []
  if (!form.class_ids?.length) errs.push('Escolha ao menos uma turma.')
  if (!form.modes?.length) errs.push('Escolha ao menos uma forma de entrega.')
  const due = localInputToISO(form.due_at)
  if (due && new Date(due) <= now) errs.push('O prazo precisa ser no futuro.')
  return errs
}

/** Prazo legível: "até 12/12, 18:00" ou "sem prazo". */
export function dueLabel(iso) {
  if (!iso) return 'sem prazo'
  const d = new Date(iso)
  return `até ${d.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })}, ${d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}`
}

export const ACTIVITY_STATUS_LABEL = { draft: 'Rascunho', published: 'Aberta', closed: 'Encerrada' }

/** Palavras, como o backend conta (letras, números, hífen e apóstrofo). */
export function wordCount(text) {
  return (String(text ?? '').match(/[\p{L}\p{N}'-]+/gu) ?? []).length
}

/** Mínimo de palavras para enviar (backend: MinSubmitWords). */
export const MIN_SUBMIT_WORDS = 20

/**
 * Diferença palavra a palavra entre duas versões (RE-04), por LCS.
 * Devolve [{ type: 'same'|'add'|'del', text }], juntando palavras vizinhas
 * do mesmo tipo. Textos longos (mais de 4000 palavras somadas) caem num
 * resumo sem alinhamento, para não travar a tela.
 */
export function wordDiff(before, after) {
  const a = String(before ?? '').split(/(\s+)/).filter((t) => t !== '')
  const b = String(after ?? '').split(/(\s+)/).filter((t) => t !== '')
  if (a.length + b.length > 8000) return [{ type: 'del', text: before }, { type: 'add', text: after }]
  const n = a.length
  const m = b.length
  const dp = Array.from({ length: n + 1 }, () => new Uint16Array(m + 1))
  for (let i = n - 1; i >= 0; i--)
    for (let j = m - 1; j >= 0; j--) dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1])
  const out = []
  const push = (type, text) => {
    const last = out[out.length - 1]
    if (last && last.type === type) last.text += text
    else out.push({ type, text })
  }
  let i = 0
  let j = 0
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      push('same', a[i])
      i++
      j++
    } else if (dp[i + 1][j] >= dp[i][j + 1]) push('del', a[i++])
    else push('add', b[j++])
  }
  while (i < n) push('del', a[i++])
  while (j < m) push('add', b[j++])
  return out
}

function normalizeForMatch(s) {
  return s
    .replace(/[“”«»]/g, '"')
    .replace(/[‘’]/g, "'")
    .toLowerCase()
}

/**
 * Marca no texto os trechos citados como evidência. Devolve partes
 * [{ text, marks: [índices das evidências] }] na ordem do texto. A busca
 * ignora caixa e aspas tipográficas; espaços precisam bater.
 */
export function highlightEvidence(text, quotes) {
  const src = String(text ?? '')
  const norm = normalizeForMatch(src)
  const ranges = []
  quotes.forEach((q, idx) => {
    const full = normalizeForMatch(String(q ?? '').trim())
    const trimmed = full.replace(/^["'.]+|["'.]+$/g, '')
    for (const needle of [full, trimmed]) {
      const at = needle ? norm.indexOf(needle) : -1
      if (at >= 0) {
        ranges.push({ start: at, end: at + needle.length, idx })
        break
      }
    }
  })
  const cuts = new Set([0, src.length])
  ranges.forEach((r) => {
    cuts.add(r.start)
    cuts.add(r.end)
  })
  const points = [...cuts].sort((x, y) => x - y)
  const parts = []
  for (let k = 0; k < points.length - 1; k++) {
    const s = points[k]
    const e = points[k + 1]
    if (s === e) continue
    const marks = ranges.filter((r) => r.start <= s && r.end >= e).map((r) => r.idx)
    parts.push({ text: src.slice(s, e), marks })
  }
  return parts
}

export const SUBMISSION_STATUS_LABEL = {
  draft: 'Rascunho',
  submitted: 'Enviada',
  processing: 'Lendo o manuscrito',
  awaiting_validation: 'Confira a transcrição',
  evaluating: 'Em correção',
  completed: 'Corrigida',
  failed: 'Falha na correção',
}

/** Séries da trilha ENEM (9º ao 3º EM). */
export const ENEM_GRADES = ['EF9', 'EM1', 'EM2', 'EM3']
export const ENEM_RUBRIC_ID = 'rub_didax_enem'
export const ENEM_DISCLAIMER = 'Pontuação estimada pelo DIDAX. Não é a nota oficial do Inep e não prevê a nota no ENEM.'
export const ENEM_MODE_LABEL = { formativo: 'Formativa (9º ano)', desenvolvimento: 'Desenvolvimento', simulado: 'Simulado ENEM' }

/** "00:59:30" do tempo que falta; "00:00:00" quando acabou. */
export function remainingLabel(deadlineMs, nowMs) {
  const left = Math.max(0, Math.floor((deadlineMs - nowMs) / 1000))
  const h = String(Math.floor(left / 3600)).padStart(2, '0')
  const m = String(Math.floor((left % 3600) / 60)).padStart(2, '0')
  const s = String(left % 60).padStart(2, '0')
  return `${h}:${m}:${s}`
}

/** Fim do tempo de prova (ms) ou null se a atividade não tem tempo. */
export function simuladoDeadline(activity, submission) {
  if (!activity?.time_limit_minutes || !submission?.started_at) return null
  return new Date(submission.started_at).getTime() + activity.time_limit_minutes * 60000
}

export const READING_PART_LABEL = { texto: 'Texto', palavras: 'Lista de palavras', pseudopalavras: 'Lista de pseudopalavras' }
export const READING_KIND_LABEL = { leitura: 'Leitura de texto', teste_fluencia: 'Teste de fluência (2º ano)' }
export const PROFILE_OPTIONS = [
  ['pre_leitor_1', 'Pré-leitor 1 · não lê'],
  ['pre_leitor_2', 'Pré-leitor 2 · nomeia letras'],
  ['pre_leitor_3', 'Pré-leitor 3 · lê silabando'],
  ['pre_leitor_4', 'Pré-leitor 4 · lê até 10 palavras'],
  ['leitor_iniciante', 'Leitor iniciante'],
  ['leitor_fluente', 'Leitor fluente'],
]
export const PROSODY_LABEL = { boa: 'Boa', media: 'Média', baixa: 'Baixa', indefinida: '—' }

/** Menor confiança entre as partes da leitura; null sem análise automática. */
export function lowestConfidence(parts) {
  const scores = parts.map((p) => p.confidence?.score).filter((s) => s != null)
  return scores.length ? Math.min(...scores) : null
}

/** Tempo máximo de gravação da parte: 60 s no teste de fluência, 90 s na leitura. */
export const recordingLimit = (kind) => (kind === 'teste_fluencia' ? 60 : 90)

/** "93%" a partir de 0,93; "—" sem valor. */
export const percent = (v) => (v == null ? '—' : `${Math.round(v * 100)}%`)

/** Separa as palavras de uma lista digitada (vírgula, espaço ou quebra de linha). */
export const splitList = (text) =>
  String(text ?? '')
    .split(/[\s,;]+/)
    .map((w) => w.trim())
    .filter(Boolean)

// ---------------------------------------------- evolução (SPEC-023 Fase 4) ----

export const INTERVENTION_STATUS_LABEL = {
  planejada: 'Planejada',
  em_andamento: 'Em andamento',
  concluida: 'Concluída',
  cancelada: 'Cancelada',
}

/** Situações para onde a intervenção pode ir; encerrada não muda mais. */
export function nextStatuses(status) {
  if (status === 'concluida' || status === 'cancelada') return []
  return ['planejada', 'em_andamento', 'concluida', 'cancelada'].filter((s) => s !== status)
}

/** Chave estável da recomendação, para lembrar as recusadas na sessão. */
export const recommendationKey = (r) => `${r.competency}|${r.skill}`

/**
 * Recomendações ainda abertas: não recusadas e sem intervenção (não cancelada)
 * na mesma competência. Compara pela competência porque o professor pode ter
 * editado a habilidade ao aceitar.
 */
export function openRecommendations(recs = [], interventions = [], dismissed = new Set()) {
  const live = interventions.filter((i) => i.status !== 'cancelada').map((i) => i.recommendation)
  const takenComp = new Set(live.filter((r) => r.competency).map((r) => r.competency))
  const takenKey = new Set(live.map(recommendationKey))
  return recs.filter((r) => {
    const taken = r.competency ? takenComp.has(r.competency) : takenKey.has(recommendationKey(r))
    return !taken && !dismissed.has(recommendationKey(r))
  })
}

/** Valida a recomendação editada antes de virar intervenção. */
export function interventionErrors(rec) {
  const errors = {}
  if (!rec.skill?.trim()) errors.skill = 'Informe a habilidade.'
  if (!rec.activity?.trim()) errors.activity = 'Informe a atividade.'
  return errors
}

/** Largura (0–100) da barra de uma posição média 0..1. */
export const rankWidth = (rank) => Math.max(4, Math.round((rank ?? 0) * 100))

/** "2026-11" → "nov/2026". */
export function monthLabel(ym) {
  const [y, m] = String(ym).split('-').map(Number)
  if (!y || !m) return ym
  return `${new Date(y, m - 1, 1).toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '')}/${y}`
}

/**
 * Turma da intervenção: a pedida, senão a primeira do professor que tem o
 * aluno. Devolve null se nenhuma turma tem o aluno.
 */
export function interventionClass(classes = [], studentId, classId) {
  if (classId) return classes.find((c) => c.id === classId) ?? null
  return classes.find((c) => (c.students ?? []).some((s) => s.id === studentId)) ?? null
}

/** "Ana", "Ana e Beto", "Ana, Beto e mais 2". */
export function studentsLabel(names = []) {
  const list = names.filter(Boolean)
  if (list.length <= 1) return list[0] ?? ''
  if (list.length === 2) return `${list[0]} e ${list[1]}`
  return `${list[0]}, ${list[1]} e mais ${list.length - 2}`
}

/**
 * Ações da intervenção do Letramento pela situação: a principal primeiro.
 * Encerrada (concluída ou cancelada) não muda mais.
 */
export function interventionActions(status) {
  if (status === 'planejada') return [{ status: 'em_andamento', label: 'Marcar em andamento' }, { status: 'concluida', label: 'Concluir para todos' }, { status: 'cancelada', label: 'Cancelar intervenção', danger: true }]
  if (status === 'em_andamento') return [{ status: 'concluida', label: 'Concluir para todos' }, { status: 'cancelada', label: 'Cancelar intervenção', danger: true }]
  return []
}

/** Intervenção de leitura aplica avaliação de leitura; as outras, redação (ENEM nas competências c1..c5). */
export function interventionApplyKind(competency = '') {
  if (competency.startsWith('leitura')) return 'leitura'
  return /^c[1-5]$/.test(competency) ? 'enem' : 'redacao'
}

/** Quem a intervenção propõe concluir: avançou e ainda está em acompanhamento (D-23). */
export const toConclude = (progress = []) => progress.filter((p) => p.outcome === 'avancou' && !p.concluded)

/** Situação de um aluno na intervenção, para a tela. */
export function progressLabel(p) {
  if (p.concluded) return { text: 'Concluída', tone: 'ok' }
  if (p.outcome === 'avancou') return { text: 'Avançou', tone: 'ok' }
  if (p.outcome === 'nao_avancou') return { text: 'Ainda não avançou', tone: 'warn' }
  return { text: 'Aguardando a correção', tone: 'neutral' }
}

/**
 * Intervenções que uma atividade nova pode vincular (D-23): abertas, de uma das
 * turmas escolhidas e do mesmo tipo (redação, simulado ENEM ou leitura).
 */
export function linkableInterventions(items = [], classIds = [], kind = 'redacao') {
  return items.filter(
    (i) => i.status !== 'concluida' && i.status !== 'cancelada' && classIds.includes(i.class_id) && interventionApplyKind(i.recommendation?.competency) === kind,
  )
}
