/**
 * Recursos que a escola contrata (DIDAX-COM-004). A sessão traz
 * `user.modules`, sempre explícita; o backend é quem bloqueia (403
 * module_disabled). Aqui só se decide o que esconder.
 */

export const Module = {
  // Core
  planejamento: 'planejamento',
  avaliacoes: 'avaliacoes',
  correcao: 'correcao',
  paineis: 'paineis',
  // Gestão
  diagnostico: 'diagnostico',
  intervencoes: 'intervencoes',
  materiais: 'materiais',
  quizAoVivo: 'quiz_ao_vivo',
  familiaBoletim: 'familia_boletim',
  // Letramento, em partes vendáveis à parte
  producaoTextual: 'producao_textual',
  redacaoEnem: 'redacao_enem',
  fluenciaLeitora: 'fluencia_leitora',
}

const CORE = [Module.planejamento, Module.avaliacoes, Module.correcao, Module.paineis]
const GESTAO = [Module.diagnostico, Module.intervencoes, Module.materiais, Module.quizAoVivo, Module.familiaBoletim]

/** As três partes do Letramento: qualquer uma liga o item do menu. */
export const LETRAMENTO = [Module.producaoTextual, Module.redacaoEnem, Module.fluenciaLeitora]

/** Nomes de antes dos recursos (sessão gravada antes da troca). */
const LEGACY = { gestao: GESTAO, engajamento: GESTAO, familia: GESTAO, vida_escolar: GESTAO, fluencia: LETRAMENTO }

/**
 * Sessão no formato antigo (só nomes de módulo, ou vazia = só o Core): vira
 * os recursos, como o backend faz ao ler o banco (school.ModulesFromStored).
 */
function sessionModules(mods) {
  if (!mods.every((m) => m in LEGACY)) return mods
  return [...CORE, ...mods.flatMap((m) => LEGACY[m])]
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
 * Texto do jogador quando a escola da partida não tem o Quiz ao vivo (MD-33):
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
  return hasModule(user, LETRAMENTO) && hasFeature(user, Feature.literacyWriting)
}

/**
 * Intervenções servem ao Diagnóstico (Gestão) e ao Letramento: a tela
 * existe se qualquer um dos dois vale. Só a parte do Letramento, sem a flag
 * da escola, não basta.
 */
export function interventionsOn(user) {
  return hasModule(user, Module.intervencoes) || letramentoOn(user)
}
