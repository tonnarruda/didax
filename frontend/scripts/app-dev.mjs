#!/usr/bin/env node
/**
 * Testa o app do professor num aparelho ou emulador sem loja e sem prod.
 *
 *   npm run app:dev -- android        (ou ios)
 *   npm run app:dev -- android --target <id>   (aparelho certo; ver `npx cap run android --list`)
 *   npm run app:dev -- android --wifi          (pela rede em vez do cabo)
 *
 * O app carrega as telas do Vite deste Mac (recarrega a cada mudança) e as
 * chamadas /v1 passam pelo proxy do Vite até a API local (VITE_API_TARGET,
 * padrão http://localhost:8080): mesma origem, sem CORS e sem tocar em prod.
 * No Android o caminho é o cabo USB (`adb reverse`): o localhost do aparelho
 * vira o deste Mac, sem depender de Wi-Fi. No iOS, ou com --wifi, o aparelho
 * e o Mac precisam estar na mesma rede.
 *
 * Enquanto roda, o capacitor.config.json ganha server.url e cleartext (o
 * Android bloqueia HTTP sem isso), e o `cap sync` mexe em arquivos nativos
 * versionados (AndroidManifest.xml, network_security_config.xml, Info.plist).
 * Ao sair (Ctrl+C), mesmo com erro, tudo volta ao original: o app da loja
 * nunca leva HTTP liberado. Se o script cair, a próxima execução restaura.
 * Antes de um build de verdade, `npm run app:sync` tira o endereço de dev da
 * cópia que fica nos projetos nativos (fora do git).
 */
import { spawn, spawnSync } from 'node:child_process'
import { existsSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { networkInterfaces } from 'node:os'
import { fileURLToPath } from 'node:url'

const ROOT = fileURLToPath(new URL('..', import.meta.url))
const CONFIG = `${ROOT}capacitor.config.json`
const BACKUP = `${ROOT}.capacitor.config.json.dev-backup`
/** Arquivos versionados que o `cap sync` com cleartext altera ou cria. */
const TOUCHED = [
  CONFIG,
  `${ROOT}android/app/src/main/AndroidManifest.xml`,
  `${ROOT}android/app/src/main/res/xml/network_security_config.xml`,
  `${ROOT}ios/App/App/Info.plist`,
]
const PORT = Number(process.env.APP_DEV_PORT ?? 5174)
const API = process.env.VITE_API_TARGET ?? 'http://localhost:8080'

const [platform, ...args] = process.argv.slice(2)
if (platform !== 'android' && platform !== 'ios') {
  console.error('Uso: npm run app:dev -- android|ios [--target <id>] [--wifi]')
  process.exit(2)
}
const usb = platform === 'android' && !args.includes('--wifi')
const extra = args.filter((a) => a !== '--wifi')
const targetAt = extra.indexOf('--target')
const target = targetAt >= 0 ? extra[targetAt + 1] : null

const ADB = process.env.ANDROID_HOME ? `${process.env.ANDROID_HOME}/platform-tools/adb` : 'adb'
/** Roda o adb no aparelho escolhido (ou no único conectado). */
function adb(...cmd) {
  return spawnSync(ADB, [...(target ? ['-s', target] : []), ...cmd], { encoding: 'utf8' })
}

/** IPv4 da rede local: é por ele que o aparelho chega ao Vite deste Mac. */
function lanIP() {
  for (const list of Object.values(networkInterfaces())) {
    for (const a of list ?? []) {
      if (a.family === 'IPv4' && !a.internal && !a.address.startsWith('169.254.')) return a.address
    }
  }
  return null
}

/** Guarda o estado dos arquivos (conteúdo, ou null se não existia). */
function snapshot() {
  const files = Object.fromEntries(TOUCHED.map((f) => [f, existsSync(f) ? readFileSync(f, 'utf8') : null]))
  writeFileSync(BACKUP, JSON.stringify(files))
}

/** Devolve os arquivos ao estado do snapshot e apaga o backup. */
function restoreFiles() {
  if (!existsSync(BACKUP)) return false
  const files = JSON.parse(readFileSync(BACKUP, 'utf8'))
  for (const [file, content] of Object.entries(files)) {
    if (content === null) rmSync(file, { force: true })
    else writeFileSync(file, content)
  }
  rmSync(BACKUP)
  return true
}

// Sessão anterior caiu sem restaurar: volta tudo ao original primeiro.
if (restoreFiles()) console.log('Arquivos do app restaurados de uma sessão anterior.')

const ip = usb ? 'localhost' : lanIP()
if (!ip) {
  console.error('Sem rede local: conecte o Mac ao mesmo Wi-Fi do aparelho.')
  process.exit(1)
}

try {
  const res = await fetch(`${API}/v1/healthz`)
  if (!res.ok) throw new Error(String(res.status))
} catch {
  console.warn(`Aviso: a API local não respondeu em ${API}. Suba com \`make run\` em backend/ (ou ajuste VITE_API_TARGET).`)
}

const npx = process.platform === 'win32' ? 'npx.cmd' : 'npx'

// `cap run` copia o webDir: na primeira vez ele ainda não existe.
if (!existsSync(`${ROOT}dist-app/index.html`)) {
  const built = spawnSync('npm', ['run', 'build:app'], { cwd: ROOT, stdio: 'inherit' })
  if (built.status !== 0) process.exit(built.status ?? 1)
}

const vite = spawn(npx, ['vite', '--mode', 'app', '--port', String(PORT), '--strictPort'], {
  cwd: ROOT,
  stdio: 'inherit',
  env: {
    ...process.env,
    // Vazio: as chamadas vão para /v1 do próprio Vite, que repassa à API local.
    VITE_API_URL: '',
    VITE_API_TARGET: API,
    VITE_DEV_HOST: '0.0.0.0',
    VITE_ALLOWED_HOSTS: `${ip},localhost,127.0.0.1`,
  },
})

function restore() {
  restoreFiles()
}
function unreverse() {
  if (usb) adb('reverse', '--remove', `tcp:${PORT}`)
}
function quit(code = 0) {
  restore()
  unreverse()
  vite.kill('SIGTERM')
  console.log('\nFim do teste. Antes de um build de verdade: npm run app:sync')
  process.exit(code)
}
process.on('SIGINT', () => quit(0))
process.on('SIGTERM', () => quit(0))
vite.on('exit', (code) => quit(code ?? 0))

const url = `http://${ip}:${PORT}`
for (let i = 0; i < 60; i++) {
  try {
    await fetch(`http://127.0.0.1:${PORT}/`)
    break
  } catch {
    await new Promise((r) => setTimeout(r, 500))
  }
}

if (usb) {
  // O localhost do aparelho passa a ser o deste Mac, pelo cabo.
  const rev = adb('reverse', `tcp:${PORT}`, `tcp:${PORT}`)
  if (rev.status !== 0) {
    console.error(`adb reverse falhou: ${(rev.stderr || rev.stdout).trim()}`)
    console.error('Confira `adb devices` (com vários aparelhos, use --target) ou rode com --wifi.')
    quit(1)
  }
}

snapshot()
const config = JSON.parse(readFileSync(CONFIG, 'utf8'))
config.server = { ...(config.server ?? {}), url, cleartext: true }
writeFileSync(CONFIG, `${JSON.stringify(config, null, 2)}\n`)

console.log(`\nApp carregando ${url} (API: ${API}). Ctrl+C encerra.\n`)
const run = spawnSync(npx, ['cap', 'run', platform, ...extra], { cwd: ROOT, stdio: 'inherit' })
// O app instalado já foi gerado com o endereço de dev: os arquivos do repositório voltam ao original.
restore()
if (run.status !== 0) quit(run.status ?? 1)
console.log('\nApp aberto no aparelho. Edite o código: a tela recarrega sozinha. Ctrl+C encerra.')
