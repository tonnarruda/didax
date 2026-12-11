import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { expect, test, type Page } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Backoffice } from './screenplay/Backoffice'
import { BACKOFFICE_ROUTES, BackofficeApi, DASHBOARD_KEYS, FAIR_USE_KEYS, IMPORT_KEYS, MODULES_KEYS, OPERATOR, SCHOOL_KEYS } from './screenplay/mock/BackofficeApi'

// O backoffice é outro app (didax-backoffice.vercel.app); no dev, o Vite o serve pelo host.
const BACKOFFICE_URL = 'http://backoffice.localhost:5173'
const SCHOOL_URL = 'http://127.0.0.1:5173'
test.use({ baseURL: BACKOFFICE_URL })

test.describe('Backoffice fora do app da escola', () => {
  test('o host da escola não serve o backoffice', async ({ page }) => {
    const bundles: string[] = []
    page.on('response', (r) => { if (r.url().includes('/src/backoffice/')) bundles.push(r.url()) })
    for (const path of ['/backoffice', '/backoffice/inicio']) {
      await page.goto(SCHOOL_URL + path)
      await expect(page).toHaveURL(`${SCHOOL_URL}/login`)
      await expect(page.locator('.bo__tag')).toHaveCount(0)
    }
    expect((await page.request.get(`${SCHOOL_URL}/backoffice.html`)).status()).toBe(404)
    expect(bundles).toEqual([])
  })
})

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
  const form = page.getByRole('form', { name: /Nova escola|Cadastro da escola/ })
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
    await expect(page).toHaveURL(/\/escolas\/sch_escola-piloto\/usuarios$/)
    // O topo da escola diz só o essencial: situação, cidade, módulos e contas.
    await expect(page.locator('.bo-facts')).toContainText('São Paulo/SP')
    expect(api.schoolWrites[0]).toMatchObject({
      id: 'sch_escola-piloto',
      cnpj: '11222333000181',
      address: { cep: '01310100', uf: 'SP' },
      contact: { phone: '11988887777', email: 'direcao@piloto.com.br' },
    })
    await page.getByRole('link', { name: 'Importar planilha' }).click()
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

    await page.getByRole('navigation', { name: 'Seções da escola' }).getByRole('link', { name: 'Pessoas' }).click()
    // A lista separa por papel e abre na primeira aba com gente (Professores,
    // aqui): a aluna importada fica na aba Alunos.
    await page.getByRole('tablist', { name: 'Papel' }).getByRole('tab', { name: /^Alunos/ }).click()
    const ana = page.getByRole('row', { name: /Ana Souza/ })
    await expect(ana).toContainText('ana.souza')
    await expect(ana).toContainText('Aguardando senha')
    await expect(page.locator('.bo-facts')).toContainText('0 de 2 contas ativas')
  })

  it('menu lateral igual ao do app marca a seção atual @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    const nav = page.getByRole('navigation', { name: 'Backoffice' })
    await expect(page.locator('aside.sidebar')).toBeVisible()
    await expect(nav.getByRole('link')).toHaveText(['Início', 'Escolas', 'Propostas', 'IA', 'Módulos', 'Sistema'])
    await expect(nav.getByRole('link', { name: 'Início' })).toHaveClass(/nav-item--active/)
    await nav.getByRole('link', { name: 'Escolas' }).click()
    await expect(nav.getByRole('link', { name: 'Nova escola' })).toHaveCount(0)
    await expect(nav.getByRole('link', { name: 'Escolas' })).toHaveClass(/nav-item--active/)
    await expect(nav.getByRole('link', { name: 'Início' })).not.toHaveClass(/nav-item--active/)
    await page.getByRole('link', { name: 'Escola Piloto', exact: true }).click()
    await expect(nav.getByRole('link', { name: 'Escolas' })).toHaveClass(/nav-item--active/)
    await nav.getByRole('link', { name: 'Sistema' }).click()
    await expect(nav.getByRole('link', { name: 'Sistema' })).toHaveClass(/nav-item--active/)
    await expect(nav.getByRole('link', { name: 'Escolas' })).not.toHaveClass(/nav-item--active/)
    await expect(page.locator('.sidebar__footer')).toContainText('Operadora Didax')
  })

  it('cadastro incompleto ou CNPJ inválido não chega ao servidor @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/escolas/nova')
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
    await page.goto('/escolas/sch_piloto/cadastro')
    await expect(page.getByRole('status').filter({ hasText: 'Cadastro incompleto' })).toBeVisible()
    await expect(page.getByLabel('ID no sistema')).toBeDisabled()
    // O cadastro não mistura o contrato: módulos e limite ficam na aba Contrato.
    await expect(page.getByLabel('Módulos contratados')).toHaveCount(0)
    await fillSchool(page, { ...PILOTO, name: 'Escola Piloto Centro', contactName: 'Novo Diretor' })
    await page.getByRole('button', { name: 'Salvar cadastro' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'Cadastro salvo.' })).toBeVisible()
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Escola Piloto Centro')
    await expect(page.getByRole('form', { name: 'Cadastro da escola' }).getByLabel('Nome', { exact: true })).toHaveValue('Novo Diretor')
    expect(api.schoolWrites[0]).toMatchObject({ name: 'Escola Piloto Centro', cnpj: '11222333000181' })
  })

  it('validação com erro mostra a linha e não libera a importação @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/escolas/sch_piloto/importar')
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
    await page.goto('/escolas/sch_piloto/usuarios')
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

    // Histórico da escola › Feito pela equipe Didax.
    await page.getByRole('navigation', { name: 'Seções da escola' }).getByRole('link', { name: 'Histórico' }).click()
    await page.getByRole('group', { name: 'Quem fez' }).getByRole('link', { name: 'Feito pela equipe Didax' }).click()
    await expect(page.getByRole('table', { name: 'Auditoria' })).toContainText('Desativou usuário')
    expect(native).toEqual([])
  })

  it('desativar e reativar escola no fim do Contrato, com o impacto na confirmação @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedUser({ id: 'stu_1', name: 'Ana', role: 'aluno', login: 'ana.5a', status: 'active', classes: ['5A'], school: 'sch_piloto' })
    api.seedUser({ id: 'stu_2', name: 'Bia', role: 'aluno', login: 'bia.5a', status: 'pending', classes: ['5A'], school: 'sch_piloto' })
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    const native = forbidNativeDialogs(page)
    // Desativar não fica no topo da escola, longe do clique por engano.
    await page.goto('/escolas/sch_piloto')
    await expect(page.getByRole('button', { name: 'Desativar escola' })).toHaveCount(0)
    await page.getByRole('navigation', { name: 'Seções da escola' }).getByRole('link', { name: 'Contrato' }).click()
    await expect(page.getByRole('form', { name: 'Contrato da escola' })).toBeVisible()
    await page.getByRole('button', { name: 'Desativar escola' }).click()
    await answerConfirm(page, 'Desativar escola', '2 pessoas perdem o acesso a Escola Piloto até você reativar.', 'Desativar')
    await expect(page.locator('.bo-facts')).toContainText('Desativada')
    await expect(page.getByRole('status').filter({ hasText: 'Escola desativada' })).toBeVisible()

    await page.getByRole('button', { name: 'Reativar escola' }).click()
    await answerConfirm(page, 'Reativar escola', 'Escola Piloto volta a ter acesso.', 'Reativar')
    await expect(page.locator('.bo-facts')).toContainText('Ativa')
    await expect(page.getByRole('status').filter({ hasText: 'Escola desativada' })).toHaveCount(0)
    expect(native).toEqual([])
  })

  it('lista de escolas busca e filtra; a escola abre pelo nome @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedSchool('sch_outra', 'Outra Escola', 'suspended')
    await api.install(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/escolas')
    const table = page.getByRole('table', { name: 'Escolas' })
    // Sem ações por linha: desativar fica dentro da escola.
    await expect(table.getByRole('button')).toHaveCount(0)
    await page.getByLabel('Buscar escola').fill('outra')
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toHaveCount(0)
    await expect(table.getByRole('row', { name: /Outra Escola/ })).toContainText('Desativada')
    await page.getByLabel('Buscar escola').fill('')
    await page.getByLabel('Filtrar por situação').selectOption('active')
    await expect(table.getByRole('row', { name: /Outra Escola/ })).toHaveCount(0)
    await page.getByLabel('Buscar escola').fill('nada')
    await page.getByRole('button', { name: 'Limpar busca e filtros' }).click()
    await expect(table.getByRole('row', { name: /Outra Escola/ })).toBeVisible()
    await table.getByRole('link', { name: 'Escola Piloto' }).click()
    await expect(page).toHaveURL(/\/escolas\/sch_piloto\/usuarios$/)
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
    await sidebar.getByRole('link', { name: 'Sistema' }).click()
    await expect(sidebar).not.toBeInViewport()

    const noOverflow = async () =>
      expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
    for (const path of [
      '/inicio',
      '/escolas',
      '/escolas/sch_piloto/usuarios',
      '/escolas/sch_piloto/importar',
      '/escolas/sch_piloto/contrato',
      '/escolas/sch_piloto/cadastro',
      '/escolas/nova',
      '/ia',
      '/sistema?aba=auditoria',
    ]) {
      await page.goto(path)
      await expect(page.locator('h1.bo-head__title')).toBeVisible()
      await noOverflow()
    }
    // Tabela vira cartão: rótulo ao lado do valor, sem cabeçalho de tabela.
    await page.goto('/escolas/sch_piloto/usuarios')
    await expect(page.locator('table[aria-label="Pessoas"] thead')).toBeHidden()
    // O login fica sob o nome, na mesma célula; o longo não pode empurrar a tela.
    await expect(page.getByRole('row', { name: /Ana Souza/ })).toContainText('familia.souza.com.muito.longo@exemplo.com.br')
    await noOverflow()
  })

  it('início lista o que precisa de ação, da mais grave para a mais leve, e reemite convite vencendo @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.dashboard = {
      ...api.dashboard,
      schools: 2, active_schools: 2, active_users: 4, pending_users: 4, activation_rate: 0.5,
      month_start: '2026-12-01', cost_month_micro_usd: 1_100_000,
      expiring_invites: [
        { user_id: 'usr_b2', name: 'Bruno Lima', login: 'bruno@b.com', role: 'professor', school_id: 'sch_b', school_name: 'Escola B', expires_at: new Date(Date.now() + 30 * 3_600_000).toISOString() },
      ],
      low_activation: [{ id: 'sch_b', name: 'Escola B', status: 'active', students: 3, active: 1, pending: 3, activation_rate: 0.25 }],
    }
    api.seedSchool('sch_b', 'Escola B')
    api.seedUser({ id: 'usr_b2', name: 'Bruno Lima', role: 'professor', login: 'bruno@b.com', status: 'pending', classes: [], school: 'sch_b' })
    api.opsErrors = 2
    api.anthropic = { ...api.anthropic, check: { at: '2026-12-08T12:00:00Z' }, available_micro_usd: 5_000_000, committed_unspent_micro_usd: 9_000_000, below_committed: true }
    api.fairUsePeople = [
      { school_id: 'sch_a', school_name: 'Escola A', user_id: 'u1', name: 'Ana Souza', role: 'professor', calls: 40, unpriced: 0, cost_micro_usd: 16_500_000, features: [], over: true },
    ]
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await expect(page).toHaveURL(/\/inicio$/)
    const stats = page.getByRole('list', { name: 'Resumo' })
    await expect(stats).toContainText('Escolas ativas2de 2 cadastradas')
    await expect(stats).toContainText('Contas ativas50%4 de 8 com senha')
    await expect(stats).toContainText('Gasto em dezembroUS$ 1,10')
    await expect(stats).toContainText('Saldo da AnthropicUS$ 5,00')

    const items = page.getByRole('list', { name: 'Precisa de atenção' }).getByRole('listitem')
    await expect(items).toHaveCount(5)
    await expect(items.nth(0)).toContainText('2 falhas da API nas últimas 24 horas')
    await expect(items.nth(1)).toContainText('O saldo da Anthropic não cobre o que as escolas ainda podem gastar')
    await expect(items.nth(2)).toContainText('1 pessoa passou de US$ 15,00 de IA em dez/2026')
    await expect(items.nth(2)).toContainText('Ana Souza.')
    await expect(items.nth(3)).toContainText('Escola B: só 25% das contas ativas')
    await expect(items.nth(4)).toContainText('O convite de Bruno Lima vence amanhã')

    // Reemitir o convite vencendo sem sair do Início, pelo modal próprio.
    await items.nth(4).getByRole('button', { name: 'Gerar convite novo' }).click()
    await answerConfirm(page, 'Gerar convite', 'Bruno Lima', 'Gerar convite')
    await expect(page.getByLabel('Link de convite')).toHaveValue('http://127.0.0.1:5173/convite#token=reemitido-usr_b2')
    expect(native).toEqual([])

    // Cada pendência leva para onde se resolve.
    await items.nth(0).getByRole('link', { name: 'Ver falhas' }).click()
    await expect(page).toHaveURL(/\/sistema$/)
    await expect(page.getByRole('tab', { name: 'Saúde' })).toHaveAttribute('aria-selected', 'true')
  })

  it('início sem pendência diz que está tudo em dia; endereços antigos levam às telas novas @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.anthropic = { ...api.anthropic, check: { at: '2026-12-08T12:00:00Z' }, available_micro_usd: 50_000_000 }
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await expect(page.getByText('Tudo em dia')).toBeVisible()
    await expect(page.getByRole('list', { name: 'Precisa de atenção' })).toHaveCount(0)

    for (const [old, now, tab] of [
      ['/painel', /\/inicio$/, ''],
      ['/creditos', /\/ia$/, 'Consumo'],
      ['/qualidade-ia', /\/ia\?aba=qualidade$/, 'Qualidade'],
      ['/auditoria', /\/sistema\?aba=auditoria$/, 'Auditoria'],
      ['/saude', /\/sistema$/, 'Saúde'],
    ] as const) {
      await page.goto(old)
      await expect(page).toHaveURL(now)
      if (tab) await expect(page.getByRole('tab', { name: tab })).toHaveAttribute('aria-selected', 'true')
    }
  })

  it('operador adiciona a diretora como coordenadora com os dados do responsável @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto', 'active', {
      contact: { name: 'Diretora Ana', email: 'direcao@piloto.com.br', phone: '11988887777' },
    })
    await api.install(page)
    const native = forbidNativeDialogs(page)

    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/escolas/sch_piloto/usuarios')
    await page.getByRole('button', { name: 'Adicionar pessoa' }).click()
    const form = page.getByRole('form', { name: 'Adicionar pessoa' })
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
    await page.getByRole('button', { name: 'Adicionar pessoa' }).click()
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
    await page.goto('/escolas/sch_piloto/usuarios')
    await page.getByRole('button', { name: 'Adicionar pessoa' }).click()
    const form = page.getByRole('form', { name: 'Adicionar pessoa' })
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
    await page.getByRole('button', { name: 'Adicionar pessoa' }).click()
    const form2 = page.getByRole('form', { name: 'Adicionar pessoa' })
    await form2.getByLabel('Nome', { exact: true }).fill('Célia da Costa Reis')
    await form2.getByLabel('E-mail').fill('celia@escola.com')
    await form2.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(page.getByText('Link de Célia da Costa Reis (celia@escola.com)')).toBeVisible()
    await expect(page.getByRole('status').getByText('celia.reis', { exact: true })).toBeVisible()
  })

  it('login inválido mostra erro e o login vai sempre para o Início @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)

    await actor.attemptsTo(Backoffice.failsToLogIn(OPERATOR.email, 'errada'))
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await expect(page).toHaveURL(/\/inicio$/)

    // Sessão expira numa página interna: o novo login volta ao Início, não à página antiga.
    api.expire()
    await page.goto('/escolas/sch_piloto/importar')
    await expect(page.locator('.login__title')).toHaveText('Backoffice Didax')
    await page.fill('#bo-email', OPERATOR.email)
    await page.fill('#bo-password', OPERATOR.password)
    await page.click('button.login__submit')
    await expect(page).toHaveURL(/\/inicio$/)
    await expect(page.locator('h1.bo-head__title')).toHaveText('Início')
  })
})

const backofficeGo = [
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/dashboard.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice_modules.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice_fairuse.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/backoffice_credits.go'), 'utf8'),
  readFileSync(resolve(__dirname, '../../backend/internal/httpapi/ops.go'), 'utf8'),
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
  const save = (page: Page) => page.getByRole('button', { name: 'Salvar contrato' }).click()
  const fluency = (page: Page) => page.getByRole('checkbox', { name: 'Letramento' })

  it('página Módulos: Core, Gestão e o Letramento como módulo adicional, sem preço e sem contagem de escolas @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.getByRole('navigation', { name: 'Backoffice' }).getByRole('link', { name: 'Módulos' }).click()

    const levels = page.getByRole('list', { name: 'Soluções' })
    await expect(levels.getByRole('heading', { level: 3 })).toHaveText(['DIDAX Core', 'DIDAX Gestão', 'DIDAX Letramento'])
    const card = (name: string) => levels.locator('.bo__plan').filter({ has: page.getByRole('heading', { name, exact: true }) })
    await expect(card('DIDAX Core')).toContainText('Produto principal')
    await expect(card('DIDAX Core')).toContainText('Inclui:')
    await expect(card('DIDAX Gestão')).toContainText('Solução completa')
    await expect(card('DIDAX Gestão')).toContainText('Tudo do Core, mais:')
    // O Gestão junta Engajamento, portal dos responsáveis e Vida escolar.
    await expect(card('DIDAX Gestão')).toContainText('Portal dos responsáveis')
    await expect(card('DIDAX Gestão')).toContainText('Boletim e fechamento de bimestre')
    // Letramento é módulo adicional: não herda o Gestão. Só a fluência existe
    // hoje; o resto aparece como em desenvolvimento.
    const letramento = card('DIDAX Letramento')
    await expect(letramento).toContainText('Módulo adicional')
    await expect(letramento).toContainText('Combina com Core ou Gestão:')
    await expect(letramento).not.toContainText('Tudo do')
    await expect(letramento.getByRole('listitem')).toHaveCount(5)
    await expect(letramento.getByRole('listitem').first()).not.toContainText('em desenvolvimento')
    await expect(letramento.getByRole('listitem').filter({ hasText: 'em desenvolvimento' })).toHaveCount(4)
    await expect(letramento).toContainText('Funcionalidades em desenvolvimento.')
    await expect(card('DIDAX Gestão')).not.toContainText(/fluência/i)
    await expect(levels).not.toContainText(/R\$|US\$|\/ ?m[eê]s|escolas? neste/i)
    await expect(levels).not.toContainText(/Prefeitura|Escola privada|Completo/)
  })

  it('trocar os módulos no Contrato pede confirmação; cancelar não grava; cadastro incompleto não bloqueia @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto') // cadastro vazio, todos os módulos
    api.hidden = { materials: 38, quizzes: 12, open_live_sessions: 0, guardian_links: 2, fluency_tasks: 0 }
    await api.install(page)
    const native = forbidNativeDialogs(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    // Os endereços antigos (aba Módulos, aba Dados e módulos) levam ao Contrato.
    await page.goto('/escolas/sch_piloto/modulos')
    await expect(page).toHaveURL(/\/escolas\/sch_piloto\/contrato$/)
    await page.goto('/escolas/sch_piloto/dados')
    await expect(page).toHaveURL(/\/escolas\/sch_piloto\/contrato$/)
    await expect(page.getByRole('navigation', { name: 'Seções da escola' }).getByRole('link', { name: 'Módulos', exact: true })).toHaveCount(0)
    await expect(levelSelect(page)).toHaveValue('gestao')
    await expect(fluency(page)).toBeChecked()

    await levelSelect(page).selectOption('core')
    await save(page)
    await answerConfirm(page, 'Mudar os módulos para Core + Letramento?', '38 materiais e 12 quizzes ficam ocultos', 'Cancelar')
    expect(api.moduleWrites).toHaveLength(0)
    expect(api.schoolWrites).toHaveLength(0)

    await save(page)
    await answerConfirm(page, 'Mudar os módulos para Core + Letramento?', '2 responsáveis perdem o acesso ao portal', 'Mudar módulos')
    await expect(page.getByText('Contrato salvo.')).toBeVisible()
    // O Letramento, módulo adicional, fica com o Core.
    expect(api.modulesOf('sch_piloto')).toEqual(['fluencia'])
    // Só os módulos mudaram: o cadastro incompleto não foi validado nem regravado.
    expect(api.schoolWrites).toHaveLength(0)

    // Subir de nível não pede confirmação.
    await levelSelect(page).selectOption('gestao')
    await save(page)
    await expect(page.getByText('Contrato salvo.')).toBeVisible()
    await expect(page.getByRole('alertdialog')).toHaveCount(0)
    expect(api.modulesOf('sch_piloto')).toEqual(['engajamento', 'familia', 'vida_escolar', 'fluencia'])

    // Tirar só a Fluência pede confirmação e mantém o nível.
    await fluency(page).uncheck()
    await save(page)
    await answerConfirm(page, 'Mudar os módulos para Gestão?', 'atividades do Letramento ficam ocultas', 'Mudar módulos')
    await expect(page.getByText('Contrato salvo.')).toBeVisible()
    expect(api.modulesOf('sch_piloto')).toEqual(['engajamento', 'familia', 'vida_escolar'])
    expect(native).toEqual([])
  })

  it('versão velha dos módulos não sobrescreve: avisa e recarrega @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto', 'active', {}, ['engajamento', 'familia', 'vida_escolar'])
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/escolas/sch_piloto/contrato')
    await expect(levelSelect(page)).toHaveValue('gestao')

    api.bumpModulesVersion('sch_piloto')
    await fluency(page).check()
    await save(page)
    await expect(page.getByText('Outra pessoa mudou os módulos desta escola. A tela foi atualizada: confira e salve de novo.')).toBeVisible()
    expect(api.modulesOf('sch_piloto')).toEqual(['engajamento', 'familia', 'vida_escolar'])
  })

  it('escola nova nasce com os módulos e o limite escolhidos; a lista mostra e filtra por módulos @regression', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_antiga', 'Escola Antiga', 'active', {}, [])
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))
    await page.goto('/escolas/nova')
    await fillSchool(page)
    await expect(levelSelect(page)).toHaveValue('core')
    await levelSelect(page).selectOption('gestao')
    await expect(fluency(page)).not.toBeChecked()
    await fluency(page).check()
    await page.getByLabel('Limite de professores').fill('30')
    await page.getByRole('button', { name: 'Criar escola' }).click()
    await expect(page).toHaveURL(/\/usuarios$/)
    expect(api.schoolWrites.at(-1)).toMatchObject({ package: 'gestao', fluency: true })

    await page.goto('/escolas')
    const table = page.getByRole('table', { name: 'Escolas' })
    await expect(table.getByRole('row', { name: /Escola Antiga/ })).toContainText('Core')
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toContainText('Gestão + Letramento')
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toContainText('0 / 30')
    await page.getByLabel('Filtrar por módulos').selectOption('gestao')
    await expect(table.getByRole('row', { name: /Escola Antiga/ })).toHaveCount(0)
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toBeVisible()
    await page.getByLabel('Filtrar por módulos').selectOption('fluencia')
    await expect(table.getByRole('row', { name: /Escola Antiga/ })).toHaveCount(0)
    await expect(table.getByRole('row', { name: /Escola Piloto/ })).toBeVisible()
  })
})

describe('Backoffice · limite de professores (SPEC-022 PR 7)', () => {
  it('limite no Contrato: no limite, professor novo é recusado; a lista mostra ocupados / limite @critical', async ({ actor, page }) => {
    const api = new BackofficeApi()
    api.seedSchool('sch_piloto', 'Escola Piloto')
    api.seedUser({ id: 'usr_marcia', name: 'Márcia Lima', role: 'professor', login: 'marcia@escola.com', status: 'active', classes: [], school: 'sch_piloto' })
    await api.install(page)
    await actor.attemptsTo(Backoffice.logsIn(OPERATOR.email, OPERATOR.password))

    await page.goto('/escolas/sch_piloto/contrato')
    const limit = page.getByLabel('Limite de professores')
    await expect(page.getByText('Hoje: 1 ativo e 0 aguardando senha.')).toBeVisible()
    await limit.fill('1')
    await page.getByRole('button', { name: 'Salvar contrato' }).click()
    await expect(page.getByText('Contrato salvo.')).toBeVisible()

    await page.goto('/escolas/sch_piloto/usuarios')
    await page.getByRole('button', { name: 'Adicionar pessoa' }).click()
    const form = page.getByRole('form', { name: 'Adicionar pessoa' })
    await form.getByLabel('Papel').selectOption('professor')
    await form.getByLabel('Nome', { exact: true }).fill('Prof Novo')
    await form.getByLabel('E-mail').fill('prof.novo@escola.com')
    await form.getByRole('button', { name: 'Salvar e gerar convite' }).click()
    await expect(form.getByRole('alert')).toContainText('A escola chegou ao limite de 1 professor do plano')

    await page.goto('/escolas')
    await expect(page.getByRole('row', { name: /Escola Piloto/ })).toContainText('1 / 1')
    await page.goto('/escolas/sch_piloto/auditoria')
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
    await page.goto('/ia?aba=uso-justo')

    const alert = page.getByRole('region', { name: 'Acima do limite' })
    await expect(alert).toContainText('1 pessoa passou de US$ 15,00 em dez/2026: Prof Caro.')
    await expect(alert).not.toContainText('Prof Leve')
    const table = page.getByRole('table', { name: 'Custo por pessoa' })
    await expect(table.getByRole('row')).toHaveCount(3)
    // Quem passou vem primeiro e marcado, com o custo por funcionalidade.
    await expect(table.getByRole('row').nth(1)).toContainText('Prof Caro')
    await expect(table.getByRole('row').nth(1)).toContainText('US$ 16,50')
    await expect(table.getByRole('row').nth(1)).toHaveClass(/bo__row--alert/)

    const form = page.getByRole('form', { name: 'Limite do alerta' })
    await form.getByLabel('Alerta acima de US$').fill('20')
    await form.getByRole('button', { name: 'Salvar' }).click()
    await expect(page.getByRole('status')).toHaveText('Limite do alerta salvo.')
    await expect(alert).toContainText('Ninguém passou de US$ 20,00 em dez/2026.')
  })
})
