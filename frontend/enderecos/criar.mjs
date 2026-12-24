// Cria o endereço de uma ou mais escolas na Cloudflare.
//
//   node enderecos/criar.mjs sch_colegio-azul [sch_outra…]   (em frontend/)
//
// Escola com slug próprio: passe o slug (escola-demo) no lugar do ID.
//
// O workers.dev não aceita "qualquer coisa-didax" de uma vez: cada endereço é
// um Worker, que repassa para o didax-app. Rodar de novo não estraga nada.
import { execFileSync } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))

/** Mesma regra de backend/internal/domain/school/slug.go. */
export const slugOf = (id) => id.replace(/^sch_/, '').replaceAll('_', '-').replace(/^-+|-+$/g, '')

export const configFor = (slug) => ({
  name: `${slug}-didax`,
  main: join(here, 'worker.mjs'),
  compatibility_date: '2026-12-01',
  workers_dev: true,
  preview_urls: false,
  services: [{ binding: 'APP', service: 'didax-app' }],
})

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const ids = process.argv.slice(2)
  const bad = ids.filter((id) => !/^(sch_)?[a-z0-9_-]{1,44}$/.test(id) || !slugOf(id) || slugOf(id) === 'backoffice')
  if (!ids.length || bad.length) {
    console.error(bad.length ? `ID de escola inválido: ${bad.join(', ')}` : 'Uso: node enderecos/criar.mjs sch_colegio-azul')
    process.exit(1)
  }
  const dir = mkdtempSync(join(tmpdir(), 'didax-endereco-'))
  try {
    for (const id of ids) {
      const file = join(dir, `${slugOf(id)}.json`)
      writeFileSync(file, JSON.stringify(configFor(slugOf(id))))
      execFileSync('npx', ['-y', 'wrangler@4', 'deploy', '--config', file], { stdio: 'inherit' })
    }
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
}
