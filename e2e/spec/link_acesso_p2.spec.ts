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

/** BACKLOG-PILOTO P2-4: a escola gera o link de acesso do aluno que esqueceu a senha. */
describe('Link de acesso pela escola (P2-4)', () => {
  it('coordenação gera link novo para o aluno, com confirmação própria @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedClass('cls_9a', '9º ano A', 'usr_ana', [{ id: 'stu_bia', name: 'Beatriz Lima' }])
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Authenticate.asCoordinator())
    await page.goto('/coordenador/turmas/cls_9a?tab=students')
    await page.getByRole('navigation', { name: 'Seções da turma' }).getByRole('button', { name: 'Alunos' }).click()
    await page.getByRole('button', { name: 'Gerar link de acesso para Beatriz Lima' }).click()

    const confirm = page.getByRole('dialog')
    await expect(confirm).toContainText('A senha atual continua valendo até o link ser usado')
    await confirm.getByRole('button', { name: 'Gerar link' }).click()

    const result = page.getByRole('dialog', { name: 'Link de acesso' })
    await expect(result.getByLabel('Link de convite')).toHaveValue(/\/convite#token=reset-stu_bia$/)
    await expect(result).toContainText('Link novo para Beatriz Lima')
    await result.locator('.modal__foot').getByRole('button', { name: 'Fechar' }).click()
    await expect(page.getByRole('dialog')).toHaveCount(0)

    expect(api.classCalls).toContainEqual(expect.objectContaining({ method: 'POST', path: '/v1/school/people/stu_bia/access-link' }))
    expect(native).toEqual([])
  })

  it('professor não vê a ação de gerar link @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedClass('cls_9a', '9º ano A', 'usr_ana', [{ id: 'stu_bia', name: 'Beatriz Lima' }])
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessor())
    await page.goto('/turmas/cls_9a')
    await page.getByRole('navigation', { name: 'Seções da turma' }).getByRole('button', { name: 'Alunos' }).click()
    await expect(page.locator('.student-list')).toContainText('Beatriz Lima')
    await expect(page.getByRole('button', { name: /Gerar link de acesso/ })).toHaveCount(0)
    expect(api.classCalls.filter((c) => c.path.includes('access-link'))).toHaveLength(0)
  })
})

describe('Professores pela escola (P2-4)', () => {
  it('coordenação convida professor novo e reemite o link de quem não entrou @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Authenticate.asCoordinator())
    await page.goto('/coordenador/turmas')
    await page.getByRole('button', { name: 'Professores' }).click()
    const dialog = page.getByRole('dialog', { name: 'Professores' })

    // Professor ativo: sem link (redefinir a senha dele é com a Didax).
    await expect(dialog.locator('.professors__row', { hasText: 'Ana' })).toContainText('Ativo')
    await expect(dialog.getByRole('button', { name: 'Gerar link de acesso para Ana' })).toHaveCount(0)

    const form = dialog.getByRole('form', { name: 'Convidar professor' })
    await form.getByLabel('Nome').fill('Márcia Souza')
    await form.getByLabel('E-mail ou usuário').fill('marcia@escola.com.br')
    await form.getByRole('button', { name: 'Convidar' }).click()
    await expect(dialog.getByLabel('Link de convite')).toHaveValue(/\/convite#token=inv-usr_/)
    await expect(dialog).toContainText('Convite criado para Márcia Souza')
    expect(api.classCalls).toContainEqual(
      expect.objectContaining({ method: 'POST', path: '/v1/school/people', body: { role: 'professor', name: 'Márcia Souza', email: 'marcia@escola.com.br' } }),
    )

    // Aparece pendente e com link reemitível.
    const row = dialog.locator('.professors__row', { hasText: 'Márcia Souza' })
    await expect(row).toContainText('Aguardando primeiro acesso')
    await row.getByRole('button', { name: 'Gerar link de acesso para Márcia Souza' }).click()
    await expect(dialog).toContainText('Link novo para Márcia Souza')
    await expect(dialog.getByLabel('Link de convite')).toHaveValue(/\/convite#token=reset-usr_/)

    // Login repetido: erro no próprio modal.
    await form.getByLabel('Nome').fill('Outra Márcia')
    await form.getByLabel('E-mail ou usuário').fill('marcia@escola.com.br')
    await form.getByRole('button', { name: 'Convidar' }).click()
    await expect(dialog.getByText('já existe alguém com este login')).toBeVisible()
    expect(native).toEqual([])
  })
})
