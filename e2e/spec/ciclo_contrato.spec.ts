import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { expect, test } from '@playwright/test'

import {
  CYCLE_BACKEND_ROUTES,
  CYCLE_BNCC_COVERAGE_KEYS,
  CYCLE_HANDOFF_SEED_KEYS,
  CYCLE_PENDING_APPROVAL_KEYS,
  CYCLE_PLAN_KEYS,
  CYCLE_TODAY_HOME_KEYS,
} from './screenplay/mock/contractFields'
import { DidaxApi, draftPlan, publishedMaterial } from './screenplay/mock/DidaxApi'

const serverGo = readFileSync(resolve(__dirname, '../../backend/internal/httpapi/server.go'), 'utf8')

function hasKeys(value: Record<string, unknown>, keys: readonly string[]) {
  for (const key of keys) {
    expect(value, `campo ausente: ${key}`).toHaveProperty(key)
  }
}

/**
 * Canário de path + shape do mock. Semântica HTTP real: cycle_http_test.go.
 */
test.describe('Contrato ciclo pedagogico', () => {
  for (const route of CYCLE_BACKEND_ROUTES) {
    test(`backend registra ${route}`, () => {
      expect(serverGo, `rota ausente em server.go: ${route}`).toContain(`"${route}"`)
    })
  }

  test('draftPlan expõe campos do ciclo', () => {
    hasKeys(draftPlan('Contrato') as unknown as Record<string, unknown>, CYCLE_PLAN_KEYS)
    hasKeys(publishedMaterial('Material') as unknown as Record<string, unknown>, [
      'id',
      'title',
      'subject',
      'grade',
      'status',
    ])
  })

  test('pending_approvals e today seguem o shape do mock', () => {
    const api = new DidaxApi()
    const plan = draftPlan('Contrato Fila')
    api.seedPlan(plan)
    api.seedSession('celia@escola.didax')

    const coord = api.respond('GET', '/v1/coordenador/home')
    expect(coord.status).toBe(200)
    const pending = (coord.json as { pending_approvals: Record<string, unknown>[] }).pending_approvals
    expect(pending).toHaveLength(1)
    hasKeys(pending[0], CYCLE_PENDING_APPROVAL_KEYS)

    plan.status = 'published'
    api.seedPlan(plan)
    api.seedMaterial(publishedMaterial('Contrato Material'))
    const aluno = api.respond('GET', '/v1/aluno/home')
    expect(aluno.status).toBe(200)
    const home = aluno.json as { today: Record<string, unknown>; materials: Record<string, unknown>[] }
    hasKeys(home.today, CYCLE_TODAY_HOME_KEYS)
    // Material publicado fica em materials, fora de today: não depende do dia.
    expect(home.today).not.toHaveProperty('materials')
    expect(home.materials.map((item) => item.title)).toContain('Contrato Material')
  })

  test('bncc-coverage e handoff seed seguem o shape do mock', () => {
    const api = new DidaxApi()
    api.seedCoverage([{ code: 'EF09HI04', description: 'x', plan_count: 1 }])
    const coverage = api.respond('GET', '/v1/reports/bncc-coverage')
    expect(coverage.status).toBe(200)
    hasKeys(coverage.json as Record<string, unknown>, CYCLE_BNCC_COVERAGE_KEYS)

    api.seedHandoff({
      source_plan_id: '00000000-0000-4000-8000-000000000099',
      title: 'Contrato',
      subject: 'História',
      grade: '9º ano',
      duration_minutes: 50,
      objectives: ['a'],
      competencies: [],
      skills: [],
      outline: ['b'],
      syllabus: 'c',
    })
    const handoff = api.respond('GET', '/v1/handoffs/avaliacoes')
    expect(handoff.status).toBe(200)
    hasKeys((handoff.json as { seed: Record<string, unknown> }).seed, CYCLE_HANDOFF_SEED_KEYS)
  })
})
