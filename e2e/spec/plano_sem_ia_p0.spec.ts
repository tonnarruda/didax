import { expect } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'

/** BACKLOG-PILOTO P0-6: o professor cria plano sem depender da IA. */
describe('Plano sem IA (P0-6)', () => {
  it('professor cria plano pelo briefing sem chamar a IA e cai no editor @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())

    await page.goto('/planos/novo')
    await page.getByPlaceholder('Ex.: Frações Equivalentes').fill('Frações na receita de bolo')
    await page.getByRole('button', { name: 'Criar sem IA' }).click()

    await expect(page).toHaveURL(/\/planos\/[^/]+$/)
    await expect(page.getByLabel('Título do plano')).toHaveValue('Frações na receita de bolo')
    await expect(page.getByRole('button', { name: 'Enviar para aprovação' })).toBeVisible()
    expect(api.manualCreates).toBe(1)
    expect(api.generateCalls).toBe(0)

    // Conteúdo mínimo: plano só com título não vai para a coordenação e o
    // professor vê o que falta (decisão de 2026-11-08).
    await page.getByRole('button', { name: 'Enviar para aprovação' }).click()
    await expect(page.getByText('plano incompleto: preencha ao menos um objetivo, ao menos uma etapa ou atividade')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Enviar para aprovação' })).toBeEnabled()
  })

  it('sem assunto, Criar sem IA não cria nada e pede o tema @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())

    await page.goto('/planos/novo')
    await page.getByRole('button', { name: 'Criar sem IA' }).click()

    await expect(page.getByText('Informe o assunto da aula.')).toBeVisible()
    await expect(page).toHaveURL(/\/planos\/novo$/)
    expect(api.manualCreates).toBe(0)
  })
})
