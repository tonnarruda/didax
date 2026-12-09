/**
 * Campos mínimos que o mock E2E e as respostas HTTP do ciclo devem expor.
 * A semântica comportamental fica em backend/internal/httpapi/cycle_http_test.go.
 */
export const CYCLE_PLAN_KEYS = ['id', 'status', 'info', 'content', 'owner_id', 'awaiting_review'] as const

export const CYCLE_PENDING_APPROVAL_KEYS = [
  'id',
  'title',
  'subject',
  'grade',
  'owner_id',
  'updated_at',
] as const

export const CYCLE_TODAY_HOME_KEYS = ['plans', 'homework', 'assessments', 'events'] as const

export const CYCLE_BNCC_COVERAGE_KEYS = ['covered', 'covered_count', 'plan_count'] as const

export const CYCLE_HANDOFF_SEED_KEYS = [
  'source_plan_id',
  'title',
  'subject',
  'grade',
  'duration_minutes',
  'objectives',
  'outline',
  'syllabus',
] as const

export const CYCLE_BACKEND_ROUTES = [
  'POST /v1/lesson-plans/{id}/approve',
  'POST /v1/lesson-plans/{id}/return',
  'POST /v1/lesson-plans/{id}/submit-review',
  'GET /v1/coordenador/home',
  'GET /v1/aluno/home',
  'GET /v1/reports/bncc-coverage',
  'GET /v1/notifications',
  'PATCH /v1/notifications/{id}/read',
  'POST /v1/assessments/from-handoff',
  'POST /v1/materials/from-handoff',
  'GET /v1/handoffs/{module}',
] as const

/** SPEC-015: rotas de convite e login que a tela usa. */
export const ONBOARDING_BACKEND_ROUTES = [
  'POST /v1/auth/invites/inspect',
  'POST /v1/auth/invites/accept',
  'POST /v1/auth/login',
  'GET /v1/auth/me',
] as const

/** Campos do preview de convite (InvitePreviewResponse em invites.go). */
export const INVITE_PREVIEW_KEYS = ['name', 'login', 'school_name', 'expires_at'] as const
