/**
 * Prepara a foto de perfil no navegador: corta o centro em quadrado e reduz
 * para 256×256 em JPEG. Uma foto de celular (5 MB) vira ~30 KB antes do envio,
 * e o EXIF (inclusive GPS) fica para trás porque o canvas não o copia.
 */

export const AVATAR_SIZE = 256
const ACCEPTED = ['image/jpeg', 'image/png', 'image/webp']
const MAX_INPUT_BYTES = 15 * 1024 * 1024

export class AvatarImageError extends Error {}

/** Valida o arquivo escolhido antes de decodificar. Devolve a mensagem de erro ou ''. */
export function avatarFileProblem(file) {
  if (!file) return 'Nenhum arquivo escolhido.'
  if (!ACCEPTED.includes(file.type)) return 'Use uma imagem JPG, PNG ou WebP.'
  if (file.size > MAX_INPUT_BYTES) return 'A imagem passa de 15 MB.'
  return ''
}

/** Retângulo central quadrado da imagem (corte "cover"). */
export function centerSquare(width, height) {
  const side = Math.min(width, height)
  return { sx: Math.round((width - side) / 2), sy: Math.round((height - side) / 2), side }
}

export async function resizeAvatar(file) {
  const problem = avatarFileProblem(file)
  if (problem) throw new AvatarImageError(problem)

  let bitmap
  try {
    bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
  } catch {
    throw new AvatarImageError('Não foi possível abrir essa imagem.')
  }
  try {
    const { sx, sy, side } = centerSquare(bitmap.width, bitmap.height)
    const canvas = document.createElement('canvas')
    canvas.width = AVATAR_SIZE
    canvas.height = AVATAR_SIZE
    const ctx = canvas.getContext('2d')
    // Fundo branco: PNG transparente não vira quadrado preto no JPEG.
    ctx.fillStyle = '#fff'
    ctx.fillRect(0, 0, AVATAR_SIZE, AVATAR_SIZE)
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(bitmap, sx, sy, side, side, 0, 0, AVATAR_SIZE, AVATAR_SIZE)
    const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.85))
    if (!blob) throw new AvatarImageError('Não foi possível preparar a imagem.')
    return blob
  } finally {
    bitmap.close?.()
  }
}
