/** Regras puras do backoffice (SPEC-016) — testáveis sem DOM. */

export const ROLE_LABEL = {
  administrador: 'Administrador',
  diretor: 'Diretor',
  coordenador: 'Coordenador',
  professor: 'Professor',
  aluno: 'Aluno',
}

/** Abas da lista de usuários. Administração e direção ficam junto da coordenação (gestão). */
export const ROLE_TABS = [
  { key: 'coordenacao', label: 'Gestão', roles: ['administrador', 'diretor', 'coordenador'] },
  { key: 'professores', label: 'Professores', roles: ['professor'] },
  { key: 'alunos', label: 'Alunos', roles: ['aluno'] },
]

/**
 * Quantos usuários cada aba mostra com a busca e o status atuais, e qual aba
 * abrir: a pedida (se existe) ou a primeira com alguém.
 *
 * @param {{ role: string }[]} users já filtrados por texto e status
 * @param {string | null} wanted
 */
export function roleTabs(users, wanted) {
  const tabs = ROLE_TABS.map((t) => ({ ...t, count: users.filter((u) => t.roles.includes(u.role)).length }))
  const active =
    tabs.find((t) => t.key === wanted) ?? tabs.find((t) => t.count > 0) ?? tabs[0]
  return { tabs, active }
}

export const USER_STATUS_LABEL = {
  pending: 'Aguardando senha',
  active: 'Ativo',
  disabled: 'Desativado',
}

export const SCHOOL_STATUS_LABEL = { active: 'Ativa', suspended: 'Desativada' }

export const ACTION_LABEL = {
  login: 'Entrou no backoffice',
  'escola.criar': 'Criou escola',
  'escola.suspender': 'Desativou escola',
  'escola.editar': 'Editou dados da escola',
  'escola.reativar': 'Reativou escola',
  importacao: 'Importou usuários e turmas',
  'convite.emitir': 'Gerou convite',
  'usuario.desativar': 'Desativou usuário',
  'usuario.reativar': 'Reativou usuário',
  'usuario.adicionar': 'Adicionou usuário',
  'creditos.configurar': 'Configurou créditos de IA',
  'creditos.liberar': 'Liberou créditos de IA',
  'creditos.ajustar': 'Ajustou créditos de IA',
  'anthropic.aporte': 'Registrou aporte na Anthropic',
  'anthropic.conferencia': 'Conferiu o saldo da Anthropic',
  'creditos.pesos': 'Mudou os pesos de créditos de IA',
  'modulos.alterar': 'Mudou os módulos da escola',
  'modulos.migrar': 'Ligou os módulos na migração',
  'professores.limite': 'Mudou o limite de professores',
  'uso_justo.limite': 'Mudou o limite de uso justo de IA',
}

/** ID de escola: "sch_" + minúsculas, números, _ ou - (SC-01). */
export function validSchoolId(id = '') {
  return /^sch_[a-z0-9_-]{1,44}$/.test(id)
}

/** Sugere um ID a partir do nome: "Colégio São José" → "sch_colegio-sao-jose". */
export function suggestSchoolId(name = '') {
  const slug = name
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 44)
    .replace(/-+$/g, '')
  return slug ? `sch_${slug}` : ''
}

/** Só a data, formato curto brasileiro: "28/11/2027". */
export function formatDate(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleDateString('pt-BR')
}

/** Data e hora no fuso do navegador, formato curto brasileiro. */
export function formatDateTime(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}

/**
 * Filtra usuários da escola por texto (nome ou login), papel e status.
 * @param {Array<{name:string, login:string, role:string, status:string}>} users
 */
export function filterUsers(users, { text = '', role = '', status = '' } = {}) {
  const q = text.trim().toLowerCase()
  return users.filter(
    (u) =>
      (!role || u.role === role) &&
      (!status || u.status === status) &&
      (!q || u.name.toLowerCase().includes(q) || u.login.toLowerCase().includes(q) || (u.username ?? '').toLowerCase().includes(q)),
  )
}

function csvCell(value) {
  const s = String(value ?? '')
  return /[";\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

/**
 * CSV de convites igual ao da CLI (IM-13): ";" e BOM para o Excel em português.
 * @param {Array<{line:number, role:string, name:string, login:string, username?:string, outcome:string, invite_link?:string, invite_expires_at?:string}>} users
 */
export function invitesCsv(users) {
  const header = ['linha', 'papel', 'nome', 'login', 'situacao', 'link_convite', 'expira_em', 'usuario']
  const rows = users.map((u) => [
    u.line,
    u.role,
    u.name,
    u.login,
    u.outcome,
    u.invite_link ?? '',
    u.invite_expires_at ? formatDateTime(u.invite_expires_at) : '',
    u.username ?? '',
  ])
  return '﻿' + [header, ...rows].map((r) => r.map(csvCell).join(';')).join('\r\n') + '\r\n'
}

/** Resumo de contagens de um relatório de importação. */
export function summarizeImport(report) {
  const count = (list, key) =>
    list.reduce((acc, item) => ({ ...acc, [item[key]]: (acc[item[key]] ?? 0) + 1 }), {})
  return {
    users: count(report.users ?? [], 'outcome'),
    classes: count(report.classes ?? [], 'outcome'),
    invites: (report.users ?? []).filter((u) => u.invite_link).length,
    enrollments: report.enrollments ?? 0,
  }
}

// ---------------------------------------------------------------- cadastro --

export const UFS = [
  'AC', 'AL', 'AP', 'AM', 'BA', 'CE', 'DF', 'ES', 'GO', 'MA', 'MT', 'MS', 'MG', 'PA',
  'PB', 'PR', 'PE', 'PI', 'RJ', 'RN', 'RS', 'RO', 'RR', 'SC', 'SP', 'SE', 'TO',
]

export const digits = (s = '') => String(s).replace(/\D/g, '')

/** CNPJ com dígitos verificadores (mesma regra do backend, BO-11). */
export function validCNPJ(value = '') {
  const d = digits(value)
  if (d.length !== 14 || /^(\d)\1{13}$/.test(d)) return false
  const dv = (base, weights) => {
    const sum = weights.reduce((acc, w, i) => acc + Number(base[i]) * w, 0)
    const r = sum % 11
    return r < 2 ? 0 : 11 - r
  }
  const d1 = dv(d, [5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2])
  const d2 = dv(d, [6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2])
  return d1 === Number(d[12]) && d2 === Number(d[13])
}

/** Máscaras progressivas para os campos enquanto o operador digita. */
export function maskCNPJ(value = '') {
  const d = digits(value).slice(0, 14)
  return d
    .replace(/^(\d{2})(\d)/, '$1.$2')
    .replace(/^(\d{2})\.(\d{3})(\d)/, '$1.$2.$3')
    .replace(/\.(\d{3})(\d)/, '.$1/$2')
    .replace(/(\d{4})(\d)/, '$1-$2')
}

export function maskCEP(value = '') {
  return digits(value).slice(0, 8).replace(/^(\d{5})(\d)/, '$1-$2')
}

export function maskPhone(value = '') {
  const d = digits(value).slice(0, 11)
  if (d.length <= 2) return d.length ? `(${d}` : ''
  const rest = d.slice(2)
  const head = `(${d.slice(0, 2)}) `
  if (rest.length <= 4) return head + rest
  if (d.length === 11) return `${head}${rest.slice(0, 5)}-${rest.slice(5)}`
  return `${head}${rest.slice(0, 4)}-${rest.slice(4)}`
}

/** Perfil vazio para o formulário. */
export function emptyProfile() {
  return {
    id: '',
    name: '',
    legal_name: '',
    cnpj: '',
    address: { cep: '', street: '', number: '', complement: '', district: '', city: '', uf: '' },
    contact: { name: '', email: '', phone: '' },
  }
}

/** Converte a escola da API em valores de formulário (com máscaras). */
export function profileFromSchool(s) {
  return {
    id: s.id,
    name: s.name ?? '',
    legal_name: s.legal_name ?? '',
    cnpj: maskCNPJ(s.cnpj ?? ''),
    address: { ...emptyProfile().address, ...s.address, cep: maskCEP(s.address?.cep ?? '') },
    contact: { ...emptyProfile().contact, ...s.contact, phone: maskPhone(s.contact?.phone ?? '') },
  }
}

/**
 * Valida o cadastro no cliente (mesmas regras do backend). Devolve
 * { campo: mensagem }; vazio quando ok. Campos: name, legal_name, cnpj, cep,
 * street, number, district, city, uf, contact_name, contact_email, contact_phone.
 */
export function validateProfile(p, { requireId = false } = {}) {
  const e = {}
  const req = (key, value, label) => {
    if (!String(value ?? '').trim()) e[key] = `Informe ${label}.`
  }
  if (requireId && !validSchoolId(p.id)) e.id = 'Use sch_ seguido de letras minúsculas, números, _ ou -.'
  req('name', p.name, 'o nome')
  req('legal_name', p.legal_name, 'a razão social')
  if (!validCNPJ(p.cnpj)) e.cnpj = 'CNPJ inválido.'
  if (digits(p.address.cep).length !== 8) e.cep = 'CEP com 8 dígitos.'
  req('street', p.address.street, 'o logradouro')
  req('number', p.address.number, 'o número')
  req('district', p.address.district, 'o bairro')
  req('city', p.address.city, 'a cidade')
  if (!UFS.includes(p.address.uf)) e.uf = 'Escolha a UF.'
  req('contact_name', p.contact.name, 'o nome do responsável')
  if (!/^[^\s@,;]+@[^\s@,;]+$/.test(p.contact.email.trim())) e.contact_email = 'E-mail inválido.'
  const phone = digits(p.contact.phone).length
  if (phone !== 10 && phone !== 11) e.contact_phone = 'Telefone com DDD.'
  return e
}

/** Corpo da API a partir do formulário (só dígitos onde o backend espera). */
export function profilePayload(p) {
  return {
    id: p.id,
    name: p.name.trim(),
    legal_name: p.legal_name.trim(),
    cnpj: digits(p.cnpj),
    address: { ...p.address, cep: digits(p.address.cep) },
    contact: { ...p.contact, email: p.contact.email.trim(), phone: digits(p.contact.phone) },
  }
}

export const formatCNPJ = (v) => maskCNPJ(v)
export const formatPhone = (v) => maskPhone(v)

/**
 * Confirmação ao desativar ou reativar a escola. Desativar bloqueia login e
 * renovação de sessão de todos os usuários (SC-03); as sessões abertas param
 * em até 1 minuto (SPEC-022 MD-16).
 */
export function schoolStatusConfirm(school) {
  if (school.status !== 'active') {
    return {
      title: 'Reativar escola',
      message: `${school.name} volta a ter acesso. Os usuários conseguem entrar de novo.`,
      confirmLabel: 'Reativar',
      tone: 'primary',
    }
  }
  const n = school.users ?? 0
  const impact =
    n === 0 ? 'Ninguém da escola conseguirá entrar' : n === 1 ? '1 pessoa perde o acesso' : `${n} pessoas perdem o acesso`
  return {
    title: 'Desativar escola',
    message: `${impact} a ${school.name} até você reativar. Quem estiver usando é desconectado em até 1 minuto.`,
    confirmLabel: 'Desativar',
    tone: 'danger',
  }
}

/** Confirmação ao gerar convite ou link de redefinição. */
export function inviteConfirm(user) {
  return user.status === 'active'
    ? {
        title: 'Gerar link de redefinição',
        message: `${user.name} já tem senha. O link novo permite definir outra, e os links anteriores deixam de valer.`,
        confirmLabel: 'Gerar link',
        tone: 'primary',
      }
    : {
        title: 'Gerar convite',
        message: `Um link novo será criado para ${user.name}. Os links anteriores deixam de valer.`,
        confirmLabel: 'Gerar convite',
        tone: 'primary',
      }
}

/** Confirmação ao desativar ou reativar um usuário. */
export function userStatusConfirm(user) {
  return user.status === 'disabled'
    ? {
        title: 'Reativar usuário',
        message: `${user.name} volta a ter acesso. Se ainda não definiu a senha, gere um convite.`,
        confirmLabel: 'Reativar',
        tone: 'primary',
      }
    : {
        title: 'Desativar usuário',
        message: `${user.name} não consegue mais entrar, e os convites dessa pessoa deixam de valer.`,
        confirmLabel: 'Desativar',
        tone: 'danger',
      }
}

// ------------------------------------------------------------------ painel --

/** "75%" a partir de 0.75; sem casas decimais. */
export function formatPercent(rate) {
  return `${Math.round((rate ?? 0) * 100)}%`
}

/** "07/11" a partir de "2026-11-07". */
export function dayLabel(day = '') {
  const [, m, d] = day.split('-')
  return d && m ? `${d}/${m}` : day
}

/** Número com separador brasileiro: 1.284. */
export function formatCount(n) {
  return Number(n ?? 0).toLocaleString('pt-BR')
}

/** Ticks "limpos" do eixo: 0 até um teto redondo >= max, em ~4 passos. */
export function niceTicks(max) {
  if (!max || max <= 0) return [0, 1]
  const rough = max / 4
  const pow = 10 ** Math.floor(Math.log10(rough))
  const step = [1, 2, 5, 10].map((m) => m * pow).find((s) => s >= rough)
  const top = Math.ceil(max / step) * step
  const ticks = []
  for (let v = 0; v <= top + step / 2; v += step) ticks.push(Math.round(v))
  return ticks
}

/** "hoje", "ontem", "há 3 dias", "nunca". */
export function relativeDays(iso, now = new Date()) {
  if (!iso) return 'nunca'
  const days = Math.floor((now.getTime() - new Date(iso).getTime()) / 86_400_000)
  if (days <= 0) return 'hoje'
  if (days === 1) return 'ontem'
  return `há ${days} dias`
}

/** "vence hoje", "vence amanhã", "vence em 2 dias". */
export function expiresIn(iso, now = new Date()) {
  const hours = (new Date(iso).getTime() - now.getTime()) / 3_600_000
  if (hours < 24) return 'vence hoje'
  if (hours < 48) return 'vence amanhã'
  return `vence em ${Math.floor(hours / 24)} dias`
}

/**
 * Agrupa as turmas do usuário pelo nome, para a lista mostrar "6º ano A" uma
 * vez com as disciplinas ao lado, em vez de repetir o nome por disciplina.
 * Mantém a ordem de chegada (a API já ordena por nome e disciplina).
 *
 * @param {{ name: string, subject?: string }[] | null | undefined} classes
 * @returns {{ name: string, subjects: string[] }[]}
 */
export function groupClasses(classes) {
  const groups = new Map()
  for (const c of classes ?? []) {
    const name = String(c?.name ?? '').trim()
    if (!name) continue
    if (!groups.has(name)) groups.set(name, [])
    const subject = String(c?.subject ?? '').trim()
    const subjects = groups.get(name)
    if (subject && !subjects.includes(subject)) subjects.push(subject)
  }
  return [...groups].map(([name, subjects]) => ({ name, subjects }))
}

/** Funcionalidade do produto que originou chamadas de IA (BO-15, "onde"). */
export const AI_FEATURE_LABEL = {
  plano_gerar: 'Gerar plano de aula',
  plano_revisar: 'Revisar plano com IA',
  plano_anual: 'Gerar plano anual',
  plano_sequencia: 'Gerar aulas da unidade',
  plano_perguntas: 'Perguntas antes de gerar o plano',
  questoes: 'Banco de questões',
  prova: 'Gerar prova',
  material: 'Material didático',
  recuperacao: 'Recuperação pelo diagnóstico',
  correcao_scan: 'Correção por scan',
  correcao_aberta: 'Correção de discursivas',
  feedback: 'Feedback de correção',
  chat: 'Chat do Tuco',
  quiz: 'Gerar quiz',
  quiz_editar: 'Editar quiz com IA',
  desconhecida: 'Origem desconhecida',
}

export const aiFeatureLabel = (key) => AI_FEATURE_LABEL[key] ?? key

/**
 * Linhas do painel "Onde a IA foi usada": todas as escolas (schoolId vazio)
 * ou uma escola. Sempre devolve lista, mesmo com dados ausentes.
 */
export function aiFeatureRows(data, schoolId = '') {
  if (!data) return []
  if (!schoolId) return data.ai_by_feature ?? []
  return data.per_school?.find((s) => s.id === schoolId)?.ai_by_feature ?? []
}

/** Participação no total; fatias abaixo de 0,5% aparecem como "<1%", não "0%". */
export function aiShare(count, total) {
  if (!total || !count) return formatPercent(0)
  const rate = count / total
  return rate < 0.005 ? '<1%' : formatPercent(rate)
}

/**
 * Custo estimado em dólar a partir de micro-dólares (1e-6 US$), como a API
 * devolve: "US$ 12,34". Valores positivos abaixo de 1 centavo aparecem como
 * "< US$ 0,01", não "US$ 0,00", para não esconder uso real.
 */
export function formatUSD(micro) {
  const n = Number(micro ?? 0)
  if (n > 0 && n < 10_000) return '< US$ 0,01'
  return (n / 1e6).toLocaleString('pt-BR', { style: 'currency', currency: 'USD' }).replace(/\s/g, ' ')
}

const MONTHS = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro']

/**
 * Rótulo do mês corrente a partir do month_start da API ("2026-12-01"), que já
 * vem no horário de Brasília: "Gasto em dezembro". Sem data, "Gasto no mês".
 */
export function monthCostLabel(monthStart) {
  const month = Number(String(monthStart ?? '').slice(5, 7))
  return month >= 1 && month <= 12 ? `Gasto em ${MONTHS[month - 1]}` : 'Gasto no mês'
}

/** Tokens em formato curto: 950, 12,3 mil, 1,2 mi. */
export function formatTokens(n) {
  const v = Number(n ?? 0)
  if (v < 1000) return formatCount(v)
  if (v < 1_000_000) return `${(v / 1000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mil`
  return `${(v / 1_000_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mi`
}

/**
 * Linhas do painel "Gasto de IA por pessoa": de uma escola ou de todas
 * (schoolId vazio), do mais caro para o mais barato. Cada linha leva o nome
 * da escola para a visão geral.
 */
export function aiUserRows(data, schoolId = '') {
  if (!data) return []
  const schools = (data.per_school ?? []).filter((s) => !schoolId || s.id === schoolId)
  const rows = schools.flatMap((s) =>
    (s.ai_users ?? []).map((u) => ({ ...u, school_id: s.id, school_name: s.name })),
  )
  return rows.sort((a, b) => b.cost_micro_usd - a.cost_micro_usd || b.count - a.count)
}

/** Nome para exibir: usuário removido ou chamada sem usuário não somem da lista. */
export function aiUserName(u) {
  if (u.name) return u.name
  return u.user_id ? 'Usuário removido' : 'Sem usuário identificado'
}

/**
 * Nome curto de um modelo: "claude-haiku-5-5" vira "Haiku 5.5" e
 * "claude-sonnet-5" vira "Sonnet 5". Formato desconhecido (com data,
 * prefixo de nuvem) aparece como veio.
 */
export function aiModelLabel(id = '') {
  const m = /^claude-([a-z]+)-(\d+)(?:-(\d))?$/.exec(id)
  if (!m) return id
  const name = m[1][0].toUpperCase() + m[1].slice(1)
  return m[3] ? `${name} ${m[2]}.${m[3]}` : `${name} ${m[2]}`
}

/**
 * Coluna "Onde usou" do "Gasto de IA por pessoa": a funcionalidade de maior
 * gasto e quantas outras a pessoa usou.
 */
export function aiUserWhereSummary(u) {
  const list = u?.by_feature ?? []
  if (list.length === 0) return '—'
  const first = aiFeatureLabel(list[0].feature)
  return list.length > 1 ? `${first} e mais ${list.length - 1}` : first
}

/**
 * Detalhe de uma pessoa: cada funcionalidade em que usou IA, na ordem que a
 * API manda (maior gasto primeiro), com a parte do gasto da pessoa. Sem
 * gasto conhecido (só modelos sem preço), a parte é pelas chamadas.
 */
export function aiUserFeatureRows(u) {
  const list = u?.by_feature ?? []
  const totalCost = list.reduce((sum, f) => sum + Number(f.cost_micro_usd ?? 0), 0)
  const totalCount = list.reduce((sum, f) => sum + Number(f.count ?? 0), 0)
  return list.map((f) => ({
    feature: f.feature,
    label: aiFeatureLabel(f.feature),
    count: Number(f.count ?? 0),
    errors: Number(f.errors ?? 0),
    cost_micro_usd: Number(f.cost_micro_usd ?? 0),
    share: totalCost > 0 ? aiShare(f.cost_micro_usd, totalCost) : aiShare(f.count, totalCount),
    models: (f.models ?? []).map(aiModelLabel),
  }))
}

/**
 * Variação do gasto de 7 dias contra os 7 anteriores, em texto. Sem base de
 * comparação, diz isso em vez de mostrar "+∞%".
 */
export function costDelta(current, previous) {
  const cur = Number(current ?? 0)
  const prev = Number(previous ?? 0)
  if (prev === 0) return cur === 0 ? 'sem gasto nas duas semanas' : 'sem gasto nos 7 dias anteriores'
  const change = (cur - prev) / prev
  if (Math.abs(change) < 0.005) return 'igual aos 7 dias anteriores'
  const pct = Math.round(Math.abs(change) * 100)
  return `${change > 0 ? '+' : '−'}${pct}% vs 7 dias anteriores`
}

/** Custo médio por chamada em micro-dólares; zero sem chamadas. */
export function costPerCall(costMicro, calls) {
  return calls > 0 ? Math.round(Number(costMicro ?? 0) / calls) : 0
}

/** Tokens de entrada totais (com leitura e escrita de cache) e de saída. */
export function tokenTotals(t) {
  const input = (t?.input ?? 0) + (t?.cache_read ?? 0) + (t?.cache_write ?? 0)
  const output = t?.output ?? 0
  return { input, output, total: input + output }
}

/**
 * Escolas com uso de IA nos 30 dias, da que mais gastou para a que menos, com
 * a fatia de cada uma no gasto total. Escola sem nenhuma chamada fica de fora.
 */
export function schoolCostRows(data) {
  const schools = (data?.per_school ?? []).filter((s) => (s.ai_30d ?? 0) > 0 || (s.cost_30d_micro_usd ?? 0) > 0)
  const total = schools.reduce((n, s) => n + (s.cost_30d_micro_usd ?? 0), 0)
  return schools
    .map((s) => ({
      id: s.id,
      name: s.name,
      cost: s.cost_30d_micro_usd ?? 0,
      calls: s.ai_30d ?? 0,
      unpriced: s.unpriced_30d ?? 0,
      tokens: tokenTotals(s.ai_tokens_30d),
      share: total ? (s.cost_30d_micro_usd ?? 0) / total : 0,
    }))
    .sort((a, b) => b.cost - a.cost || b.calls - a.calls || a.name.localeCompare(b.name))
}

/** Cores categóricas da rosca, validadas para daltonismo (skill dataviz). "Outras" fica em cinza. */
export const PIE_SLOTS = 6

/**
 * Fatias da rosca: as maiores até PIE_SLOTS e, se sobrar, uma fatia "Outras"
 * com o resto (pizza com muitas fatias não se lê). Fatias de valor zero saem.
 * A cor segue a entidade, não a posição: as nomeadas recebem a cor pela ordem
 * alfabética do nome, então trocar de lugar no ranking não troca a cor.
 *
 * @param {{ id: string, name: string, value: number }[]} items já ordenados do maior para o menor
 */
export function pieSlices(items, max = PIE_SLOTS) {
  const positive = (items ?? []).filter((it) => it.value > 0)
  const named = positive.length > max ? positive.slice(0, max - 1) : positive
  const rest = positive.slice(named.length)
  const byName = [...named].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
  const slices = named.map((it) => ({ ...it, slot: byName.indexOf(it) + 1 }))
  if (rest.length) {
    slices.push({
      id: '__outras',
      name: `Outras (${rest.length})`,
      value: rest.reduce((n, it) => n + it.value, 0),
      slot: 0,
      others: rest,
    })
  }
  const total = slices.reduce((n, s) => n + s.value, 0)
  return slices.map((s) => ({ ...s, share: total ? s.value / total : 0 }))
}

// ------------------------------------------------------------ créditos de IA --
// SPEC-018. A escola vê créditos; o operador vê também o dólar (só no backoffice).

export const CREDITS_MODE_LABEL = { sombra: 'Sombra (registra, não bloqueia)', ativo: 'Ativo (bloqueia sem saldo)' }
export const CREDITS_MODE_SHORT = { sombra: 'Sombra', ativo: 'Ativo' }

export const GRANT_REASON_LABEL = {
  pacote_vendido: 'Pacote vendido',
  cortesia: 'Cortesia',
  piloto: 'Piloto',
  compensacao: 'Compensação',
}

export const ENTRY_KIND_LABEL = {
  debit: 'Uso',
  overage: 'Uso sem saldo (sombra)',
  refund: 'Devolução',
  grant: 'Liberação',
  adjust: 'Ajuste',
}

/** Pacotes do catálogo (CR-05), na ordem de exibição. */
export const PACKAGES = [
  { key: 'P', credits: 500 },
  { key: 'M', credits: 1500 },
  { key: 'G', credits: 5000 },
]

/** Número com separador de milhar: 1500 → "1.500". */
export function formatCredits(n) {
  return Number(n ?? 0).toLocaleString('pt-BR')
}

/** Uso da franquia em % inteiro, limitado a 0–100 para a barra; null sem franquia. */
export function creditsPercent(used, allowance) {
  if (!allowance || allowance <= 0) return null
  return Math.max(0, Math.min(100, Math.round((Number(used ?? 0) * 100) / allowance)))
}

/** Faixa de cor da barra de uso: ok (<80), alerta (80–99), esgotado (100). */
export function creditsTone(percent) {
  if (percent === null || percent === undefined) return 'ok'
  if (percent >= 100) return 'out'
  if (percent >= 80) return 'warn'
  return 'ok'
}

/**
 * Créditos de uma linha do extrato com sinal, do ponto de vista do saldo da
 * escola: uso e ajuste tiram, devolução e liberação põem. Excedente em sombra
 * não mexe em saldo nenhum, mas aparece com sinal de uso.
 */
export function signedCredits(entry) {
  const n = Number(entry?.credits ?? 0)
  return ['debit', 'overage', 'adjust'].includes(entry?.kind) ? -n : n
}

/** Texto de uma linha do extrato: "Gerar plano de aula · Prof. Ana" ou o motivo. */
export function entryDescription(entry) {
  if (!entry) return ''
  if (entry.kind === 'grant') {
    const reason = GRANT_REASON_LABEL[entry.reason] ?? entry.reason
    return entry.note ? `${reason} · ${entry.note}` : reason
  }
  if (entry.kind === 'adjust') return entry.note || 'Ajuste'
  const who = entry.user_name || entry.user_id || ''
  const what = aiFeatureLabel(entry.feature)
  return who ? `${what} · ${who}` : what
}

/**
 * Valida o formulário de liberação (CR-10). Pacote tem precedência sobre a
 * quantidade livre. Devolve { body, error }.
 */
export function grantPayload({ pkg = '', credits = '', reason = '', note = '' }) {
  if (!GRANT_REASON_LABEL[reason]) return { error: 'Escolha o motivo da liberação.' }
  if (note.length > 300) return { error: 'Observação muito longa (máx. 300 caracteres).' }
  if (pkg) {
    if (!PACKAGES.some((p) => p.key === pkg)) return { error: 'Pacote inválido.' }
    return { body: { package: pkg, reason, note: note.trim() } }
  }
  const n = Number(String(credits).replace(/\./g, ''))
  if (!Number.isInteger(n) || n < 1 || n > 100000) return { error: 'Informe de 1 a 100.000 créditos.' }
  return { body: { credits: n, reason, note: note.trim() } }
}

/** Confirmação da liberação: diz quanto, para quem e por quanto tempo. */
export function grantConfirm(schoolName, body) {
  const credits = body.package ? PACKAGES.find((p) => p.key === body.package)?.credits : body.credits
  const what = body.package ? `o pacote ${body.package} (${formatCredits(credits)} créditos)` : `${formatCredits(credits)} créditos`
  return {
    title: 'Liberar créditos de IA?',
    message: `${schoolName} recebe ${what}, motivo "${GRANT_REASON_LABEL[body.reason]}". Os créditos valem 12 meses e são usados depois da franquia do mês. A liberação não se desfaz: correção é um ajuste registrado.`,
    confirmLabel: 'Liberar créditos',
  }
}

/** Confirmação da mudança de modo: ligar o bloqueio é a que pesa. */
export function modeConfirm(schoolName, mode) {
  if (mode === 'ativo') {
    return {
      title: 'Ligar o bloqueio por créditos?',
      message: `Quando o saldo de ${schoolName} acabar, os professores deixam de usar a IA até a virada do mês ou uma liberação de créditos.`,
      confirmLabel: 'Ligar bloqueio',
      tone: 'danger',
    }
  }
  return {
    title: 'Voltar para o modo sombra?',
    message: `${schoolName} passa a usar a IA sem limite. O consumo continua no extrato.`,
    confirmLabel: 'Voltar para sombra',
  }
}

/** "25,50" ou "25.50" → 25.5; NaN se inválido. */
export function parseUSD(text = '') {
  const t = String(text).trim().replace(/\s/g, '')
  if (!/^\d+([.,]\d{1,2})?$/.test(t)) return NaN
  return Number(t.replace(',', '.'))
}

export const CALIBRATION_FLAG = {
  prejuizo: { label: 'Peso baixo: prejuízo', tone: 'danger' },
  folga: { label: 'Peso alto: folga', tone: 'violet' },
  sem_cobranca: { label: 'Custo sem crédito', tone: 'warn' },
}

/** "2026-11" → "nov/2026". */
export function periodLabel(period = '') {
  const [y, m] = period.split('-').map(Number)
  if (!y || !m) return period
  const names = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
  return `${names[m - 1]}/${y}`
}

// ------------------------------------------------------ consumo por escola --

/**
 * Dias até o saldo da Anthropic acabar no ritmo dos últimos 7 dias. null sem
 * gasto no período (não dá para prever); 0 com saldo zerado ou negativo.
 */
export function runwayDays(availableMicro, spent7dMicro) {
  const available = Number(availableMicro ?? 0)
  const perDay = Number(spent7dMicro ?? 0) / 7
  if (available <= 0) return 0
  if (perDay <= 0) return null
  return Math.floor(available / perDay)
}

/** Custo efetivo de 1 crédito: custo ÷ créditos; null sem crédito cobrado. */
export function costPerCredit(costMicro, credits) {
  const c = Number(credits ?? 0)
  return c > 0 ? Math.round(Number(costMicro ?? 0) / c) : null
}

/** Filtra as linhas de consumo por nome (sem acento e caixa) e modo. */
export function filterConsumption(rows, { text = '', mode = '' } = {}) {
  const norm = (s) =>
    String(s ?? '')
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
  const q = norm(text.trim())
  return (rows ?? []).filter((r) => (!mode || r.mode === mode) && (!q || norm(r.school_name).includes(q)))
}

const usdPlain = (micro) => (Number(micro ?? 0) / 1e6).toFixed(4).replace('.', ',')

/** CSV do consumo por escola: ";" e BOM para o Excel em português; dólar com 4 casas. */
export function consumptionCsv(period, rows, { reference = 0, current = false } = {}) {
  const header = ['mes', 'escola', 'modo', 'franquia', 'usado_franquia', 'uso_franquia_pct', 'creditos_cobrados', 'de_pacotes', 'excedente', 'chamadas', 'custo_usd', 'usd_por_credito', 'leitura', 'maior_custo', 'franquia_usd', 'extras_creditos', 'extras_restantes', 'extras_usd', 'pode_gastar_creditos', 'pode_gastar_usd']
  const body = (rows ?? []).map((r) => [
    period,
    r.school_name,
    CREDITS_MODE_SHORT[r.mode] ?? r.mode,
    r.allowance,
    r.used,
    r.allowance ? r.percent : '',
    r.credits,
    r.from_packages,
    r.overage,
    r.calls,
    usdPlain(r.cost_micro_usd),
    r.credits > 0 ? usdPlain(r.micro_usd_per_credit) : '',
    CALIBRATION_FLAG[r.flag]?.label ?? '',
    r.top_feature ? aiFeatureLabel(r.top_feature) : '',
    r.allowance ? usdPlain(r.allowance * reference) : '',
    current ? (r.extra_credits ?? 0) : '',
    current ? (r.extra_remaining ?? 0) : '',
    current ? usdPlain((r.extra_credits ?? 0) * reference) : '',
    current ? (r.available ?? 0) : '',
    current ? usdPlain((r.available ?? 0) * reference) : '',
  ])
  return '\ufeff' + [header, ...body].map((r) => r.map(csvCell).join(';')).join('\r\n') + '\r\n'
}

/** Custo de 1 crédito com 4 casas ("US$ 0,0200"): em centavos, 0,02004 e 0,02 se confundem. */
export function formatUSDPerCredit(micro) {
  const n = Number(micro ?? 0) / 1e6
  return `US$ ${n.toLocaleString('pt-BR', { minimumFractionDigits: 4, maximumFractionDigits: 4 })}`
}

/** Diferença do custo real de 1 crédito para a referência: "+0,2%", "−56%", "0%". */
export function vsReference(micro, reference) {
  if (!reference) return ''
  const pct = ((Number(micro ?? 0) - reference) * 100) / reference
  const abs = Math.abs(pct)
  const text = abs.toLocaleString('pt-BR', { maximumFractionDigits: abs < 10 ? 1 : 0 })
  if (text === '0') return '0%'
  return `${pct > 0 ? '+' : '−'}${text}%`
}

// ----------------------------------------------------- calibração de pesos --
// SPEC-018 CR-21. Margem = quanto o crédito cobrado sobra sobre o custo real,
// tomando US$ 0,02 como o valor de 1 crédito: 1 − custo por crédito ÷ 0,02.

/** Peso válido: inteiro de 1 a max. */
export function validWeight(value, max = 100) {
  const n = Number(value)
  return Number.isInteger(n) && n >= 1 && n <= max
}

/**
 * Créditos que a funcionalidade teria cobrado no período com o peso w. Com
 * crédito cobrado, escala pelo peso; sem crédito mas com chamadas (custo sem
 * cobrança), supõe uma ação por chamada. Sem uso, 0.
 */
export function projectedCredits(f, w) {
  if (f.credits > 0 && f.weight > 0) return (f.credits * w) / f.weight
  if (f.calls > 0 && f.cost_micro_usd > 0) return f.calls * w
  return 0
}

/** Margem (fração) de um custo sobre créditos; null sem crédito. */
export function marginOf(costMicro, credits, reference) {
  if (!(credits > 0)) return null
  return 1 - costMicro / credits / reference
}

/** Margem em % com sinal: 0.3 → "+30%", -0.5 → "−50%". */
export function formatMargin(m) {
  if (m === null || m === undefined || !Number.isFinite(m)) return '—'
  const pct = Math.round(m * 100)
  if (pct === 0) return '0%'
  return `${pct > 0 ? '+' : '−'}${Math.abs(pct)}%`
}

/**
 * Resumo da calibração no período, com a projeção dos pesos editados.
 * edits: { [feature]: peso } (só os que o operador mexeu; o resto fica igual).
 */
export function calibrationSummary(features, edits, reference) {
  let cost = 0
  let credits = 0
  let calls = 0
  let projected = 0
  let projectedCost = 0
  let alerts = 0
  for (const f of features ?? []) {
    cost += f.cost_micro_usd
    credits += f.credits
    calls += f.calls
    if (f.flag === 'prejuizo' || f.flag === 'sem_cobranca') alerts += 1
    const w = edits?.[f.feature] ?? f.weight
    const p = projectedCredits(f, w)
    if (p > 0) {
      projected += p
      projectedCost += f.cost_micro_usd
    }
  }
  return {
    cost,
    credits,
    calls,
    alerts,
    perCredit: credits > 0 ? Math.round(cost / credits) : null,
    margin: marginOf(cost, credits, reference),
    projectedMargin: marginOf(projectedCost, projected, reference),
  }
}

/** Mudanças entre a tabela vigente e a editada, na ordem das funcionalidades. */
export function weightsDiff(current, edits) {
  return Object.keys(current ?? {})
    .sort()
    .filter((f) => edits?.[f] !== undefined && Number(edits[f]) !== current[f])
    .map((f) => ({ feature: f, from: current[f], to: Number(edits[f]) }))
}

/** Diferenças de uma versão do histórico para a anterior (lista mais recente primeiro). */
export function versionChanges(history, i) {
  const cur = history?.[i]
  const prev = history?.[i + 1]
  if (!cur || !prev) return []
  return weightsDiff(prev.weights, cur.weights)
}

/** Tempo no ar: "3 d 4 h", "5 h 12 min", "8 min". */
export function formatUptime(seconds) {
  const s = Math.max(0, Math.floor(Number(seconds) || 0))
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (d > 0) return `${d} d ${h} h`
  if (h > 0) return `${h} h ${m} min`
  return `${m} min`
}

/** Rótulo do código de falha da API. */
export const FAILURE_LABEL = {
  internal: 'Erro interno',
  panic: 'Pânico (falha não tratada)',
  ai_unavailable: 'IA indisponível',
  ai_invalid_output: 'Resposta inválida da IA',
  ai_timeout: 'IA demorou demais',
}

/** Motivo de um pedido recusado (4xx), pelo código do erro. */
export const REFUSAL_LABEL = {
  unauthenticated: 'Sem sessão ou sessão vencida',
  forbidden: 'Sem permissão',
  not_found: 'Não encontrado',
  validation_failed: 'Dados inválidos',
  conflict: 'Conflito',
  version_conflict: 'Editado por outra pessoa',
  rate_limited: 'Muitas tentativas',
  ai_quota_exhausted: 'Cota de IA da escola esgotada',
  ai_teacher_limit_reached: 'Limite de IA do professor',
  ai_credits_insufficient: 'Créditos de IA insuficientes',
  unsupported_export_format: 'Formato de exportação não aceito',
  account_disabled: 'Conta desativada',
  school_suspended: 'Escola desativada',
}

/** Status 4xx sem código no corpo (resposta do roteador). */
export const STATUS_LABEL = {
  400: 'Pedido malformado',
  401: 'Sem sessão',
  403: 'Sem permissão',
  404: 'Não encontrado',
  405: 'Método não aceito',
  413: 'Envio grande demais',
  429: 'Muitas tentativas',
}

/**
 * Qualidade da IA (F2-10): "60% · 3 de 5"; sem base, "—". rate vem de 0 a 1.
 */
export function rateOf(rate, n, d) {
  if (rate === null || rate === undefined || !d) return '—'
  return `${formatPercent(rate)} · ${formatCount(n)} de ${formatCount(d)}`
}

/** Linhas da tabela de qualidade da IA, já com os textos da tela. */
export function aiQualityRows(data) {
  return (data?.rows ?? []).map((r) => ({
    feature: r.feature,
    label: aiFeatureLabel(r.feature),
    generated: formatCount(r.generated),
    approval: rateOf(r.approval, r.published, r.generated),
    states: r.generated > 0 ? `${formatCount(r.pending)} em rascunho · ${formatCount(r.discarded)} na lixeira` : '',
    edit: rateOf(r.edit_rate, r.edited, r.tracked),
    changed: r.changed_share === null || r.changed_share === undefined ? '' : `${formatPercent(r.changed_share)} do conteúdo mudado`,
    untracked: r.untracked > 0 ? `${formatCount(r.untracked)} sem registro (gerado antes da medição)` : '',
    // Uso efetivo: avaliações publicadas com envio de aluno; material não recebe envio.
    use: r.use_rate === null || r.use_rate === undefined ? 'não se aplica' : rateOf(r.use_rate, r.used, r.use_base),
    failure: rateOf(r.failure_rate, r.errors, r.calls),
    cost: r.avg_cost_micro_usd === null || r.avg_cost_micro_usd === undefined ? '—' : formatUSD(r.avg_cost_micro_usd),
  }))
}

/* --- Módulos por escola (SPEC-022) ------------------------------------------ */

/** Módulos na ordem fixa da API, com o que cada um traz. */
export const MODULES = [
  { id: 'engajamento', label: 'Engajamento', detail: 'Materiais, quizzes e partidas ao vivo' },
  { id: 'familia', label: 'Portal dos responsáveis', detail: 'Vem com o Engajamento' },
  { id: 'vida_escolar', label: 'Vida escolar', detail: 'Frequência e boletim' },
  { id: 'fluencia', label: 'Fluência Leitora', detail: 'Fluência leitora' },
]

export const MODULE_LABEL = Object.fromEntries(MODULES.map((m) => [m.id, m.label]))

/**
 * Níveis vendidos (MD-03), uma escada: cada um inclui os anteriores. O portal
 * dos responsáveis vem com o Engajamento. A ordem é a da página Módulos e do
 * seletor no cadastro da escola; os módulos espelham o backend
 * (domain/school/modules.go, PackageModules). A Fluência Leitora fica fora da
 * escada: é vendida à parte e se soma a qualquer nível (FLUENCY_ADDON).
 */
export const MODULE_PACKAGES = [
  { id: 'essencial', label: 'Essencial', modules: [] },
  { id: 'engajamento', label: 'Engajamento', modules: ['engajamento', 'familia'] },
  { id: 'vida_escolar', label: 'Vida escolar', modules: ['engajamento', 'familia', 'vida_escolar'] },
]

/** Módulo vendido à parte, que combina com qualquer nível. */
export const FLUENCY_ADDON = { id: 'fluencia', label: 'Fluência Leitora' }

/** Lista na ordem de MODULES, sem repetição. */
export function sortModules(list = []) {
  return MODULES.map((m) => m.id).filter((id) => list.includes(id))
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** O que fica oculto ao desligar o módulo (MD-42). */
export function hiddenOnDisable(module, hidden = {}) {
  switch (module) {
    case 'engajamento': {
      const parts = [plural(hidden.materials ?? 0, 'material', 'materiais'), plural(hidden.quizzes ?? 0, 'quiz', 'quizzes')]
      const live = hidden.open_live_sessions ?? 0
      return `${parts.join(' e ')} ficam ocultos${live ? `; ${plural(live, 'partida ao vivo aberta para', 'partidas ao vivo abertas param')} de responder` : ''}`
    }
    case 'familia': {
      const n = hidden.guardian_links ?? 0
      return n ? `${plural(n, 'responsável perde', 'responsáveis perdem')} o acesso ao portal` : 'Nenhum responsável com acesso ao portal'
    }
    case 'vida_escolar':
      return 'Frequência e boletim somem das telas da escola e do portal'
    case 'fluencia':
      return `${plural(hidden.fluency_tasks ?? 0, 'tarefa de fluência fica oculta', 'tarefas de fluência ficam ocultas')}`
    default:
      return ''
  }
}

/**
 * Confirmação ao salvar módulos (MD-41). Só desligar pede confirmação; null
 * quando nada é desligado.
 */
export function modulesConfirm(schoolName, before = [], after = [], hidden = {}, cacheSeconds = 60) {
  const off = sortModules(before).filter((id) => !after.includes(id))
  if (!off.length) return null
  const lines = off.map((id) => `${MODULE_LABEL[id]}: ${hiddenOnDisable(id, hidden)}.`)
  const wait = cacheSeconds >= 60 ? `${Math.round(cacheSeconds / 60)} minuto${cacheSeconds >= 120 ? 's' : ''}` : `${cacheSeconds} segundos`
  return {
    title: off.length === 1 ? `Desligar ${MODULE_LABEL[off[0]]}?` : `Desligar ${off.length} módulos?`,
    message: `${lines.join(' ')} Nada é apagado: religar devolve tudo. Pode levar até ${wait} para valer em todas as telas de ${schoolName}.`,
    confirmLabel: 'Desligar',
    tone: 'danger',
  }
}

/**
 * "12 / 30" ou "12" sem limite (SPEC-022 LP-05). Conta quem ocupa vaga:
 * ativos e aguardando senha.
 */
export function teachersLabel({ teachers_active: active = 0, teachers_pending: pending = 0, teacher_limit: limit = 0 } = {}) {
  const used = active + pending
  return limit > 0 ? `${used} / ${limit}` : String(used)
}

/** Faixa da ocupação: 'out' no limite, 'warn' a partir de 90%, 'ok' abaixo ou sem limite (LP-03). */
export function teachersTone({ teachers_active: active = 0, teachers_pending: pending = 0, teacher_limit: limit = 0 } = {}) {
  if (!limit) return 'ok'
  const used = active + pending
  if (used >= limit) return 'out'
  return used * 100 >= limit * 90 ? 'warn' : 'ok'
}

/** Valida o limite digitado: inteiro de 0 a 100.000. Devolve o número ou null. */
export function parseTeacherLimit(text = '') {
  const t = String(text).trim()
  if (!/^\d{1,6}$/.test(t)) return null
  const n = Number(t)
  return n <= 100000 ? n : null
}

/** "1 ativo e 2 aguardando senha" (LP-05). */
export function teachersBreakdown({ teachers_active: active = 0, teachers_pending: pending = 0 } = {}) {
  return `${active} ${active === 1 ? 'ativo' : 'ativos'} e ${pending} aguardando senha`
}

/* --- Uso justo de IA (SPEC-022 UJ-02) --------------------------------------- */

/** "15" ou "15,5" → número em dólar; NaN se inválido ou fora de 1 a 10.000. */
export function parseFairUseUSD(text = '') {
  const n = parseUSD(text)
  return Number.isFinite(n) && n >= 1 && n <= 10000 ? n : NaN
}

/** Pessoas acima do limite, do maior custo para o menor (a API já ordena). */
export function fairUseOver(people = []) {
  return people.filter((p) => p.over)
}

/** "Planos de aula US$ 12,00 · Questões US$ 4,50" (até 3 funcionalidades). */
export function fairUseFeatures(features = [], max = 3) {
  const shown = features.slice(0, max).map((f) => `${aiFeatureLabel(f.feature)} ${formatUSD(f.cost_micro_usd)}`)
  const rest = features.length - max
  return rest > 0 ? `${shown.join(' · ')} · +${rest}` : shown.join(' · ')
}

/* --- Planos: página e cadastro (SPEC-022, plano fechado por escola) --------- */

/** O que todo plano tem: o núcleo pedagógico. */
export const CORE_FEATURES = [
  'Planos de aula com IA, alinhados à BNCC',
  'Avaliações e banco de questões',
  'Correção automática, por foto e com IA',
  'Turmas, notas e relatórios',
  'Tuco, o assistente de IA',
  'Calendário escolar',
]

/** O que cada módulo acrescenta, no vocabulário da escola. */
export const MODULE_FEATURES = {
  engajamento: ['Materiais e slides com IA', 'Quiz ao vivo com telão', 'Diagnóstico por habilidade BNCC e intervenções'],
  familia: ['Portal dos responsáveis'],
  vida_escolar: ['Frequência e chamada', 'Boletim e fechamento de bimestre'],
  fluencia: ['Avaliação de fluência leitora'],
}

/** Uma frase por nível: o que ele resolve. */
export const PLAN_TAGLINE = {
  essencial: 'Para planejar, avaliar e acompanhar a aprendizagem.',
  engajamento: 'Para aulas mais participativas e as famílias por perto.',
  vida_escolar: 'Para a chamada e o boletim da escola dentro do Didax.',
  fluencia: 'Para acompanhar a evolução da leitura dos alunos.',
}

/**
 * Cartões da página Módulos: cada nível mostra só o que acrescenta ao anterior
 * ("Tudo do Engajamento, mais:"), como uma escada. A Fluência Leitora vem por
 * último, marcada como vendida à parte.
 */
export function planCards() {
  const ladder = MODULE_PACKAGES.map((p, i) => {
    const prev = MODULE_PACKAGES[i - 1]
    const added = prev ? p.modules.filter((m) => !prev.modules.includes(m)) : []
    return {
      id: p.id,
      label: p.label,
      tagline: PLAN_TAGLINE[p.id],
      intro: prev ? `Tudo do ${prev.label}, mais:` : 'Inclui:',
      features: prev ? added.flatMap((m) => MODULE_FEATURES[m]) : CORE_FEATURES,
      addon: false,
    }
  })
  return [
    ...ladder,
    {
      id: FLUENCY_ADDON.id,
      label: FLUENCY_ADDON.label,
      tagline: PLAN_TAGLINE.fluencia,
      intro: 'Combina com qualquer nível:',
      features: MODULE_FEATURES.fluencia,
      addon: true,
    },
  ]
}

/**
 * Nível e Fluência da escola: { level, fluency }. level é null numa combinação
 * antiga, fora da escada (ex.: Vida escolar sem Engajamento).
 */
export function planOf(modules = []) {
  const fluency = modules.includes(FLUENCY_ADDON.id)
  const mine = sortModules(modules.filter((m) => m !== FLUENCY_ADDON.id)).join(',')
  const level = MODULE_PACKAGES.find((p) => sortModules(p.modules).join(',') === mine) ?? null
  return { level, fluency }
}

/** Módulos de um nível (id), com ou sem a Fluência Leitora. null para nível desconhecido. */
export function planModules(levelId, fluency = false) {
  const level = MODULE_PACKAGES.find((p) => p.id === levelId)
  if (!level) return null
  return sortModules(fluency ? [...level.modules, FLUENCY_ADDON.id] : level.modules)
}

/** Nome para a lista e a confirmação: "Engajamento + Fluência Leitora", "Essencial" ou "Combinação antiga". */
export function planLabel(modules = []) {
  const { level, fluency } = planOf(modules)
  if (!level) return 'Combinação antiga'
  return fluency ? `${level.label} + ${FLUENCY_ADDON.label}` : level.label
}

/** Escolas de um nível (id) ou com a Fluência ('fluencia'); '' = todas. */
export function filterSchoolsByPlan(schools = [], plan = '') {
  if (!plan) return schools
  if (plan === FLUENCY_ADDON.id) return schools.filter((s) => planOf(s.modules ?? []).fluency)
  return schools.filter((s) => planOf(s.modules ?? []).level?.id === plan)
}
