import type { Page, Request } from '@playwright/test'

import {
  type Assessment,
  type Coverage,
  type HandoffSeed,
  type Material,
  type Notification,
  type Plan,
  type User,
  USERS,
  newId,
} from './factories'

export { draftPlan, publishedMaterial } from './factories'
export { CYCLE_BACKEND_ROUTES } from './contractFields'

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
  /** Contas criadas pelo aceite de convite (login → senha + usuário). */
  private invitedAccounts = new Map<string, { password: string; user: User }>()
  private invites = new Map<string, { login: string; school_name: string; user: User; used: boolean }>()
  /** Turmas e pessoas da escola (SPEC-017): a coordenação gere. */
  private classes = new Map<string, { id: string; name: string; grade?: string; subject?: string; owner_id: string; students: { id: string; name: string; email?: string; created_at: string }[]; created_at: string; updated_at: string }>()
  people = {
    professor: [{ id: 'usr_ana', name: 'Ana', login: 'ana@escola.didax', role: 'professor', status: 'active' }],
    aluno: [{ id: 'stu_bia', name: 'Beatriz Lima', login: 'bia.lima.9a', role: 'aluno', status: 'active' }],
  } as Record<string, { id: string; name: string; login: string; role: string; status: string }[]>
  classCalls: { method: string; path: string; body: unknown }[] = []

  seedClass(id: string, name: string, ownerId = 'usr_ana', students: { id: string; name: string }[] = []): void {
    const now = '2026-11-07T12:00:00Z'
    this.classes.set(id, { id, name, owner_id: ownerId, students: students.map((st) => ({ ...st, created_at: now })), created_at: now, updated_at: now })
  }

  /** Contas com senha certa mas acesso negado (account_disabled / school_suspended). */
  private deniedLogins = new Map<string, string>()

  denyLogin(login: string, code: 'account_disabled' | 'school_suspended'): void {
    this.deniedLogins.set(login.toLowerCase(), code)
  }

  /** Chamadas de aceite recebidas — para provar que a validação do cliente barrou o envio. */
  acceptCalls = 0

  /** Convite pendente (SPEC-015). O token vai no fragmento da URL `/convite#token=…`. */
  seedInvite(token: string, user: User, login: string, schoolName = 'Escola A'): void {
    this.invites.set(token, { login, school_name: schoolName, user: { ...user }, used: false })
  }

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

  /** Invalida a sessão do mock (próximo refresh/API autenticada falha). */
  expireSession(): void {
    this.session = null
  }

  /**
   * Resposta do mock sem browser — usada pelo contrato de shape em ciclo_contrato.spec.ts.
   */
  respond(method: string, pathWithQuery: string, body?: unknown): { status: number; json: unknown } {
    const url = pathWithQuery.startsWith('http')
      ? pathWithQuery
      : `http://127.0.0.1${pathWithQuery.startsWith('/') ? '' : '/'}${pathWithQuery}`
    const request = {
      url: () => url,
      method: () => method,
      postDataJSON: () => {
        if (body === undefined) throw new Error('no body')
        return body
      },
    } as Request
    const result = this.dispatch(request)
    return {
      status: result.status,
      json: result.body ? JSON.parse(result.body) : null,
    }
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

  private classesRoute(method: string, path: string, url: URL, body: any) {
    const role = this.session?.role
    const isCoord = role === 'coordenador' || role === 'administrador'
    const forbidden = () => this.json(403, { error: { code: 'forbidden', message: 'turmas são geridas pela coordenação da escola' } })
    if (method !== 'GET') this.classCalls.push({ method, path, body })
    if (method === 'GET' && path === '/v1/school/people') {
      if (!isCoord) return forbidden()
      return this.json(200, { items: this.people[url.searchParams.get('role') ?? ''] ?? [] })
    }
    const visible = [...this.classes.values()].filter((c) =>
      isCoord ? true : role === 'aluno' ? c.students.some((st) => st.id === this.session?.id) : c.owner_id === this.session?.id,
    )
    if (method === 'GET' && path === '/v1/classes') return this.json(200, { items: visible })
    if (method === 'POST' && path === '/v1/classes') {
      if (!isCoord) return forbidden()
      if (!body?.name?.trim()) return this.json(422, { error: { code: 'validation_failed', message: 'nome da turma é obrigatório' } })
      if (!body?.owner_id) return this.json(422, { error: { code: 'validation_failed', message: 'escolha o professor responsável' } })
      const id = `cls_${newId().slice(0, 8)}`
      this.seedClass(id, body.name, body.owner_id)
      Object.assign(this.classes.get(id)!, { grade: body.grade, subject: body.subject })
      return this.json(201, this.classes.get(id))
    }
    const m = path.match(/^\/v1\/classes\/([^/]+)(\/students(?:\/([^/]+))?|\/attendance)?$/)
    if (!m) return this.json(404, { error: { code: 'not_found', message: 'rota mock' } })
    const c = this.classes.get(decodeURIComponent(m[1]))
    if (!c || !visible.includes(c)) return this.json(404, { error: { code: 'not_found', message: 'turma não encontrada' } })
    if (m[2] === '/attendance') return this.json(200, { items: [] })
    if (method === 'GET' && !m[2]) return this.json(200, c)
    if (!isCoord) return forbidden()
    if (method === 'PATCH' && !m[2]) {
      Object.assign(c, { name: body.name ?? c.name, grade: body.grade ?? c.grade, subject: body.subject ?? c.subject, owner_id: body.owner_id ?? c.owner_id })
      return this.json(200, c)
    }
    if (method === 'DELETE' && !m[2]) {
      if (c.students.length) return this.json(409, { error: { code: 'conflict', message: 'a turma tem alunos: remova-os antes de excluir' } })
      this.classes.delete(c.id)
      return { status: 204, contentType: 'application/json', body: '' }
    }
    if (method === 'POST' && m[2] === '/students') {
      const now = '2026-11-07T12:00:00Z'
      if (body?.user_id) {
        const p = this.people.aluno.find((x) => x.id === body.user_id)
        if (!p) return this.json(422, { error: { code: 'validation_failed', message: 'aluno não encontrado nesta escola' } })
        c.students.push({ id: p.id, name: p.name, created_at: now })
        return this.json(201, c)
      }
      if (!body?.name?.trim()) return this.json(422, { error: { code: 'validation_failed', message: 'nome é obrigatório' } })
      const login = body.email || body.username || `${body.name.toLowerCase().split(' ').join('.')}.${c.name.toLowerCase().replace(/[^a-z0-9]/g, '')}`
      const id = `stu_${newId().slice(0, 6)}`
      this.people.aluno.push({ id, name: body.name, login, role: 'aluno', status: 'pending' })
      c.students.push({ id, name: body.name, email: body.email || undefined, created_at: now })
      return this.json(201, {
        ...c,
        invite: { login, name: body.name, link: `http://127.0.0.1:5173/convite#token=tok-${id}`, expires_at: '2026-11-21T12:00:00Z' },
      })
    }
    if (method === 'DELETE' && m[3]) {
      c.students = c.students.filter((st) => st.id !== decodeURIComponent(m[3]))
      return this.json(200, c)
    }
    return this.json(404, { error: { code: 'not_found', message: 'rota mock' } })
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
    if (method === 'POST' && path === '/v1/auth/invites/inspect') {
      const body = payload as { token?: string }
      const invite = this.invites.get(body?.token ?? '')
      if (!invite || invite.used) {
        return this.json(404, { error: { code: 'not_found', message: 'convite inválido ou expirado' } })
      }
      return this.json(200, {
        name: invite.user.name,
        login: invite.login,
        school_name: invite.school_name,
        expires_at: '2026-11-24T09:00:00Z',
      })
    }
    if (method === 'POST' && path === '/v1/auth/invites/accept') {
      this.acceptCalls++
      const body = payload as { token?: string; password?: string }
      const invite = this.invites.get(body?.token ?? '')
      if (!invite || invite.used) {
        return this.json(404, { error: { code: 'not_found', message: 'convite inválido ou expirado' } })
      }
      if ([...(body.password ?? '')].length < 8) {
        return this.json(400, {
          error: { code: 'validation_failed', message: 'a senha precisa ter pelo menos 8 caracteres' },
        })
      }
      invite.used = true
      this.invitedAccounts.set(invite.login.toLowerCase(), { password: body.password ?? '', user: invite.user })
      return { status: 204, contentType: 'application/json', body: '' }
    }
    if (method === 'POST' && path === '/v1/auth/login') {
      const body = payload as { login?: string; email?: string; password?: string }
      const identifier = (body.login ?? body.email ?? '').trim().toLowerCase()
      const account = USERS[identifier] ?? this.invitedAccounts.get(identifier)
      if (!account || account.password !== body.password) {
        return this.json(401, { error: { code: 'unauthenticated', message: 'credencial inválida' } })
      }
      const denied = this.deniedLogins.get(identifier)
      if (denied) {
        return this.json(403, { error: { code: denied, message: 'acesso negado' } })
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
    if (path === '/v1/classes' || path.startsWith('/v1/classes/') || path === '/v1/school/people') {
      return this.classesRoute(method, path, url, payload)
    }
    return this.json(404, {
      error: { code: 'not_found', message: `rota mock não implementada: ${method} ${path}` },
    })
  }
}



