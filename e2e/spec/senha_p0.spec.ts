import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'

function forbidNativeDialogs(page: Page): string[] {
  const seen: string[] = []
  page.on('dialog', (d) => {
    seen.push(d.message())
    void d.dismiss().catch(() => {})
  })
  return seen
}

/** BACKLOG-PILOTO P0-7: cada usuário troca a própria senha; "esqueci" orienta. */
describe('Senha (P0-7)', () => {
  it('aluno troca a senha em Configurações e entra com a nova @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    const native = forbidNativeDialogs(page)
    await actor.attemptsTo(Authenticate.asStudent())

    await page.goto('/aluno/configuracoes')
    const card = page.getByRole('form', { name: 'Alterar senha' })
    await card.getByLabel('Senha atual').fill('errada!!')
    await card.getByLabel('Nova senha', { exact: true }).fill('nova-senha-123')
    await card.getByLabel('Confirmar nova senha').fill('nova-senha-123')
    await card.getByRole('button', { name: 'Alterar senha' }).click()
    // Recusa aparece no cartão e a sessão continua (422, não 401).
    await expect(card.getByText('senha atual incorreta')).toBeVisible()
    await expect(page).toHaveURL(/\/aluno\/configuracoes$/)

    await card.getByLabel('Senha atual').fill('Didax!demo')
    await card.getByRole('button', { name: 'Alterar senha' }).click()
    await expect(card.getByText('Senha alterada.')).toBeVisible()
    await expect(card.getByText('outros aparelhos conectados foram desconectados')).toBeVisible()
    await expect(card.getByLabel('Senha atual')).toHaveValue('')
    // Continua logado com a sessão nova: navegar não volta para o login.
    await page.goto('/aluno')
    await expect(page.getByRole('button', { name: 'Notificações' })).toBeVisible()

    await actor.attemptsTo(Authenticate.signOut())
    await actor.attemptsTo(Authenticate.with('ana.beatriz@aluno.didax', 'nova-senha-123'))
    expect(native).toEqual([])
  })

  it('confirmação diferente bloqueia o envio @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asCoordinator())

    await page.goto('/coordenador/configuracoes')
    const card = page.getByRole('form', { name: 'Alterar senha' })
    await card.getByLabel('Senha atual').fill('Didax!demo')
    await card.getByLabel('Nova senha', { exact: true }).fill('nova-senha-123')
    await card.getByLabel('Confirmar nova senha').fill('outra-senha-123')
    await expect(card.getByText('As senhas não conferem.')).toBeVisible()
    await expect(card.getByRole('button', { name: 'Alterar senha' })).toBeDisabled()
    expect(api.changedPasswords.size).toBe(0)
  })

  it('"Esqueci minha senha" orienta a pedir novo link à escola @critical', async ({ page }) => {
    const api = new DidaxApi()
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await page.goto('/login')
    await expect(page.getByText('Fale com a coordenação da sua escola')).toHaveCount(0)
    await page.getByRole('button', { name: 'Esqueci minha senha' }).click()
    await expect(page.getByRole('status')).toContainText('novo link de acesso')
    expect(native).toEqual([])
  })
})
