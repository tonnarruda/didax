import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

import { contrast, luminance, parseColorTokens } from './contrast.js'

const tokens = parseColorTokens(readFileSync(new URL('../styles/tokens.css', import.meta.url), 'utf8'))

test('contraste conhecido', () => {
  assert.equal(Math.round(contrast('#000000', '#ffffff')), 21)
  assert.equal(contrast('#5138cd', '#5138cd'), 1)
  assert.equal(luminance('#FFFFFF'), 1)
  assert.throws(() => luminance('#fff'))
})

test('tokens resolvem var() até o hex', () => {
  assert.equal(tokens['warning-bg'], tokens['tile-amber-bg'])
  assert.equal(tokens['danger-fg'], '#b01818')
  assert.equal(tokens['focus-ring'], tokens['didax-primary'])
  assert.throws(() => parseColorTokens('--a: var(--b); --b: var(--a);'))
})

// NF-15: todo par texto/fundo usado pelos componentes passa no AA (4,5:1).
const textPairs = [
  ['text', 'surface'],
  ['text', 'surface-page'],
  ['text-strong', 'surface'],
  ['text-muted', 'surface'],
  ['text-muted', 'surface-page'],
  ['didax-link', 'surface'],
  ['surface', 'didax-primary'], // texto do botão primário
  ['surface', 'didax-primary-hover'],
  ['didax-primary', 'didax-active-bg'], // item ativo e aviso informativo
  ['success-fg', 'success-bg'],
  ['warning-fg', 'warning-bg'],
  ['danger-fg', 'danger-bg'],
  ['danger-fg', 'surface'], // erro de campo
  ['surface', 'danger-fg'], // botão de perigo
  ['text', 'tile-violet-bg'],
  ['text-muted', 'surface-tuco'], // bloco "seu login" do convite
  ['text-strong', 'surface-tuco'],
]

for (const [fg, bg] of textPairs) {
  test(`AA: --${fg} sobre --${bg}`, () => {
    assert.ok(tokens[fg] && tokens[bg], 'token ausente')
    const c = contrast(tokens[fg], tokens[bg])
    assert.ok(c >= 4.5, `${c.toFixed(2)}:1`)
  })
}

// 3:1 para bordas de campo e anel de foco (WCAG 1.4.11).
for (const [fg, bg] of [['focus-ring', 'surface'], ['text-muted', 'surface']]) {
  test(`não texto ≥ 3:1: --${fg} sobre --${bg}`, () => {
    assert.ok(contrast(tokens[fg], tokens[bg]) >= 3)
  })
}

// Registro do motivo dos tokens novos: os da main não servem para texto de aviso.
test('as cores de aviso da main não passam no AA como texto', () => {
  assert.ok(contrast(tokens.positive, tokens.surface) < 3)
  assert.ok(contrast(tokens['tile-amber-fg'], tokens.surface) < 3)
})
