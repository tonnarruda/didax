import test from 'node:test'
import assert from 'node:assert/strict'

import { forbiddenMessage, serverReason } from './errorText.js'

test('o 403 mostra o motivo do servidor como frase', () => {
  assert.equal(forbiddenMessage('só a coordenação reabre um período fechado'), 'Só a coordenação reabre um período fechado.')
  assert.equal(forbiddenMessage('Indicadores indisponíveis.'), 'Indicadores indisponíveis.')
})

test('sem motivo útil, a mensagem genérica', () => {
  assert.equal(forbiddenMessage(''), 'Você não tem permissão para isso.')
  assert.equal(forbiddenMessage('negado'), 'Você não tem permissão para isso.')
  assert.equal(serverReason(undefined), '')
})
