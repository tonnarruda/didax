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
  if (seconds >= READING_TARGET_S) return 'Pode terminar a frase. Depois toque em Terminei de ler.'
  return 'Leia o texto em voz alta. Quando terminar, toque em Terminei de ler.'
}

/** Apoio de acessibilidade no vocabulário do aluno. */
export function accessibilitySupportLabel(flags = []) {
  if ((flags || []).includes('extended_time')) return 'Você tem tempo estendido para esta leitura.'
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
    canReprocess: session.state === 'dead_letter',
    priority: Boolean(session.current?.classification?.needs_priority_review),
  }
}

function sortSubmitted(a, b) {
  const rank = (row) => {
    if (row.action === 'Revisar' && row.priority) return 0
    if (row.action === 'Revisar') return 1
    if (row.classification === 'IA analisando') return 2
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
      return {
        id,
        name: student.name || 'Aluno',
        tierLabel: tier ? tierLabel(tier) : 'Ainda sem faixa',
        reviewCount: mine.filter((session) => REVIEW_STATES.has(session.state)).length,
        waitingCount: mine.filter((session) => session.state === 'created').length,
      }
    })
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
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
