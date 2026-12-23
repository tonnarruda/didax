import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'
import { resetModuleCatalog } from '@/hooks/useModuleCatalog'

// O react-router cria Request com o AbortSignal do jsdom, que o Request do
// Node (undici) recusa. Nos testes o sinal não importa: é descartado.
const NodeRequest = globalThis.Request
class TestRequest extends NodeRequest {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    const { signal: _signal, ...rest } = init ?? {}
    void _signal
    super(input, rest)
  }
}
globalThis.Request = TestRequest as typeof Request

afterEach(() => {
  cleanup()
  sessionStorage.clear()
  vi.unstubAllGlobals()
  resetModuleCatalog()
})
