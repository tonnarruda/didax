import type { Page, Request } from '@playwright/test'

type Role = 'professor' | 'coordenador' | 'aluno'

type User = {
  id: string
  email: string
  name: string
  role: Role
  tenant_id: string
}

type Plan = {
  id: string
  owner_id: string
  status: 'draft' | 'published'
  origin: string
  version: number
  favorite: boolean
  year: number
  info: {
    title: string
    subject: string
    grade: string
    class_ids: string[]
    duration_minutes: number
  }
  content: {
    objectives: string[]
    competencies: unknown[]
    skills: unknown[]
    syllabus: string
    methodology: string
    stages: { name: string; duration_minutes: number; description: string }[]
    resources: string[]
    assessment: string[]
    activities: unknown[]
    homework: string
    notes: string
  }
  shares: unknown[]
  created_at: string
  updated_at: string
  review_comment?: string
  review_due_at?: string
}

type Notification = {
  id: string
  title: string
  body: string
  created_at: string
  read: boolean
}

type HandoffSeed = {
  source_plan_id: string
  title: string
  subject: string
  grade: string
  duration_minutes: number
  objectives: string[]
  competencies: { code: string; description: string }[]
  skills: { code: string; description: string }[]
  outline: string[]
  syllabus: string
}

type Assessment = {
  id: string
  title: string
  subject: string
  grade: string
  class_ids: string[]
  status: string
  origin: string
  source_plan_id?: string
  rubric: string
  items: unknown[]
  created_at: string
  updated_at: string
}

type Material = {
  id: string
  title: string
  type: string
  subject: string
  grade: string
  class_ids: string[]
  status: string
  origin: string
  source_plan_id?: string
  outline: string[]
  body: string
  created_at: string
  updated_at: string
}

type Coverage = {
  covered: { code: string; description: string; plan_count: number }[]
  covered_count: number
  plan_count: number
}

function newId(): string {
  return crypto.randomUUID()
}

export function publishedMaterial(title: string): Material {
  const now = '2026-09-13T12:00:00Z'
  return {
    id: newId(),
    title,
    type: 'slides',
    subject: 'História',
    grade: '9º ano',
    class_ids: ['cls_9a'],
    status: 'published',
    origin: 'manual',
    outline: ['Introdução'],
    body: 'Revolução Francesa',
    created_at: now,
    updated_at: now,
  }
}

const USERS: Record<string, { password: string; user: User }> = {
  'ana@escola.didax': {
    password: 'Didax!demo',
    user: { id: 'usr_ana', email: 'ana@escola.didax', name: 'Ana', role: 'professor', tenant_id: 'sch_a' },
  },
  'celia@escola.didax': {
    password: 'Didax!demo',
    user: { id: 'usr_coord', email: 'celia@escola.didax', name: 'Célia', role: 'coordenador', tenant_id: 'sch_a' },
  },
  'ana.beatriz@aluno.didax': {
    password: 'Didax!demo',
    user: {
      id: 'stu_e582edf5eced3b15',
      email: 'ana.beatriz@aluno.didax',
      name: 'Ana Beatriz',
      role: 'aluno',
      tenant_id: 'sch_a',
    },
  },
}

export function draftPlan(title: string, homework = 'Ler o capítulo 3'): Plan {
  const now = '2026-09-13T12:00:00Z'
  return {
    id: newId(),
    owner_id: 'usr_ana',
    status: 'draft',
    origin: 'manual',
    version: 1,
    favorite: false,
    year: 2026,
    info: {
      title,
      subject: 'História',
      grade: '9º ano',
      class_ids: ['cls_9a'],
      duration_minutes: 50,
    },
    content: {
      objectives: ['Identificar as causas'],
      competencies: [],
      skills: [],
      syllabus: 'Revolução Francesa',
      methodology: 'Expositiva',
      stages: [{ name: 'Introdução', duration_minutes: 50, description: 'Repertório' }],
      resources: [],
      assessment: [],
      activities: [],
      homework,
      notes: '',
    },
    shares: [],
    created_at: now,
    updated_at: now,
  }
}

/** API in-memory interceptada em `/v1/**` — contrato lido do frontend e dos DTOs. */
export class DidaxApi {
  private plans = new Map<string, Plan>()
  private assessments = new Map<string, Assessment>()
  private materials = new Map<string, Material>()
  private notifications: Notification[] = []
  private session: User | null = null
  private handoff: { module: string; seed: HandoffSeed } | null = null
  private coverage: Coverage = { covered: [], covered_count: 0, plan_count: 0 }
  private coverageByBimester = new Map<string, Coverage>()

  seedPlan(plan: Plan): void {
    this.plans.set(plan.id, structuredClone(plan))
  }

  seedNotification(item: Notification): void {
    this.notifications.push({ ...item })
  }

  seedHandoff(seed: HandoffSeed, module = 'avaliacoes'): void {
    this.handoff = { module, seed: structuredClone(seed) }
  }

  seedMaterial(item: Material): void {
    this.materials.set(item.id, structuredClone(item))
  }

  seedCoverage(covered: { code: string; description: string; plan_count: number }[]): void {
    this.coverage = { covered, covered_count: covered.length, plan_count: covered[0]?.plan_count ?? 0 }
  }

  seedCoverageForBimester(
    bimester: string,
    covered: { code: string; description: string; plan_count: number }[],
  ): void {
    this.coverageByBimester.set(bimester, {
      covered,
      covered_count: covered.length,
      plan_count: covered[0]?.plan_count ?? 0,
    })
  }

  /** Pré-autentica o mock para o boot via refresh — evita login UI em testes que não exercitam auth. */
  seedSession(email: string): void {
    const account = USERS[email]
    if (!account) throw new Error(`conta mock desconhecida: ${email}`)
    this.session = { ...account.user }
  }

  async install(page: Page): Promise<void> {
    await page.context().route('**/v1/**', async (route) => {
      try {
        const result = this.dispatch(route.request())
        await route.fulfill({
          status: result.status,
          contentType: result.contentType ?? 'application/json',
          body: result.body ?? '',
        })
      } catch {
        await route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":{"code":"internal"}}' })
      }
    })
  }

  private json(status: number, payload: unknown) {
    return { status, contentType: 'application/json', body: JSON.stringify(payload) }
  }

  private dispatch(request: Request) {
    const url = new URL(request.url())
    const path = url.pathname
    const method = request.method()
    let payload: unknown
    try {
      payload = request.postDataJSON()
    } catch {
      payload = undefined
    }

    if (method === 'POST' && path === '/v1/auth/refresh') {
      if (!this.session) {
        return this.json(401, { error: { code: 'unauthenticated', message: 'refresh token ausente' } })
      }
      return this.json(200, {
        token_type: 'Bearer',
        access_token: `mock-${this.session.role}`,
        expires_in: 3600,
        user: this.session,
      })
    }
    if (method === 'POST' && path === '/v1/auth/login') {
      const body = payload as { email?: string; password?: string }
      const account = USERS[body.email ?? '']
      if (!account || account.password !== body.password) {
        return this.json(401, { error: { code: 'unauthenticated', message: 'credenciais inválidas' } })
      }
      this.session = account.user
      return this.json(200, {
        token_type: 'Bearer',
        access_token: `mock-${account.user.role}`,
        expires_in: 3600,
        user: account.user,
      })
    }
    if (method === 'POST' && path === '/v1/auth/logout') {
      this.session = null
      return { status: 204, contentType: 'application/json', body: '' }
    }
    if (method === 'GET' && path === '/v1/notifications') {
      return this.json(200, { items: this.notifications })
    }
    const readMatch = path.match(/^\/v1\/notifications\/([^/]+)\/read$/)
    if (method === 'PATCH' && readMatch) {
      const id = decodeURIComponent(readMatch[1])
      this.notifications = this.notifications.map((item) =>
        item.id === id ? { ...item, read: true } : item,
      )
      return this.json(200, { ok: true })
    }
    if (method === 'GET' && path === '/v1/coordenador/home') {
      const pending = [...this.plans.values()]
        .filter((plan) => plan.status === 'draft')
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
      return this.json(200, {
        stats: { plans: this.plans.size, assessments: 0, classes: 0, materials: 0, professors_active: 1 },
        recent_plans: [],
        recent_assessments: [],
        pending_approvals: pending,
        analytics: null,
      })
    }
    if (method === 'GET' && path === '/v1/aluno/home') {
      const published = [...this.plans.values()].filter((plan) => plan.status === 'published')
      return this.json(200, {
        stats: { classes: 1, assessments: 0, grades: 0 },
        recent_assessments: [],
        recent_grades: [],
        upcoming_events: [],
        today: {
          plans: published.map((plan) => ({
            id: plan.id,
            title: plan.info.title,
            subject: plan.info.subject,
            grade: plan.info.grade,
            updated_at: plan.updated_at,
          })),
          materials: [...this.materials.values()]
            .filter((item) => item.status === 'published')
            .map((item) => ({
              id: item.id,
              title: item.title,
              subject: item.subject,
              grade: item.grade,
              updated_at: item.updated_at,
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
      return this.json(200, {
        continue_items: [],
        recent: [],
        upcoming_events: [],
        analytics: null,
        tip: { message: 'Dica mockada.' },
        quick_actions: [],
      })
    }
    const returnMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)\/return$/)
    if (method === 'POST' && returnMatch) {
      const plan = this.plans.get(returnMatch[1])
      const body = payload as { comment?: string }
      const comment = (body.comment ?? '').trim()
      if (!plan) return this.json(404, { error: { code: 'not_found' } })
      if (!comment) return this.json(422, { error: { code: 'validation_failed' } })
      plan.review_comment = comment
      plan.status = 'draft'
      return this.json(200, plan)
    }
    const approveMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)\/approve$/)
    if (method === 'POST' && approveMatch) {
      const plan = this.plans.get(approveMatch[1])
      if (!plan) return this.json(404, { error: { code: 'not_found' } })
      const body = payload as { comment?: string }
      if (body?.comment) plan.review_comment = body.comment
      plan.status = 'published'
      return this.json(200, plan)
    }
    const planMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)$/)
    if (method === 'GET' && planMatch) {
      const plan = this.plans.get(planMatch[1])
      if (!plan) return this.json(404, { error: { code: 'not_found' } })
      return this.json(200, plan)
    }
    const handoffMatch = path.match(/^\/v1\/handoffs\/([^/]+)$/)
    if (method === 'GET' && handoffMatch) {
      const module = decodeURIComponent(handoffMatch[1])
      if (!this.handoff || this.handoff.module !== module) {
        return this.json(404, { error: { code: 'not_found' } })
      }
      return this.json(200, this.handoff)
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
      this.assessments.set(created.id, created)
      return this.json(201, created)
    }
    const assessmentMatch = path.match(/^\/v1\/assessments\/([^/]+)$/)
    if (method === 'GET' && assessmentMatch) {
      const value = this.assessments.get(assessmentMatch[1])
      if (!value) return this.json(404, { error: { code: 'not_found' } })
      return this.json(200, value)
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
      this.materials.set(created.id, created)
      return this.json(201, created)
    }
    const materialMatch = path.match(/^\/v1\/materials\/([^/]+)$/)
    if (method === 'GET' && materialMatch) {
      const value = this.materials.get(materialMatch[1])
      if (!value) return this.json(404, { error: { code: 'not_found' } })
      return this.json(200, value)
    }
    if (method === 'GET' && path === '/v1/reports/summary') {
      return this.json(200, { avg_score: null, at_risk_students: [], hard_topics: [], class_evolution: [] })
    }
    if (method === 'GET' && path === '/v1/reports/bncc-coverage') {
      const bimester = url.searchParams.get('bimester')
      if (bimester && this.coverageByBimester.has(bimester)) {
        return this.json(200, this.coverageByBimester.get(bimester))
      }
      return this.json(200, this.coverage)
    }
    if (method === 'GET' && path === '/v1/lesson-plans') {
      const status = url.searchParams.get('status')
      let items = [...this.plans.values()]
      if (status) {
        items = items.filter((plan) => plan.status === status)
      }
      return this.json(200, { items, total: items.length })
    }
    if (method === 'GET' && path === '/v1/calendar/events') {
      return this.json(200, { items: [] })
    }
    if (method === 'GET' && path === '/v1/classes') {
      return this.json(200, { items: [] })
    }
    return this.json(404, {
      error: { code: 'not_found', message: `rota mock não implementada: ${method} ${path}` },
    })
  }
}

/** Rotas do ciclo pedagógico que o mock E2E e o backend HTTP devem cobrir. */
export const CYCLE_BACKEND_ROUTES = [
  'POST /v1/lesson-plans/{id}/approve',
  'POST /v1/lesson-plans/{id}/return',
  'GET /v1/coordenador/home',
  'GET /v1/aluno/home',
  'GET /v1/reports/bncc-coverage',
  'GET /v1/notifications',
  'PATCH /v1/notifications/{id}/read',
  'POST /v1/assessments/from-handoff',
  'POST /v1/materials/from-handoff',
  'GET /v1/handoffs/{module}',
] as const
