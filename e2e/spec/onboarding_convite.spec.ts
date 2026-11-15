import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { expect, test } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Invite } from './screenplay/Invite'
import { DidaxApi } from './screenplay/mock/DidaxApi'
import { INVITE_PREVIEW_KEYS, ONBOARDING_BACKEND_ROUTES } from './screenplay/mock/contractFields'

const TOKEN = 'tok_E2E_0123456789abcdefghijklmnopqrstuvwxyz'
const student = {
  id: 'stu_convite_e2e',
  username: 'ana.souza.5a',
  name: 'Ana Souza',
  role: 'aluno' as const,
  tenant_id: 'sch_a',
}

describe('Onboarding convite', () => {
  it('aluno sem e-mail ativa a conta pelo convite e entra com o usuário gerado @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedInvite(TOKEN, student, 'ana.souza.5a')
    await api.install(page)

    await actor.attemptsTo(
      Invite.opens(TOKEN, 'Ana Souza', 'ana.souza.5a'),
      Invite.setsPassword('senha-da-ana', 'ana.souza.5a'),
      Invite.logsInWith('senha-da-ana'),
    )
    expect(page.url()).toContain('/aluno')
  })

  it('convite já usado, desconhecido ou sem token mostra a mensagem única @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedInvite(TOKEN, student, 'ana.souza.5a')
    await api.install(page)

    await actor.attemptsTo(Invite.seesInvalid('#token=nao-existe'), Invite.seesInvalid(''))
    // Uso único: depois de aceito, o mesmo link vira inválido.
    await actor.attemptsTo(
      Invite.opens(TOKEN, 'Ana Souza', 'ana.souza.5a'),
      Invite.setsPassword('senha-da-ana', 'ana.souza.5a'),
      Invite.seesInvalid(`#token=${TOKEN}`),
    )
  })

  it('senhas diferentes não chegam ao servidor @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedInvite(TOKEN, student, 'ana.souza.5a')
    await api.install(page)

    await actor.attemptsTo(
      Invite.opens(TOKEN, 'Ana Souza', 'ana.souza.5a'),
      Invite.typesMismatchedPasswords('senha-da-ana', 'senha-da-bia'),
    )
    expect(api.acceptCalls).toBe(0)
  })

  it('token vai no fragmento e nunca na URL das chamadas @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedInvite(TOKEN, student, 'ana.souza.5a')
    await api.install(page)
    const urls: string[] = []
    page.on('request', (req) => urls.push(req.url()))

    await actor.attemptsTo(Invite.opens(TOKEN, 'Ana Souza', 'ana.souza.5a'))
    const apiCalls = urls.filter((u) => u.includes('/v1/'))
    expect(apiCalls.length).toBeGreaterThan(0)
    for (const u of apiCalls) {
      expect(u, 'token não pode ir na URL de chamada à API (IV-09)').not.toContain(TOKEN)
    }
  })
})

describe('Login mensagens', () => {
  const tryLogin = async (page: import('@playwright/test').Page, login: string, password: string) => {
    await page.goto('/login')
    await page.fill('#login-email', login)
    await page.fill('#login-password', password)
    await page.click('button.login__submit')
    return page.locator('.login__error[role="alert"]')
  }

  it('senha errada, conta desativada e escola desativada têm mensagens próprias @critical', async ({ page }) => {
    const api = new DidaxApi()
    api.denyLogin('ana.beatriz@aluno.didax', 'account_disabled')
    api.denyLogin('celia@escola.didax', 'school_suspended')
    await api.install(page)

    const wrong = await tryLogin(page, 'ana.beatriz@aluno.didax', 'senha-errada')
    await expect(wrong).toHaveText('Login ou senha incorretos.')
    await expect(wrong).not.toContainText('sessão')

    await expect(await tryLogin(page, 'ana.beatriz@aluno.didax', 'Didax!demo')).toHaveText(
      'Sua conta está desativada. Procure a escola.',
    )
    await expect(await tryLogin(page, 'celia@escola.didax', 'Didax!demo')).toHaveText(
      'O acesso da sua escola está desativado no momento. Procure a escola.',
    )
    await expect(await tryLogin(page, 'ninguem@escola.didax', 'qualquer')).toHaveText('Login ou senha incorretos.')
  })
})

const serverGo = readFileSync(resolve(__dirname, '../../backend/internal/httpapi/server.go'), 'utf8')

test.describe('Contrato onboarding convite', () => {
  for (const route of ONBOARDING_BACKEND_ROUTES) {
    test(`backend registra ${route}`, () => {
      expect(serverGo, `rota ausente em server.go: ${route}`).toContain(`"${route}"`)
    })
  }

  test('preview do mock segue o DTO do backend', () => {
    const api = new DidaxApi()
    api.seedInvite(TOKEN, student, 'ana.souza.5a')
    const res = api.respond('POST', '/v1/auth/invites/inspect', { token: TOKEN })
    expect(res.status).toBe(200)
    for (const key of INVITE_PREVIEW_KEYS) {
      expect(res.json as Record<string, unknown>).toHaveProperty(key)
    }
    const dto = readFileSync(resolve(__dirname, '../../backend/internal/httpapi/invites.go'), 'utf8')
    for (const key of INVITE_PREVIEW_KEYS) {
      expect(dto, `campo ${key} ausente no DTO`).toContain(`json:"${key}`)
    }
  })
})
