import type { Page, Request } from '@playwright/test'

/** Campos lidos de backend/internal/httpapi/backoffice.go (DTOs). */
export const BACKOFFICE_ROUTES = [
  'GET /v1/backoffice/dashboard',
  'POST /v1/backoffice/auth/login',
  'POST /v1/backoffice/auth/logout',
  'GET /v1/backoffice/auth/me',
  'GET /v1/backoffice/schools',
  'POST /v1/backoffice/schools',
  'GET /v1/backoffice/schools/{id}',
  'PATCH /v1/backoffice/schools/{id}',
  'POST /v1/backoffice/schools/{id}/suspend',
  'POST /v1/backoffice/schools/{id}/activate',
  'GET /v1/backoffice/schools/{id}/users',
  'POST /v1/backoffice/schools/{id}/users',
  'GET /v1/backoffice/schools/{id}/classes',
  'POST /v1/backoffice/schools/{id}/import',
  'POST /v1/backoffice/users/{id}/invite',
  'POST /v1/backoffice/users/{id}/disable',
  'POST /v1/backoffice/users/{id}/enable',
  'GET /v1/backoffice/audit',
  'GET /v1/backoffice/schools/{id}/modules',
  'PATCH /v1/backoffice/schools/{id}/modules',
  'PATCH /v1/backoffice/schools/{id}/teacher-limit',
  'GET /v1/backoffice/fair-use',
  'PUT /v1/backoffice/fair-use/threshold',
  'GET /v1/backoffice/ops/summary',
  'GET /v1/backoffice/credits',
] as const

/** SPEC-022 UJ-02: GET /fair-use (boFairUseJSON). */
export const FAIR_USE_KEYS = ['period', 'current', 'periods', 'threshold_micro_usd', 'cost_micro_usd', 'calls', 'people', 'schools'] as const

type FairUsePerson = {
  school_id: string; school_name: string; user_id: string; name: string; role: string
  calls: number; unpriced: number; cost_micro_usd: number; over?: boolean
  features: { feature: string; calls: number; cost_micro_usd: number }[]
}

export const SCHOOL_KEYS = ['id', 'name', 'legal_name', 'cnpj', 'address', 'contact', 'status', 'users', 'pending', 'active', 'students', 'classes', 'modules', 'teachers_active', 'teachers_pending', 'teacher_limit'] as const
/** SPEC-022 MD-40: GET/PATCH /schools/{id}/modules (boModulesJSON). */
export const MODULES_KEYS = ['school_id', 'modules', 'version', 'hidden', 'packages', 'cache_seconds', 'teacher_limit', 'teachers_active', 'teachers_pending'] as const

const ALL_MODULES = ['engajamento', 'familia', 'vida_escolar', 'fluencia']
/** Níveis em escada (MD-03), como o backend; a Fluência é vendida à parte. */
const PACKAGES: Record<string, string[]> = {
  essencial: [],
  engajamento: ['engajamento', 'familia'],
  vida_escolar: ['engajamento', 'familia', 'vida_escolar'],
}
const sortModules = (list: string[]) => ALL_MODULES.filter((m) => list.includes(m))
export const DASHBOARD_KEYS = [
  'generated_at', 'schools', 'active_schools', 'users', 'active_users', 'pending_users',
  'activation_rate', 'active_7d', 'ai_7d', 'ai_30d', 'cost_30d_micro_usd', 'cost_7d_micro_usd', 'cost_prev_7d_micro_usd', 'month_start', 'cost_month_micro_usd', 'ai_month', 'unpriced_30d', 'ai_by_day', 'ai_by_model', 'ai_by_feature', 'per_school',
  'expiring_invites', 'low_activation',
] as const
export const IMPORT_KEYS = ['school_id', 'dry_run', 'errors', 'users', 'classes', 'enrollments'] as const

type Profile = {
  name: string
  legal_name: string
  cnpj: string
  address: { cep: string; street: string; number: string; complement: string; district: string; city: string; uf: string }
  contact: { name: string; email: string; phone: string }
}
type School = Profile & { id: string; status: string; created_at: string; modules: string[]; modules_version: number; teacher_limit: number }

const EMPTY_PROFILE: Omit<Profile, 'name'> = {
  legal_name: '',
  cnpj: '',
  address: { cep: '', street: '', number: '', complement: '', district: '', city: '', uf: '' },
  contact: { name: '', email: '', phone: '' },
}
type User = { id: string; name: string; role: string; login: string; username?: string; status: string; classes: string[]; school: string }

const PARTICLES = new Set(['de', 'da', 'do', 'das', 'dos', 'e'])

/** Espelho simplificado do backend: usuário "nome.sobrenome", sem acento nem partícula. */
export function nameSurname(name: string): string {
  const words = name
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .split(/\s+/)
    .map((w) => w.replace(/[^a-z0-9]/g, ''))
    .filter(Boolean)
  while (words.length > 1 && PARTICLES.has(words[words.length - 1])) words.pop()
  return words.length > 1 ? `${words[0]}.${words[words.length - 1]}` : (words[0] ?? '')
}

const OPERATOR = { email: 'ops@didax.com.br', password: 'senha-operador', id: 'opr_1', name: 'Operadora Didax' }
const TOKEN = 'mock-operator-token'

/**
 * Backoffice em memória. A importação lê o multipart: arquivo com a turma
 * "9Z" simula um erro de validação; senão cria os alunos/professores listados.
 */
export class BackofficeApi {
  private schools = new Map<string, School>()
  private users: User[] = []
  private audit: { at: string; operator_email: string; action: string; school_id?: string; target?: string; detail?: string }[] = []
  private loggedIn = false
  importCalls: { dryRun: boolean }[] = []
  addUserCalls: Record<string, unknown>[] = []
  /** Painel servido em GET /dashboard; semeado pelo teste (formato do DTO). */
  dashboard: Record<string, unknown> = emptyDashboard()

  /** Uso justo (UJ-02): pessoas com custo no mês e limite do alerta. */
  fairUsePeople: FairUsePerson[] = []
  fairUseThreshold = 15_000_000

  /** Saldo pré-pago na Anthropic (GET /credits, campo anthropic). Sem check nem topups = nunca conferido. */
  anthropic: Record<string, unknown> = { micro_usd_per_credit: 10_000, topups: [], committed_unspent_micro_usd: 0, available_micro_usd: 0, below_committed: false }
  /** Falhas 5xx em GET /ops/summary (Início e Sistema). */
  opsErrors = 0

  /** Corpos recebidos em POST/PATCH de escola — provam o que o formulário enviou. */
  schoolWrites: Record<string, unknown>[] = []

  /** Conteúdo que fica oculto ao desligar cada módulo (MD-42). */
  hidden = { materials: 0, quizzes: 0, open_live_sessions: 0, guardian_links: 0, fluency_tasks: 0 }
  /** Corpos recebidos em PATCH de módulos. */
  moduleWrites: Record<string, unknown>[] = []

  seedSchool(id: string, name: string, status = 'active', profile: Partial<Profile> = {}, modules: string[] = ALL_MODULES): void {
    this.schools.set(id, {
      ...structuredClone(EMPTY_PROFILE), name, ...profile, id, status, created_at: '2026-11-07T12:00:00Z',
      modules: [...modules], modules_version: 0, teacher_limit: 0,
    })
  }

  /** Simula outra pessoa salvando os módulos: a versão da tela fica velha. */
  bumpModulesVersion(id: string): void {
    this.schools.get(id)!.modules_version++
  }

  /** Mesma regra do backend: só confere presença e formato básico. */
  private profileErrors(body: any): { field: string; reason: string }[] {
    const errs: { field: string; reason: string }[] = []
    const need = (field: string, v: unknown) => {
      if (!String(v ?? '').trim()) errs.push({ field, reason: 'required' })
    }
    need('name', body?.name)
    need('legal_name', body?.legal_name)
    if (!/^\d{14}$/.test(body?.cnpj ?? '')) errs.push({ field: 'cnpj', reason: 'invalid' })
    if (!/^\d{8}$/.test(body?.address?.cep ?? '')) errs.push({ field: 'cep', reason: 'invalid' })
    need('street', body?.address?.street)
    need('number', body?.address?.number)
    need('district', body?.address?.district)
    need('city', body?.address?.city)
    need('uf', body?.address?.uf)
    need('contact_name', body?.contact?.name)
    need('contact_email', body?.contact?.email)
    if (!/^\d{10,11}$/.test(body?.contact?.phone ?? '')) errs.push({ field: 'contact_phone', reason: 'invalid' })
    return errs
  }

  seedUser(user: User): void {
    this.users.push({ ...user })
  }

  /** Simula expiração: a próxima chamada autenticada recebe 401. */
  expire(): void {
    this.loggedIn = false
  }

  async install(page: Page): Promise<void> {
    await page.context().route('**/v1/backoffice/**', async (route) => {
      const r = this.dispatch(route.request())
      await route.fulfill({ status: r.status, contentType: 'application/json', body: r.body ?? '' })
    })
  }

  respond(method: string, path: string, body?: unknown, auth = true): { status: number; json: unknown } {
    const req = {
      url: () => `http://127.0.0.1${path}`,
      method: () => method,
      headers: () => (auth ? { authorization: `Bearer ${TOKEN}` } : {}),
      postData: () => (body === undefined ? null : JSON.stringify(body)),
      postDataJSON: () => body,
    } as unknown as Request
    if (auth) this.loggedIn = true
    const r = this.dispatch(req)
    return { status: r.status, json: r.body ? JSON.parse(r.body) : null }
  }

  private json(status: number, payload: unknown) {
    return { status, body: JSON.stringify(payload) }
  }

  private err(status: number, code: string, message: string) {
    return this.json(status, { error: { code, message } })
  }

  private stats(s: School) {
    const us = this.users.filter((u) => u.school === s.id)
    const classes = new Set(us.flatMap((u) => u.classes))
    const { modules_version: _v, ...rest } = s
    const profs = us.filter((u) => u.role === 'professor')
    return {
      ...rest,
      teachers_active: profs.filter((u) => u.status === 'active').length,
      teachers_pending: profs.filter((u) => u.status === 'pending').length,
      users: us.length,
      pending: us.filter((u) => u.status === 'pending').length,
      active: us.filter((u) => u.status === 'active').length,
      disabled: us.filter((u) => u.status === 'disabled').length,
      students: us.filter((u) => u.role === 'aluno').length,
      classes: classes.size,
    }
  }

  private modulesView(s: School) {
    const st = this.stats(s)
    return {
      school_id: s.id, modules: [...s.modules], version: s.modules_version, hidden: { ...this.hidden },
      packages: PACKAGES, cache_seconds: 60,
      teacher_limit: s.teacher_limit, teachers_active: st.teachers_active, teachers_pending: st.teachers_pending,
    }
  }

  /** SPEC-022 LP-04: professor novo no limite é recusado como na API. */
  private teacherLimitError(s: School) {
    const st = this.stats(s)
    const used = st.teachers_active + st.teachers_pending
    if (!s.teacher_limit || used < s.teacher_limit) return null
    return this.err(422, 'teacher_limit_reached', `A escola chegou ao limite de ${s.teacher_limit} ${s.teacher_limit === 1 ? 'professor' : 'professores'} do plano (${used} ocupados). Para aumentar, fale com o Didax.`)
  }

  /** Módulos atuais da escola, para o teste conferir o que foi gravado. */
  modulesOf(id: string): string[] {
    return [...(this.schools.get(id)?.modules ?? [])]
  }

  private fairUseView() {
    const people = this.fairUsePeople
      .map((p) => ({ ...p, over: p.cost_micro_usd > this.fairUseThreshold }))
      .sort((a, b) => b.cost_micro_usd - a.cost_micro_usd)
    const bySchool = new Map<string, { school_id: string; school_name: string; calls: number; cost_micro_usd: number; people: number; over: number }>()
    for (const p of people) {
      const s = bySchool.get(p.school_id) ?? { school_id: p.school_id, school_name: p.school_name, calls: 0, cost_micro_usd: 0, people: 0, over: 0 }
      s.calls += p.calls
      s.cost_micro_usd += p.cost_micro_usd
      s.people++
      if (p.over) s.over++
      bySchool.set(p.school_id, s)
    }
    return {
      period: '2026-12', current: true, periods: ['2026-12', '2026-11'], threshold_micro_usd: this.fairUseThreshold,
      cost_micro_usd: people.reduce((n, p) => n + p.cost_micro_usd, 0), calls: people.reduce((n, p) => n + p.calls, 0),
      people, schools: [...bySchool.values()],
    }
  }

  private log(action: string, school_id?: string, target?: string, detail?: string) {
    this.audit.unshift({ at: new Date().toISOString(), operator_email: OPERATOR.email, action, school_id, target, detail })
  }

  private dispatch(request: Request): { status: number; body?: string } {
    const url = new URL(request.url())
    const path = url.pathname
    const method = request.method()
    let body: any
    try {
      body = request.postDataJSON()
    } catch {
      body = undefined
    }

    if (method === 'POST' && path === '/v1/backoffice/auth/login') {
      if (body?.email !== OPERATOR.email || body?.password !== OPERATOR.password) {
        return this.err(401, 'unauthenticated', 'e-mail ou senha inválidos')
      }
      this.loggedIn = true
      this.log('login', undefined, OPERATOR.email)
      return this.json(200, {
        access_token: TOKEN,
        expires_at: new Date(Date.now() + 30 * 60_000).toISOString(),
        operator: { id: OPERATOR.id, email: OPERATOR.email, name: OPERATOR.name },
      })
    }
    const auth = request.headers()['authorization']
    if (!this.loggedIn || auth !== `Bearer ${TOKEN}`) {
      return this.err(401, 'unauthenticated', 'sessão de operador inválida')
    }
    if (method === 'POST' && path === '/v1/backoffice/auth/logout') {
      this.loggedIn = false
      return { status: 204 }
    }
    if (method === 'GET' && path === '/v1/backoffice/dashboard') {
      return this.json(200, this.dashboard)
    }
    if (method === 'GET' && path === '/v1/backoffice/schools') {
      return this.json(200, { items: [...this.schools.values()].map((s) => this.stats(s)) })
    }
    if (method === 'POST' && path === '/v1/backoffice/schools') {
      this.schoolWrites.push(body)
      if (!/^sch_[a-z0-9_-]{1,44}$/.test(body?.id ?? '')) return this.err(422, 'validation_failed', 'ID da escola inválido')
      const errs = this.profileErrors(body)
      if (errs.length) return this.json(422, { error: { code: 'validation_failed', message: 'cadastro incompleto', details: errs } })
      if (this.schools.has(body.id)) return this.err(409, 'conflict', 'escola já existe')
      if ([...this.schools.values()].some((x) => x.cnpj === body.cnpj)) {
        return this.err(409, 'conflict', 'já existe uma escola com este CNPJ')
      }
      const { id: _id, package: pkg = 'essencial', fluency = false, ...profile } = body
      if (!(pkg in PACKAGES)) return this.err(422, 'validation_failed', `nível de módulos desconhecido: ${pkg}`)
      this.seedSchool(body.id, body.name, 'active', profile, sortModules(fluency ? [...PACKAGES[pkg], 'fluencia'] : PACKAGES[pkg]))
      this.log('escola.criar', body.id, body.id, body.name)
      return this.json(201, this.stats(this.schools.get(body.id)!))
    }
    let m = path.match(/^\/v1\/backoffice\/schools\/([^/]+)(\/.*)?$/)
    if (m) {
      const school = this.schools.get(decodeURIComponent(m[1]))
      if (!school) return this.err(404, 'not_found', 'escola não encontrada')
      const sub = m[2] ?? ''
      if (method === 'GET' && sub === '') return this.json(200, this.stats(school))
      if (method === 'GET' && sub === '/modules') return this.json(200, this.modulesView(school))
      if (method === 'PATCH' && sub === '/modules') {
        this.moduleWrites.push(body)
        if (!Array.isArray(body?.modules) || typeof body?.version !== 'number') {
          return this.err(422, 'validation_failed', 'informe a lista completa de módulos e a versão lida')
        }
        if (body.modules.some((m: string) => !ALL_MODULES.includes(m))) return this.err(422, 'validation_failed', 'módulo desconhecido')
        if (body.version !== school.modules_version) {
          return this.err(409, 'version_conflict', 'os módulos da escola foram alterados por outra pessoa; recarregue a página')
        }
        const before = school.modules.join(', ') || 'nenhum (Essencial)'
        school.modules = sortModules(body.modules)
        school.modules_version++
        this.log('modulos.alterar', school.id, school.id, `módulos: ${before} → ${school.modules.join(', ') || 'nenhum (Essencial)'}`)
        return this.json(200, this.modulesView(school))
      }
      if (method === 'PATCH' && sub === '') {
        this.schoolWrites.push(body)
        const errs = this.profileErrors(body)
        if (errs.length) return this.json(422, { error: { code: 'validation_failed', message: 'cadastro incompleto', details: errs } })
        const { id: _id, ...profile } = body
        Object.assign(school, profile)
        this.log('escola.editar', school.id, school.id)
        return this.json(200, this.stats(school))
      }
      if (method === 'POST' && (sub === '/suspend' || sub === '/activate')) {
        school.status = sub === '/suspend' ? 'suspended' : 'active'
        this.log(sub === '/suspend' ? 'escola.suspender' : 'escola.reativar', school.id, school.id)
        return this.json(200, this.stats(school))
      }
      if (method === 'PATCH' && sub === '/teacher-limit') {
        const n = body?.teacher_limit
        if (!Number.isInteger(n) || n < 0 || n > 100000) return this.err(422, 'validation_failed', 'limite inválido')
        const before = school.teacher_limit
        school.teacher_limit = n
        const label = (v: number) => (v === 0 ? 'sem limite' : String(v))
        this.log('professores.limite', school.id, school.id, `limite de professores: ${label(before)} → ${label(n)}`)
        return this.json(200, this.modulesView(school))
      }
      if (method === 'POST' && sub === '/users') {
        this.addUserCalls.push(body)
        if (body?.role === 'professor') {
          const limitErr = this.teacherLimitError(school)
          if (limitErr) return limitErr
        }
        if (!String(body?.name ?? '').trim()) return this.err(422, 'validation_failed', 'nome é obrigatório')
        if (body.role === 'aluno' && !(body.class_ids ?? []).length) {
          return this.err(422, 'validation_failed', 'aluno precisa de pelo menos uma turma')
        }
        const email = String(body.email ?? '').trim().toLowerCase()
        if (!email && body.role !== 'aluno') return this.err(422, 'validation_failed', `${body.role} precisa de email ou usuario`)
        // Usuário obrigatório, gerado do nome; homônimo ganha sufixo.
        const base = nameSurname(String(body.name))
        let username = base
        for (let i = 2; this.users.some((u) => u.username === username || u.login === username); i++) username = `${base}${i}`
        const login = email || username
        if (this.users.some((u) => u.login === login)) return this.err(409, 'conflict', 'esta pessoa já está cadastrada')
        this.users.push({ id: `usr_${login}`, name: body.name, role: body.role, login, username, status: 'pending', classes: [], school: school.id })
        this.log('usuario.adicionar', school.id, login)
        return this.json(201, {
          login,
          username,
          name: body.name,
          link: `http://127.0.0.1:5173/convite#token=novo-${login}`,
          expires_at: '2026-11-21T12:00:00Z',
        })
      }
      if (method === 'GET' && sub === '/users') {
        return this.json(200, { items: this.users.filter((u) => u.school === school.id).map(({ school: _s, ...u }) => u) })
      }
      if (method === 'GET' && sub === '/classes') {
        const names = [...new Set(this.users.filter((u) => u.school === school.id).flatMap((u) => u.classes))]
        return this.json(200, {
          items: names.map((n, i) => ({
            id: `cls_${i}`,
            name: n,
            owner_name: this.users.find((u) => u.role === 'professor' && u.school === school.id)?.name ?? '',
            students: this.users.filter((u) => u.role === 'aluno' && u.classes.includes(n)).length,
          })),
        })
      }
      if (method === 'POST' && sub === '/import') return this.importMock(school, request.postDataBuffer()?.toString('utf8') ?? '')
    }
    m = path.match(/^\/v1\/backoffice\/users\/([^/]+)\/(invite|disable|enable)$/)
    if (m && method === 'POST') {
      const user = this.users.find((u) => u.id === decodeURIComponent(m![1]))
      if (!user) return this.err(404, 'not_found', 'usuário não encontrado')
      if (m[2] === 'invite') {
        this.log('convite.emitir', user.school, user.login)
        return this.json(200, {
          login: user.login,
          name: user.name,
          link: `http://127.0.0.1:5173/convite#token=reemitido-${user.id}`,
          expires_at: '2026-11-21T12:00:00Z',
        })
      }
      user.status = m[2] === 'disable' ? 'disabled' : 'pending'
      this.log(m[2] === 'disable' ? 'usuario.desativar' : 'usuario.reativar', user.school, user.login)
      return this.json(200, { id: user.id, status: user.status })
    }
    // Página de créditos: o mínimo para abrir as abas (o consumo não é simulado).
    if (method === 'GET' && path === '/v1/backoffice/credits') {
      return this.json(200, { period: '2026-12', anthropic: this.anthropic })
    }
    if (method === 'GET' && path === '/v1/backoffice/ops/summary') {
      return this.json(200, {
        errors_total: this.opsErrors, groups: [], client_errors: [], client_errors_total: 0, dropped_events: 0,
        database: { ok: true, latency_ms: 1 }, uptime_seconds: 60, started_at: new Date().toISOString(), version: '',
      })
    }
    if (method === 'GET' && path === '/v1/backoffice/fair-use') return this.json(200, this.fairUseView())
    if (method === 'PUT' && path === '/v1/backoffice/fair-use/threshold') {
      const usd = body?.threshold_usd
      if (typeof usd !== 'number' || usd < 1 || usd > 10000) return this.err(422, 'validation_failed', 'o limite do alerta deve ficar entre US$ 1 e US$ 10.000 por mês')
      this.fairUseThreshold = Math.round(usd * 1e6)
      this.log('uso_justo.limite', undefined, 'uso_justo')
      return this.json(200, this.fairUseView())
    }
    if (method === 'GET' && path === '/v1/backoffice/audit') {
      const schoolId = url.searchParams.get('school_id')
      return this.json(200, { items: this.audit.filter((a) => !schoolId || a.school_id === schoolId) })
    }
    return this.err(404, 'not_found', `rota mock não implementada: ${method} ${path}`)
  }

  private importMock(school: School, multipart: string) {
    const dryRun = /name="dry_run"\r\n\r\ntrue/.test(multipart)
    this.importCalls.push({ dryRun })
    const base = { school_id: school.id, dry_run: dryRun, errors: [] as unknown[], users: [] as unknown[], classes: [] as unknown[], enrollments: 0 }
    if (multipart.includes(';9Z')) {
      return this.json(200, {
        ...base,
        errors: [{ file: 'usuarios.csv', line: 2, message: 'turma "9Z" não está em turmas.csv nem cadastrada na escola' }],
      })
    }
    // Linhas "papel;nome;email;usuario;turmas" de usuarios.csv.
    const rows = multipart
      .split(/\r?\n/)
      .filter((l) => /^(professor|aluno|coordenador);/.test(l))
      .map((l) => l.split(';'))
    const users = rows.map((r, i) => {
      const username = r[3] || nameSurname(r[1])
      const login = r[2] || username
      return { line: i + 2, role: r[0], name: r[1], login, username, classes: r[4] ? r[4].split('|') : [] }
    })
    const enrollments = users.filter((u) => u.role === 'aluno').reduce((n, u) => n + u.classes.length, 0)
    if (dryRun) {
      return this.json(200, {
        ...base,
        users: users.map((u) => ({ line: u.line, role: u.role, name: u.name, login: u.login, username: u.username, outcome: 'seria criado' })),
        classes: [{ line: 2, code: '5A', name: '5º ano A', outcome: 'seria criada' }],
        enrollments,
      })
    }
    for (const u of users) {
      this.users.push({ id: `usr_${u.login}`, name: u.name, role: u.role, login: u.login, username: u.username, status: 'pending', classes: u.classes.map(() => '5º ano A'), school: school.id })
    }
    this.log('importacao', school.id, school.id, `${users.length} usuário(s)`)
    return this.json(200, {
      ...base,
      users: users.map((u) => ({
        line: u.line,
        role: u.role,
        name: u.name,
        login: u.login,
        username: u.username,
        outcome: 'criado',
        invite_link: `http://127.0.0.1:5173/convite#token=tok-${u.login}`,
        invite_expires_at: '2026-11-21T12:00:00Z',
      })),
      classes: [{ line: 2, code: '5A', name: '5º ano A', outcome: 'criada' }],
      enrollments,
    })
  }
}

export { OPERATOR }

/** Painel vazio: 30 dias sem uso, nenhuma escola. */
export function emptyDashboard(): Record<string, unknown> {
  const days = Array.from({ length: 30 }, (_, i) => {
    const d = new Date(Date.UTC(2026, 9, 12 + i))
    return { day: d.toISOString().slice(0, 10), count: 0, cost_micro_usd: 0 }
  })
  return {
    generated_at: '2026-11-10T15:00:00Z',
    schools: 0, active_schools: 0, users: 0, active_users: 0, pending_users: 0,
    activation_rate: 0, active_7d: 0, ai_7d: 0, ai_30d: 0, cost_30d_micro_usd: 0, cost_7d_micro_usd: 0, cost_prev_7d_micro_usd: 0, month_start: '2026-11-01', cost_month_micro_usd: 0, ai_month: 0, unpriced_30d: 0,
    ai_by_model: [], ai_by_day: days, ai_by_feature: [], per_school: [], expiring_invites: [], low_activation: [],
  }
}
