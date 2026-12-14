/**
 * Onde o Didax está rodando: no navegador ou no app do professor (Capacitor,
 * Android e iOS). O app carrega as telas de outra origem (capacitor://localhost
 * ou https://localhost) e fala com a API direto, sem o cookie de refresh.
 */
import { Capacitor } from '@capacitor/core'

/** true dentro do app nativo. */
export function isNativeApp() {
  return Capacitor.isNativePlatform()
}

/** 'ios', 'android' ou 'web'. */
export function nativePlatform() {
  return Capacitor.getPlatform()
}

/** Build do app (vite --mode app): só as telas do professor. */
export const APP_TARGET = import.meta.env?.VITE_TARGET === 'app'

/** Cabeçalho que identifica o app para a API (httpapi.AppClientHeader). */
export const APP_CLIENT_HEADER = 'X-Didax-Client'
