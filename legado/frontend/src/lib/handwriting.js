// Envio da redação no papel (SPEC-023 MS-01..04): mesmas regras do servidor,
// para o aluno saber antes de enviar. O servidor continua sendo quem decide.

export const MAX_PAGES = 4
export const MAX_IMAGE_BYTES = 15 * 1024 * 1024
export const MAX_PDF_BYTES = 20 * 1024 * 1024
const IMAGE_TYPES = ['image/jpeg', 'image/png']
const PDF = 'application/pdf'

const isPdf = (f) => f.type === PDF || /\.pdf$/i.test(f.name || '')
const isImage = (f) => IMAGE_TYPES.includes(f.type) || /\.(jpe?g|png)$/i.test(f.name || '')

/**
 * Junta os arquivos escolhidos aos que já estão na lista. Regras: até 4 fotos
 * (JPEG ou PNG, 15 MB cada) ou um PDF sozinho (20 MB). Devolve a lista nova e,
 * se algo ficou de fora, o motivo em português.
 */
export function addFiles(current = [], incoming = []) {
  let files = [...current]
  let error = ''
  for (const f of incoming) {
    if (isPdf(f)) {
      if (files.length > 0 || incoming.length > 1) {
        error = 'O PDF vai sozinho: envie um PDF ou até 4 fotos, sem misturar.'
        continue
      }
      if (f.size > MAX_PDF_BYTES) {
        error = 'Esse PDF passa de 20 MB. Tente exportar com menos qualidade.'
        continue
      }
      files = [f]
      continue
    }
    if (!isImage(f)) {
      error = 'Arquivo não aceito: use foto JPEG ou PNG, ou um PDF.'
      continue
    }
    if (files.some(isPdf)) {
      error = 'O PDF vai sozinho: remova o PDF para enviar fotos.'
      continue
    }
    if (f.size > MAX_IMAGE_BYTES) {
      error = `A foto “${f.name}” passa de 15 MB.`
      continue
    }
    if (files.length >= MAX_PAGES) {
      error = 'No máximo 4 páginas.'
      continue
    }
    files.push(f)
  }
  return { files, error }
}

export function removeFile(files = [], index) {
  return files.filter((_, i) => i !== index)
}

/** "1 página", "3 páginas" ou "PDF" para o botão de envio. */
export function filesLabel(files = []) {
  if (files.length === 1 && isPdf(files[0])) return 'PDF'
  return files.length === 1 ? '1 página' : `${files.length} páginas`
}

export { isPdf }
