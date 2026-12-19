import { ApiError, ErrorCode, apiURL, authFetch } from './client.js'

async function fail(response) {
  let envelope = null
  try {
    envelope = (await response.json())?.error ?? null
  } catch {
    envelope = null
  }
  return new ApiError({
    code: envelope?.code ?? ErrorCode.internal,
    message: envelope?.message ?? `HTTP ${response.status}`,
    retryable: response.status >= 500,
    details: envelope?.details ?? [],
    status: response.status,
  })
}

/** Foto do próprio usuário como Blob, ou null quando não há foto. */
export async function getAvatar(signal) {
  const response = await authFetch(apiURL('/me/avatar'), { signal })
  if (response.status === 404) return null
  if (!response.ok) throw await fail(response)
  return response.blob()
}

/** Troca a foto. `blob` já vem redimensionado (ver lib/avatarImage.js). */
export async function putAvatar(blob) {
  const response = await authFetch(apiURL('/me/avatar'), {
    method: 'PUT',
    headers: { 'Content-Type': blob.type || 'image/jpeg' },
    body: blob,
  })
  if (!response.ok) throw await fail(response)
}

export async function deleteAvatar() {
  const response = await authFetch(apiURL('/me/avatar'), { method: 'DELETE' })
  if (!response.ok) throw await fail(response)
}
