import { StatusBar, Style } from '@capacitor/status-bar'

import { isNativeApp, nativePlatform } from './platform.js'

/** Cor de um token do Didax (tokens.css), para o que é nativo e não lê CSS. */
function token(name) {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim()
}

/**
 * Barra de status do aparelho no tom da tela: roxa com ícones claros no
 * Início (topo roxo), branca com ícones escuros nas outras. No navegador não
 * faz nada. No Android 15+ o app desenha por baixo da barra (edge-to-edge) e
 * a cor de fundo é ignorada; o estilo dos ícones vale sempre.
 */
export async function paintStatusBar({ dark }) {
  if (!isNativeApp()) return
  try {
    await StatusBar.setStyle({ style: dark ? Style.Dark : Style.Light })
    if (nativePlatform() === 'android') {
      await StatusBar.setBackgroundColor({ color: token(dark ? '--didax-primary' : '--surface') })
    }
  } catch {
    // Plugin ausente num build antigo: a barra fica como o sistema quiser.
  }
}
