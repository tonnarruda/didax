import { describe, it } from '@serenity-js/playwright-test'
import { expect } from '@playwright/test'

import { Authenticate } from './screenplay/Authenticate'
import { LiveQuiz } from './screenplay/LiveQuiz'
import { DidaxApi, readyQuiz } from './screenplay/mock/DidaxApi'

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

  it('a tela de partida oferece só Clássico e Times e abre o telão com código e QR Code @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedQuiz(readyQuiz())
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      LiveQuiz.opensRoomFromSetup('quz_e2e'),
    )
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
