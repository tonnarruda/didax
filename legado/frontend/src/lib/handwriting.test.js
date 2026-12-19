import assert from 'node:assert/strict'
import { test } from 'node:test'

import { MAX_IMAGE_BYTES, addFiles, filesLabel, removeFile } from './handwriting.js'

const img = (name, size = 1000) => ({ name, size, type: 'image/jpeg' })
const pdf = (name = 'r.pdf', size = 1000) => ({ name, size, type: 'application/pdf' })

test('addFiles aceita até 4 fotos', () => {
  const r = addFiles([img('a'), img('b'), img('c')], [img('d'), img('e')])
  assert.deepEqual(r.files.map((f) => f.name), ['a', 'b', 'c', 'd'])
  assert.equal(r.error, 'No máximo 4 páginas.')
})

test('addFiles: PDF vai sozinho', () => {
  assert.deepEqual(addFiles([], [pdf()]), { files: [pdf()], error: '' })
  assert.match(addFiles([img('a')], [pdf()]).error, /sozinho/)
  assert.match(addFiles([pdf()], [img('a')]).error, /remova o PDF/)
  assert.match(addFiles([], [pdf(), img('a')]).error, /sozinho/)
})

test('addFiles: tipo e tamanho', () => {
  assert.match(addFiles([], [{ name: 'x.heic', size: 10, type: 'image/heic' }]).error, /não aceito/)
  assert.match(addFiles([], [img('grande', MAX_IMAGE_BYTES + 1)]).error, /15 MB/)
  assert.match(addFiles([], [pdf('g.pdf', 21 * 1024 * 1024)]).error, /20 MB/)
  assert.equal(addFiles([], [{ name: 'foto.PNG', size: 10, type: '' }]).files.length, 1)
})

test('removeFile e filesLabel', () => {
  assert.deepEqual(removeFile([img('a'), img('b')], 0).map((f) => f.name), ['b'])
  assert.equal(filesLabel([img('a')]), '1 página')
  assert.equal(filesLabel([img('a'), img('b')]), '2 páginas')
  assert.equal(filesLabel([pdf()]), 'PDF')
})
