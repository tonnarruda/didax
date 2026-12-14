/**
 * Câmera do app do professor (Capacitor): foto da folha de resposta pela
 * câmera ou pela galeria, devolvida como File para o mesmo envio do site
 * (scans.uploadFile). No navegador não é usada: lá vale o <input type="file">.
 */
import { Camera, CameraResultType, CameraSource } from '@capacitor/camera'

// Largura bastante para o QR e as bolhas; menor que a foto cheia para o
// envio não demorar no 4G.
const PHOTO = { quality: 85, width: 2000, correctOrientation: true }

let seq = 0

async function toFile(webPath, format = 'jpeg') {
  const blob = await (await fetch(webPath)).blob()
  seq += 1
  const ext = format === 'png' ? 'png' : 'jpg'
  return new File([blob], `folha-${Date.now()}-${seq}.${ext}`, { type: blob.type || `image/${format}` })
}

/** O professor fechou a câmera ou a galeria sem escolher: não é erro. */
export function isCancel(err) {
  return /cancel/i.test(err?.message ?? '')
}

/** Uma foto pela câmera. null se o professor cancelou. */
export async function takeSheetPhoto() {
  try {
    const photo = await Camera.getPhoto({ ...PHOTO, source: CameraSource.Camera, resultType: CameraResultType.Uri, saveToGallery: false })
    return await toFile(photo.webPath, photo.format)
  } catch (err) {
    if (isCancel(err)) return null
    throw err
  }
}

/** Várias fotos da galeria. Lista vazia se o professor cancelou. */
export async function pickSheetPhotos() {
  try {
    const { photos } = await Camera.pickImages({ ...PHOTO, limit: 0 })
    return Promise.all(photos.map((p) => toFile(p.webPath, p.format)))
  } catch (err) {
    if (isCancel(err)) return []
    throw err
  }
}
