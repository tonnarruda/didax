export const TIER_LABEL = {
  pre_leitor: 'Pré-leitor',
  leitor_iniciante: 'Leitor iniciante',
  leitor_em_desenvolvimento: 'Leitor em desenvolvimento',
  leitor_fluente: 'Leitor fluente',
}

export const STATE_LABEL = {
  created: 'Aguardando leitura',
  audio_validated: 'Áudio recebido',
  processing_ai: 'Analisando',
  pending_teacher_review: 'Para revisar',
  teacher_adjusted: 'Revisada',
  consolidated: 'Consolidada',
  audio_purged: 'Áudio apagado',
  invalid_audio: 'Áudio inválido',
  failed_retryable: 'Falha temporária',
  dead_letter: 'Precisa reprocessar',
}

export function tierLabel(tier) {
  return TIER_LABEL[tier] || 'Sem faixa'
}

export const METRIC_HINT = {
  accuracy: 'Palavras lidas corretamente',
  ppm: 'Palavras lidas por minuto',
  pcpm: 'Palavras corretas por minuto',
}

export const PROSODY_LEGEND = [
  { level: 1, hint: 'Muitas pausas' },
  { level: 2, hint: 'Pausas frequentes' },
  { level: 3, hint: 'Leitura contínua' },
  { level: 4, hint: 'Contínua, com variação de voz' },
]

/** Nome do nível de prosódia indicado na revisão. */
export function prosodyLabel(level) {
  const item = PROSODY_LEGEND.find((entry) => entry.level === Number(level))
  return item ? `Nível ${item.level} · ${item.hint}` : 'Sem nível'
}

export function needsReviewHighlight(token, threshold = 0.7) {
  if (!token) return false
  const flags = token.flags || []
  const limit = Number.isFinite(threshold) ? threshold : 0.7
  return token.confidence < limit
    || ['substitution', 'syllabification', 'omission'].includes(token.status)
    || flags.includes('overlapping_speech')
    || flags.includes('regional_variation')
}

export const READING_TARGET_S = 60
export const READING_CAP_S = 120

export function captureShouldStop(seconds) {
  return seconds >= READING_CAP_S
}

/** Relógio da captura no formato m:ss. */
export function formatCaptureClock(seconds) {
  const total = Math.max(0, Math.floor(Number(seconds) || 0))
  const minutes = Math.floor(total / 60)
  const rest = total % 60
  return `${minutes}:${String(rest).padStart(2, '0')}`
}

/** Orientação da leitura conforme o tempo já gravado. */
export function captureHint(seconds) {
  if (seconds >= READING_CAP_S) return 'O tempo acabou. Vamos enviar a sua leitura.'
  if (seconds >= READING_TARGET_S) return 'Pode terminar a frase. Depois toque em Parar e Enviar.'
  return 'Leia o texto em voz alta. Quando terminar, toque em Parar e Enviar.'
}

/** Segundos que faltam para o minuto de leitura. */
export function remainingCaptureSeconds(seconds) {
  const elapsed = Math.max(0, Math.floor(Number(seconds) || 0))
  return Math.max(0, READING_TARGET_S - elapsed)
}

/** Parágrafos do texto, na ordem em que o aluno lê. */
export function readingParagraphs(raw) {
  return String(raw || '')
    .split(/\n+/)
    .map((part) => part.trim())
    .filter(Boolean)
}

/** Próxima palavra da lista, sem passar da última. */
export function nextWordIndex(index, total) {
  const size = Math.max(0, Math.floor(Number(total) || 0))
  if (size === 0) return 0
  const current = Math.max(0, Math.floor(Number(index) || 0))
  return Math.min(current + 1, size - 1)
}

/** Lista durante a leitura: a palavra que ainda não chegou vem sem o texto. */
export function wordDeck(words = [], index = 0) {
  return words.map((word, position) => {
    if (position < index) return { word, state: 'done' }
    if (position === index) return { word, state: 'now' }
    return { word: '', state: 'next' }
  })
}

/** A palavra avança sozinha depois de ser dita e de uma pausa curta. */
export function wordSaidAndPaused({ heardSpeech, speaking, silentMs } = {}) {
  return Boolean(heardSpeech) && !speaking && Number(silentMs) >= 700
}

/** Progresso da lista: palavra atual, total e ano, quando houver. */
export function wordListProgress(index, total, grade) {
  const size = Math.max(0, Math.floor(Number(total) || 0))
  const current = size === 0 ? 1 : Math.min(Math.max(0, Math.floor(Number(index) || 0)) + 1, size)
  const label = `Palavra ${current} de ${size}`
  const year = Math.floor(Number(grade) || 0)
  if (year >= 1 && year <= 5) return `${label} · ${year}º ano`
  return label
}

/** Tarefas de fluência que o aluno ainda precisa ler. */
export function studentFluencyTasks(items = []) {
  return (Array.isArray(items) ? items : []).filter((item) => item?.id)
}

/** Título da tarefa na lista do aluno. */
export function studentFluencyTaskTitle(session) {
  const title = String(session?.title || '').trim()
  if (title) return title
  if (session?.assessment_type === 'words') {
    const words = readingWords(session?.text_body)
    if (words.length) return words.join(', ')
    return 'Lista de palavras'
  }
  const body = String(session?.text_body || '').trim()
  if (body) return body.split('\n')[0].trim()
  return 'Leitura'
}

/** Tipo da leitura, sem o ano. */
export function studentFluencyTaskType(session) {
  return session?.assessment_type === 'words' ? 'Leitura de palavras' : 'Leitura de texto'
}

/** Ano da leitura, quando estiver entre o 1º e o 5º. */
export function studentFluencyGradeLabel(session) {
  const year = Math.floor(Number(session?.grade) || 0)
  if (year >= 1 && year <= 5) return `${year}º ano`
  return ''
}

/** Tipo da tarefa no vocabulário do aluno. */
export function studentFluencyTaskKind(session) {
  const kind = studentFluencyTaskType(session)
  const grade = studentFluencyGradeLabel(session)
  return grade ? `${kind} · ${grade}` : kind
}

const STUDENT_READ_STATES = new Set(['created', 'invalid_audio'])
const STUDENT_PROCESS_STATES = new Set(['audio_validated', 'processing_ai', 'failed_retryable', 'dead_letter'])
const STUDENT_REVIEW_STATES = new Set(['pending_teacher_review', 'teacher_adjusted'])
const STUDENT_DONE_STATES = new Set(['consolidated', 'audio_purged'])
const STUDENT_HIDDEN_STATES = new Set(['cancelled', 'expired'])

/** O aluno ainda pode gravar esta leitura. */
export function studentCanReadFluencyTask(session) {
  return Boolean(session?.id) && STUDENT_READ_STATES.has(session?.state || 'created')
}

/** Data e hora da leitura na lista do aluno. */
export function studentFluencyWhen(iso) {
  const date = new Date(iso)
  if (!iso || Number.isNaN(date.getTime())) return ''
  const day = date.toLocaleDateString('pt-BR')
  const time = date.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  return `${day} • ${time}`
}

function studentAccuracy(session) {
  if (!STUDENT_DONE_STATES.has(session?.state)) return null
  const value = Number(session?.accuracy_pct)
  if (!Number.isFinite(value)) return null
  return Math.round(value)
}

/** Nome que não revela o texto nem as palavras antes da leitura. */
function studentNeutralTitle(session, number) {
  const name = session?.assessment_type === 'words' ? 'Lista de palavras' : 'Texto'
  return number ? `${name} ${number}` : name
}

/** Número de cada leitura dentro do seu tipo, da mais antiga para a mais nova. */
function studentTaskNumbers(tasks) {
  const count = { words: 0, text: 0 }
  const numbers = new Map()
  const oldestFirst = [...tasks].sort((a, b) => String(a.created_at || '').localeCompare(String(b.created_at || ''))
    || String(a.id).localeCompare(String(b.id)))
  for (const task of oldestFirst) {
    const key = task.assessment_type === 'words' ? 'words' : 'text'
    count[key] += 1
    numbers.set(task.id, count[key])
  }
  return numbers
}

/** Linha da lista de fluência do aluno. O título real só aparece na leitura concluída. */
export function studentFluencyListItem(session, number) {
  if (!session?.id || STUDENT_HIDDEN_STATES.has(session.state)) return null
  const accuracy = studentAccuracy(session)
  const retry = session.state === 'invalid_audio'
  let status = 'todo'
  let statusLabel = 'Para ler'
  let action = 'read'
  let actionLabel = 'Ler'
  if (retry) {
    statusLabel = 'Ler de novo'
    actionLabel = 'Ler de novo'
  } else if (STUDENT_PROCESS_STATES.has(session.state)) {
    status = 'processing'
    statusLabel = 'Em processamento'
    action = 'follow'
    actionLabel = 'Acompanhar'
  } else if (STUDENT_REVIEW_STATES.has(session.state)) {
    status = 'review'
    statusLabel = 'Revisão necessária'
    action = 'follow'
    actionLabel = 'Acompanhar'
  } else if (STUDENT_DONE_STATES.has(session.state)) {
    status = 'done'
    statusLabel = 'Concluída'
    action = 'result'
    actionLabel = 'Ver resultado'
  }
  return {
    id: session.id,
    title: status === 'done' ? studentFluencyTaskTitle(session) : studentNeutralTitle(session, number),
    kind: studentFluencyTaskType(session),
    kindKey: session.assessment_type === 'words' ? 'words' : 'text',
    gradeLabel: studentFluencyGradeLabel(session),
    when: studentFluencyWhen(session.created_at),
    status,
    statusLabel,
    action,
    actionLabel,
    accuracy,
    accuracyLabel: accuracy != null ? 'Precisão' : (action === 'read' ? '' : 'Aguardando resultado'),
    session,
  }
}

function studentListRank(item) {
  if (item.action === 'read') return 0
  if (item.status === 'processing') return 1
  if (item.status === 'review') return 2
  return 3
}

/** Leituras do aluno, com o que falta ler primeiro. */
export function studentFluencyListItems(items = []) {
  const tasks = studentFluencyTasks(items)
  const numbers = studentTaskNumbers(tasks)
  return tasks
    .map((session) => studentFluencyListItem(session, numbers.get(session.id)))
    .filter(Boolean)
    .sort((a, b) => studentListRank(a) - studentListRank(b)
      || String(b.session?.created_at || '').localeCompare(String(a.session?.created_at || ''))
      || a.title.localeCompare(b.title, 'pt-BR'))
}

/** Tarefa escolhida na lista, ou nenhuma. */
export function studentSelectedFluencyTask(items, selectedId) {
  if (!selectedId) return null
  const found = studentFluencyTasks(items).find((item) => item.id === selectedId) || null
  return studentCanReadFluencyTask(found) ? found : null
}

/** Quantidade de palavras do texto pedido ao aluno. */
export function readingWordCount(session) {
  const counted = Number(session?.word_count)
  if (Number.isFinite(counted) && counted > 0) return counted
  return readingWords(session?.text_body).length
}

/** Apoio de acessibilidade no vocabulário do aluno. */
export function accessibilitySupportLabel(flags = []) {
  if ((flags || []).includes('extended_time')) return 'Você tem tempo estendido para esta leitura.'
  return ''
}

/** O cronômetro aparece para o aluno, salvo quando o professor desliga. */
export function studentShowsTimer(session) {
  return session?.show_timer !== false
}

/** Situação da leitura em relação ao início e ao prazo. */
export function readingWindowState(session = {}, now = Date.now()) {
  const start = Date.parse(session?.starts_at || '')
  const due = Date.parse(session?.due_at || '')
  if (Number.isFinite(start) && now < start) return 'not_started'
  if (Number.isFinite(due) && now > due) return 'closed'
  return 'open'
}

function formatSchedule(iso) {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleString('pt-BR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })
}

/** Recado do prazo para o aluno, ou vazio quando a leitura já pode começar. */
export function readingWindowMessage(session = {}, now = Date.now()) {
  const state = readingWindowState(session, now)
  if (state === 'not_started') return `A leitura começa em ${formatSchedule(session.starts_at)}.`
  if (state === 'closed') return 'O prazo desta leitura acabou.'
  return ''
}

function localInputValue(date) {
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/** Início na criação e prazo 7 dias depois, no formato do datetime-local. */
export function defaultReadingSchedule(now = new Date()) {
  const start = new Date(now)
  const due = new Date(now)
  due.setDate(due.getDate() + 7)
  return { startsAt: localInputValue(start), dueAt: localInputValue(due) }
}

/** Converte o valor do campo datetime-local para ISO. */
export function localInputToISO(value) {
  const raw = String(value || '').trim()
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return ''
  return date.toISOString()
}

/** Recusa prazo de entrega anterior ao início. */
export function scheduleProblem(startsAt, dueAt) {
  if (!startsAt || !dueAt) return ''
  const start = new Date(startsAt).getTime()
  const due = new Date(dueAt).getTime()
  if (!Number.isFinite(start) || !Number.isFinite(due)) return 'Informe datas válidas.'
  if (due <= start) return 'O prazo de entrega precisa ser depois do início.'
  return ''
}

/** Motivo de áudio inválido em linguagem de criança, sem código técnico. */
export function invalidAudioMessage(reason) {
  if (reason === 'silence_or_low_gain' || reason === 'no_speech_recognized') {
    return 'Não ouvimos a sua leitura. Chegue mais perto e leia de novo.'
  }
  if (reason === 'snr_below_threshold') {
    return 'O lugar estava barulhento. Vá a um canto mais quieto e leia de novo.'
  }
  if (reason === 'severe_clipping') {
    return 'O som ficou alto demais. Afaste um pouco o microfone e leia de novo.'
  }
  return 'O áudio não ficou bom. Pode ler de novo.'
}

export const TOKEN_CYCLE = [
  'correct',
  'substitution',
  'omission',
  'insertion',
  'repetition',
  'self_correction',
  'syllabification',
  'hesitation',
]

export function nextTokenStatus(status) {
  const i = TOKEN_CYCLE.indexOf(status)
  return TOKEN_CYCLE[(i + 1) % TOKEN_CYCLE.length]
}

export const TOKEN_STATUS_LABEL = {
  correct: 'Correto',
  substitution: 'Troca',
  omission: 'Omissão',
  insertion: 'Inserção',
  repetition: 'Repetição',
  self_correction: 'Autocorreção',
  syllabification: 'Silabação',
  hesitation: 'Hesitação',
}

/** Nome do status do trecho na revisão. */
export function tokenStatusLabel(status) {
  return TOKEN_STATUS_LABEL[status] || 'Sem status'
}

/** Legenda da revisão, na ordem da taxonomia. */
export const TOKEN_LEGEND = TOKEN_CYCLE.map((status) => ({
  status,
  label: tokenStatusLabel(status),
}))

/** Texto do chip: na troca, mostra a palavra esperada e a palavra dita. */
export function tokenChipText(token) {
  const expected = token?.expected || ''
  const spoken = token?.spoken || ''
  if (token?.status === 'substitution' && spoken && spoken.toLocaleLowerCase('pt-BR') !== expected.toLocaleLowerCase('pt-BR')) {
    return `${expected} → ${spoken}`
  }
  return expected || spoken
}

const SUBMITTED_STATES = new Set([
  'audio_validated',
  'processing_ai',
  'pending_teacher_review',
  'teacher_adjusted',
  'consolidated',
  'audio_purged',
  'invalid_audio',
  'failed_retryable',
  'dead_letter',
])

const REVIEW_STATES = new Set(['pending_teacher_review', 'teacher_adjusted'])
const ANALYZING_STATES = new Set(['audio_validated', 'processing_ai'])
const WAITING_ANALYSIS_STATES = new Set(['audio_validated', 'processing_ai', 'failed_retryable', 'dead_letter'])
const DONE_STATES = new Set(['consolidated', 'audio_purged'])

/** A leitura entra na lista do professor depois que o aluno envia o áudio. */
export function readingWasSubmitted(session) {
  return SUBMITTED_STATES.has(session?.state)
}

function classificationOf(session) {
  const state = session?.state
  if (DONE_STATES.has(state) && session?.final_snapshot?.classification) return session.final_snapshot.classification
  return session?.current?.classification || session?.final_snapshot?.classification || {}
}

function sessionTier(session) {
  const classification = classificationOf(session)
  return classification.tier || classification.suggested_tier || ''
}

function suggestedTier(session) {
  return classificationOf(session).suggested_tier || ''
}

/** Texto da classificação para o professor: a decisão do professor vale; a sugestão da IA fica visível até consolidar. */
export function aiClassificationText(session) {
  const state = session?.state
  if (session?.analysis_available === false && WAITING_ANALYSIS_STATES.has(state)) return 'Análise indisponível'
  if (ANALYZING_STATES.has(state)) return 'IA analisando'
  if (state === 'invalid_audio') return 'Sem classificação'
  if (state === 'failed_retryable' || state === 'dead_letter') return 'Análise incompleta'
  const tier = sessionTier(session)
  if (!tier) return 'Sem classificação'
  const label = tierLabel(tier)
  if (DONE_STATES.has(state)) return label
  const suggested = suggestedTier(session)
  if (suggested && suggested !== tier) return `${label} · decidida por você`
  return `${label} · sugerida pela IA`
}

function teacherRow(session, names, classes) {
  const review = REVIEW_STATES.has(session.state)
  return {
    id: session.id,
    studentName: names[session.student_ref] || 'Aluno',
    className: classes[session.class_id] || '',
    state: session.state,
    stateLabel: STATE_LABEL[session.state] || session.state,
    classification: aiClassificationText(session),
    action: review ? 'Revisar' : '',
    canCancel: ['created', 'invalid_audio', 'dead_letter'].includes(session.state),
    canReprocess: session.state === 'dead_letter' && session.analysis_available !== false,
    priority: Boolean(session.current?.classification?.needs_priority_review),
  }
}

function sortSubmitted(a, b) {
  const rank = (row) => {
    if (row.action === 'Revisar' && row.priority) return 0
    if (row.action === 'Revisar') return 1
    if (ANALYZING_STATES.has(row.state)) return 2
    if (row.state === 'invalid_audio' || row.state === 'dead_letter' || row.state === 'failed_retryable') return 3
    return 4
  }
  return rank(a) - rank(b) || a.studentName.localeCompare(b.studentName, 'pt-BR')
}

/** Leituras que o aluno já enviou, com a classificação da IA quando houver. */
export function teacherReadingRows(sessions, { names = {}, classes = {}, classId = '' } = {}) {
  return (sessions || [])
    .filter((session) => readingWasSubmitted(session) && (!classId || session.class_id === classId))
    .map((session) => teacherRow(session, names, classes))
    .sort(sortSubmitted)
}

/** Separa palavras por linha, vírgula, ponto e vírgula ou espaço. */
export function parseWordList(raw) {
  return String(raw || '')
    .split(/[\s,;]+/)
    .map((word) => word.trim())
    .filter(Boolean)
}

/** Palavras da leitura em sequência, sem o traço usado só como separador. */
export function readingWords(raw) {
  return parseWordList(raw).filter((word) => !/^[-–—]+$/.test(word))
}

/** Materiais publicados do tipo pedido. Kind vazio conta como texto. */
export function publishedMaterials(items, kind = 'text') {
  return (items || []).filter((item) => {
    const itemKind = item?.kind === 'words' ? 'words' : 'text'
    return item?.status === 'published' && item?.current_version_id && itemKind === kind
  })
}

/** Texto que o professor digitou para o aluno ler. */
export function typedReadingText(raw) {
  return String(raw || '').trim()
}

/** Filtra textos ou listas publicados por busca e ano. */
export function filterPublishedMaterials(items, { query = '', grade = '' } = {}) {
  const q = String(query || '').trim().toLowerCase()
  const year = Number(grade) || 0
  return (items || []).filter((item) => {
    if (year && Number(item?.grade) !== year) return false
    if (!q) return true
    const hay = `${item?.title || ''} ${item?.body || ''}`.toLowerCase()
    return hay.includes(q)
  })
}

/** Metadados do material publicado no cartão de escolha. */
export function materialMeta(item) {
  const parts = []
  if (item?.grade) parts.push(`${item.grade}º ano`)
  if (item?.word_count) parts.push(`${item.word_count} palavras`)
  if (item?.bncc_codes?.length) parts.push(`BNCC: ${item.bncc_codes.join(', ')}`)
  return parts.join(' · ')
}

/** Trecho curto do texto para o cartão de escolha. */
export function materialExcerpt(body, limit = 180) {
  const text = String(body || '').replace(/\s+/g, ' ').trim()
  if (text.length <= limit) return text
  const cut = text.slice(0, limit)
  const lastSpace = cut.lastIndexOf(' ')
  return `${(lastSpace > 0 ? cut.slice(0, lastSpace) : cut).trim()}…`
}

/** Alunos marcados para receber a leitura, na ordem da escolha. */
export function selectedStudents(ids = []) {
  const seen = new Set()
  const out = []
  for (const id of ids || []) {
    const value = String(id || '').trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    out.push(value)
  }
  return out
}

/** Ano da turma no módulo, de 1 a 5. */
export function fluencyGradeNumber(grade) {
  const match = String(grade || '').match(/^(\d+)/)
  const n = match ? Number(match[1]) : 0
  return n >= 1 && n <= 5 ? n : 0
}

/** Leituras pedidas que o aluno ainda não enviou. */
export function teacherWaitingRows(sessions, { names = {}, classes = {}, classId = '' } = {}) {
  return (sessions || [])
    .filter((session) => session?.state === 'created' && (!classId || session.class_id === classId))
    .map((session) => teacherRow(session, names, classes))
    .sort((a, b) => a.studentName.localeCompare(b.studentName, 'pt-BR'))
}

const DIFFICULTY_KEYS = [
  { key: 'omission_rate', label: 'Omissão' },
  { key: 'syllabification_rate', label: 'Silabação' },
  { key: 'hesitation_rate', label: 'Hesitação' },
  { key: 'repetition_rate', label: 'Repetição' },
  { key: 'self_correction_rate', label: 'Autocorreção' },
]

function readingKind(reading) {
  return reading?.assessment_type === 'words' ? 'words' : 'text'
}

function readingDay(value) {
  return String(value || '').slice(0, 10)
}

function byCreatedAt(a, b) {
  return String(a.created_at || '').localeCompare(String(b.created_at || '')) || String(a.id || '').localeCompare(String(b.id || ''))
}

/** Recorte da ficha: bimestre, janela do ano ou últimas N leituras. */
export function filterProgressReadings(readings, { scope = 'bimestre', period, windowId = '', lastN = 5, kind = 'text' } = {}) {
  const ofKind = (readings || []).filter((row) => readingKind(row) === kind)
  if (scope === 'ano') {
    return ofKind.filter((row) => !windowId || row.window_id === windowId).sort(byCreatedAt)
  }
  if (scope === 'ultimas') {
    const n = Number(lastN) > 0 ? Number(lastN) : 5
    return [...ofKind].sort(byCreatedAt).slice(-n)
  }
  if (!period?.start || !period?.end) return []
  return ofKind
    .filter((row) => {
      const day = readingDay(row.created_at)
      return day >= period.start && day <= period.end
    })
    .sort(byCreatedAt)
}

/** Pontos da curva: só leituras consolidadas, em ordem. */
export function progressCurve(readings, kind = 'text') {
  return (readings || [])
    .filter((row) => row?.consolidated && readingKind(row) === kind)
    .sort(byCreatedAt)
}

/** Leituras da ficha que ainda esperam a revisão do professor. */
export function pendingProgressReadings(readings) {
  return (readings || []).filter((row) => REVIEW_STATES.has(row?.state))
}

function readingStamp(value) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

/** Rótulo do eixo: horário no mesmo dia, data quando as leituras cruzam dias. */
export function progressChartAxisLabel(createdAt, points) {
  const date = readingStamp(createdAt)
  if (!date) return ''
  const days = new Set(
    (points || [])
      .map((point) => readingStamp(point?.created_at))
      .filter(Boolean)
      .map((stamp) => stamp.toLocaleDateString('en-CA')),
  )
  if (days.size <= 1) {
    return date.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  }
  return date.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
}

/** Índices das marcas do eixo, para o rótulo não se sobrepor. */
export function progressChartTickIndexes(count) {
  const n = Number(count) || 0
  if (n <= 0) return []
  if (n <= 6) return Array.from({ length: n }, (_, index) => index)
  const last = n - 1
  return [...new Set([0, Math.round(last * 0.25), Math.round(last * 0.5), Math.round(last * 0.75), last])]
}

/** Largura da barra de dificuldade, em porcentagem da taxa. */
export function difficultyBarPercent(rate) {
  const n = Number(rate)
  if (!Number.isFinite(n) || n <= 0) return 0
  return Math.min(100, n * 100)
}

/** Pontos do gráfico da ficha, com eixo de 0 até o teto da métrica. */
export function progressChart(curve, metric = 'accuracy_pct') {
  const points = curve || []
  const values = points.map((point) => Number(point?.[metric] || 0))
  const peak = values.length ? Math.max(...values) : 0
  const ceiling = metric === 'accuracy_pct' ? 100 : Math.max(peak, 10)
  return {
    metric,
    ceiling,
    points: points.map((point, index) => {
      const value = Number(point?.[metric] || 0)
      return {
        id: point.id,
        index,
        value,
        x: points.length <= 1 ? 0.5 : index / (points.length - 1),
        y: ceiling <= 0 ? 0 : value / ceiling,
        tier: point.tier || '',
        created_at: point.created_at,
      }
    }),
  }
}

/** Compara a última leitura consolidada com a anterior do mesmo tipo. */
export function compareProgress(readings, kind = 'text') {
  const curve = progressCurve(readings, kind)
  if (curve.length < 2) return null
  const previous = curve[curve.length - 2]
  const current = curve[curve.length - 1]
  return {
    previous,
    current,
    accuracyDelta: Number(current.accuracy_pct || 0) - Number(previous.accuracy_pct || 0),
    ppmDelta: Number(current.ppm || 0) - Number(previous.ppm || 0),
  }
}

/** Médias das dificuldades nas leituras consolidadas, da mais alta para a mais baixa. */
export function difficultyProfile(readings, kind = 'text') {
  const curve = progressCurve(readings, kind)
  if (curve.length === 0) return []
  return DIFFICULTY_KEYS
    .map(({ key, label }) => ({
      key,
      label,
      value: curve.reduce((sum, row) => sum + Number(row[key] || 0), 0) / curve.length,
    }))
    .sort((a, b) => b.value - a.value || a.label.localeCompare(b.label, 'pt-BR'))
}

/** Cobertura das leituras pedidas ao aluno. */
export function coverageProfile(readings) {
  const list = readings || []
  return {
    requested: list.length,
    consolidated: list.filter((row) => row?.consolidated).length,
    reviewing: list.filter((row) => REVIEW_STATES.has(row?.state)).length,
    waiting: list.filter((row) => row?.state === 'created').length,
  }
}

/** Período letivo que contém a data, ou null. */
export function currentPeriod(periods, day) {
  const date = readingDay(day)
  return (periods || []).find((period) => period?.start && period?.end && date >= period.start && date <= period.end) || null
}

function analysisOf(session) {
  if (DONE_STATES.has(session?.state) && session?.final_snapshot) return session.final_snapshot
  return session?.current || session?.final_snapshot || {}
}

function mean(values) {
  if (!values.length) return 0
  return values.reduce((sum, value) => sum + value, 0) / values.length
}

function pct(part, total) {
  if (!total) return 0
  return Math.round((part / total) * 100)
}

function readingIsCancelled(session) {
  return session?.state === 'cancelled'
}

/** Painel inicial do professor: participação, PCPM, faixas e fila de revisão. */
export function teacherDashboard(sessions, { students = [], names = {}, classes = {}, classId = '' } = {}) {
  const scoped = (sessions || []).filter((session) => !readingIsCancelled(session) && (!classId || session.class_id === classId))
  const submitted = scoped.filter((session) => readingWasSubmitted(session))
  const submittedStudents = new Set(submitted.map((session) => session.student_ref).filter(Boolean))
  const askedStudents = new Set(scoped.map((session) => session.student_ref).filter(Boolean))
  const roster = (students || []).map((student) => student.id || student.student_id).filter(Boolean)
  const total = roster.length || askedStudents.size
  const participated = roster.length
    ? roster.filter((id) => submittedStudents.has(id)).length
    : submittedStudents.size
  const consolidated = scoped.filter((session) => DONE_STATES.has(session.state))
  const textDone = consolidated.filter((session) => readingKind(session) === 'text')
  const latestByStudent = new Map()
  ;[...consolidated].sort(byCreatedAt).forEach((session) => {
    if (session.student_ref) latestByStudent.set(session.student_ref, session)
  })
  const tiers = Object.fromEntries(Object.keys(TIER_LABEL).map((tier) => [tier, 0]))
  latestByStudent.forEach((session) => {
    const tier = sessionTier(session)
    if (tier in tiers) tiers[tier] += 1
  })
  const pending = submitted
    .filter((session) => REVIEW_STATES.has(session.state))
    .sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || '')))
    .map((session) => ({
      id: session.id,
      studentName: names[session.student_ref] || 'Aluno',
      className: classes[session.class_id] || '',
      title: activityTitle(session),
      pcpm: Number(analysisOf(session).metrics?.pcpm || 0),
      tier: sessionTier(session),
      durationS: Number(session.audio?.duration_s || 0),
    }))
  const recentMap = new Map()
  ;[...scoped].sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || ''))).forEach((session) => {
    const title = activityTitle(session)
    const key = activityGroupKey(session)
    if (!recentMap.has(key)) {
      recentMap.set(key, {
        key,
        title,
        className: classes[session.class_id] || '',
        kind: readingKind(session),
        kindLabel: readingKind(session) === 'words' ? 'Lista de palavras' : 'Leitura de texto',
        asked: 0,
        submitted: 0,
        waiting: 0,
        done: 0,
        pcpmValues: [],
        pending: 0,
        sampleId: session.id,
        reviewId: '',
        openId: '',
      })
    }
    const row = recentMap.get(key)
    row.asked += 1
    if (session.state === 'created') row.waiting += 1
    if (readingWasSubmitted(session)) {
      row.submitted += 1
      if (!row.openId) row.openId = session.id
    }
    if (REVIEW_STATES.has(session.state)) {
      row.pending += 1
      if (!row.reviewId) row.reviewId = session.id
    }
    if (DONE_STATES.has(session.state)) row.done += 1
    if (DONE_STATES.has(session.state) && readingKind(session) === 'text') {
      row.pcpmValues.push(Number(analysisOf(session).metrics?.pcpm || 0))
    }
  })
  const recent = [...recentMap.values()].slice(0, 6).map((row) => {
    const status = activityStatus(row)
    return {
      ...row,
      status,
      statusLabel: ACTIVITY_STATUS_LABEL[status],
      participationPct: pct(row.submitted, row.asked),
      avgPcpm: mean(row.pcpmValues),
      openId: row.openId || row.sampleId,
    }
  })
  const classified = latestByStudent.size
  const leading = leadingShare(tiers, classified)
  return {
    participation: { submitted: participated, total, pct: pct(participated, total) },
    avgPcpm: mean(textDone.map((session) => Number(analysisOf(session).metrics?.pcpm || 0))),
    avgAccuracy: mean(consolidated.map((session) => Number(analysisOf(session).metrics?.accuracy_pct || 0))),
    avgProsody: mean(consolidated.map((session) => Number(analysisOf(session).prosody?.suggested_level || 0)).filter(Boolean)),
    evaluated: submitted.length,
    pendingReview: pending.length,
    waiting: scoped.filter((session) => session.state === 'created').length,
    tiers,
    classified,
    preLeitorCount: tiers.pre_leitor || 0,
    leading,
    tierShares: Object.entries(TIER_LABEL).map(([tier, label]) => ({
      tier,
      label,
      count: tiers[tier] || 0,
      pct: pct(tiers[tier] || 0, classified),
    })),
    participationSeries: dailySeries(scoped, (_day, daySessions) => pct(
      new Set(daySessions.filter((session) => readingWasSubmitted(session)).map((session) => session.student_ref).filter(Boolean)).size,
      new Set(daySessions.map((session) => session.student_ref).filter(Boolean)).size,
    )),
    pcpmSeries: dailySeries(textDone, (_day, daySessions) => mean(daySessions.map((session) => Number(analysisOf(session).metrics?.pcpm || 0)))),
    evaluatedSeries: dailySeries(submitted, (_day, daySessions) => daySessions.length),
    pending,
    recent,
  }
}

function leadingShare(tiers, classified) {
  if (!classified) return null
  const [tier, count] = Object.entries(tiers || {}).sort((a, b) => b[1] - a[1] || tierRank(b[0]) - tierRank(a[0]))[0] || []
  if (!tier || !count) return null
  return { tier, label: TIER_LABEL[tier], count, pct: Math.round((count / classified) * 100) }
}

function tierRank(tier) {
  return Object.keys(TIER_LABEL).indexOf(tier)
}

function dailySeries(sessions, pick) {
  const buckets = new Map()
  ;[...(sessions || [])].sort(byCreatedAt).forEach((session) => {
    const day = readingDay(session.created_at)
    if (!day) return
    if (!buckets.has(day)) buckets.set(day, [])
    buckets.get(day).push(session)
  })
  return [...buckets.entries()].map(([day, daySessions]) => pick(day, daySessions))
}

const ACTIVITY_STATUS_LABEL = {
  aguardando: 'Aguardando leitura',
  revisar: 'Para revisar',
  andamento: 'Em andamento',
  concluida: 'Concluída',
}

/** Chave estável da atividade: turma, tipo, dia e material pedido. */
export function activityGroupKey(session) {
  const title = activityTitle(session)
  const material = String(session?.title || session?.text_body || title)
  return `${session?.class_id || ''}|${readingKind(session)}|${readingDay(session?.created_at)}|${material}`
}

function activityTitle(session) {
  const titled = String(session?.title || '').trim()
  if (titled) return titled
  const body = String(session?.text_body || '').trim()
  if (readingKind(session) === 'words') {
    const words = body.split(/[\s,;]+/).map((word) => word.trim()).filter((word) => word && !/^[-–—]+$/.test(word))
    if (words.length === 0) return 'Lista de palavras'
    const preview = words.slice(0, 4).join(', ')
    return words.length > 4 ? `${preview}…` : preview
  }
  if (!body) return 'Leitura de texto'
  const first = body.split('\n')[0].trim()
  return first.length > 72 ? `${first.slice(0, 69)}…` : first
}

function activityStatus(row) {
  if (row.asked > 0 && row.done === row.asked) return 'concluida'
  if (row.pending > 0) return 'revisar'
  if (row.waiting === row.asked) return 'aguardando'
  return 'andamento'
}

function matchesActivityQuery(row, query) {
  const q = String(query || '').trim().toLocaleLowerCase('pt-BR')
  if (!q) return true
  return [row.title, row.className, row.kindLabel, row.statusLabel]
    .join(' ')
    .toLocaleLowerCase('pt-BR')
    .includes(q)
}

/** Leituras pedidas agrupadas como atividades da turma. */
export function teacherActivities(sessions, { classes = {}, classId = '', query = '', status = '', kind = '' } = {}) {
  const scoped = (sessions || []).filter((session) => !readingIsCancelled(session) && (!classId || session.class_id === classId))
  const groups = new Map()
  ;[...scoped].sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || ''))).forEach((session) => {
    const title = activityTitle(session)
    const key = activityGroupKey(session)
    if (!groups.has(key)) {
      groups.set(key, {
        key,
        title,
        className: classes[session.class_id] || '',
        kind: readingKind(session),
        kindLabel: readingKind(session) === 'words' ? 'Lista de palavras' : 'Leitura de texto',
        createdAt: session.created_at || '',
        asked: 0,
        submitted: 0,
        waiting: 0,
        pending: 0,
        done: 0,
        pcpmValues: [],
        tierCounts: {},
        sampleId: session.id,
        reviewId: '',
        openId: '',
        audioId: '',
      })
    }
    const row = groups.get(key)
    row.asked += 1
    if (session.state === 'created') row.waiting += 1
    if (readingWasSubmitted(session)) {
      row.submitted += 1
      if (!row.audioId) row.audioId = session.id
    }
    if (REVIEW_STATES.has(session.state)) {
      row.pending += 1
      if (!row.reviewId) row.reviewId = session.id
    }
    if (DONE_STATES.has(session.state)) {
      row.done += 1
      const tier = sessionTier(session)
      if (tier) row.tierCounts[tier] = (row.tierCounts[tier] || 0) + 1
      if (readingKind(session) === 'text') {
        row.pcpmValues.push(Number(analysisOf(session).metrics?.pcpm || 0))
      }
    }
    if (readingWasSubmitted(session) && !row.openId) row.openId = session.id
  })
  const grouped = [...groups.values()].map((row) => {
    const nextStatus = activityStatus(row)
    const resultTier = leadingShare(row.tierCounts, row.done)?.tier || ''
    return {
      ...row,
      status: nextStatus,
      statusLabel: ACTIVITY_STATUS_LABEL[nextStatus],
      participationPct: pct(row.submitted, row.asked),
      avgPcpm: mean(row.pcpmValues),
      resultTier,
      resultLabel: resultTier ? tierLabel(resultTier) : '—',
      openId: row.openId || row.sampleId,
    }
  })
  const visible = grouped.filter((row) => (!kind || row.kind === kind) && matchesActivityQuery(row, query))
  const counts = { todas: visible.length, aguardando: 0, revisar: 0, andamento: 0, concluida: 0 }
  visible.forEach((row) => {
    counts[row.status] += 1
  })
  return {
    counts,
    items: visible.filter((row) => !status || row.status === status),
  }
}

/** Resultado da atividade: a leitura pedida e a situação de cada aluno. */
export function teacherActivityDetail(sessions, students, { key = '', names = {}, classes = {} } = {}) {
  if (!key) return null
  const scoped = (sessions || []).filter((session) => !readingIsCancelled(session) && activityGroupKey(session) === key)
  if (scoped.length === 0) return null
  const activity = teacherActivities(scoped, { classes }).items[0]
  const roster = new Map((students || []).map((student) => [student.id || student.student_id, student.name || 'Aluno']))
  const items = [...scoped]
    .sort((a, b) => {
      const nameA = names[a.student_ref] || roster.get(a.student_ref) || 'Aluno'
      const nameB = names[b.student_ref] || roster.get(b.student_ref) || 'Aluno'
      return nameA.localeCompare(nameB, 'pt-BR')
    })
    .map((session) => {
      const done = DONE_STATES.has(session.state)
      const metrics = analysisOf(session).metrics || {}
      const tier = done ? sessionTier(session) : ''
      return {
        id: session.id,
        studentId: session.student_ref,
        name: names[session.student_ref] || roster.get(session.student_ref) || 'Aluno',
        state: session.state,
        stateLabel: STATE_LABEL[session.state] || 'Aguardando leitura',
        pcpm: done && readingKind(session) === 'text' ? Number(metrics.pcpm || 0) : null,
        accuracy: done ? Number(metrics.accuracy_pct || 0) : null,
        tier,
        tierLabel: tier ? tierLabel(tier) : '—',
        hasAudio: readingWasSubmitted(session),
        durationS: Number(session.audio?.duration_s || 0),
      }
    })
  return { ...activity, items }
}

/** Alunos da turma com a última faixa consolidada e o que falta revisar. */
export function teacherStudentRows(students, sessions, { classId = '' } = {}) {
  return (students || [])
    .map((student) => {
      const id = student.id || student.student_id
      const mine = (sessions || []).filter((session) => session?.student_ref === id && (!classId || session.class_id === classId))
      const done = mine
        .filter((session) => DONE_STATES.has(session.state))
        .sort((a, b) => String(a.created_at || '').localeCompare(String(b.created_at || '')))
      const last = done[done.length - 1]
      const tier = last ? sessionTier(last) : ''
      const submitted = mine.filter((session) => readingWasSubmitted(session))
      const lastAudio = [...submitted].sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || '')))[0]
      const textDone = done.filter((session) => readingKind(session) === 'text')
      return {
        id,
        name: student.name || 'Aluno',
        registrationCode: student.registration_code || '',
        tier,
        tierLabel: tier ? tierLabel(tier) : 'Ainda sem faixa',
        avgPcpm: mean(textDone.map((session) => Number(analysisOf(session).metrics?.pcpm || 0))),
        avgAccuracy: mean(done.map((session) => Number(analysisOf(session).metrics?.accuracy_pct || 0))),
        asked: mine.length,
        submitted: submitted.length,
        participationPct: pct(submitted.length, mine.length),
        lastAudio: lastAudio ? {
          id: lastAudio.id,
          title: activityTitle(lastAudio),
          createdAt: lastAudio.created_at || '',
        } : null,
        reviewCount: mine.filter((session) => REVIEW_STATES.has(session.state)).length,
        waitingCount: mine.filter((session) => session.state === 'created').length,
      }
    })
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
}

/** Painel da aba Alunos: totais da turma e a lista filtrada. */
export function teacherStudentBoard(students, sessions, { classId = '', className = '', query = '', tier = '', status = '' } = {}) {
  const rows = teacherStudentRows(students, sessions, { classId })
  const submittedStudents = rows.filter((row) => row.submitted > 0).length
  const textPcpm = (sessions || [])
    .filter((session) => (!classId || session.class_id === classId) && DONE_STATES.has(session.state) && readingKind(session) === 'text')
    .map((session) => Number(analysisOf(session).metrics?.pcpm || 0))
  const q = String(query || '').trim().toLocaleLowerCase('pt-BR')
  const items = rows.filter((row) => {
    if (q && ![row.name, row.registrationCode, row.tierLabel].join(' ').toLocaleLowerCase('pt-BR').includes(q)) return false
    if (tier && row.tier !== tier) return false
    if (status === 'revisar' && row.reviewCount === 0) return false
    if (status === 'aguardando' && row.waitingCount === 0) return false
    if (status === 'faixa' && !row.tier) return false
    if (status === 'sem_faixa' && row.tier) return false
    return true
  })
  return {
    total: rows.length,
    className,
    participationPct: pct(submittedStudents, rows.length),
    avgPcpm: mean(textPcpm),
    priorityCount: rows.filter((row) => row.tier === 'pre_leitor').length,
    items,
  }
}

const REPORT_PERIOD_DAYS = { '30d': 30, '90d': 90, ano: 365 }

function sessionInPeriod(session, period, now) {
  if (!period || period === 'tudo') return true
  const days = REPORT_PERIOD_DAYS[period]
  if (!days) return true
  const stamp = Date.parse(session?.created_at)
  const end = Date.parse(now) || Date.now()
  if (!Number.isFinite(stamp)) return false
  return stamp >= end - days * 24 * 60 * 60 * 1000
}

function emptyTiers() {
  return Object.fromEntries(Object.keys(TIER_LABEL).map((tier) => [tier, 0]))
}

function tierSharesOf(tiers) {
  const classified = Object.values(tiers).reduce((sum, count) => sum + count, 0)
  return Object.entries(TIER_LABEL).map(([tier, label]) => ({
    tier,
    label,
    count: tiers[tier] || 0,
    pct: pct(tiers[tier] || 0, classified),
  }))
}

function reportBuckets(sessions) {
  const sorted = [...sessions].sort(byCreatedAt)
  const months = new Set(sorted.map((session) => String(session.created_at || '').slice(0, 7)).filter(Boolean))
  const days = new Set(sorted.map((session) => readingDay(session.created_at)).filter(Boolean))
  const keyOf = months.size > 1
    ? (session) => String(session.created_at || '').slice(0, 7)
    : days.size > 1
      ? (session) => readingDay(session.created_at)
      : (session) => session.id
  const groups = new Map()
  sorted.forEach((session) => {
    const key = keyOf(session)
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key).push(session)
  })
  return [...groups.entries()].map(([id, list]) => ({
    id,
    created_at: list[list.length - 1].created_at,
    sessions: list,
  }))
}

function reportPcpmSeries(textDone) {
  return reportBuckets(textDone).map((bucket) => ({
    id: bucket.id,
    created_at: bucket.created_at,
    pcpm: mean(bucket.sessions.map((session) => Number(analysisOf(session).metrics?.pcpm || 0))),
    accuracy: mean(bucket.sessions.map((session) => Number(analysisOf(session).metrics?.accuracy_pct || 0))),
  }))
}

function reportTierSeries(consolidated) {
  const lastByStudent = new Map()
  return reportBuckets(consolidated).map((bucket) => {
    bucket.sessions.forEach((session) => {
      if (session.student_ref) lastByStudent.set(session.student_ref, session)
    })
    const counts = emptyTiers()
    lastByStudent.forEach((session) => {
      const tier = sessionTier(session)
      if (tier in counts) counts[tier] += 1
    })
    return { id: bucket.id, created_at: bucket.created_at, counts }
  })
}

function reportAdvances(textDone, names, rows) {
  const byStudent = new Map()
  textDone.forEach((session) => {
    if (!session.student_ref) return
    if (!byStudent.has(session.student_ref)) byStudent.set(session.student_ref, [])
    byStudent.get(session.student_ref).push(session)
  })
  return [...byStudent.entries()]
    .map(([id, list]) => {
      const first = list[0]
      const last = list[list.length - 1]
      const from = Number(analysisOf(first).metrics?.pcpm || 0)
      const to = Number(analysisOf(last).metrics?.pcpm || 0)
      const tier = sessionTier(last)
      return {
        id,
        name: names[id] || rows.find((row) => row.id === id)?.name || 'Aluno',
        from,
        to,
        delta: list.length < 2 ? null : to - from,
        readings: list.length,
        tier,
        tierLabel: tier ? tierLabel(tier) : 'Ainda sem faixa',
      }
    })
    .sort((a, b) => (b.delta ?? Number.NEGATIVE_INFINITY) - (a.delta ?? Number.NEGATIVE_INFINITY) || a.name.localeCompare(b.name, 'pt-BR'))
}

/** Relatório da turma: evolução de PCPM, faixas, atenção e dificuldades já medidas. */
export function teacherReports(sessions, students, { classId = '', className = '', names = {}, period = '30d', now = new Date() } = {}) {
  const scoped = (sessions || []).filter((session) => (!classId || session.class_id === classId) && sessionInPeriod(session, period, now))
  const consolidated = scoped.filter((session) => DONE_STATES.has(session.state)).sort(byCreatedAt)
  const textDone = consolidated.filter((session) => readingKind(session) === 'text')
  const firstByStudent = new Map()
  const lastByStudent = new Map()
  consolidated.forEach((session) => {
    if (!session.student_ref) return
    if (!firstByStudent.has(session.student_ref)) firstByStudent.set(session.student_ref, session)
    lastByStudent.set(session.student_ref, session)
  })
  const initial = emptyTiers()
  const current = emptyTiers()
  firstByStudent.forEach((session) => {
    const tier = sessionTier(session)
    if (tier in initial) initial[tier] += 1
  })
  lastByStudent.forEach((session) => {
    const tier = sessionTier(session)
    if (tier in current) current[tier] += 1
  })
  const series = reportPcpmSeries(textDone)
  const rows = teacherStudentRows(students, scoped, { classId })
  const advances = reportAdvances(textDone, names, rows)
  const compared = advances.filter((row) => row.delta != null)
  const improved = compared.filter((row) => row.delta > 0)
  const bestGain = improved[0] || null
  const tierSeries = reportTierSeries(textDone)
  const priority = [...lastByStudent.entries()]
    .filter(([, session]) => sessionTier(session) === 'pre_leitor')
    .map(([id, session]) => ({
      id,
      name: names[id] || rows.find((row) => row.id === id)?.name || 'Aluno',
      pcpm: Number(analysisOf(session).metrics?.pcpm || 0),
      accuracy: Number(analysisOf(session).metrics?.accuracy_pct || 0),
      tier: 'pre_leitor',
      tierLabel: tierLabel('pre_leitor'),
    }))
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
  const difficulties = DIFFICULTY_KEYS
    .map(({ key, label }) => ({
      key,
      label,
      value: mean(textDone.map((session) => Number(analysisOf(session).metrics?.[key] || 0))),
    }))
    .sort((a, b) => b.value - a.value || a.label.localeCompare(b.label, 'pt-BR'))
  const avgAccuracy = mean(consolidated.map((session) => Number(analysisOf(session).metrics?.accuracy_pct || 0)))
  const avgProsody = mean(consolidated.map((session) => Number(analysisOf(session).prosody?.suggested_level || 0)).filter(Boolean))
  const avgPcpm = mean(textDone.map((session) => Number(analysisOf(session).metrics?.pcpm || 0)))
  const errors = reportErrorProfile(consolidated)
  return {
    className,
    period,
    avgPcpm,
    avgAccuracy,
    avgProsody,
    series,
    pcpmDelta: series.length < 2 ? null : series[series.length - 1].pcpm - series[0].pcpm,
    accuracyDelta: series.length < 2 ? null : series[series.length - 1].accuracy - series[0].accuracy,
    bestGain,
    improved: improved.length,
    compared: compared.length,
    advances,
    tierSeries,
    initial,
    current,
    initialShares: tierSharesOf(initial),
    currentShares: tierSharesOf(current),
    classified: lastByStudent.size,
    preLeitorDelta: (current.pre_leitor || 0) - (initial.pre_leitor || 0),
    priority,
    skills: [
      { key: 'accuracy', label: 'Precisão de decodificação', value: avgAccuracy, share: avgAccuracy / 100 },
      { key: 'prosody', label: 'Ritmo e entonação', value: avgProsody, share: avgProsody / 4 },
      { key: 'pcpm', label: 'Velocidade de leitura', value: avgPcpm, share: null },
    ],
    difficulties,
    students: rows,
    pendingReview: scoped.filter((session) => REVIEW_STATES.has(session.state)).length,
    consolidated: consolidated.length,
    ...errors,
  }
}

function tokenCount(tokens, statuses) {
  return (tokens || []).filter((token) => statuses.includes(token?.status)).length
}

const ERROR_GROUPS = [
  { key: 'hesitation', label: 'Hesitação / Silabação', statuses: ['hesitation', 'syllabification'] },
  { key: 'substitution', label: 'Troca', statuses: ['substitution'] },
  { key: 'omission', label: 'Omissão', statuses: ['omission'] },
  { key: 'self_correction', label: 'Autocorreção', statuses: ['self_correction'] },
  { key: 'repetition', label: 'Repetição', statuses: ['repetition'] },
  { key: 'insertion', label: 'Inserção', statuses: ['insertion'] },
]

function errorGroupOf(status) {
  return ERROR_GROUPS.find((group) => group.statuses.includes(status)) || null
}

function reportErrorProfile(consolidated) {
  const counts = Object.fromEntries(ERROR_GROUPS.map((group) => [group.key, 0]))
  const words = new Map()
  const swaps = new Map()
  const errorsPerReading = []
  let tokenTotal = 0
  consolidated.forEach((session) => {
    const tokens = analysisOf(session).tokens || []
    let errors = 0
    tokens.forEach((token) => {
      tokenTotal += 1
      const group = errorGroupOf(token?.status)
      if (!group) return
      counts[group.key] += 1
      errors += 1
      const word = String(token.expected || token.spoken || '').trim()
      if (word) {
        const key = word.toLocaleLowerCase('pt-BR')
        if (!words.has(key)) words.set(key, { word, errors: 0, students: new Set(), groups: {} })
        const row = words.get(key)
        row.errors += 1
        if (session.student_ref) row.students.add(session.student_ref)
        row.groups[group.key] = (row.groups[group.key] || 0) + 1
      }
      if (token.status === 'substitution' && token.expected && token.spoken) {
        const label = `${token.expected} → ${token.spoken}`
        swaps.set(label, (swaps.get(label) || 0) + 1)
      }
    })
    if (tokens.length > 0) errorsPerReading.push(errors)
  })
  const errorOccurrences = ERROR_GROUPS.reduce((sum, group) => sum + counts[group.key], 0)
  const distribution = ERROR_GROUPS
    .map((group) => ({
      key: group.key,
      label: group.label,
      count: counts[group.key],
      share: errorOccurrences ? counts[group.key] / errorOccurrences : 0,
    }))
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label, 'pt-BR'))
  const challengingWords = [...words.values()]
    .map((row) => {
      const commonKey = Object.entries(row.groups).sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0], 'pt-BR'))[0]?.[0]
      const common = ERROR_GROUPS.find((group) => group.key === commonKey)
      return {
        word: row.word,
        errors: row.errors,
        students: row.students.size,
        common: common ? common.label : '',
      }
    })
    .sort((a, b) => b.errors - a.errors || b.students - a.students || a.word.localeCompare(b.word, 'pt-BR'))
  return {
    tokensAvailable: tokenTotal > 0,
    errorOccurrences,
    dominantError: distribution[0]?.count ? distribution[0] : null,
    avgErrors: mean(errorsPerReading),
    distribution,
    challengingWords,
    criticalWords: challengingWords.length,
    substitutions: [...swaps.entries()]
      .map(([label, count]) => ({ label, count }))
      .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label, 'pt-BR')),
  }
}

/** Diagnóstico de um aluno: última leitura revisada, erros contados e evolução de PCPM. */
export function teacherStudentDiagnosis(sessions, student, { classId = '', period = '30d', now = new Date() } = {}) {
  const id = student?.id || student?.student_id || ''
  const scoped = (sessions || [])
    .filter((session) => session?.student_ref === id && (!classId || session.class_id === classId) && sessionInPeriod(session, period, now))
  const done = scoped.filter((session) => DONE_STATES.has(session.state)).sort(byCreatedAt)
  const last = done[done.length - 1] || null
  const analysis = last ? analysisOf(last) : {}
  const tokens = analysis.tokens || []
  const tier = last ? sessionTier(last) : ''
  return {
    id,
    name: student?.name || 'Aluno',
    last: last ? {
      id: last.id,
      title: activityTitle(last),
      createdAt: last.created_at || '',
      kind: readingKind(last),
      tier,
      tierLabel: tier ? tierLabel(tier) : 'Ainda sem faixa',
      pcpm: Number(analysis.metrics?.pcpm || 0),
      accuracy: Number(analysis.metrics?.accuracy_pct || 0),
      prosody: Number(analysis.prosody?.suggested_level || analysis.prosody?.level || 0),
      durationS: Number(last.audio?.duration_s || 0),
      tokens,
      hasAudio: Boolean(last.audio) || DONE_STATES.has(last.state),
    } : null,
    errors: [
      { key: 'substitution', label: 'Troca', count: tokenCount(tokens, ['substitution']) },
      { key: 'hesitation', label: 'Hesitação / Silabação', count: tokenCount(tokens, ['hesitation', 'syllabification']) },
      { key: 'repetition', label: 'Repetição', count: tokenCount(tokens, ['repetition']) },
      { key: 'omission', label: 'Omissão', count: tokenCount(tokens, ['omission']) },
    ],
    series: done
      .filter((session) => readingKind(session) === 'text')
      .map((session) => ({
        id: session.id,
        created_at: session.created_at,
        pcpm: Number(analysisOf(session).metrics?.pcpm || 0),
        tier: sessionTier(session),
      })),
    readings: done.length,
  }
}

const QUEUE_KEY = 'didax.fluency.uploadQueue'

export function readUploadQueue(storage = globalThis.localStorage) {
  try {
    return JSON.parse(storage?.getItem(QUEUE_KEY) || '[]')
  } catch {
    return []
  }
}

export function enqueueUpload(item, storage = globalThis.localStorage) {
  const next = readUploadQueue(storage).filter((x) => x.sessionId !== item.sessionId)
  next.push(item)
  storage?.setItem(QUEUE_KEY, JSON.stringify(next))
  return next
}

export function dequeueUpload(sessionId, storage = globalThis.localStorage) {
  const next = readUploadQueue(storage).filter((x) => x.sessionId !== sessionId)
  storage?.setItem(QUEUE_KEY, JSON.stringify(next))
  return next
}

const KEY_STORE = 'didax.fluency.uploadKey'
let memoryKey = ''

async function uploadCryptoKey() {
  const raw = globalThis.sessionStorage?.getItem(KEY_STORE) || memoryKey
  if (raw) {
    const bytes = Uint8Array.from(atob(raw), (c) => c.charCodeAt(0))
    return crypto.subtle.importKey('raw', bytes, 'AES-GCM', false, ['encrypt', 'decrypt'])
  }
  const key = await crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, true, ['encrypt', 'decrypt'])
  const exported = new Uint8Array(await crypto.subtle.exportKey('raw', key))
  memoryKey = btoa(String.fromCharCode(...exported))
  globalThis.sessionStorage?.setItem(KEY_STORE, memoryKey)
  return key
}

function b64(bytes) {
  let s = ''
  bytes.forEach((b) => { s += String.fromCharCode(b) })
  return btoa(s)
}

function fromB64(text) {
  return Uint8Array.from(atob(text), (c) => c.charCodeAt(0))
}

export async function encryptUploadPayload(sessionId, bytes) {
  const key = await uploadCryptoKey()
  const iv = crypto.getRandomValues(new Uint8Array(12))
  const cipher = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, bytes))
  return { sessionId, iv: b64(iv), ciphertext: b64(cipher) }
}

export async function decryptUploadPayload(item) {
  const key = await uploadCryptoKey()
  const plain = await crypto.subtle.decrypt(
    { name: 'AES-GCM', iv: fromB64(item.iv) },
    key,
    fromB64(item.ciphertext),
  )
  return new Uint8Array(plain)
}

export async function blobToWav(blob, sampleRate = 16000) {
  const ctx = new AudioContext({ sampleRate })
  const decoded = await ctx.decodeAudioData(await blob.arrayBuffer())
  const left = decoded.getChannelData(0)
  let mono = left
  if (decoded.numberOfChannels > 1) {
    const right = decoded.getChannelData(1)
    mono = left.map((v, i) => (v + right[i]) / 2)
  }
  let samples = mono
  if (decoded.sampleRate !== sampleRate) {
    const ratio = decoded.sampleRate / sampleRate
    const n = Math.floor(mono.length / ratio)
    samples = new Float32Array(n)
    for (let i = 0; i < n; i++) samples[i] = mono[Math.floor(i * ratio)]
  }
  await ctx.close()
  return encodeWav(samples, sampleRate)
}

export function encodeWav(floatSamples, sampleRate = 16000) {
  const n = floatSamples.length
  const buf = new ArrayBuffer(44 + n * 2)
  const view = new DataView(buf)
  const write = (offset, text) => {
    for (let i = 0; i < text.length; i++) view.setUint8(offset + i, text.charCodeAt(i))
  }
  write(0, 'RIFF')
  view.setUint32(4, 36 + n * 2, true)
  write(8, 'WAVE')
  write(12, 'fmt ')
  view.setUint32(16, 16, true)
  view.setUint16(20, 1, true)
  view.setUint16(22, 1, true)
  view.setUint32(24, sampleRate, true)
  view.setUint32(28, sampleRate * 2, true)
  view.setUint16(32, 2, true)
  view.setUint16(34, 16, true)
  write(36, 'data')
  view.setUint32(40, n * 2, true)
  for (let i = 0; i < n; i++) {
    const s = Math.max(-1, Math.min(1, floatSamples[i]))
    view.setInt16(44 + i * 2, s < 0 ? s * 0x8000 : s * 0x7fff, true)
  }
  return new Blob([buf], { type: 'audio/wav' })
}
