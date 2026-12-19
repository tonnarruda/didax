import type { Request } from '@playwright/test'

import { json, type JsonResult } from './handlers'

/**
 * Quiz ao vivo no mock (SPEC-020). Contrato copiado de
 * backend/internal/httpapi/quizzes.go e live.go (quizResponse, hostViewJSON,
 * playerViewJSON). O stream responde um evento `snapshot` e fecha: o cliente
 * reconecta sozinho (1 s, 2 s, 4 s…) e recebe o estado novo.
 */

export type QuizQuestion = {
  id: string
  type: 'quiz' | 'true_false' | 'poll'
  prompt: string
  choices: string[]
  correct: number | null
  time_limit: number
  image_id: string
  skill_codes: string[]
}

export type Quiz = {
  id: string
  title: string
  subject: string
  grade: string
  version: number
  questions: QuizQuestion[]
}

export type LiveState = {
  quizzes: Map<string, Quiz>
  quizPatches: unknown[]
  session: { id: string; code: string; quizId: string; mode: string; state: 'lobby' | 'question'; players: { id: string; nickname: string; token: string }[] } | null
}

export function newLiveState(): LiveState {
  return { quizzes: new Map(), quizPatches: [], session: null }
}

export function readyQuiz(id = 'quz_e2e'): Quiz {
  return {
    id, title: 'E2E Planetas', subject: 'Ciências', grade: '6º ano', version: 1,
    questions: [{ id: 'qq_1', type: 'quiz', prompt: 'Qual é o maior planeta?', choices: ['Terra', 'Júpiter', 'Marte', 'Vênus'], correct: 1, time_limit: 20, image_id: '', skill_codes: [] }],
  }
}

const now = () => new Date().toISOString()

function quizResponse(q: Quiz) {
  return {
    id: q.id, owner_id: 'usr_ana', title: q.title, subject: q.subject, grade: q.grade, version: q.version,
    question_count: q.questions.length, ready: true, trashed: false, problems: [], questions: q.questions,
    created_at: now(), updated_at: now(),
  }
}

function hostView(s: NonNullable<LiveState['session']>, q: Quiz) {
  const question = s.state === 'question'
    ? { index: 0, total: q.questions.length, type: q.questions[0].type, prompt: q.questions[0].prompt, choices: q.questions[0].choices, time_limit: 20, image_id: '', started_at: now(), deadline: new Date(Date.now() + 20_000).toISOString() }
    : null
  return {
    session_id: s.id, quiz_id: s.quizId, code: s.code, title: q.title, mode: s.mode, state: s.state, version: s.state === 'lobby' ? 1 : 2,
    allow_anonymous: true, class_id: '', teams: [], answered: 0, active: s.players.length, reveal: null, leaderboard: [],
    players: s.players.map((p) => ({ id: p.id, nickname: p.nickname, team: -1, status: 'active', has_answer: false, student: false })),
    question, server_time: now(),
  }
}

function playerView(s: NonNullable<LiveState['session']>, q: Quiz, nickname: string) {
  const h = hostView(s, q)
  return {
    session_id: s.id, title: q.title, mode: s.mode, state: s.state, version: h.version, nickname, team: -1, team_name: '', team_color: '',
    status: 'active', question: h.question, answered: false, my_choice: -1, reveal: null, was_correct: null, round_points: 0,
    score: 0, position: 0, players: s.players.length, correct_count: 0, podium: [], team_rank: [], server_time: now(),
  }
}

const sse = (payload: unknown): JsonResult => ({
  status: 200, contentType: 'text/event-stream; charset=utf-8', body: `event: snapshot\ndata: ${JSON.stringify(payload)}\n\n`,
})

export function handleLiveQuiz(state: LiveState, method: string, path: string, payload: unknown, request: Request): JsonResult | null {
  let m: RegExpMatchArray | null
  if (method === 'GET' && path === '/v1/quizzes') {
    return json(200, { items: [...state.quizzes.values()].map((q) => { const { questions: _q, problems: _p, ...rest } = quizResponse(q); return rest }) })
  }
  if ((m = path.match(/^\/v1\/quizzes\/([^/]+)\/export\.pdf$/)) && method === 'GET') {
    if (!state.quizzes.has(m[1])) return json(404, { error: { code: 'not_found', message: 'quiz não encontrado' } })
    return { status: 200, contentType: 'application/pdf', body: '%PDF-1.4\n% e2e\n', headers: { 'Content-Disposition': 'attachment; filename="e2e-planetas.pdf"' } }
  }
  if ((m = path.match(/^\/v1\/quizzes\/([^/]+)\/sessions$/)) && method === 'POST') {
    const q = state.quizzes.get(m[1])
    if (!q) return json(404, { error: { code: 'not_found', message: 'quiz não encontrado' } })
    state.session ??= { id: 'lvs_e2e', code: '482913', quizId: q.id, mode: (payload as { mode?: string })?.mode ?? 'classic', state: 'lobby', players: [] }
    return json(201, hostView(state.session, q))
  }
  if ((m = path.match(/^\/v1\/quizzes\/([^/]+)$/))) {
    const q = state.quizzes.get(m[1])
    if (!q) return json(404, { error: { code: 'not_found', message: 'quiz não encontrado' } })
    if (method === 'GET') return json(200, quizResponse(q))
    if (method === 'PATCH') {
      const body = payload as { expected_version?: number; title?: string; questions?: QuizQuestion[] }
      state.quizPatches.push(structuredClone(body))
      if (body.expected_version !== q.version) return json(409, { error: { code: 'version_conflict', message: 'o quiz foi alterado em outra aba' } })
      if (body.title !== undefined) q.title = body.title
      if (body.questions) q.questions = body.questions.map((x) => ({ ...x, correct: x.type === 'poll' ? null : x.correct }))
      q.version++
      return json(200, quizResponse(q))
    }
  }
  const s = state.session
  if (method === 'POST' && path === '/v1/live/join') {
    const body = payload as { code: string; nickname: string }
    if (!s || body.code !== s.code) return json(404, { error: { code: 'not_found', message: 'não achamos uma sala aberta com esse código' } })
    const player = { id: `lvp_${s.players.length + 1}`, nickname: body.nickname, token: `tok_${s.players.length + 1}` }
    s.players.push(player)
    return json(201, { session_id: s.id, player_id: player.id, nickname: player.nickname, token: player.token, student: false })
  }
  if (!s) return null
  const q = state.quizzes.get(s.quizId) as Quiz
  if (method === 'GET' && path === `/v1/live/sessions/${s.id}/stream`) {
    const token = request.headers()['x-didax-player']
    const player = s.players.find((p) => p.token === token)
    if (token && !player) return json(404, { error: { code: 'not_found', message: 'partida não encontrada' } })
    return sse(player ? playerView(s, q, player.nickname) : hostView(s, q))
  }
  if (method === 'POST' && path === `/v1/live/sessions/${s.id}/commands`) {
    if ((payload as { action?: string })?.action === 'start') s.state = 'question'
    return json(200, hostView(s, q))
  }
  return null
}
