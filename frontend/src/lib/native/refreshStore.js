/**
 * Refresh token do app nativo. No navegador ele fica no cookie HttpOnly e
 * nunca passa por aqui. No app, a API devolve o token no corpo e ele vai para
 * o armazenamento seguro do aparelho (Keychain no iOS, Keystore no Android).
 */
import { SecureStoragePlugin } from 'capacitor-secure-storage-plugin'

import { isNativeApp } from './platform.js'

const KEY = 'didax.refresh'

/** Refresh guardado, ou null. */
export async function loadRefresh() {
  if (!isNativeApp()) return null
  try {
    const { value } = await SecureStoragePlugin.get({ key: KEY })
    return value || null
  } catch {
    // Chave ausente: o plugin rejeita em vez de devolver vazio.
    return null
  }
}

/** Guarda o refresh novo (cada refresh gira o token). */
export async function saveRefresh(token) {
  if (!isNativeApp() || !token) return
  await SecureStoragePlugin.set({ key: KEY, value: token })
}

/** Apaga o refresh (logout ou sessão recusada). */
export async function clearRefresh() {
  if (!isNativeApp()) return
  try {
    await SecureStoragePlugin.remove({ key: KEY })
  } catch {
    // Já não havia token.
  }
}
