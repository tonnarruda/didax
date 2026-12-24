import assert from 'node:assert/strict'
import { test } from 'node:test'

import { rightSchoolAddress, schoolSlugFromHost } from './schoolAddress.js'

const AZUL = 'https://colegio-azul.didaxedu.app'

test('o slug é o subdomínio de didaxedu.app', () => {
  assert.equal(schoolSlugFromHost('colegio-azul.didaxedu.app'), 'colegio-azul')
  assert.equal(schoolSlugFromHost('A.DidaxEdu.app'), 'a')
  for (const h of ['didaxedu.app', 'www.didaxedu.app', 'app.didaxedu.app', 'api.didaxedu.app', 'admin.didaxedu.app', 'backoffice.didaxedu.app',
    'a.b.didaxedu.app', '-a.didaxedu.app', 'azul.didaxedu.app.evil.com', 'azul.outrodidaxedu.app', '127.0.0.1', 'localhost', '']) {
    assert.equal(schoolSlugFromHost(h), '', h)
  }
})

test('o endereço antigo segue valendo na transição', () => {
  assert.equal(schoolSlugFromHost('colegio-azul-didax.app-edu.workers.dev'), 'colegio-azul')
  assert.equal(schoolSlugFromHost('A-didax.localhost'), 'a')
  for (const h of ['didax-app.app-edu.workers.dev', 'didax.app-edu.workers.dev', 'backoffice-didax.app-edu.workers.dev', '-didax.x.dev']) {
    assert.equal(schoolSlugFromHost(h), '', h)
  }
  assert.equal(rightSchoolAddress('colegio-azul-didax.app-edu.workers.dev', AZUL), '', 'mesma escola não sai do lugar')
  assert.equal(rightSchoolAddress('verde-didax.app-edu.workers.dev', AZUL), `${AZUL}/login?outra-escola=1`)
})

test('quem entra pelo endereço de outra escola vai para o da sua', () => {
  assert.equal(rightSchoolAddress('verde.didaxedu.app', AZUL), `${AZUL}/login?outra-escola=1`)
  assert.equal(rightSchoolAddress('colegio-azul.didaxedu.app', AZUL), '')
  assert.equal(rightSchoolAddress('app.didaxedu.app', AZUL), '', 'o endereço geral serve a todas')
  assert.equal(rightSchoolAddress('verde.didaxedu.app', undefined), '')
  assert.equal(rightSchoolAddress('verde.didaxedu.app', 'lixo'), '')
})
