/**
 * Módulos pagos da escola (SPEC-022). A sessão traz `user.modules`, sempre
 * explícita; o backend é quem bloqueia (403 module_disabled). Aqui só se
 * decide o que esconder.
 */

export const Module = {
  // DIDAX Gestão: materiais, quiz ao vivo, diagnóstico, intervenções, portal
  // dos responsáveis, frequência e boletim. Até dez/2026 eram três módulos.
  gestao: 'gestao',
  // Letramento, vendido à parte.
  fluencia: 'fluencia',
}

/** Nomes da divisão antiga que viraram o Gestão (sessão gravada antes da troca). */
const LEGACY_GESTAO = ['engajamento', 'familia', 'vida_escolar']

function sessionModules(mods) {
  return mods.some((m) => LEGACY_GESTAO.includes(m)) ? [...mods, Module.gestao] : mods
}

/** Texto do link direto para recurso fora do plano (MD-33): só some, sem venda. */
export const MODULE_DISABLED_MESSAGE = 'Este recurso não faz parte do plano da sua escola.'

/**
 * O módulo está ligado para a sessão? Sessão sem o campo (anterior à
 * SPEC-022, ou sem usuário) vale "todos": esconder sem o backend bloquear só
 * criaria tela faltando. Uma lista vale se qualquer um estiver ligado (tela
 * que serve a dois módulos, como Intervenções).
 */
export function hasModule(user, module) {
  if (!Array.isArray(user?.modules)) return true
  const mods = sessionModules(user.modules)
  return Array.isArray(module) ? module.some((m) => mods.includes(m)) : mods.includes(module)
}

/**
 * Itens de menu visíveis: item com `module` só aparece com o módulo ligado
 * (MD-32); item com `when`, só se a regra valer para a sessão (tela que
 * depende de módulo e feature flag, como Intervenções).
 */
export function filterByModule(items, user) {
  return items.filter((item) => (!item.module || hasModule(user, item.module)) && (!item.when || item.when(user)))
}

/** Releitura de /me quando a aba volta depois de tanto tempo parada (MD-31). */
export const MODULES_STALE_MS = 5 * 60 * 1000

/** A releitura vale a pena? `last` é o instante da última leitura (ms). */
export function modulesStale(last, now = Date.now()) {
  return !last || now - last >= MODULES_STALE_MS
}

/**
 * Texto do jogador quando a escola da partida não tem o Gestão (MD-33):
 * quem joga pode nem ser da escola, então não fala em "sua escola".
 */
export const LIVE_MODULE_DISABLED_MESSAGE = 'O quiz ao vivo não está disponível para esta escola.'

/** Mensagem de erro do quiz ao vivo para o jogador. */
export function livePlayErrorMessage(err) {
  if (err?.code === 'module_disabled') return LIVE_MODULE_DISABLED_MESSAGE
  return err?.userMessage || err?.message || 'Não foi possível entrar na partida.'
}

/** Feature flags da escola (SPEC-023 D-07), vindas da sessão em `user.features`. */
export const Feature = { literacyWriting: 'literacy_writing' }

/**
 * A feature flag vale para a sessão? Ao contrário dos módulos, sessão sem o
 * campo vale "não": flag nova nasce desligada (fail-closed).
 */
export function hasFeature(user, feature) {
  const list = user?.features
  return Array.isArray(list) && list.includes(feature)
}

/**
 * O Letramento vale para a sessão? Módulo contratado e flag da escola ligada
 * no backoffice (SPEC-023 D-07, D-11): sem a flag, nada do Letramento aparece.
 */
export function letramentoOn(user) {
  return hasModule(user, Module.fluencia) && hasFeature(user, Feature.literacyWriting)
}

/**
 * Intervenções servem ao Diagnóstico (Gestão) e ao Letramento: a tela
 * existe se qualquer um dos dois vale. Só o módulo `fluencia` não basta.
 */
export function interventionsOn(user) {
  return hasModule(user, Module.gestao) || letramentoOn(user)
}
