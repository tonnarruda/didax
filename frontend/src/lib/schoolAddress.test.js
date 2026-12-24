import assert from 'node:assert/strict'
import { test } from 'node:test'

import { rightSchoolAddress, schoolSlugFromHost } from './schoolAddress.js'

const AZUL = 'https://colegio-azul-didax.app-edu.workers.dev'

test('o slug vem do começo do host', () => {
  assert.equal(schoolSlugFromHost('colegio-azul-didax.app-edu.workers.dev'), 'colegio-azul')
  assert.equal(schoolSlugFromHost('A-didax.localhost'), 'a')
  for (const h of ['didax-app.app-edu.workers.dev', 'didax.app-edu.workers.dev', '127.0.0.1', 'localhost', '-didax.x.dev', '']) {
    assert.equal(schoolSlugFromHost(h), '', h)
  }
})

test('quem entra pelo endereço de outra escola vai para o da sua', () => {
  assert.equal(rightSchoolAddress('verde-didax.app-edu.workers.dev', AZUL), `${AZUL}/login?outra-escola=1`)
  assert.equal(rightSchoolAddress('colegio-azul-didax.app-edu.workers.dev', AZUL), '')
  assert.equal(rightSchoolAddress('didax-app.app-edu.workers.dev', AZUL), '', 'o endereço geral serve a todas')
  assert.equal(rightSchoolAddress('verde-didax.app-edu.workers.dev', undefined), '')
  assert.equal(rightSchoolAddress('verde-didax.app-edu.workers.dev', 'lixo'), '')
})
