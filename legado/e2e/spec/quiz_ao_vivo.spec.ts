import { describe, it } from '@serenity-js/playwright-test'
import { expect } from '@playwright/test'

import { Authenticate } from './screenplay/Authenticate'
import { LiveQuiz } from './screenplay/LiveQuiz'
import { DidaxApi, readyQuiz } from './screenplay/mock/DidaxApi'
import { publishedMaterial } from './screenplay/mock/factories'

// SPEC-020. O tempo real (SSE, revelação, pontuação) é coberto pelos testes Go
// (backend/internal/httpapi/live_test.go, app/live); aqui ficam as telas.
describe('Quiz ao vivo', () => {
  it('professora edita o enunciado e o salvamento manda a versão lida @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedQuiz(readyQuiz())
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      LiveQuiz.editPrompt('quz_e2e', 'Qual é o maior planeta do Sistema Solar?'),
    )
    const last = api.quizPatches.at(-1) as { expected_version: number; questions: { prompt: string }[] }
    expect(last.expected_version).toBe(1)
    expect(last.questions[0].prompt).toBe('Qual é o maior planeta do Sistema Solar?')
  })

  it('Baixar PDF baixa o arquivo direto, sem abrir página @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedQuiz(readyQuiz())
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded())
    await page.goto('/quizzes/quz_e2e')
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: 'Baixar PDF' }).click()
    expect((await download).suggestedFilename()).toBe('e2e-planetas.pdf')
  })

  it('Jogar no editor abre o telão com código e QR Code, e Espaço começa a partida @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedQuiz(readyQuiz())
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      LiveQuiz.opensRoomFromEditor('quz_e2e'),
    )
    // Um aluno entra (pela API do mock) e o professor começa pelo teclado.
    api.respond('POST', '/v1/live/join', { code: '482913', nickname: 'Lia' })
    await expect(page.getByText('Lia', { exact: true })).toBeVisible({ timeout: 15_000 })
    await page.keyboard.press('Space')
    await expect(page.getByRole('heading', { name: 'Qual é o maior planeta?' })).toBeVisible()
  })

  it('o quiz aparece na lista de Materiais, com Jogar, e o filtro de tipo isola os quizzes @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedMaterial(publishedMaterial('Slides do Sistema Solar'))
    api.seedQuiz(readyQuiz())
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded())
    await page.goto('/materiais')
    // Lista no padrão de Planos: um cartão por material ou quiz.
    const rows = page.locator('.pl-grid .plan-card')
    await expect(rows).toHaveCount(2)
    const quizRow = rows.filter({ hasText: 'E2E Planetas' })
    await expect(quizRow).toContainText('Quiz · Ciências · 6º ano')
    await expect(quizRow.getByRole('button', { name: 'Jogar E2E Planetas' })).toBeVisible()

    await page.getByRole('button', { name: 'Tipo' }).click()
    // O rádio do filtro é escondido pelo CSS: o professor clica no rótulo.
    await page.locator('.filter__option', { hasText: 'Quiz' }).click()
    await expect(rows).toHaveCount(1)
    await expect(rows.first()).toContainText('E2E Planetas')

    await quizRow.getByRole('link', { name: 'E2E Planetas' }).click()
    await expect(page).toHaveURL(/\/quizzes\/quz_e2e$/)
  })

  it('aluno sem conta entra pelo link do QR Code e chega à sala @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedQuiz(readyQuiz())
    await api.install(page)
    // A sala precisa existir: a professora abre pela API do mock, sem tela.
    api.respond('POST', '/v1/quizzes/quz_e2e/sessions', { mode: 'classic' })
    api.expireSession()

    await actor.attemptsTo(LiveQuiz.joinsAnonymously('482913', 'Lia'))
  })
})
