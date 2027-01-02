import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { Modules } from './screenplay/Modules'
import { DidaxApi, draftPlan } from './screenplay/mock/DidaxApi'

describe('Módulos por escola (SPEC-022)', () => {
  it('escola Core: menu sem Materiais e link direto "fora do plano" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules([])
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Modules.seesMenuItem('Planos de Aula'),
      Modules.doesNotSeeMenuItem('Materiais'),
      Modules.opensOutOfPlan('/letramento'),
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

/** Core + Letramento: sem o Gestão. */
const NO_GESTAO = ['fluencia']

/** Abre o plano na aba Materiais e anexos, onde ficam slides e materiais da aula. */
async function openPlanMaterialsTab(page: Page, planId: string) {
  await page.goto(`/planos/${planId}`)
  await page.getByRole('tab', { name: 'Materiais e anexos' }).click()
}

describe('Módulos por escola · Gestão (SPEC-022 PR 5)', () => {
  it('sem o Gestão: home sem "Criar slides", editor sem slides e materiais, links diretos "fora do plano" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules(NO_GESTAO)
    const plan = { ...draftPlan('E2E Plano sem slides'), kind: 'aula' as const }
    api.seedPlan(plan)
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    await expect(page.getByRole('button', { name: /Criar slides/ })).toHaveCount(0)
    await expect(page.getByRole('button', { name: /Criar plano de aula/ })).toBeVisible()
    // O Radar reúne o que era Diagnóstico, Intervenções e a Gestão.
    await actor.attemptsTo(Modules.doesNotSeeMenuItem('Radar'))

    await openPlanMaterialsTab(page, plan.id)
    await expect(page.getByRole('button', { name: 'Gerar lista de materiais' }).first()).toBeVisible()
    await expect(page.getByRole('button', { name: 'Gerar slides' })).toHaveCount(0)
    await expect(page.getByText('Materiais desta aula')).toHaveCount(0)

    for (const path of ['/materiais', '/materiais/mat_1', '/quizzes/quz_1', '/telao/lsn_1', '/radar', '/diagnostico', '/intervencoes/itv_1', '/radar/investigacoes']) {
      await page.goto(path)
      await expect(page.getByRole('heading', { name: 'Recurso fora do plano da escola' })).toBeVisible()
    }
  })

  it('com o Gestão: o mesmo plano mostra "Gerar slides" e a home o atalho (controle)', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = { ...draftPlan('E2E Plano com slides'), kind: 'aula' as const }
    api.seedPlan(plan)
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded())

    await expect(page.getByRole('button', { name: /Criar slides/ })).toBeVisible()
    await actor.attemptsTo(Modules.seesMenuItem('Radar'), Modules.doesNotSeeMenuItem('Diagnóstico'), Modules.doesNotSeeMenuItem('Intervenções'))
    await openPlanMaterialsTab(page, plan.id)
    await expect(page.getByRole('button', { name: 'Gerar slides' }).first()).toBeVisible()
    await expect(page.getByText('Materiais desta aula').first()).toBeVisible()
  })

  it('jogador de escola sem o Gestão vê mensagem própria ao entrar na sala @critical', async ({ page }) => {
    const api = new DidaxApi()
    api.setModules(NO_GESTAO)
    await api.install(page)

    await page.goto('/jogar/123456')
    await page.getByLabel('Apelido').fill('Bia')
    await page.getByRole('button', { name: 'Entrar', exact: true }).click()
    await expect(page.getByRole('alert')).toHaveText('O quiz ao vivo não está disponível para esta escola.')
  })

  it('só com o Letramento: as intervenções são uma seção dele, e o endereço antigo leva para lá', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules(NO_GESTAO)
    api.setFeatures(['literacy_writing'])
    api.seedSession('ana@escola.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessorSeeded(), Modules.doesNotSeeMenuItem('Radar'))

    await page.goto('/intervencoes')
    await expect(page).toHaveURL(/\/letramento\/intervencoes$/)
    await expect(page.getByRole('navigation', { name: 'Seções do Letramento' }).getByRole('link', { name: 'Intervenções' })).toHaveAttribute('aria-current', 'page')
  })
})

describe('Módulos por escola · Portal, frequência e boletim (SPEC-022 PR 6)', () => {
  it('aluno sem o Gestão: sem Boletim no menu e link direto "fora do plano" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules(NO_GESTAO)
    api.seedSession('ana.beatriz@aluno.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asStudentSeeded(), Modules.seesMenuItem('Minhas turmas'), Modules.doesNotSeeMenuItem('Boletim'))
    await page.goto('/aluno/boletim')
    await expect(page.getByRole('heading', { name: 'Recurso fora do plano da escola' })).toBeVisible()
  })

  it('aluno com o Gestão vê Boletim no menu (controle)', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana.beatriz@aluno.didax')
    await api.install(page)
    await actor.attemptsTo(Authenticate.asStudentSeeded(), Modules.seesMenuItem('Boletim'))
  })

  it('coordenação sem o Gestão não vê a aba do portal dos responsáveis; com o Gestão, vê @regression', async ({ actor, page }) => {
    for (const [modules, visible] of [[NO_GESTAO, false], [['gestao'], true]] as const) {
      const api = new DidaxApi()
      api.setModules([...modules])
      api.seedSession('celia@escola.didax')
      await api.install(page)
      await actor.attemptsTo(Authenticate.asCoordinatorSeeded())
      await page.goto('/coordenador/configuracoes')
      await expect(page.getByRole('tab', { name: 'Perfil' })).toBeVisible()
      await expect(page.getByRole('tab', { name: 'Portal dos responsáveis' })).toHaveCount(visible ? 1 : 0)
      await page.context().unrouteAll({ behavior: 'ignoreErrors' })
    }
  })

  it('ninguém da escola vê os módulos contratados: não há aba de módulos @regression', async ({ actor, page }) => {
    // O professor só tem a seção Perfil, e com uma seção só a barra de abas some.
    for (const [email, path, login, hasTabs] of [
      ['celia@escola.didax', '/coordenador/configuracoes', Authenticate.asCoordinatorSeeded(), true],
      ['ana@escola.didax', '/configuracoes', Authenticate.asProfessorSeeded(), false],
    ] as const) {
      const api = new DidaxApi()
      api.setModules(['gestao'])
      api.seedSession(email)
      await api.install(page)
      await actor.attemptsTo(login)
      await page.goto(path)
      await expect(page.getByText('Seu nome no Didax, o idioma e os avisos que você recebe.')).toBeVisible()
      await expect(page.getByRole('tab', { name: 'Perfil' })).toHaveCount(hasTabs ? 1 : 0)
      await expect(page.getByRole('tab', { name: /módulo|plano/i })).toHaveCount(0)
      await page.context().unrouteAll({ behavior: 'ignoreErrors' })
    }
  })

  it('login recusado por falta do Gestão mostra o motivo próprio @regression', async ({ page }) => {
    // O mock não tem conta de responsável: a recusa é simulada numa conta
    // existente; o que se prova é o texto da tela para o código da API.
    const api = new DidaxApi()
    api.denyLogin('ana@escola.didax', 'guardian_portal_unavailable')
    await api.install(page)
    await page.goto('/login')
    await page.locator('#login-email').fill('ana@escola.didax')
    await page.locator('#login-password').fill('Didax!demo')
    await page.locator('button.login__submit').click()
    await expect(page.locator('.login__error[role="alert"]')).toHaveText('O portal dos responsáveis não está disponível para esta escola. Procure a escola.')
  })
})
