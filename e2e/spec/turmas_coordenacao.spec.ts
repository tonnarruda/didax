import { expect, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { DidaxApi } from './screenplay/mock/DidaxApi'

/** Falha se o navegador abrir qualquer diálogo nativo (alert/confirm/prompt). */
function forbidNativeDialogs(page: Page): string[] {
  const seen: string[] = []
  page.on('dialog', (d) => {
    seen.push(d.message())
    void d.dismiss().catch(() => {})
  })
  return seen
}

describe('Turmas coordenacao', () => {
  it('professor só consulta: sem criar, editar nem matricular @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedClass('cls_9a', '9º ano A', 'usr_ana', [{ id: 'stu_bia', name: 'Beatriz Lima' }])
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/turmas')
    await expect(page.getByRole('heading', { name: 'Turmas', level: 1 })).toBeVisible()
    await expect(page.getByText('As turmas em que você é o professor responsável.')).toBeVisible()
    await expect(page.getByRole('button', { name: /Nova turma/ })).toHaveCount(0)
    await expect(page.getByRole('button', { name: /Excluir/ })).toHaveCount(0)

    await page.getByText('9º ano A').click()
    await expect(page.getByRole('button', { name: /Editar turma/ })).toHaveCount(0)
    await page.getByRole('navigation', { name: 'Seções da turma' }).getByRole('button', { name: 'Alunos' }).click()
    await expect(page.getByText('Beatriz Lima')).toBeVisible()
    await expect(page.getByRole('button', { name: /Matricular aluno/ })).toHaveCount(0)
    await expect(page.getByRole('button', { name: /Remover/ })).toHaveCount(0)
    expect(api.classCalls).toEqual([])
  })

  it('professor sem turmas vê que elas vêm da coordenação @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/turmas')
    await expect(page.getByText('As turmas são criadas pela coordenação da escola.')).toBeVisible()
  })

  it('coordenação cria turma com professor, matricula aluno novo com convite e existente @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Authenticate.asCoordinator())
    await page.goto('/coordenador/turmas')
    await page.getByRole('button', { name: /Nova turma/ }).click()
    const create = page.getByRole('dialog')
    await create.getByLabel('Nome da turma').fill('6º ano B')
    await expect(create.getByRole('button', { name: 'Criar' })).toBeDisabled()
    await create.getByLabel('Professor responsável').selectOption('usr_ana')
    await create.getByRole('button', { name: 'Criar' }).click()
    await expect(page.getByRole('heading', { name: '6º ano B' })).toBeVisible()
    expect(api.classCalls[0]).toMatchObject({ method: 'POST', path: '/v1/classes', body: { name: '6º ano B', owner_id: 'usr_ana' } })

    // Aluno novo: nasce com login e o link aparece no modal.
    await page.getByRole('navigation', { name: 'Seções da turma' }).getByRole('button', { name: 'Alunos' }).click()
    await page.getByRole('button', { name: /Matricular aluno/ }).first().click()
    const modal = page.getByRole('dialog')
    await modal.getByRole('button', { name: 'Novo aluno' }).click()
    await modal.getByLabel('Nome').fill('João Pedro')
    await modal.getByRole('button', { name: 'Criar aluno e gerar convite' }).click()
    await expect(modal.getByLabel('Link de convite')).toHaveValue(/\/convite#token=tok-stu_/)
    await expect(modal).toContainText('João Pedro')
    await modal.getByRole('button', { name: 'Concluir' }).click()
    await expect(page.locator('.student-list')).toContainText('João Pedro')

    // Aluno já cadastrado: escolhido da lista da escola.
    await page.getByRole('button', { name: /Matricular aluno/ }).first().click()
    await expect(modal.getByRole('button', { name: 'Aluno já cadastrado' })).toHaveAttribute('aria-pressed', 'true')
    await modal.getByLabel('Aluno').selectOption('stu_bia')
    await modal.getByRole('button', { name: 'Matricular' }).click()
    await expect(page.locator('.student-list')).toContainText('Beatriz Lima')

    // Remover pede confirmação própria e mantém a conta.
    await page.getByRole('button', { name: 'Remover Beatriz Lima' }).click()
    const confirm = page.getByRole('dialog')
    await expect(confirm).toContainText('A conta do aluno continua ativa')
    await confirm.getByRole('button', { name: 'Remover' }).click()
    await expect(page.locator('.student-list')).not.toContainText('Beatriz Lima')
    expect(native).toEqual([])
  })

  it('coordenação troca o professor e não exclui turma com alunos @regression', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.people.professor.push({ id: 'usr_bruno', name: 'Bruno', login: 'bruno@escola.didax', role: 'professor', status: 'active' })
    api.seedClass('cls_9a', '9º ano A', 'usr_ana', [{ id: 'stu_bia', name: 'Beatriz Lima' }])
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Authenticate.asCoordinator())
    await page.goto('/coordenador/turmas')
    await expect(page.getByText('Professor: Ana')).toBeVisible()
    await page.getByRole('button', { name: 'Excluir 9º ano A' }).click()
    await expect(page.getByRole('dialog')).toContainText('tem alunos. Remova os alunos antes de excluir')
    await page.getByRole('dialog').getByRole('button', { name: 'Excluir' }).click()
    await expect(page.getByText(/remova-os antes de excluir/)).toBeVisible()

    await page.getByText('9º ano A').click()
    await page.getByRole('button', { name: /Editar turma/ }).click()
    await page.getByLabel('Professor responsável').selectOption('usr_bruno')
    await page.getByRole('dialog').getByRole('button', { name: 'Salvar' }).click()
    expect(api.classCalls.at(-1)).toMatchObject({ method: 'PATCH', body: { owner_id: 'usr_bruno' } })
    expect(native).toEqual([])
  })
})
