import { expect } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'

/** PDF mínimo válido (cabeçalho %PDF) para o upload do livro. */
const PDF = Buffer.from('%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF')

describe('Plano anual e plano a partir de livro (FR-38..FR-47)', () => {
  it('o fluxo atual do plano de aula continua igual @regression @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/planos/novo')

    const dialog = page.getByRole('dialog')
    await expect(dialog.getByRole('radio', { name: /Plano de aula/ })).toHaveAttribute('aria-checked', 'true')
    await expect(dialog.getByRole('radio', { name: /Do zero/ })).toHaveAttribute('aria-checked', 'true')
    await expect(dialog.getByLabel('Duração da aula')).toBeVisible()
    await expect(dialog.getByRole('region', { name: 'Livro de referência' })).toHaveCount(0)

    // Assunto continua obrigatório no plano de aula do zero.
    await dialog.getByRole('button', { name: 'Continuar com o Tuco' }).click()
    await expect(dialog.getByText('Informe o assunto da aula.')).toBeVisible()
    expect(api.generations).toHaveLength(0)
  })

  it('professor gera um plano anual por trimestre e edita uma unidade @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/planos/novo')

    const dialog = page.getByRole('dialog')
    await dialog.getByRole('radio', { name: /Plano anual/ }).click()
    await expect(dialog.getByLabel('Duração da aula')).toHaveCount(0)
    await dialog.getByLabel('Divisão do ano').selectOption('trimestre')
    await dialog.getByRole('spinbutton', { name: /Aulas por semana/ }).fill('3')
    await expect(dialog.getByText('Foco do ano')).toBeVisible()
    // Sem assunto e sem refinamento: gera direto.
    await dialog.getByRole('button', { name: 'Gerar plano anual' }).click()
    await expect(page).toHaveURL(/\/planos\/[0-9a-f-]+/)

    const sent = api.generations[0]
    expect(sent.multipart).toBe(false)
    expect(sent.payload).toMatchObject({ kind: 'anual', base: 'zero', period_kind: 'trimestre', lessons_per_week: 3 })
    expect(sent.payload.duration_minutes).toBeUndefined()

    // Editor do anual: uma aba por período, totais e unidades editáveis.
    const editor = page.getByTestId('annual-editor')
    await expect(editor).toBeVisible()
    await expect(page.getByRole('navigation', { name: 'Abas do plano' })).toHaveCount(0)
    const periods = editor.getByRole('tablist', { name: 'Períodos do ano' }).getByRole('tab')
    await expect(periods).toHaveText([/1º trimestre/, /2º trimestre/, /3º trimestre/])
    await expect(editor.getByTestId('annual-total-lessons')).toHaveText('54')
    await periods.nth(1).click()
    await editor.getByLabel('Título da unidade 1').fill('Frações e decimais')
    await editor.getByLabel('Aulas previstas da unidade 1').fill('12')

    // Salvamento automático manda a divisão anual inteira.
    await expect.poll(() => api.patches.length, { timeout: 8000 }).toBeGreaterThan(0)
    const last = api.patches.at(-1) as { content: { annual: { periods: { units: { title: string; lessons: number }[] }[] } } }
    expect(last.content.annual.periods[1].units[0]).toMatchObject({ title: 'Frações e decimais', lessons: 12 })
    await expect(editor.getByTestId('annual-total-lessons')).toHaveText('56')

    // Ações de aula não aparecem no painel de IA do anual.
    const rail = page.getByRole('complementary', { name: 'Ações com IA' })
    await expect(rail.getByRole('button', { name: 'Simplificar linguagem' })).toBeVisible()
    await expect(rail.getByRole('button', { name: 'Criar dinâmica' })).toHaveCount(0)
  })

  it('professor gera plano de aula a partir do resumo e do PDF do livro @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/planos/novo')

    const dialog = page.getByRole('dialog')
    await dialog.getByRole('radio', { name: /Resumo de livro/ }).click()
    const book = dialog.getByRole('region', { name: 'Livro de referência' })
    await expect(book).toBeVisible()

    // Base livro sem resumo e sem PDF não avança.
    await dialog.getByRole('button', { name: 'Continuar com o Tuco' }).click()
    await expect(dialog.getByText('Cole o resumo do livro ou envie o PDF.')).toBeVisible()

    // Arquivo que não é PDF é barrado na tela.
    await book.getByLabel('PDF do livro').setInputFiles({ name: 'foto.png', mimeType: 'image/png', buffer: Buffer.from('png') })
    await expect(dialog.getByText('Envie um arquivo PDF.')).toBeVisible()

    await book.getByLabel('Título do livro').fill('Matemática Viva 5')
    await book.getByLabel('Resumo do livro').fill('Cap. 3: frações equivalentes com material concreto.')
    await book.getByLabel('PDF do livro').setInputFiles({ name: 'cap3.pdf', mimeType: 'application/pdf', buffer: PDF })
    await expect(book.getByText('cap3.pdf')).toBeVisible()

    await dialog.getByRole('button', { name: 'Continuar com o Tuco' }).click()
    await dialog.getByRole('button', { name: 'Compreender o conceito' }).click()
    await dialog.getByRole('button', { name: 'Aula expositiva dialogada' }).click()
    await dialog.getByRole('button', { name: 'Gerar plano' }).click()
    await expect(page).toHaveURL(/\/planos\/[0-9a-f-]+/)

    const sent = api.generations[0]
    expect(sent.multipart).toBe(true)
    expect(sent.fileName).toBe('cap3.pdf')
    expect(sent.payload).toMatchObject({
      kind: 'aula', base: 'livro', book_title: 'Matemática Viva 5',
      book_summary: 'Cap. 3: frações equivalentes com material concreto.',
    })
    // O assunto ficou vazio: é opcional com base no livro.
    expect(sent.payload.theme).toBe('')
  })

  it('a lista mostra o selo Anual e o filtro por tipo vai para a API @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/planos/novo')
    const dialog = page.getByRole('dialog')
    await dialog.getByRole('radio', { name: /Plano anual/ }).click()
    await dialog.getByRole('button', { name: 'Gerar plano anual' }).click()
    await expect(page).toHaveURL(/\/planos\/[0-9a-f-]+/)

    await page.goto('/planos')
    const card = page.locator('.plan-card').filter({ hasText: 'Plano anual' }).first()
    await expect(card.getByText('Anual', { exact: true })).toBeVisible()
    await expect(card).toContainText('4 bimestres')
    await expect(card).toContainText('72 aulas')

    const listCall = page.waitForRequest((r) => r.url().includes('/v1/lesson-plans?') && r.url().includes('kind=anual'))
    await page.getByRole('button', { name: 'Tipo' }).click()
    await page.locator('.filter__panel').getByText('Plano anual', { exact: true }).click()
    await listCall
  })
})
