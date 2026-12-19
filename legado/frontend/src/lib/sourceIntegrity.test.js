import assert from 'node:assert/strict'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { test } from 'node:test'

// Um marcador de conflito esquecido num CSS não quebra build nem teste: o
// navegador descarta as regras seguintes e a tela perde o estilo em silêncio
// (aconteceu com a página Módulos do backoffice, SPEC-022).

const SRC = new URL('..', import.meta.url).pathname

function files(dir) {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) return files(path)
    return /\.(css|js|jsx)$/.test(name) ? [path] : []
  })
}

test('nenhum arquivo do front tem marcador de conflito de merge', () => {
  const found = files(SRC).filter((f) => /^(<<<<<<< |=======$|>>>>>>> )/m.test(readFileSync(f, 'utf8')))
  assert.deepEqual(found, [])
})

test('todo CSS do front fecha as chaves que abre', () => {
  const broken = files(SRC)
    .filter((f) => f.endsWith('.css'))
    .filter((f) => {
      const css = readFileSync(f, 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
      let depth = 0
      for (const c of css) {
        if (c === '{') depth++
        if (c === '}' && --depth < 0) return true
      }
      return depth !== 0
    })
  assert.deepEqual(broken, [])
})
