import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { expect, test } from '@playwright/test'

import { CYCLE_BACKEND_ROUTES } from './screenplay/mock/DidaxApi'

/**
 * Garante que as rotas do ciclo usadas pelo mock E2E existem no backend HTTP.
 * Camada de contrato leve — a semântica fica em backend/internal/httpapi/cycle_http_test.go.
 */
test.describe('Contrato ciclo pedagogico', () => {
  const serverGo = readFileSync(
    resolve(__dirname, '../../backend/internal/httpapi/server.go'),
    'utf8',
  )

  for (const route of CYCLE_BACKEND_ROUTES) {
    test(`backend registra ${route}`, () => {
      expect(serverGo, `rota ausente em server.go: ${route}`).toContain(`"${route}"`)
    })
  }
})
