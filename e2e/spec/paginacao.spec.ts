import { expect } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'
import { draftPlan, publishedMaterial } from './screenplay/mock/factories'

const titles = (n: number, prefix: string) => Array.from({ length: n }, (_, i) => `${prefix} ${String(i + 1).padStart(2, '0')}`)

describe('Paginação das listas: 10 por padrão, com 20 e 50', () => {
  it('a lista mostra 10 por página, navega e troca para 20 e 50 @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    for (const t of titles(25, 'Material')) api.seedMaterial(publishedMaterial(t))
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/materiais')

    // Materiais em cartões, no padrão da lista de Planos.
    const rows = page.locator('.pl-grid .plan-card')
    const pager = page.getByRole('navigation', { name: 'Paginação dos materiais' })

    // Padrão: 10 itens, página 1.
    await expect(rows).toHaveCount(10)
    await expect(pager).toContainText('Mostrando 1–10 de 25 materiais')
    await expect(pager.getByRole('button', { name: 'Página 1' })).toHaveAttribute('aria-current', 'page')
    await expect(pager.getByRole('button', { name: 'Anterior' })).toBeDisabled()

    // Última página parcial.
    await pager.getByRole('button', { name: 'Página 3' }).click()
    await expect(rows).toHaveCount(5)
    await expect(rows.first()).toContainText('Material 21')
    await expect(pager.getByRole('button', { name: 'Próxima' })).toBeDisabled()

    // 20 por página volta para a página 1.
    await pager.getByLabel('Itens por página').selectOption('20')
    await expect(rows).toHaveCount(20)
    await expect(pager).toContainText('Mostrando 1–20 de 25 materiais')

    // 50: tudo cabe, mas o seletor continua para a pessoa voltar a 10.
    await pager.getByLabel('Itens por página').selectOption('50')
    await expect(rows).toHaveCount(25)
    await expect(pager.getByRole('button', { name: 'Página 2' })).toHaveCount(0)

    // A escolha fica guardada ao recarregar.
    await page.reload()
    await expect(rows).toHaveCount(25)
    await expect(pager.getByLabel('Itens por página')).toHaveValue('50')
  })

  it('lista com até 10 itens não mostra paginação @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    for (const t of titles(4, 'Material')) api.seedMaterial(publishedMaterial(t))
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/materiais')

    await expect(page.locator('.pl-grid .plan-card')).toHaveCount(4)
    await expect(page.getByRole('navigation', { name: 'Paginação dos materiais' })).toHaveCount(0)
  })

  it('planos pedem 10 ao servidor por padrão e o tamanho escolhido vai no limit @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    for (const t of titles(25, 'Plano')) api.seedPlan(draftPlan(t))
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())

    const first = page.waitForRequest((r) => r.url().includes('/v1/lesson-plans?') && r.url().includes('limit=10'))
    await page.goto('/planos')
    await first
    await expect(page.locator('.plan-card')).toHaveCount(10)

    const bigger = page.waitForRequest((r) => r.url().includes('/v1/lesson-plans?') && r.url().includes('limit=20'))
    await page.locator('.plans__foot').getByLabel('Itens por página').selectOption('20')
    await bigger
    await expect(page.locator('.plan-card')).toHaveCount(20)
  })
})
