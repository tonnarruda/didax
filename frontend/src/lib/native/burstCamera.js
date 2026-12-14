/**
 * Câmera em rajada do app do professor (correção por foto): a pré-visualização
 * fica atrás da página (toBack) e cada toque no obturador vira uma folha, sem
 * sair da câmera. As fotos saem como File, para o mesmo envio do site
 * (scans.uploadFile). No navegador não é usada.
 */
import { CameraPreview } from '@capacitor-community/camera-preview'

// Largura bastante para o QR e as bolhas; menor que a foto cheia para o
// envio não demorar no 4G (a mesma régua de lib/native/camera.js).
const PHOTO = { quality: 85, width: 2000 }

let seq = 0

function base64ToFile(b64) {
  const bin = atob(b64)
  const bytes = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i += 1) bytes[i] = bin.charCodeAt(i)
  seq += 1
  return new File([bytes], `folha-${Date.now()}-${seq}.jpg`, { type: 'image/jpeg' })
}

/** Abre a câmera traseira atrás da página. Pede a permissão na primeira vez. */
export async function startBurst() {
  await CameraPreview.start({
    position: 'rear',
    toBack: true,
    disableAudio: true,
    enableZoom: true,
    enableHighResolution: true,
    lockAndroidOrientation: false,
    width: window.screen.width,
    height: window.screen.height,
  })
}

/** Fotografa uma folha. */
export async function captureSheet() {
  const { value } = await CameraPreview.capture(PHOTO)
  return base64ToFile(value)
}

/** Liga ou desliga a lanterna (sala escura). false se o aparelho não tiver. */
export async function setTorch(on) {
  try {
    const { result } = await CameraPreview.getSupportedFlashModes()
    if (!result?.includes('torch')) return false
    await CameraPreview.setFlashMode({ flashMode: on ? 'torch' : 'off' })
    return true
  } catch {
    return false
  }
}

/** Fecha a câmera. Seguro chamar mais de uma vez. */
export async function stopBurst() {
  try {
    await CameraPreview.stop()
  } catch {
    // Já estava fechada.
  }
}
