import type { Page, Request } from '@playwright/test'

import type { Coverage, HandoffSeed, Material, Notification, Plan, User } from './factories'
import { USERS } from './factories'
import { ALL_MODULES, dispatchMock, type MockState } from './handlers'
import { newLiveState, type Quiz } from './quizHandlers'

export { readyQuiz } from './quizHandlers'

export { draftPlan, publishedMaterial } from './factories'
export { CYCLE_BACKEND_ROUTES } from './contractFields'

/** API in-memory interceptada em `/v1/**` — contrato lido do frontend e dos DTOs. */
export class DidaxApi {
  private state: MockState = {
    plans: new Map(),
    assessments: new Map(),
    materials: new Map(),
    notifications: [],
    session: null,
    handoff: null,
    coverage: { covered: [], covered_count: 0, plan_count: 0 },
    coverageByBimester: new Map(),
    invites: new Map(),
    invitedAccounts: new Map(),
    deniedLogins: new Map(),
    acceptCalls: 0,
    generations: [],
    patches: [],
    live: newLiveState(),
    modules: [...ALL_MODULES],
    features: [],
    suspended: false,
  }

  /** SPEC-022 MD-16: suspende a escola; a próxima chamada autenticada recebe 403. */
  suspendSchool(): void {
    this.state.suspended = true
  }

  /** SPEC-022: módulos ligados na escola (o padrão é todos). */
  setModules(modules: string[]): void {
    this.state.modules = [...modules]
  }

  /** SPEC-023 D-07: feature flags da escola (ex.: literacy_writing). */
  setFeatures(features: string[]): void {
    this.state.features = [...features]
  }

  /** SPEC-020: quiz pronto para jogar. */
  seedQuiz(quiz: Quiz): void {
    this.state.live.quizzes.set(quiz.id, structuredClone(quiz))
  }

  /** SPEC-020: corpos de PATCH recebidos pelo editor do quiz. */
  get quizPatches() {
    return this.state.live.quizPatches
  }

  /** Pedidos de geração recebidos (FR-38/FR-45). */
  get generations() {
    return this.state.generations
  }

  /** Corpos de PATCH recebidos do editor. */
  get patches() {
    return this.state.patches
  }

  /** Convite pendente (SPEC-015). O token vai no fragmento da URL `/convite#token=…`. */
  seedInvite(token: string, user: User, login: string, schoolName = 'Escola A'): void {
    this.state.invites.set(token, { login, school_name: schoolName, user: { ...user }, used: false })
  }

  /** Conta com senha certa mas acesso negado (US-04, SC-03). */
  denyLogin(login: string, code: 'account_disabled' | 'school_suspended' | 'guardian_portal_unavailable'): void {
    this.state.deniedLogins.set(login.toLowerCase(), code)
  }

  /** Chamadas de aceite recebidas — prova que a validação do cliente barrou o envio. */
  get acceptCalls(): number {
    return this.state.acceptCalls
  }

  seedPlan(plan: Plan): void {
    this.state.plans.set(plan.id, structuredClone(plan))
  }

  seedNotification(item: Notification): void {
    this.state.notifications.push({ ...item })
  }

  seedHandoff(seed: HandoffSeed, module = 'avaliacoes'): void {
    this.state.handoff = { module, seed: structuredClone(seed) }
  }

  seedMaterial(item: Material): void {
    this.state.materials.set(item.id, structuredClone(item))
  }

  seedCoverage(covered: { code: string; description: string; plan_count: number }[]): void {
    this.state.coverage = {
      covered,
      covered_count: covered.length,
      plan_count: covered[0]?.plan_count ?? 0,
    }
  }

  seedCoverageForBimester(
    bimester: string,
    covered: { code: string; description: string; plan_count: number }[],
  ): void {
    this.state.coverageByBimester.set(bimester, {
      covered,
      covered_count: covered.length,
      plan_count: covered[0]?.plan_count ?? 0,
    })
  }

  /** Pré-autentica o mock para o boot via refresh — evita login UI em testes que não exercitam auth. */
  seedSession(email: string): void {
    const account = USERS[email]
    if (!account) throw new Error(`conta mock desconhecida: ${email}`)
    this.state.session = { ...account.user }
  }

  /** Invalida a sessão do mock (próximo refresh/API autenticada falha). */
  expireSession(): void {
    this.state.session = null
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
    const result = dispatchMock(this.state, request)
    return {
      status: result.status,
      json: result.body ? JSON.parse(result.body) : null,
    }
  }

  async install(page: Page): Promise<void> {
    await page.context().route('**/v1/**', async (route) => {
      try {
        const result = dispatchMock(this.state, route.request())
        await route.fulfill({
          status: result.status,
          contentType: result.contentType ?? 'application/json',
          headers: result.headers,
          body: result.body ?? '',
        })
      } catch {
        await route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: '{"error":{"code":"internal"}}',
        })
      }
    })
  }
}
