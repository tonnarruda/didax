import { test } from 'node:test'
import assert from 'node:assert/strict'

import { ApiError, buildQuery, createClient, ErrorCode, needsSchool } from './client.js'

const json = (status, body, headers = {}) =>
  new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json', ...headers } })

/** fetch falso: responde pela fila e guarda os pedidos. */
function fakeFetch(...responses) {
  const calls = []
  const impl = async (url, init) => {
    calls.push({ url, ...init, headers: Object.fromEntries(init.headers.entries()) })
    const r = responses.shift()
    if (typeof r === 'function') return r(url, init)
    if (r instanceof Error) throw r
    return r
  }
  return { impl, calls }
}

function client(fetchImpl, over = {}) {
  const state = { token: 'tok-1', school: 'sch-1', refreshes: 0, expired: 0 }
  const api = createClient({
    fetchImpl,
    getToken: () => state.token,
    getSchoolId: () => state.school,
    refresh: async () => {
      state.refreshes++
      state.token = 'tok-2'
      return true
    },
    onSessionExpired: () => state.expired++,
    ...over,
  })
  return { api, state }
}

test('cabeçalhos: token sempre, escola só em /schools/current e /ai', async () => {
  const f = fakeFetch(json(200, { a: 1 }), json(200, {}), json(200, {}), json(200, {}))
  const { api } = client(f.impl)
  assert.deepEqual(await api.get('/ai/wallet'), { a: 1 })
  await api.get('/schools/current/class-groups', { query: { status: 'ACTIVE', empty: '', no: null } })
  await api.get('/curriculum/grade-levels')
  await api.get('/schools/current', { headers: { 'X-School-Id': 'outra' } })
  assert.equal(f.calls[0].url, '/api/v1/ai/wallet')
  assert.equal(f.calls[0].headers.authorization, 'Bearer tok-1')
  assert.equal(f.calls[0].headers['x-school-id'], 'sch-1')
  assert.equal(f.calls[0].credentials, 'same-origin')
  assert.equal(f.calls[1].url, '/api/v1/schools/current/class-groups?status=ACTIVE')
  assert.equal(f.calls[2].headers['x-school-id'], undefined)
  assert.equal(f.calls[3].headers['x-school-id'], 'outra') // explícito vence a escola ativa
})

test('corpo JSON e 204', async () => {
  const f = fakeFetch(new Response(null, { status: 204 }), json(201, { id: 'x' }))
  const { api } = client(f.impl)
  assert.equal(await api.del('/ai/lesson-plans/1'), null)
  assert.deepEqual(await api.post('/ai/lesson-plans', { title: 'A' }), { id: 'x' })
  assert.equal(f.calls[1].headers['content-type'], 'application/json')
  assert.equal(f.calls[1].body, '{"title":"A"}')
  assert.equal(f.calls[1].method, 'POST')
})

test('401: um refresh e a chamada repetida com o token novo', async () => {
  const f = fakeFetch(json(401, { error: { code: 'UNAUTHENTICATED', message: 'x' } }), json(200, { ok: true }))
  const { api, state } = client(f.impl)
  assert.deepEqual(await api.get('/auth/me'), { ok: true })
  assert.equal(state.refreshes, 1)
  assert.equal(f.calls[1].headers.authorization, 'Bearer tok-2')
})

// SPEC-002 FR-14: refresh token reusado revoga tudo; chamadas simultâneas esperam o mesmo refresh.
test('três 401 simultâneos fazem um refresh só', async () => {
  let release
  const gate = new Promise((r) => (release = r))
  const unauthorized = () => json(401, { error: { code: 'UNAUTHENTICATED', message: 'x' } })
  const f = fakeFetch(unauthorized(), unauthorized(), unauthorized(), json(200, 1), json(200, 2), json(200, 3))
  const { api, state } = client(f.impl, {
    refresh: async () => {
      state.refreshes++
      await gate
      state.token = 'tok-2'
      return true
    },
  })
  const all = Promise.all([api.get('/ai/wallet'), api.get('/auth/me'), api.get('/ai/lesson-plans')])
  await new Promise((r) => setTimeout(r, 10))
  release()
  assert.deepEqual((await all).sort(), [1, 2, 3])
  assert.equal(state.refreshes, 1)
})

test('refresh recusado: avisa a sessão expirada e devolve o 401', async () => {
  const f = fakeFetch(json(401, { error: { code: 'UNAUTHENTICATED', message: 'sessão expirada' } }))
  const { api, state } = client(f.impl, { refresh: async () => false })
  await assert.rejects(api.get('/ai/wallet'), (e) => e instanceof ApiError && e.status === 401 && e.code === 'UNAUTHENTICATED')
  assert.equal(state.expired, 1)
})

test('refresh que lança conta como recusado', async () => {
  const f = fakeFetch(json(401, {}))
  const { api, state } = client(f.impl, {
    refresh: async () => {
      throw new Error('rede')
    },
  })
  await assert.rejects(api.get('/ai/wallet'))
  assert.equal(state.expired, 1)
})

test('401 de novo depois do refresh não entra em laço', async () => {
  const f = fakeFetch(json(401, {}), json(401, { error: { code: 'UNAUTHENTICATED', message: 'x' } }))
  const { api, state } = client(f.impl)
  await assert.rejects(api.get('/ai/wallet'), (e) => e.status === 401)
  assert.equal(state.refreshes, 1)
  assert.equal(f.calls.length, 2)
})

test('rotas da própria sessão não disparam refresh', async () => {
  for (const path of ['/auth/login', '/auth/refresh', '/auth/logout', '/auth/invites/abc/accept']) {
    const f = fakeFetch(json(401, { error: { code: 'UNAUTHENTICATED', message: 'Login ou senha incorretos.' } }))
    const { api, state } = client(f.impl)
    await assert.rejects(api.post(path, {}), (e) => e.message === 'Login ou senha incorretos.')
    assert.equal(state.refreshes, 0, path)
  }
})

test('envelope de erro, details e Retry-After', async () => {
  const f = fakeFetch(
    json(422, { error: { code: 'UNPROCESSABLE', message: 'dados inválidos', details: [{ field: 'name', reason: 'required' }] } }),
    json(429, { error: { code: 'RATE_LIMITED', message: 'Muitas ações' } }, { 'Retry-After': '40' }),
    new Response('<html>proxy</html>', { status: 502 }),
  )
  const { api } = client(f.impl)
  await assert.rejects(api.post('/x', {}), (e) => e.status === 422 && e.details[0].field === 'name')
  await assert.rejects(api.post('/x', {}), (e) => e.code === 'RATE_LIMITED' && e.retryAfter === 40)
  await assert.rejects(api.get('/x'), (e) => e.status === 502 && e.code === ErrorCode.INTERNAL && e.message.length > 0)
})

test('sem rede e cancelado viram ApiError próprios', async () => {
  const abort = Object.assign(new Error('aborted'), { name: 'AbortError' })
  const f = fakeFetch(new TypeError('Failed to fetch'), abort)
  const { api } = client(f.impl)
  await assert.rejects(api.get('/x'), (e) => e.code === ErrorCode.NETWORK && e.status === 0)
  await assert.rejects(api.get('/x'), (e) => e.code === ErrorCode.ABORTED)
})

test('FormData vai sem Content-Type (o navegador põe o boundary)', async () => {
  const f = fakeFetch(json(201, {}))
  const { api } = client(f.impl)
  const fd = new FormData()
  fd.append('payload', '{}')
  await api.post('/ai/lesson-plans/generate', fd)
  assert.equal(f.calls[0].headers['content-type'], undefined)
  assert.equal(f.calls[0].body, fd)
})

test('needsSchool e buildQuery', () => {
  assert.ok(needsSchool('/schools/current'))
  assert.ok(needsSchool('/schools/current/members'))
  assert.ok(needsSchool('/ai'))
  assert.ok(needsSchool('/ai/wallet'))
  assert.ok(!needsSchool('/aide'))
  assert.ok(!needsSchool('/backoffice/schools/x/ai-wallet'))
  assert.ok(!needsSchool('/schools/currently'))
  assert.equal(buildQuery({ codes: ['A', 'B'], q: 'fração', limit: 0 }), '?codes=A&codes=B&q=fra%C3%A7%C3%A3o&limit=0')
  assert.equal(buildQuery({}), '')
})
