import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Backoffice } from './screenplay/Backoffice'
import { BACKOFFICE_ROUTES, BackofficeApi, DASHBOARD_KEYS, FAIR_USE_KEYS, IMPORT_KEYS, MODULES_KEYS, OPERATOR, SCHOOL_KEYS } from './screenplay/mock/BackofficeApi'

const TURMAS = 'codigo;nome;professor\n5A;5º ano A;marcia@escola.com\n'
const USUARIOS = 'papel;nome;email;usuario;turmas\nprofessor;Márcia Lima;marcia@escola.com;;\naluno;Ana Souza;;;5A\n'
const csv = (name: string, content: string) => ({ name, mimeType: 'text/csv', buffer: Buffer.from(content) })

const PILOTO = {
  name: 'Escola Piloto',
  legal: 'Escola Piloto Ltda',
  cnpj: '11222333000181',
  cep: '01310100',
  street: 'Av. Paulista',
  number: '1000',
  district: 'Bela Vista',
  city: 'São Paulo',
  uf: 'SP',
  contactName: 'Diretora Ana',
  contactEmail: 'direcao@piloto.com.br',
  contactPhone: '11988887777',
}

/**
 * Confirmação própria do backoffice (BO-13): confere título e mensagem e
 * responde pelo botão do modal. Nunca é o diálogo nativo do navegador.
 */
async function answerConfirm(page: Page, title: string, message: string | RegExp, button: string) {
  const dialog = page.getByRole('alertdialog', { name: title })
  await expect(dialog).toBeVisible()
  await expect(dialog).toContainText(message)
  await dialog.getByRole('button', { name: button, exact: true }).click()
  await expect(dialog).toHaveCount(0)
}

/** Falha se o navegador abrir qualquer diálogo nativo (alert/confirm/prompt). */
function forbidNativeDialogs(page: Page): string[] {
  const seen: string[] = []
  page.on('dialog', (d) => {
    seen.push(d.message())
    void d.dismiss().catch(() => {})
  })
  return seen
}

/** Preenche o cadastro completo (BO-11). Campos mascarados recebem só dígitos. */
async function fillSchool(page: Page, d = PILOTO) {
  const form = page.getByRole('form', { name: /Nova escola|Dados da escola/ })
  await form.getByLabel('Nome da escola').fill(d.name)
  await form.getByLabel('Razão social').fill(d.legal)
  await form.getByLabel('CNPJ').fill(d.cnpj)
  await form.getByLabel('CEP').fill(d.cep)
  await form.getByLabel('Logradouro').fill(d.street)
  await form.getByLabel('Número').fill(d.number)
  await form.getByLabel('Bairro').fill(d.district)
  await form.getByLabel('Cidade').fill(d.city)
  await form.getByLabel('UF').selectOption(d.uf)
  await form.getByLabel('Nome', { exact: true }).fill(d.contactName)
  await form.getByLabel('E-mail').fill(d.contactEmail)
  await form.getByLabel('Telefone').fill(d.contactPhone)
}

describe('Backoffice', () => {
  it('operador cria escola, valida, importa e baixa os convites @smoke @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.getByRole('navigation', { name: 'Backoffice' }).getByRole('link', { name: 'Escolas' }).click()
    await page.getByRole('main').getByRole('link', { name: 'Nova escola' }).click()
    await fillSchool(page)
    await page.getByRole('button', { name: 'Criar escola' }).click()
    await expect(page).toHaveURL(/\/backoffice\/escolas\/sch_escola-piloto\/usuarios$/)
    await expect(page.locator('.bo__subtitle')).toContainText('CNPJ 11.222.333/0001-81')
    await expect(page.locator('.bo__subtitle')).toContainText('São Paulo/SP')
    expect(api.schoolWrites[0]).toMatchObject({
      id: 'sch_escola-piloto',
      cnpj: '11222333000181',
      address: { cep: '01310100', uf: 'SP' },
      contact: { phone: '11988887777', email: 'direcao@piloto.com.br' },
    })
    await page.getByRole('link', { name: 'Importar' }).click()
    await expect(page).toHaveURL(/\/importar$/)

    const importar = page.getByRole('button', { name: 'Importar' })
    await page.getByLabel('turmas.csv').setInputFiles(csv('turmas.csv', TURMAS))
    await page.getByLabel('usuarios.csv').setInputFiles(csv('usuarios.csv', USUARIOS))
    await expect(importar).toBeDisabled()

    await page.getByRole('button', { name: 'Validar' }).click()
    const summary = page.getByTestId('import-summary')
    await expect(summary).toContainText('Validação ok. Nada foi gravado ainda.')
    await expect(summary).toContainText('Matrículas previstas: 1')
    await expect(importar).toBeEnabled()

    await importar.click()
    await expect(summary).toContainText('Importação concluída.')
    await expect(summary).toContainText('Convites gerados: 2')
    expect(api.importCalls.map((c) => c.dryRun)).toEqual([true, false])

    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name: 'Baixar convites (.csv)' }).click(),
    ])
    expect(download.suggestedFilename()).toBe('convites-sch_escola-piloto.csv')
    const content = readFileSync((await download.path())!, 'utf8')
    expect(content.startsWith('﻿linha;papel;nome;login;situacao;link_convite;expira_em;usuario')).toBe(true)
    expect(content).toContain('ana.souza;criado;http://127.0.0.1:5173/convite#token=tok-ana.souza;')
    // Professora com e-mail também tem usuário gerado (nome.sobrenome).
    expect(content).toMatch(/Márcia Lima;marcia@escola\.com;criado;[^\r\n]*;marcia\.lima\r\n/)

    await page.getByRole('link', { name: 'Usuários' }).click()
    // A lista separa por papel e abre na primeira aba com gente (Professores,
    // aqui): a aluna importada fica na aba Alunos.
    await page.getByRole('tablist', { name: 'Papel' }).getByRole('tab', { name: /^Alunos/ }).click()
    const ana = page.getByRole('row', { name: /Ana Souza/ })
    await expect(ana).toContainText('ana.souza')
    await expect(ana).toContainText('Aguardando senha')
    await expect(page.locator('.bo__subtitle')).toContainText('1 aluno · 0 ativos · 2 aguardando senha · 1 turma')
  })

  it('menu lateral igual ao do app marca a seção atual @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    const nav = page.getByRole('navigation', { name: 'Backoffice' })
    await expect(page.locator('aside.sidebar')).toBeVisible()
    await expect(nav.getByRole('link')).toHaveText(['Painel', 'Escolas', 'Módulos', 'Créditos de IA', 'Qualidade da IA', 'Auditoria', 'Saúde do sistema'])
    await expect(nav.getByRole('link', { name: 'Painel' })).toHaveClass(/nav-item--active/)
    await nav.getByRole('link', { name: 'Escolas' }).click()
    await expect(nav.getByRole('link', { name: 'Nova escola' })).toHaveCount(0)
    await expect(nav.getByRole('link', { name: 'Escolas' })).toHaveClass(/nav-item--active/)
    await expect(nav.getByRole('link', { name: 'Painel' })).not.toHaveClass(/nav-item--active/)
    await page.getByRole('link', { name: 'Escola Piloto', exact: true }).click()
    await expect(nav.getByRole('link', { name: 'Escolas' })).toHaveClass(/nav-item--active/)
    await nav.getByRole('link', { name: 'Auditoria' }).click()
    await expect(nav.getByRole('link', { name: 'Auditoria' })).toHaveClass(/nav-item--active/)
    await expect(nav.getByRole('link', { name: 'Escolas' })).not.toHaveClass(/nav-item--active/)
    await expect(page.locator('.sidebar__footer')).toContainText('Operadora Didax')
  })

  it('cadastro incompleto ou CNPJ inválido não chega ao servidor @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/nova')
    await page.getByRole('button', { name: 'Criar escola' }).click()
    const form = page.getByRole('form', { name: 'Nova escola' })
    await expect(form.locator('.field__error')).toHaveCount(13)
    await fillSchool(page, { ...PILOTO, cnpj: '11222333000180' })
    await page.getByRole('button', { name: 'Criar escola' }).click()
    await expect(form.locator('.field--error')).toHaveCount(1)
    await expect(form.locator('.field--error')).toContainText('CNPJ inválido.')
    await expect(form.getByLabel('CNPJ')).toHaveValue('11.222.333/0001-80')
    expect(api.schoolWrites).toHaveLength(0)
  })

  it('operador edita os dados da escola e o responsável @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/sch_piloto/dados')
    await expect(page.getByRole('status').filter({ hasText: 'Cadastro incompleto' })).toBeVisible()
    await expect(page.getByLabel('ID no sistema')).toBeDisabled()
    await fillSchool(page, { ...PILOTO, name: 'Escola Piloto Centro', contactName: 'Novo Diretor' })
    await page.getByRole('button', { name: 'Salvar alterações' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'Dados salvos.' })).toBeVisible()
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Escola Piloto Centro')
    await expect(page.getByTestId('school-contact')).toContainText('Novo Diretor · direcao@piloto.com.br · (11) 98888-7777')
    expect(api.schoolWrites[0]).toMatchObject({ name: 'Escola Piloto Centro', cnpj: '11222333000181' })
  })

  it('validação com erro mostra a linha e não libera a importação @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/sch_piloto/importar')
    await page.getByLabel('usuarios.csv').setInputFiles(csv('usuarios.csv', 'papel;nome;turmas\naluno;Zé;9Z\n'))
    await page.getByRole('button', { name: 'Validar' }).click()
    const alert = page.locator('.bo__errors')
    await expect(alert).toContainText('1 erro(s). Nada foi gravado.')
    await expect(alert).toContainText('usuarios.csv linha 2: turma "9Z" não está')
    await expect(page.getByRole('button', { name: 'Importar' })).toBeDisabled()
    expect(api.importCalls).toEqual([{ dryRun: true }])
  })

  it('operador gera link novo e desativa usuário com confirmação @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedUser({ id: 'stu_1', name: 'Ana Souza', role: 'aluno', login: 'ana.souza.5a', status: 'pending', classes: ['5º ano A'], school: 'sch_piloto' })
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/sch_piloto/usuarios')
    const row = page.getByRole('row', { name: /Ana Souza/ })
    const native = forbidNativeDialogs(page)
    await row.getByRole('button', { name: 'Gerar convite' }).click()
    await answerConfirm(page, 'Gerar convite', 'Os links anteriores deixam de valer.', 'Gerar convite')
    await expect(page.getByLabel('Link de convite')).toHaveValue('http://127.0.0.1:5173/convite#token=reemitido-stu_1')
    await expect(page.locator('.bo__invite')).toContainText('uma única vez')

    await row.getByRole('button', { name: 'Desativar' }).click()
    await answerConfirm(page, 'Desativar usuário', 'Ana Souza não consegue mais entrar', 'Desativar')
    await expect(row).toContainText('Desativado')
    await expect(row.getByRole('button', { name: 'Gerar convite' })).toHaveCount(0)

    await page.getByRole('link', { name: 'Auditoria' }).first().click()
    await expect(page.getByRole('table', { name: 'Auditoria' })).toContainText('Desativou usuário')
    expect(native).toEqual([])
  })

  it('desativar e reativar escola pelo topo da escola, com o impacto na confirmação @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedUser({ id: 'stu_1', name: 'Ana', role: 'aluno', login: 'ana.5a', status: 'active', classes: ['5A'], school: 'sch_piloto' })
    api.seedUser({ id: 'stu_2', name: 'Bia', role: 'aluno', login: 'bia.5a', status: 'pending', classes: ['5A'], school: 'sch_piloto' })
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    const native = forbidNativeDialogs(page)
    await page.goto('/backoffice/escolas/sch_piloto')
    await page.getByRole('button', { name: 'Desativar escola' }).click()
    await answerConfirm(page, 'Desativar escola', '2 pessoas perdem o acesso a Escola Piloto até você reativar.', 'Desativar')
    await expect(page.locator('.bo__subtitle')).toContainText('Desativada')
    await expect(page.getByRole('status').filter({ hasText: 'Escola desativada' })).toBeVisible()

    await page.getByRole('button', { name: 'Reativar escola' }).click()
    await answerConfirm(page, 'Reativar escola', 'Escola Piloto volta a ter acesso.', 'Reativar')
    await expect(page.locator('.bo__subtitle')).toContainText('Ativa')
    await expect(page.getByRole('status').filter({ hasText: 'Escola desativada' })).toHaveCount(0)

    await page.getByRole('link', { name: 'Editar dados' }).click()
    await expect(page).toHaveURL(/\/backoffice\/escolas\/sch_piloto\/dados$/)
    await expect(page.getByRole('form', { name: 'Dados da escola' })).toBeVisible()
    expect(native).toEqual([])
  })

  it('lista de escolas tem Editar e Desativar em cada linha @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedSchool('sch_outra', 'Outra Escola')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas')
    const row = page.getByRole('row', { name: /Escola Piloto/ })

    // Ações só com ícone: sem texto visível, com dica e nome acessível.
    const off = row.getByRole('button', { name: 'Desativar Escola Piloto' })
    const edit = row.getByRole('link', { name: 'Editar Escola Piloto' })
    const native = forbidNativeDialogs(page)
    await expect(off).toHaveText('')
    await expect(off.locator('svg')).toHaveCount(1)
    await expect(edit).toHaveText('')
    // Dica própria, não o title do navegador.
    await expect(off).not.toHaveAttribute('title', /.*/)
    await expect(edit).not.toHaveAttribute('title', /.*/)
    await expect(off.locator('xpath=..')).toHaveAttribute('data-tip', 'Desativar escola')
    await expect(edit.locator('xpath=..')).toHaveAttribute('data-tip', 'Editar dados')

    // Cancelar pelo botão, por Esc e clicando fora não muda nada.
    await off.click()
    await answerConfirm(page, 'Desativar escola', 'Ninguém da escola conseguirá entrar', 'Cancelar')
    await off.click()
    await expect(page.getByRole('alertdialog')).toBeVisible()
    await expect(page.getByRole('alertdialog').getByRole('button', { name: 'Cancelar' })).toBeFocused()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('alertdialog')).toHaveCount(0)
    await expect(off).toBeFocused()
    await off.click()
    await page.mouse.click(5, 5)
    await expect(page.getByRole('alertdialog')).toHaveCount(0)
    await expect(row).toContainText('Ativa')

    await off.click()
    await answerConfirm(page, 'Desativar escola', 'Ninguém da escola conseguirá entrar', 'Desativar')
    await expect(row).toContainText('Desativada')
    await expect(row.getByRole('button', { name: 'Reativar Escola Piloto' }).locator('xpath=..')).toHaveAttribute('data-tip', 'Reativar escola')
    expect(native).toEqual([])
    await expect(page.getByRole('row', { name: /Outra Escola/ })).toContainText('Ativa')

    await row.getByRole('link', { name: 'Editar Escola Piloto' }).click()
    await expect(page).toHaveURL(/\/backoffice\/escolas\/sch_piloto\/dados$/)

    await page.goto('/backoffice/auditoria')
    await expect(page.getByRole('table', { name: 'Auditoria' })).toContainText('Desativou escola')
  })

  it('no celular o menu vira gaveta e nenhuma tela rola na horizontal @regression', async ({ actor, page }) => {
    await page.setViewportSize({ width: 375, height: 800 })
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto', 'active', { cnpj: '11222333000181', address: { cep: '', street: '', number: '', complement: '', district: '', city: 'São Paulo', uf: 'SP' } })
    api.seedUser({ id: 'stu_1', name: 'Ana Souza', role: 'aluno', login: 'familia.souza.com.muito.longo@exemplo.com.br', status: 'pending', classes: ['5º ano A'], school: 'sch_piloto' })
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    const sidebar = page.locator('#bo-sidebar')
    const openMenu = page.getByRole('button', { name: 'Abrir menu' })
    await expect(openMenu).toBeVisible()
    await expect(sidebar).not.toBeInViewport()
    await openMenu.click()
    await expect(openMenu).toHaveAttribute('aria-expanded', 'true')
    await expect(sidebar).toBeInViewport()
    await expect(sidebar).toContainText('Operadora Didax')
    await page.keyboard.press('Escape')
    await expect(sidebar).not.toBeInViewport()
    await openMenu.click()
    await sidebar.getByRole('link', { name: 'Auditoria' }).click()
    await expect(sidebar).not.toBeInViewport()

    const noOverflow = async () =>
      expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
    for (const path of [
      '/backoffice/painel',
      '/backoffice/escolas',
      '/backoffice/escolas/sch_piloto/usuarios',
      '/backoffice/escolas/sch_piloto/importar',
      '/backoffice/escolas/sch_piloto/dados',
      '/backoffice/escolas/nova',
      '/backoffice/auditoria',
    ]) {
      await page.goto(path)
      await expect(page.locator('h1.bo__title')).toBeVisible()
      await noOverflow()
    }
    // Tabela vira cartão: rótulo ao lado do valor, sem cabeçalho de tabela.
    await page.goto('/backoffice/escolas/sch_piloto/usuarios')
    await expect(page.locator('table[aria-label="Usuários"] thead')).toBeHidden()
    // O login fica sob o nome, na mesma célula; o longo não pode empurrar a tela.
    await expect(page.getByRole('row', { name: /Ana Souza/ })).toContainText('familia.souza.com.muito.longo@exemplo.com.br')
    await noOverflow()
  })

  it('painel mostra indicadores, gráficos com dica e reemissão de convite @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_a', 'Escola A')
    api.seedSchool('sch_b', 'Escola B')
    api.seedUser({ id: 'usr_b2', name: 'Bruno Lima', role: 'professor', login: 'bruno@b.com', status: 'pending', classes: [], school: 'sch_b' })
    const days = (api.dashboard.ai_by_day as { day: string; count: number }[]).map((d, i) => ({
      ...d, count: i === 29 ? 12 : i === 20 ? 4 : 0, cost_micro_usd: i === 29 ? 1_000_000 : i === 20 ? 250_000 : 0,
    }))
    api.dashboard = {
      ...api.dashboard,
      schools: 2, active_schools: 2, users: 8, active_users: 4, pending_users: 4,
      activation_rate: 0.5, active_7d: 3, ai_7d: 12, ai_30d: 16, ai_by_day: days,
      cost_30d_micro_usd: 1_250_000, cost_7d_micro_usd: 1_000_000, cost_prev_7d_micro_usd: 0, unpriced_30d: 0,
      month_start: '2026-12-01', cost_month_micro_usd: 1_100_000, ai_month: 13,
      ai_by_model: [
        { model: 'claude-sonnet-5', count: 10, errors: 1, unpriced: 0, cost_micro_usd: 1_249_000, tokens: { input: 120_000, output: 98_500, cache_read: 0, cache_write: 0 } },
        { model: 'claude-haiku-5-5', count: 6, errors: 0, unpriced: 0, cost_micro_usd: 1_000, tokens: { input: 950, output: 400, cache_read: 0, cache_write: 0 } },
      ],
      ai_by_feature: [
        { feature: 'plano_gerar', count: 10, errors: 1, cost_micro_usd: 1_249_000, models: ['claude-sonnet-5'] },
        { feature: 'chat', count: 6, errors: 0, cost_micro_usd: 1_000, models: ['claude-haiku-5-5'] },
      ],
      per_school: [
        { id: 'sch_a', name: 'Escola A', status: 'active', students: 3, active: 3, pending: 1, activation_rate: 0.75, active_7d: 2, last_access: new Date(Date.now() - 2 * 86_400_000).toISOString(), ai_7d: 12, ai_30d: 16,
          cost_30d_micro_usd: 1_250_000, unpriced_30d: 1, ai_tokens_30d: { input: 120_950, output: 98_900, cache_read: 0, cache_write: 0 },
          ai_by_feature: [{ feature: 'chat', count: 6, errors: 0, cost_micro_usd: 1_000, models: ['claude-haiku-5-5'] }],
          ai_users: [
            { user_id: 'usr_a1', name: 'Ana Souza', role: 'professor', count: 10, errors: 1, unpriced: 0, cost_micro_usd: 1_249_000,
              tokens: { input: 120_000, output: 98_500, cache_read: 0, cache_write: 0 },
              by_feature: [
                { feature: 'plano_gerar', count: 8, errors: 1, cost_micro_usd: 1_200_000, models: ['claude-sonnet-5'] },
                { feature: 'chat', count: 2, errors: 0, cost_micro_usd: 49_000, models: ['claude-haiku-5-5'] },
              ] },
            { user_id: 'usr_a9', name: 'Caio Aluno', role: 'aluno', count: 6, errors: 0, unpriced: 1, cost_micro_usd: 1_000,
              tokens: { input: 950, output: 400, cache_read: 0, cache_write: 0 },
              by_feature: [{ feature: 'chat', count: 6, errors: 0, cost_micro_usd: 1_000, models: ['claude-haiku-5-5'] }] },
          ] },
        { id: 'sch_b', name: 'Escola B', status: 'active', students: 3, active: 1, pending: 3, activation_rate: 0.25, active_7d: 1, ai_7d: 0, ai_30d: 0 },
      ],
      expiring_invites: [
        { user_id: 'usr_b2', name: 'Bruno Lima', login: 'bruno@b.com', role: 'professor', school_id: 'sch_b', school_name: 'Escola B', expires_at: new Date(Date.now() + 30 * 3_600_000).toISOString() },
      ],
      low_activation: [
        { id: 'sch_b', name: 'Escola B', status: 'active', students: 3, active: 1, pending: 3, activation_rate: 0.25, active_7d: 1, ai_7d: 0, ai_30d: 0 },
      ],
    }
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await expect(page).toHaveURL(/\/backoffice\/painel$/)
    await expect(page.getByTestId('kpi-activation')).toContainText('50%')
    await expect(page.getByTestId('kpi-activation')).toContainText('4 de 8 contas com senha definida')
    await expect(page.getByTestId('kpi-schools')).toContainText('2')
    await expect(page.getByTestId('kpi-pending')).toContainText('1 convite(s) vencem em 3 dias')
    await expect(page.getByTestId('kpi-active7')).toContainText('3')
    await expect(page.getByTestId('kpi-ai')).toContainText('16 em 30 dias')
    await expect(page.getByTestId('kpi-ai-cost')).toContainText('US$ 1,25')

    // Colunas: só os dias com uso desenham barra; rótulo só no máximo; dica no foco.
    const chart = page.getByRole('group', { name: 'Chamadas de IA por dia nos últimos 30 dias' })
    await expect(chart.locator('path.bo__bar')).toHaveCount(2)
    await expect(chart.locator('text.bo__value')).toHaveText(['12'])
    const lastDay = days[29].day.split('-')
    await chart.getByRole('img', { name: `${lastDay[2]}/${lastDay[1]}: 12 chamadas` }).focus()
    await expect(page.locator('.bo__chart-tip')).toContainText('12 chamadas')
    await page.getByRole('button', { name: 'Ver tabela', exact: true }).click()
    await expect(page.getByRole('table', { name: 'Chamadas de IA por dia' }).locator('tbody tr')).toHaveCount(30)
    await page.getByRole('button', { name: 'Ver gráfico', exact: true }).click()

    // Abas: a Visão geral abre por padrão e cada aba guarda seu nome na URL.
    await expect(page.getByRole('tab', { name: 'Visão geral' })).toHaveAttribute('aria-selected', 'true')
    await expect(page.getByTestId('ai-cost')).toHaveCount(0)
    await page.getByRole('tab', { name: 'Uso de IA' }).click()
    await expect(page).toHaveURL(/aba=uso/)
    // Onde a IA foi usada: por funcionalidade, todas as escolas ou uma escola.
    const where = page.getByRole('table', { name: 'Chamadas de IA por funcionalidade' })
    await expect(where.locator('tbody tr')).toHaveCount(2)
    await expect(where.locator('tbody tr').first()).toContainText('Gerar plano de aula')
    await expect(where.locator('tbody tr').first()).toContainText('63%')
    await expect(where.locator('tbody tr').first()).toContainText('claude-sonnet-5')
    await expect(where.locator('tbody tr').first()).toContainText('US$ 1,25')
    await expect(where.locator('tbody tr').nth(1)).toContainText('< US$ 0,01')
    const schoolSelect = page.getByTestId('ai-by-feature').getByLabel('Escola')
    await expect(schoolSelect.locator('option')).toHaveText(['Todas as escolas', 'Escola A'])
    await schoolSelect.selectOption('sch_a')
    await expect(where.locator('tbody tr')).toHaveCount(1)
    await expect(where.locator('tbody tr')).toContainText('Chat do Tuco')
    await expect(where.locator('tbody tr')).toContainText('100%')

    await page.getByRole('tab', { name: 'Gasto de IA' }).click()
    // Gasto de IA: indicadores, gráficos com tabela e gasto por modelo.
    const cost = page.getByTestId('ai-cost')
    await expect(cost.getByTestId('cost-month')).toContainText('Gasto em dezembro')
    await expect(cost.getByTestId('cost-month')).toContainText('US$ 1,10')
    await expect(cost.getByTestId('cost-month')).toContainText('13 chamadas desde o dia 1')
    await expect(cost.getByTestId('cost-30d')).toContainText('US$ 1,25')
    await expect(cost.getByTestId('cost-7d')).toContainText('US$ 1,00')
    await expect(cost.getByTestId('cost-7d')).toContainText('sem gasto nos 7 dias anteriores')
    await expect(cost.getByTestId('cost-per-call')).toContainText('US$ 0,08')
    await expect(cost.getByTestId('cost-top-school')).toContainText('Escola A')
    await expect(cost.getByTestId('cost-top-school')).toContainText('100% do total')
    await expect(cost.getByRole('group', { name: 'Gasto de IA por dia nos últimos 30 dias' }).locator('path.bo__bar')).toHaveCount(2)
    const bySchool = cost.getByRole('group', { name: 'Gasto de IA por escola' })
    await expect(bySchool.getByRole('img')).toHaveCount(1)
    await expect(bySchool.getByRole('img').first()).toHaveAccessibleName(/Escola A: US\$ 1,25 · 100%/)
    await bySchool.getByRole('img').first().hover()
    await expect(bySchool.locator('.bo__chart-tip')).toContainText('121 mil tokens de entrada')
    const byFeature = cost.getByRole('group', { name: 'Gasto de IA por funcionalidade' })
    await expect(byFeature.getByRole('img').first()).toHaveAccessibleName(/Gerar plano de aula: US\$ 1,25/)
    await expect(cost.getByRole('table', { name: 'Gasto de IA por modelo' }).locator('tbody tr').first()).toContainText('claude-sonnet-5')
    const schoolView = cost.getByRole('group', { name: 'Visão do gasto por escola' })
    await schoolView.getByRole('button', { name: 'Tabela' }).click()
    await expect(cost.getByRole('table', { name: 'Gasto de IA por escola' })).toContainText('121 mil / 98,9 mil')
    // Pizza: uma fatia por escola (aqui só uma, o anel inteiro), legenda com valor e %.
    await schoolView.getByRole('button', { name: 'Pizza' }).click()
    await expect(schoolView.getByRole('button', { name: 'Pizza' })).toHaveAttribute('aria-pressed', 'true')
    const schoolPie = cost.getByRole('group', { name: 'Gasto de IA por escola (pizza)' })
    await expect(schoolPie.getByRole('img')).toHaveCount(1)
    await expect(schoolPie.getByRole('listitem')).toHaveText(['Escola AUS$ 1,25 · 100%'])
    await schoolView.getByRole('button', { name: 'Barras' }).click()
    const featureView = cost.getByRole('group', { name: 'Visão do gasto por funcionalidade' })
    await featureView.getByRole('button', { name: 'Pizza' }).click()
    const featurePie = cost.getByRole('group', { name: 'Gasto de IA por funcionalidade (pizza)' })
    await expect(featurePie.getByRole('img')).toHaveCount(2)
    await featurePie.getByRole('img').first().focus()
    await expect(featurePie.locator('.bo__chart-tip')).toContainText('Gerar plano de aula')
    await expect(featurePie.locator('.bo__donut-total')).toHaveText('100%')
    const modelView = cost.getByRole('group', { name: 'Visão do gasto por modelo' })
    await modelView.getByRole('button', { name: 'Pizza' }).click()
    await expect(cost.getByRole('group', { name: 'Gasto de IA por modelo (pizza)' }).getByRole('listitem')).toHaveCount(2)
    await cost.getByRole('button', { name: 'Ver tabela do gasto por dia' }).click()
    await expect(cost.getByRole('table', { name: 'Gasto de IA por dia' }).locator('tbody tr').first()).toContainText('US$ 1,00')
    await cost.getByRole('button', { name: 'Ver gráfico do gasto por dia' }).click()

    await page.getByRole('tab', { name: 'Uso de IA' }).click()
    // Gasto por pessoa: mais caro primeiro, com escola, tokens e onde mais gastou.
    const people = page.getByRole('table', { name: 'Gasto de IA por pessoa' })
    await expect(people.locator('tbody tr')).toHaveCount(2)
    await expect(people.locator('tbody tr').first()).toContainText('Ana Souza')
    await expect(people.locator('tbody tr').first()).toContainText('Escola A')
    await expect(people.locator('tbody tr').first()).toContainText('120 mil / 98,5 mil')
    await expect(people.locator('tbody tr').first()).toContainText('US$ 1,25')
    await expect(people.locator('tbody tr').first()).toContainText('Gerar plano de aula')
    await expect(people.locator('tbody tr').nth(1)).toContainText('Aluno')
    await expect(people.locator('tbody tr').nth(1)).toContainText('+ 1 sem preço')
    // Onde cada pessoa usou a IA: resumo na linha e detalhe por funcionalidade.
    await expect(people.locator('tbody tr').first()).toContainText('Gerar plano de aula e mais 1')
    const detailBtn = people.getByRole('button', { name: 'Detalhar o uso de IA de Ana Souza' })
    await expect(detailBtn).toHaveAttribute('aria-expanded', 'false')
    await detailBtn.click()
    await expect(people.getByRole('button', { name: 'Ocultar o uso de IA de Ana Souza' })).toHaveAttribute('aria-expanded', 'true')
    const anaDetail = page.getByRole('table', { name: 'Onde Ana Souza usou a IA' })
    await expect(anaDetail.locator('tbody tr')).toHaveCount(2)
    const planRow = anaDetail.locator('tbody tr').first()
    for (const text of ['Gerar plano de aula', '8', '1 com erro', 'US$ 1,20', '96%', 'Sonnet 5']) await expect(planRow).toContainText(text)
    const chatRow = anaDetail.locator('tbody tr').nth(1)
    for (const text of ['Chat do Tuco', '2', 'US$ 0,05', '4%', 'Haiku 5.5']) await expect(chatRow).toContainText(text)
    await people.getByRole('button', { name: 'Ocultar o uso de IA de Ana Souza' }).click()
    await expect(anaDetail).toHaveCount(0)
    const peopleSelect = page.getByTestId('ai-by-user').getByLabel('Escola')
    await expect(peopleSelect.locator('option')).toHaveText(['Todas as escolas', 'Escola A'])
    await peopleSelect.selectOption('sch_a')
    await expect(people.getByRole('columnheader', { name: 'Escola' })).toHaveCount(0)
    await page.getByRole('tab', { name: 'Escolas' }).click()
    await expect(page.getByRole('table', { name: 'Uso por escola' }).locator('tbody tr').first()).toContainText('US$ 1,25')

    await page.getByRole('tab', { name: 'Visão geral' }).click()
    // Barras de ativação com valor na ponta e detalhe na dica.
    const rate = page.getByRole('group', { name: 'Ativação por escola' })
    await expect(rate.getByRole('img')).toHaveCount(2)
    await rate.getByRole('img', { name: /Escola B: 25%/ }).hover()
    await expect(rate.locator('.bo__chart-tip')).toHaveText('1 ativos de 4 · 3 aguardando senha')

    await page.getByRole('tab', { name: 'Escolas' }).click()
    await expect(page.getByRole('table', { name: 'Uso por escola' })).toContainText('há 2 dias')
    await page.getByRole('tab', { name: 'Onboarding' }).click()
    await expect(page.getByRole('list', { name: 'Escolas com ativação baixa' })).toContainText('Escola B')

    // Reemitir convite vencendo, pelo modal próprio.
    await page.getByRole('button', { name: 'Gerar convite novo para Bruno Lima' }).click()
    await answerConfirm(page, 'Gerar convite', 'Bruno Lima', 'Gerar convite')
    await expect(page.getByLabel('Link de convite')).toHaveValue('http://127.0.0.1:5173/convite#token=reemitido-usr_b2')
    expect(native).toEqual([])
  })

  it('painel sem dados mostra estados vazios @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await expect(page.getByText('Nenhuma chamada de IA nos últimos 30 dias.')).toBeVisible()
    await expect(page.getByText('Nenhuma escola com usuários importados.')).toBeVisible()
    await expect(page.getByTestId('kpi-activation')).toContainText('0%')
    await expect(page.getByTestId('kpi-ai-cost')).toContainText('US$ 0,00')
    await page.getByRole('tab', { name: 'Uso de IA' }).click()
    await expect(page.getByText('Sem uso de IA para detalhar por funcionalidade.')).toBeVisible()
    await expect(page.getByText('Ninguém usou IA nos últimos 30 dias.')).toBeVisible()
    await page.getByRole('tab', { name: 'Gasto de IA' }).click()
    await expect(page.getByText('Sem gasto de IA nos últimos 30 dias.')).toBeVisible()
    await expect(page.getByTestId('cost-7d')).toContainText('sem gasto nas duas semanas')
    await page.getByRole('tab', { name: 'Onboarding' }).click()
    await expect(page.getByText('Nenhum convite pendente vence nos próximos 3 dias.')).toBeVisible()
    // Teclado: seta para a direita vai para a próxima aba (Escolas), Home volta à primeira.
    await page.getByRole('tab', { name: 'Onboarding' }).press('ArrowRight')
    await expect(page.getByRole('tab', { name: 'Escolas' })).toBeFocused()
    await expect(page.getByRole('tab', { name: 'Escolas' })).toHaveAttribute('aria-selected', 'true')
    await page.getByRole('tab', { name: 'Escolas' }).press('Home')
    await expect(page.getByRole('tab', { name: 'Visão geral' })).toHaveAttribute('aria-selected', 'true')
  })

  it('operador adiciona a diretora como coordenadora com os dados do responsável @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto', 'active', {
      contact: { name: 'Diretora Ana', email: 'direcao@piloto.com.br', phone: '11988887777' },
    })
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/sch_piloto/usuarios')
    await page.getByRole('button', { name: 'Adicionar usuário' }).click()
    const form = page.getByRole('form', { name: 'Adicionar usuário' })
    await expect(form.getByLabel('Papel')).toHaveValue('coordenador')
    await form.getByRole('button', { name: 'Usar dados do responsável' }).click()
    await expect(form.getByLabel('Nome', { exact: true })).toHaveValue('Diretora Ana')
    await expect(form.getByLabel('E-mail')).toHaveValue('direcao@piloto.com.br')
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()

    await expect(page.getByLabel('Link de convite')).toHaveValue('http://127.0.0.1:5173/convite#token=novo-direcao@piloto.com.br')
    const row = page.getByRole('row', { name: /Diretora Ana/ })
    await expect(row).toContainText('Coordenador')
    await expect(row).toContainText('Aguardando senha')
    expect(api.addUserCalls[0]).toMatchObject({ role: 'coordenador', name: 'Diretora Ana', email: 'direcao@piloto.com.br' })

    // Repetir mostra a orientação, sem duplicar.
    await page.getByRole('button', { name: 'Adicionar usuário' }).click()
    await form.getByRole('button', { name: 'Usar dados do responsável' }).click()
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(form.getByRole('alert')).toHaveText('Esta pessoa já está cadastrada. Gere o convite pela lista abaixo.')
    expect(native).toEqual([])
  })

  it('aluno exige turma e o formulário valida antes de enviar @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedUser({ id: 'usr_p', name: 'Prof', role: 'professor', login: 'p@x.com', status: 'active', classes: ['5º ano A'], school: 'sch_piloto' })
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/sch_piloto/usuarios')
    await page.getByRole('button', { name: 'Adicionar usuário' }).click()
    const form = page.getByRole('form', { name: 'Adicionar usuário' })
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(form.getByRole('alert')).toHaveText('Informe o nome.')
    await form.getByLabel('Papel').selectOption('aluno')
    await form.getByLabel('Nome', { exact: true }).fill('Joana Lima')
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(form.getByRole('alert')).toHaveText('Escolha pelo menos uma turma para o aluno.')
    expect(api.addUserCalls).toHaveLength(0)
    await form.getByLabel('5º ano A').check()
    // Não há mais campo de usuário: ele é sempre gerado como nome.sobrenome.
    await expect(form.getByLabel('Usuário (opcional)')).toHaveCount(0)
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(page.getByLabel('Link de convite')).toBeVisible()
    await expect(page.getByText('Link de Joana Lima (joana.lima)')).toBeVisible()
    expect(api.addUserCalls[0]).toMatchObject({ role: 'aluno', class_ids: ['cls_0'] })
    expect(api.addUserCalls[0]).not.toHaveProperty('username')

    // Coordenadora com e-mail: o convite mostra o usuário gerado ao lado do e-mail.
    await page.getByRole('button', { name: 'Fechar' }).click()
    await page.getByRole('button', { name: 'Adicionar usuário' }).click()
    const form2 = page.getByRole('form', { name: 'Adicionar usuário' })
    await form2.getByLabel('Nome', { exact: true }).fill('Célia da Costa Reis')
    await form2.getByLabel('E-mail').fill('celia@escola.com')
    await form2.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(page.getByText('Link de Célia da Costa Reis (celia@escola.com)')).toBeVisible()
    await expect(page.getByRole('status').getByText('celia.reis', { exact: true })).toBeVisible()
  })

  it('login inválido mostra erro e o login vai sempre para o Painel @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.failsToLogIn(OPERATOR.email, 'errada'))
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await expect(page).toHaveURL(/\/backoffice\/painel$/)

    // Sessão expira numa página interna: o novo login volta ao Painel, não à página antiga.
    api.expire()
    await page.goto('/backoffice/escolas/sch_piloto/importar')
    await expect(page.locator('.login__title')).toHaveText('Backoffice Didax')
    await page.fill('#bo-email', OPERATOR.email)
    await page.fill('#bo-password', OPERATOR.password)
    await page.click('button.login__submit')
    await expect(page).toHaveURL(/\/backoffice\/painel$/)
    await expect(page.locator('h1.bo__title')).toHaveText('Painel')
  })
})

const backofficeGo = [
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/dashboard.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice_modules.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice_fairuse.go'), 'utf8'),
].join('\n')
const dashboardGo = readFileSync(resolve(__dirname, '../../backend/internal/httpapi/dashboard.go'), 'utf8')

test.describe('Contrato backoffice', () => {
  for (const route of BACKOFFICE_ROUTES) {
    test(`backend registra ${route}`, () => {
      expect(backofficeGo, `rota ausente: ${route}`).toContain(`"${route}"`)
    })
  }

  test('shape do mock segue os DTOs', () => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    const list = api.respond('GET', '/v1/backoffice/schools').json as { items: Record<string, unknown>[] }
    for (const key of SCHOOL_KEYS) {
      expect(list.items[0]).toHaveProperty(key)
      expect(backofficeGo).toContain(`json:"${key}"`)
    }
    for (const key of IMPORT_KEYS) expect(backofficeGo).toContain(`json:"${key}"`)
    const mods = api.respond('GET', '/v1/backoffice/schools/sch_piloto/modules').json as Record<string, unknown>
    for (const key of MODULES_KEYS) {
      expect(mods).toHaveProperty(key)
      expect(backofficeGo).toContain(`json:"${key}"`)
    }
    const fair = api.respond('GET', '/v1/backoffice/fair-use').json as Record<string, unknown>
    for (const key of FAIR_USE_KEYS) {
      expect(fair).toHaveProperty(key)
      expect(backofficeGo).toContain(`json:"${key}"`)
    }
    const dash = api.respond('GET', '/v1/backoffice/dashboard').json as Record<string, unknown>
    for (const key of DASHBOARD_KEYS) {
      expect(dash).toHaveProperty(key)
      expect(dashboardGo).toContain(`json:"${key}"`)
    }
  })
})

describe('Backoffice · módulos (SPEC-022)', () => {
  const levelSelect = (page: Page) => page.getByLabel('Módulos contratados')
  const save = (page: Page) => page.getByRole('button', { name: 'Salvar alterações' }).click()
  const fluency = (page: Page) => page.getByRole('checkbox', { name: 'Fluência Leitora' })

  it('página Módulos: três níveis em escada e a Fluência à parte, sem preço e sem contagem de escolas @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.getByRole('navigation', { name: 'Backoffice' }).getByRole('link', { name: 'Módulos' }).click()

    const levels = page.getByRole('list', { name: 'Módulos' })
    await expect(levels.getByRole('heading', { level: 2 })).toHaveText(['Essencial', 'Engajamento', 'Vida escolar', 'Fluência Leitora'])
    const card = (name: string) => levels.locator('.bo__plan').filter({ has: page.getByRole('heading', { name, exact: true }) })
    await expect(card('Essencial')).toContainText('Inclui:')
    await expect(card('Engajamento')).toContainText('Tudo do Essencial, mais:')
    // O portal dos responsáveis vem com o Engajamento.
    await expect(card('Engajamento')).toContainText('Portal dos responsáveis')
    await expect(card('Vida escolar')).toContainText('Tudo do Engajamento, mais:')
    // Fluência Leitora é vendida à parte: não herda o Vida escolar.
    await expect(card('Fluência Leitora')).toContainText('Vendido à parte')
    await expect(card('Fluência Leitora')).toContainText('Combina com qualquer nível:')
    await expect(card('Fluência Leitora')).not.toContainText('Tudo do')
    await expect(card('Vida escolar')).not.toContainText(/fluência/i)
    await expect(levels).not.toContainText(/R\$|US\$|\/ ?m[eê]s|escolas? neste/i)
    await expect(levels).not.toContainText(/Prefeitura|Escola privada|Completo/)
  })

  it('trocar os módulos em Dados da escola pede confirmação; cancelar não grava; cadastro incompleto não bloqueia @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto') // cadastro vazio, todos os módulos
    api.hidden = { materials: 38, quizzes: 12, open_live_sessions: 0, guardian_links: 2, fluency_tasks: 0 }
    await api.install(page)
    const native = forbidNativeDialogs(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    // O endereço antigo da aba Módulos da escola leva para Dados da escola.
    await page.goto('/backoffice/escolas/sch_piloto/modulos')
    await expect(page).toHaveURL(/\/escolas\/sch_piloto\/dados$/)
    await expect(page.getByRole('navigation', { name: 'Seções da escola' }).getByRole('link', { name: 'Módulos' })).toHaveCount(0)
    await expect(levelSelect(page)).toHaveValue('vida_escolar')
    await expect(fluency(page)).toBeChecked()

    await levelSelect(page).selectOption('essencial')
    await save(page)
    await answerConfirm(page, 'Mudar os módulos para Essencial + Fluência Leitora?', '38 materiais e 12 quizzes ficam ocultos', 'Cancelar')
    expect(api.moduleWrites).toHaveLength(0)
    expect(api.schoolWrites).toHaveLength(0)

    await save(page)
    await answerConfirm(page, 'Mudar os módulos para Essencial + Fluência Leitora?', '2 responsáveis perdem o acesso ao portal', 'Mudar módulos')
    await expect(page.getByText('Dados salvos.')).toBeVisible()
    // A Fluência, vendida à parte, fica com o Essencial.
    expect(api.modulesOf('sch_piloto')).toEqual(['fluencia'])
    // Só os módulos mudaram: o cadastro incompleto não foi validado nem regravado.
    expect(api.schoolWrites).toHaveLength(0)

    // Subir de nível não pede confirmação.
    await levelSelect(page).selectOption('vida_escolar')
    await save(page)
    await expect(page.getByText('Dados salvos.')).toBeVisible()
    await expect(page.getByRole('alertdialog')).toHaveCount(0)
    expect(api.modulesOf('sch_piloto')).toEqual(['engajamento', 'familia', 'vida_escolar', 'fluencia'])

    // Tirar só a Fluência pede confirmação e mantém o nível.
    await fluency(page).uncheck()
    await save(page)
    await answerConfirm(page, 'Mudar os módulos para Vida escolar?', 'tarefas de fluência ficam ocultas', 'Mudar módulos')
    await expect(page.getByText('Dados salvos.')).toBeVisible()
    expect(api.modulesOf('sch_piloto')).toEqual(['engajamento', 'familia', 'vida_escolar'])
    expect(native).toEqual([])
  })

  it('versão velha dos módulos não sobrescreve: avisa e recarrega @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto', 'active', {}, ['engajamento', 'familia'])
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/sch_piloto/dados')
    await expect(levelSelect(page)).toHaveValue('engajamento')

    api.bumpModulesVersion('sch_piloto')
    await fluency(page).check()
    await save(page)
    await expect(page.getByText('Outra pessoa mudou os módulos desta escola. A tela foi atualizada: confira e salve de novo.')).toBeVisible()
    expect(api.modulesOf('sch_piloto')).toEqual(['engajamento', 'familia'])
  })

  it('escola nova nasce com os módulos e o limite escolhidos; a lista mostra e filtra por módulos @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_antiga', 'Escola Antiga', 'active', {}, [])
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/escolas/nova')
    await fillSchool(page)
    await expect(levelSelect(page)).toHaveValue('essencial')
    await levelSelect(page).selectOption('engajamento')
    await expect(fluency(page)).not.toBeChecked()
    await fluency(page).check()
    await page.getByLabel('Limite de professores').fill('30')
    await page.getByRole('button', { name: 'Criar escola' }).click()
    await expect(page).toHaveURL(/\/usuarios$/)
    expect(api.schoolWrites.at(-1)).toMatchObject({ package: 'engajamento', fluency: true })

    await page.goto('/backoffice/escolas')
    const table = page.getByRole('table', { name: 'Escolas' })
    await expect(table.getByRole('row', { name: /Escola Antiga/ })).toContainText('Essencial')
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toContainText('Engajamento + Fluência Leitora')
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toContainText('0 / 30')
    await page.getByLabel('Filtrar por módulos').selectOption('engajamento')
    await expect(table.getByRole('row', { name: /Escola Antiga/ })).toHaveCount(0)
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toBeVisible()
    await page.getByLabel('Filtrar por módulos').selectOption('fluencia')
    await expect(table.getByRole('row', { name: /Escola Antiga/ })).toHaveCount(0)
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toBeVisible()
  })
})

describe('Backoffice · limite de professores (SPEC-022 PR 7)', () => {
  it('limite em Dados da escola: no limite, professor novo é recusado; a lista mostra ocupados / limite @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedUser({ id: 'usr_marcia', name: 'Márcia Lima', role: 'professor', login: 'marcia@escola.com', status: 'active', classes: [], school: 'sch_piloto' })
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))

    await page.goto('/backoffice/escolas/sch_piloto/dados')
    const limit = page.getByLabel('Limite de professores')
    await expect(page.getByText('Hoje: 1 ativo e 0 aguardando senha.')).toBeVisible()
    await limit.fill('1')
    await page.getByRole('button', { name: 'Salvar alterações' }).click()
    await expect(page.getByText('Dados salvos.')).toBeVisible()

    await page.goto('/backoffice/escolas/sch_piloto/usuarios')
    await page.getByRole('button', { name: 'Adicionar usuário' }).click()
    const form = page.getByRole('form', { name: 'Adicionar usuário' })
    await form.getByLabel('Papel').selectOption('professor')
    await form.getByLabel('Nome', { exact: true }).fill('Prof Novo')
    await form.getByLabel('E-mail').fill('prof.novo@escola.com')
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(form.getByRole('alert')).toContainText('A escola chegou ao limite de 1 professor do plano')

    await page.goto('/backoffice/escolas')
    await expect(page.getByRole('row', { name: /Escola Piloto/ })).toContainText('1 / 1')
    await page.goto('/backoffice/escolas/sch_piloto/auditoria')
    await expect(page.getByRole('table')).toContainText('Mudou o limite de professores')
  })
})

describe('Backoffice · uso justo de IA (SPEC-022 PR 8)', () => {
  it('quem passou de US$ 15 no mês aparece no alerta com o custo por funcionalidade; o limite é configurável @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    const person = (name: string, cost: number, features: [string, number][]) => ({
      school_id: 'sch_piloto', school_name: 'Escola Piloto', user_id: `usr_${name}`, name, role: 'professor',
      calls: 10, unpriced: 0, cost_micro_usd: cost,
      features: features.map(([feature, c]) => ({ feature, calls: 5, cost_micro_usd: c })),
    })
    api.fairUsePeople = [
      person('Prof Caro', 16_500_000, [['plano_gerar', 12_000_000], ['questoes', 4_500_000]]),
      person('Prof Leve', 2_000_000, [['plano_gerar', 2_000_000]]),
    ]
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/backoffice/creditos')
    await page.getByRole('tab', { name: 'Uso Justo' }).click()

    const alert = page.getByRole('region', { name: 'Acima do limite' })
    await expect(alert).toContainText('Acima de US$ 15,00')
    await expect(alert).toContainText('Prof Caro')
    await expect(alert).toContainText('US$ 16,50')
    await expect(alert).not.toContainText('Prof Leve')
    await expect(page.getByRole('table', { name: 'Custo por pessoa' }).getByRole('row')).toHaveCount(3)

    const form = page.getByRole('form', { name: 'Limite do alerta' })
    await form.getByLabel('Custo real por pessoa no mês (US$)').fill('20')
    await form.getByRole('button', { name: 'Salvar limite' }).click()
    await expect(page.getByRole('status')).toHaveText('Limite do alerta salvo.')
    await expect(alert).toContainText('Ninguém passou do limite neste mês.')
  })
})
