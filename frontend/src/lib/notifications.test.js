import assert from 'node:assert/strict'
import test from 'node:test'

import { isExternalLink, notificationTarget, notificationWhen } from './notifications.js'

test('o aviso leva ao link gravado; os antigos, às regras de antes', () => {
  assert.equal(notificationTarget({ id: 'class-below:cls_1:2026-4', link: '/relatorios?relatorio=turma&turma=cls_1' }), '/relatorios?relatorio=turma&turma=cls_1')
  assert.equal(notificationTarget({ id: 'event-ev_1' }), '/calendario')
  assert.equal(notificationTarget({ id: 'pending-corrections-1' }), '/correcoes')
  assert.equal(notificationTarget({ id: 'literacy-pack-low-1000' }), '/configuracoes?aba=letramento')
  assert.equal(notificationTarget({ id: 'literacy-pack-empty-nenhum' }), '/configuracoes?aba=letramento')
  assert.equal(notificationTarget({ id: 'outro-aviso' }), '')
})

test('link externo (WhatsApp do aviso de atraso) abre fora do app; o resto navega dentro', () => {
  const n = { id: 'billing-overdue-ctr_1:2026-02', link: 'https://wa.me/5511999990000' }
  assert.equal(notificationTarget(n), 'https://wa.me/5511999990000')
  assert.equal(isExternalLink(notificationTarget(n)), true)
  assert.equal(isExternalLink('/correcoes'), false)
  assert.equal(isExternalLink('http://wa.me/1'), false)
  assert.equal(isExternalLink('javascript:alert(1)'), false)
  assert.equal(isExternalLink(''), false)
})

test('a data do aviso', () => {
  const now = new Date(2026, 11, 5, 18, 0)
  assert.equal(notificationWhen(new Date(2026, 11, 5, 14, 30).toISOString(), now), 'hoje, 14:30')
  assert.equal(notificationWhen(new Date(2026, 11, 4, 9, 5).toISOString(), now), 'ontem, 09:05')
  assert.equal(notificationWhen(new Date(2026, 11, 3, 16, 0).toISOString(), now), '03/12, 16:00')
  assert.equal(notificationWhen('', now), '')
})
