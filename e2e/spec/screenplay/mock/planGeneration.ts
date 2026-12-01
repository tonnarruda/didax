import type { Request } from '@playwright/test'

import type { Plan } from './factories'
import { json, type JsonResult, type MockState } from './handlers'

/**
 * Geração de plano no mock (FR-02, FR-38, FR-45): aceita o JSON de sempre ou o
 * multipart com o PDF do livro, e devolve plano de aula ou anual no formato do
 * DTO. Também atende o PATCH do editor. Cada pedido fica registrado para o
 * teste conferir o que a tela mandou.
 */

export type GenerationCall = { payload: Record<string, unknown>; fileName: string | null; multipart: boolean }

const PERIODS: Record<string, number> = { bimestre: 4, trimestre: 3, semestre: 2 }

/** Lê o pedido de geração: JSON puro, ou multipart com "payload" + "book_file". */
function readGeneration(request: Request): GenerationCall {
  const type = request.headers?.()['content-type'] ?? ''
  if (!type.startsWith('multipart/form-data')) {
    return { payload: (request.postDataJSON() ?? {}) as Record<string, unknown>, fileName: null, multipart: false }
  }
  const raw = request.postDataBuffer()?.toString('latin1') ?? ''
  const payloadMatch = raw.match(/name="payload"\r\n\r\n([\s\S]*?)\r\n--/)
  const fileMatch = raw.match(/name="book_file"; filename="([^"]*)"/)
  const payload = payloadMatch ? JSON.parse(Buffer.from(payloadMatch[1], 'latin1').toString('utf8')) : {}
  return { payload, fileName: fileMatch ? fileMatch[1] : null, multipart: true }
}

function buildPlan(id: string, call: GenerationCall): Plan {
  const p = call.payload as Record<string, string & number>
  const annual = p.kind === 'anual'
  const now = '2026-09-13T12:00:00Z'
  const periodKind = (p.period_kind as string) || 'bimestre'
  const label = PERIODS[periodKind] ? periodKind : 'bimestre'
  // Plano de um período só (period_number > 0): como a API, devolve só esse período.
  const periodNumber = Number(p.period_number) || 0
  const positions = periodNumber > 0 ? [periodNumber] : Array.from({ length: PERIODS[periodKind] ?? 4 }, (_, i) => i + 1)
  const title = annual
    ? `Plano anual · ${p.subject} · ${p.grade}`
    : (p.theme as string) || (p.book_title as string) || 'Plano de aula'
  return {
    id,
    owner_id: 'usr_ana',
    status: 'draft',
    origin: 'ai',
    kind: annual ? 'anual' : 'aula',
    version: 1,
    favorite: false,
    year: 2026,
    info: { title, subject: p.subject, grade: p.grade, class_ids: [], duration_minutes: annual ? 0 : Number(p.duration_minutes) || 50 },
    content: {
      objectives: ['Objetivo gerado'],
      competencies: [{ code: 'CG01', description: 'Competência' }],
      skills: annual ? [] : [{ code: 'EF05MA03', description: 'Frações' }],
      syllabus: '',
      methodology: '',
      stages: annual ? [] : [{ name: 'Introdução', duration_minutes: 10, description: 'Abertura' }],
      resources: call.fileName ? [`Livro: ${call.fileName}`] : [],
      assessment: [],
      activities: [],
      homework: '',
      notes: '',
      ...(annual && {
        annual: {
          period_kind: periodKind,
          ...(periodNumber > 0 && { period_number: periodNumber }),
          lessons_per_week: Number(p.lessons_per_week) || 2,
          periods: positions.map((n) => ({
            name: `${n}º ${label}`,
            units: [
              { title: `Unidade ${n}.1`, contents: ['Conteúdo A'], skills: [{ code: `EF05MA0${n}`, description: '' }], lessons: 10, methodology: '' },
              { title: `Unidade ${n}.2`, contents: [], skills: [], lessons: 8, methodology: '' },
            ],
            assessment: ['Prova do período'],
          })),
        },
      }),
    },
    wizard_input: {
      kind: annual ? 'anual' : 'aula',
      base: (p.base as string) || 'zero',
      book_title: p.book_title,
      book_summary: p.book_summary,
      book_file_name: call.fileName ?? undefined,
    },
    shares: [],
    created_at: now,
    updated_at: now,
  } as Plan
}

export function handlePlanGeneration(state: MockState, method: string, path: string, request: Request): JsonResult | null {
  if (method === 'POST' && path === '/v1/lesson-plans/generate') {
    const call = readGeneration(request)
    state.generations.push(call)
    const id = `00000000-0000-4000-8000-${String(900 + state.generations.length).padStart(12, '0')}`
    const plan = buildPlan(id, call)
    state.plans.set(id, plan)
    return json(201, plan)
  }
  const patchMatch = path.match(/^\/v1\/lesson-plans\/([^/]+)$/)
  if (method === 'PATCH' && patchMatch) {
    const plan = state.plans.get(patchMatch[1])
    if (!plan) return json(404, { error: { code: 'not_found' } })
    const body = (request.postDataJSON() ?? {}) as { expected_version?: number; info?: object; content?: object }
    if (body.expected_version !== plan.version) return json(409, { error: { code: 'version_conflict' } })
    state.patches.push(structuredClone(body))
    Object.assign(plan.info, body.info ?? {})
    Object.assign(plan.content, body.content ?? {})
    plan.version += 1
    return json(200, plan)
  }
  return null
}
