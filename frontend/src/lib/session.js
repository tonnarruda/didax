/**
 * Sessão JWT no cliente: access token em memória, refresh em cookie HttpOnly.
 * O papel vem do IdP (diretório), nunca da URL.
 */

import { areaFromPath } from './rolePath.js'

let accessToken = null
let currentUser = null

/** Devolve o cabeçalho Authorization quando há access token. */
export function authHeaders() {
  if (!accessToken) return {}
  return { Authorization: `Bearer ${accessToken}` }
}

/** Grava a sessão em memória. */
export function setSession(token, user) {
  accessToken = token || null
  currentUser = user ?? null
}

/** Encerra a sessão local. */
export function clearSession() {
  accessToken = null
  currentUser = null
}

/** Usuário autenticado, ou null. */
export function getUser() {
  return currentUser
}

/** Access token atual, ou null. */
export function getAccessToken() {
  return accessToken
}

const ROLE_LABEL = {
  professor: 'Professor',
  coordenador: 'Coordenador',
  diretor: 'Diretor',
  administrador: 'Administrador',
  aluno: 'Aluno',
  responsavel: 'Responsável',
}

/**
 * Nome do papel para mostrar ao usuário (rodapé do menu). Mesmo vocabulário
 * do backoffice. Papel desconhecido não aparece: melhor vazio que um código.
 */
export function roleLabel(role) {
  return ROLE_LABEL[role] ?? ''
}

/** Home da área correspondente ao papel do diretório. */
export function homePathForRole(role) {
  if (role === 'coordenador') return '/coordenador'
  if (role === 'aluno') return '/aluno'
  if (role === 'diretor') return '/diretor'
  if (role === 'responsavel') return '/responsavel'
  return '/'
}

/**
 * A URL da área tem de coincidir com o papel da sessão.
 * Professor não entra em /coordenador nem /aluno só mudando a rota.
 */
export function areaAllowedForRole(role, pathname = '') {
  // Quiz ao vivo (SPEC-020): a tela do jogador é pública e serve a qualquer
  // papel; o login de quem veio do QR Code volta para ela.
  if (pathname === '/jogar' || pathname.startsWith('/jogar/')) return true
  const area = areaFromPath(pathname)
  if (role === 'coordenador') return area === 'coordenador'
  if (role === 'aluno') return area === 'aluno'
  if (role === 'diretor') return area === 'diretor'
  // Responsável (F4-02): só o portal. Os outros papéis não entram nele.
  if (role === 'responsavel') return area === 'responsavel'
  return area === 'professor'
}

/**
 * O conteúdo é desta sessão? A equipe Didax com o papel de professor (admin)
 * responde por todos os professores da escola, como no backend (Actor.Owns).
 */
export function ownsContent(user, ownerId) {
  if (!user?.id || !ownerId) return false
  return ownerId === user.id || (user.role === 'professor' && user.id.startsWith('didax:'))
}
