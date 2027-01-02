import type { Request } from '@playwright/test'

import { handleLiveQuiz, type LiveState } from './quizHandlers'
import { handlePlanGeneration, type GenerationCall } from './planGeneration'

import type {
  Assessment,
  Coverage,
  HandoffSeed,
  Material,
  Notification,
  Plan,
  User,
} from './factories'
import { USERS, newId } from './factories'

export type JsonResult = { status: number; contentType?: string; body?: string; headers?: Record<string, string> }

export type MockState = {
  plans: Map<string, Plan>
  assessments: Map<string, Assessment>
  materials: Map<string, Material>
  notifications: Notification[]
  session: User | null
  handoff: { module: string; seed: HandoffSeed } | null
  coverage: Coverage
  coverageByBimester: Map<string, Coverage>
  /** SPEC-015: convites pendentes (token → convite), contas ativadas e logins negados. */
  invites: Map<string, { login: string; school_name: string; user: User; used: boolean }>
  invitedAccounts: Map<string, { password: string; user: User }>
  deniedLogins: Map<string, string>
  acceptCalls: number
  /** FR-38/FR-45: pedidos de geração e de PATCH recebidos pelo mock. */
  generations: GenerationCall[]
  patches: unknown[]
  /** SPEC-020: quiz ao vivo (quizHandlers.ts). */
  live: LiveState
  /** SPEC-022: módulos ligados na escola da sessão; o padrão é todos. */
  modules: string[]
  /** SPEC-023 D-07: feature flags da escola na sessão; o padrão é nenhuma, como no backend. */
  features: string[]
  /** SPEC-022 MD-16: escola suspensa recebe 403 em toda rota autenticada. */
  suspended: boolean
}

/** SPEC-022 MD-30: login, refresh e /me levam os módulos da escola. */
export const ALL_MODULES = ['gestao', 'fluencia']

function sessionUser(state: MockState, user: User) {
  return { ...user, modules: [...state.modules], features: [...state.features] }
}

export function json(status: number, payload: unknown): JsonResult {
  return { status, contentType: 'application/json', body: JSON.stringify(payload) }
}

export function handleAuth(state: MockState, method: string, path: string, payload: unknown): JsonResult | null {
  if (method === 'POST' && path === '/v1/auth/refresh') {
    if (!state.session) {
      return json(401, { error: { code: 'unauthenticated', message: 'refresh token ausente' } })
    }
    return json(200, {
      token_type: 'Bearer',
      access_token: `mock-${state.session.role}`,
      expires_in: 3600,
      user: sessionUser(state, state.session),
    })
  }
  if (method === 'GET' && path === '/v1/auth/me') {
    if (!state.session) {
      return json(401, { error: { code: 'unauthenticated', message: 'sessão ausente' } })
    }
    return json(200, sessionUser(state, state.session))
  }
  if (method === 'POST' && path === '/v1/auth/invites/inspect') {
    const body = payload as { token?: string }
    const invite = state.invites.get(body?.token ?? '')
    if (!invite || invite.used) {
      return json(404, { error: { code: 'not_found', message: 'convite inválido ou expirado' } })
    }
    return json(200, {
      name: invite.user.name,
      login: invite.login,
      school_name: invite.school_name,
      expires_at: '2026-11-24T09:00:00Z',
    })
  }
  if (method === 'POST' && path === '/v1/auth/invites/accept') {
    state.acceptCalls++
    const body = payload as { token?: string; password?: string }
    const invite = state.invites.get(body?.token ?? '')
    if (!invite || invite.used) {
      return json(404, { error: { code: 'not_found', message: 'convite inválido ou expirado' } })
    }
    // Mesma regra e status da API (US-07, IV-07): senha curta é 422 e o convite segue válido.
    if ([...(body.password ?? '')].length < 8) {
      return json(422, {
        error: { code: 'validation_failed', message: 'a senha precisa ter pelo menos 8 caracteres' },
      })
    }
    invite.used = true
    state.invitedAccounts.set(invite.login.toLowerCase(), { password: body.password ?? '', user: invite.user })
    return { status: 204, contentType: 'application/json', body: '' }
  }
  if (method === 'POST' && path === '/v1/auth/login') {
    // LG-01: `login` (e-mail ou usuário) tem precedência; `email` segue aceito.
    const body = payload as { login?: string; email?: string; password?: string }
    const identifier = (body.login ?? body.email ?? '').trim().toLowerCase()
    const account = USERS[identifier] ?? state.invitedAccounts.get(identifier)
    if (!account || account.password !== body.password) {
      return json(401, { error: { code: 'unauthenticated', message: 'credenciais inválidas' } })
    }
    const denied = state.deniedLogins.get(identifier)
    if (denied) {
      return json(403, { error: { code: denied, message: 'acesso negado' } })
    }
    state.session = account.user
    return json(200, {
      token_type: 'Bearer',
      access_token: `mock-${account.user.role}`,
      expires_in: 3600,
      user: sessionUser(state, account.user),
    })
  }
  if (method === 'POST' && path === '/v1/auth/logout') {
    state.session = null
    return { status: 204, contentType: 'application/json', body: '' }
  }
  return null
}

export function handleHomes(state: MockState, method: string, path: string): JsonResult | null {
  // Alunos sem intervenção (F-02): escola sem correção nenhuma. O ciclo com
  // pendência é de alunos_sem_intervencao.spec.ts.
  if (method === 'GET' && /^\/v1\/interventions\/pending(\/total)?$/.test(path)) {
    return json(200, {
      state: 'insufficient_data', students: 0, students_in_difficulty: 0, students_waiting: 0, students_conclusive: 0, students_enrolled: 0,
      skills: [], classes: [], awaiting_evaluation: [], hypotheses: [], can_create: true,
    })
  }
  // Próximo passo (F-03): professor sem turma. O ciclo é de proximo_passo.spec.ts.
  if (method === 'GET' && path === '/v1/next-steps') {
    return json(200, { updated_at: '2026-12-30T12:00:00Z', period: { id: '2026-4', name: '4º bimestre' }, items: [] })
  }
  if (method === 'GET' && path === '/v1/coordenador/home') {
    const pending = [...state.plans.values()]
      .filter((plan) => plan.status === 'draft' && plan.awaiting_review)
      .map((plan) => ({
        id: plan.id,
        title: plan.info.title,
        subject: plan.info.subject,
        grade: plan.info.grade,
        owner_id: plan.owner_id,
        updated_at: plan.updated_at,
        review_comment: plan.review_comment || undefined,
        review_due_at: plan.review_due_at || undefined,
      }))
    return json(200, {
      stats: { plans: state.plans.size, assessments: 0, classes: 0, materials: 0, professors_active: 1 },
      recent_plans: [],
      recent_assessments: [],
      pending_approvals: pending,
      analytics: null,
    })
  }
  if (method === 'GET' && path === '/v1/aluno/home') {
    const published = [...state.plans.values()].filter((plan) => plan.status === 'published')
    return json(200, {
      stats: { classes: 1, assessments: 0, grades: 0 },
      recent_assessments: [],
      recent_grades: [],
      upcoming_events: [],
      materials: [...state.materials.values()]
        .filter((item) => item.status === 'published')
        .map((item) => ({
          id: item.id,
          title: item.title,
          subject: item.subject,
          grade: item.grade,
          updated_at: item.updated_at,
        })),
      today: {
        plans: published.map((plan) => ({
          id: plan.id,
          title: plan.info.title,
          subject: plan.info.subject,
          grade: plan.info.grade,
          updated_at: plan.updated_at,
        })),
        homework: published
          .filter((plan) => plan.content.homework)
          .map((plan) => ({
            plan_id: plan.id,
            title: plan.info.title,
            subject: plan.info.subject,
            homework: plan.content.homework,
            updated_at: plan.updated_at,
          })),
        assessments: [],
        events: [],
      },
    })
  }
  if (method === 'GET' && path === '/v1/home') {
    return json(200, {
      continue_items: [],
      recent: [],
      upcoming_events: [],
      analytics: null,
      tip: { message: 'Dica mockada.' },
      returned_plans: [],
      quick_actions: [],
    })
  }
  return null
}

export function handlePlans(state: MockState, method: string, path: string, payload: unknown, url: URL): JsonResult | null {
  const returnMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)\/return$/)
  if (method === 'POST' && returnMatch) {
    const plan = state.plans.get(returnMatch[1])
    const body = payload as { comment?: string }
    const comment = (body.comment ?? '').trim()
    if (!plan) return json(404, { error: { code: 'not_found' } })
    if (!comment) return json(422, { error: { code: 'validation_failed' } })
    plan.review_comment = comment
    plan.status = 'draft'
    plan.awaiting_review = false
    return json(200, plan)
  }
  const submitMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)\/submit-review$/)
  if (method === 'POST' && submitMatch) {
    const plan = state.plans.get(submitMatch[1])
    if (!plan) return json(404, { error: { code: 'not_found' } })
    plan.awaiting_review = true
    return json(200, plan)
  }
  const approveMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)\/approve$/)
  if (method === 'POST' && approveMatch) {
    const plan = state.plans.get(approveMatch[1])
    if (!plan) return json(404, { error: { code: 'not_found' } })
    const body = payload as { comment?: string }
    if (body?.comment) plan.review_comment = body.comment
    plan.status = 'published'
    plan.awaiting_review = false
    return json(200, plan)
  }
  const planMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)$/)
  if (method === 'GET' && planMatch) {
    const plan = state.plans.get(planMatch[1])
    if (!plan) return json(404, { error: { code: 'not_found' } })
    return json(200, plan)
  }
  if (method === 'GET' && path === '/v1/lesson-plans') {
    const status = url.searchParams.get('status')
    let items = [...state.plans.values()]
    if (status) items = items.filter((plan) => plan.status === status)
    const total = items.length
    // Primeira página só: o suficiente para conferir o limit que o front pede.
    const limit = Number(url.searchParams.get('limit')) || total
    return json(200, { items: items.slice(0, limit), total, next_cursor: total > limit ? 'mock-page-2' : '' })
  }
  return null
}

export function handleHandoffContent(
  state: MockState,
  method: string,
  path: string,
  payload: unknown,
): JsonResult | null {
  const handoffMatch = path.match(/^\/v1\/handoffs\/([^/]+)$/)
  if (method === 'GET' && handoffMatch) {
    const module = decodeURIComponent(handoffMatch[1])
    if (!state.handoff || state.handoff.module !== module) {
      return json(404, { error: { code: 'not_found' } })
    }
    return json(200, state.handoff)
  }
  if (method === 'POST' && path === '/v1/assessments/from-handoff') {
    const body = payload as { title?: string; subject?: string; grade?: string; source_plan_id?: string }
    const now = '2026-09-13T12:00:00Z'
    const created: Assessment = {
      id: newId(),
      title: body.title || 'Avaliação',
      subject: body.subject || '',
      grade: body.grade || '',
      class_ids: [],
      status: 'draft',
      origin: 'handoff',
      source_plan_id: body.source_plan_id,
      rubric: '',
      items: [],
      created_at: now,
      updated_at: now,
    }
    state.assessments.set(created.id, created)
    return json(201, created)
  }
  const assessmentMatch = path.match(/^\/v1\/assessments\/([^/]+)$/)
  if (method === 'GET' && assessmentMatch) {
    const value = state.assessments.get(assessmentMatch[1])
    if (!value) return json(404, { error: { code: 'not_found' } })
    return json(200, value)
  }
  if (method === 'GET' && path === '/v1/materials') {
    return json(200, { items: [...state.materials.values()] })
  }
  if (method === 'POST' && path === '/v1/materials/from-handoff') {
    const body = payload as {
      title?: string
      type?: string
      subject?: string
      grade?: string
      class_ids?: string[]
      outline?: string[]
      body?: string
      source_plan_id?: string
    }
    const now = '2026-09-13T12:00:00Z'
    const created: Material = {
      id: newId(),
      title: body.title || 'Material',
      type: body.type || 'slides',
      subject: body.subject || '',
      grade: body.grade || '',
      class_ids: body.class_ids ?? [],
      status: 'draft',
      origin: 'handoff',
      source_plan_id: body.source_plan_id,
      outline: body.outline ?? [],
      body: body.body || '',
      created_at: now,
      updated_at: now,
    }
    state.materials.set(created.id, created)
    return json(201, created)
  }
  const materialMatch = path.match(/^\/v1\/materials\/([^/]+)$/)
  if (method === 'GET' && materialMatch) {
    const value = state.materials.get(materialMatch[1])
    if (!value) return json(404, { error: { code: 'not_found' } })
    return json(200, value)
  }
  return null
}

export function handleNotificationsReports(
  state: MockState,
  method: string,
  path: string,
  url: URL,
): JsonResult | null {
  if (method === 'GET' && path === '/v1/notifications') {
    return json(200, { items: state.notifications })
  }
  const readMatch = path.match(/^\/v1\/notifications\/([^/]+)\/read$/)
  if (method === 'PATCH' && readMatch) {
    const id = decodeURIComponent(readMatch[1])
    state.notifications = state.notifications.map((item) =>
      item.id === id ? { ...item, read: true } : item,
    )
    return json(200, { ok: true })
  }
  if (method === 'GET' && path === '/v1/reports/summary') {
    return json(200, { avg_score: null, at_risk_students: [], hard_topics: [], class_evolution: [] })
  }
  if (method === 'GET' && path === '/v1/reports/bncc-coverage') {
    const bimester = url.searchParams.get('bimester')
    if (bimester && state.coverageByBimester.has(bimester)) {
      return json(200, state.coverageByBimester.get(bimester))
    }
    return json(200, state.coverage)
  }
  if (method === 'GET' && path === '/v1/calendar/events') {
    return json(200, { items: [] })
  }
  if (method === 'GET' && path === '/v1/classes') {
    return json(200, { items: [] })
  }
  return null
}

/** Roteia `/v1/**` pelos handlers de domínio do mock. */
export function dispatchMock(state: MockState, request: Request): JsonResult {
  const url = new URL(request.url())
  const path = url.pathname
  const method = request.method()
  let payload: unknown
  try {
    payload = request.postDataJSON()
  } catch {
    payload = undefined
  }

  // Escola suspensa (MD-16): toda rota autenticada responde 403, como a API.
  const open = ['/v1/auth/login', '/v1/auth/logout', '/v1/auth/invites/inspect', '/v1/auth/invites/accept']
  if (state.suspended && path.startsWith('/v1/') && !open.includes(path) && !path.startsWith('/v1/live/') && !path.startsWith('/v1/backoffice/')) {
    return json(403, {
      error: { code: 'school_suspended', message: 'O acesso da sua escola está desativado no momento. Procure a escola.' },
    })
  }

  // SPEC-022: rota de módulo desligado responde 403, como a API (tabela de
  // donos de httpapi/modules_test.go, resumida por prefixo).
  const module = moduleOf(method, path)
  if (module && !state.modules.includes(module)) {
    return json(403, { error: { code: 'module_disabled', message: 'Este recurso não faz parte do plano da sua escola.', module } })
  }

  return (
    handleAuth(state, method, path, payload) ??
    handleNotificationsReports(state, method, path, url) ??
    handleHomes(state, method, path) ??
    handlePlanGeneration(state, method, path, request) ??
    handlePlans(state, method, path, payload, url) ??
    handleHandoffContent(state, method, path, payload) ??
    handleLiveQuiz(state.live, method, path, payload, request) ??
    json(404, { error: { code: 'not_found', message: `rota mock não implementada: ${method} ${path}` } })
  )
}

/** Módulo dono da rota, ou null se for do núcleo (SPEC-022 MD-12). */
export function moduleOf(method: string, path: string): string | null {
  // O mock usa o nome antigo `gestao` para o grupo: materiais, quiz ao vivo,
  // Radar (diagnóstico, investigações, intervenções), portal e boletim.
  if (path === '/v1/interventions/pending/total') return null
  if (/^\/v1\/(materials|quizzes|quiz-images|live|diagnosis|interventions|radar|my-activities)(\/|$)/.test(path) || path === '/v1/handoffs/slides') return 'gestao'
  if (/\/ai\/generate_slides$/.test(path)) return 'gestao'
  if (path.startsWith('/v1/school/guardians') || path.startsWith('/v1/guardian/')) return 'gestao'
  if (/^\/v1\/classes\/[^/]+\/(attendance|gradebook)/.test(path) || path === '/v1/aluno/boletim') return 'gestao'
  if (path.startsWith('/v1/fluency-')) return 'fluencia'
  return null
}
