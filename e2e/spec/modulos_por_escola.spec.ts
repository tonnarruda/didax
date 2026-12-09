import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { Modules } from './screenplay/Modules'
import { DidaxApi, draftPlan } from './screenplay/mock/DidaxApi'

describe('Módulos por escola (SPEC-022)', () => {
  it('escola sem engajamento e fluência: menu sem Materiais e link direto "fora do plano" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules(['familia', 'vida_escolar'])
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Modules.seesMenuItem('Planos de Aula'),
      Modules.doesNotSeeMenuItem('Materiais'),
      Modules.opensOutOfPlan('/fluencia'),
    )
  })

  it('escola com todos os módulos: Materiais continua no menu', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded(), Modules.seesMenuItem('Materiais'))
  })

  it('escola suspensa no meio do uso volta ao login com o motivo @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded(), Modules.seesMenuItem('Planos de Aula'))
    api.suspendSchool()
    await actor.attemptsTo(Modules.clicksMenuItem('Planos de Aula'), Modules.isBackAtLoginWithSuspension())
  })
})

const NO_ENGAGEMENT = ['familia', 'vida_escolar', 'fluencia']

/** Abre o plano na aba Materiais e anexos, onde ficam slides e materiais da aula. */
async function openPlanMaterialsTab(page: Page, planId: string) {
  await page.goto(`/planos/${planId}`)
  await page.getByRole('tab', { name: 'Materiais e anexos' }).click()
}

describe('Módulos por escola · Engajamento (SPEC-022 PR 5)', () => {
  it('sem Engajamento: home sem "Criar slides", editor sem slides e materiais, links diretos "fora do plano" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules(NO_ENGAGEMENT)
    const plan = { ...draftPlan('E2E Plano sem slides'), kind: 'aula' as const }
    api.seedPlan(plan)
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    await expect(page.getByRole('button', { name: /Criar slides/ })).toHaveCount(0)
    await expect(page.getByRole('button', { name: /Criar plano de aula/ })).toBeVisible()

    await openPlanMaterialsTab(page, plan.id)
    await expect(page.getByRole('button', { name: 'Gerar lista de materiais' }).first()).toBeVisible()
    await expect(page.getByRole('button', { name: 'Gerar slides' })).toHaveCount(0)
    await expect(page.getByText('Materiais desta aula')).toHaveCount(0)

    for (const path of ['/materiais', '/materiais/mat_1', '/quizzes/quz_1', '/telao/lsn_1']) {
      await page.goto(path)
      await expect(page.getByRole('heading', { name: 'Recurso fora do plano da escola' })).toBeVisible()
    }
  })

  it('com Engajamento: o mesmo plano mostra "Gerar slides" e a home o atalho (controle)', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = { ...draftPlan('E2E Plano com slides'), kind: 'aula' as const }
    api.seedPlan(plan)
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    await expect(page.getByRole('button', { name: /Criar slides/ })).toBeVisible()
    await openPlanMaterialsTab(page, plan.id)
    await expect(page.getByRole('button', { name: 'Gerar slides' }).first()).toBeVisible()
    await expect(page.getByText('Materiais desta aula').first()).toBeVisible()
  })

  it('jogador de escola sem Engajamento vê mensagem própria ao entrar na sala @critical', async ({ page }) => {
    const api = new DidaxApi()
    api.setModules(NO_ENGAGEMENT)
    await api.install(page)

    await page.goto('/jogar/123456')
    await page.getByLabel('Apelido').fill('Bia')
    await page.getByRole('button', { name: 'Entrar', exact: true }).click()
    await expect(page.getByRole('alert')).toHaveText('O quiz ao vivo não está disponível para esta escola.')
  })
})
