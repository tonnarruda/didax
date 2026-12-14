#!/usr/bin/env node
/**
 * Ajusta plugins nativos do app que ainda não acompanham o Android Gradle
 * Plugin 9. Roda no postinstall; é idempotente e não falha a instalação.
 *
 * camera-preview 8.0.2 (a versão mais nova publicada) chama
 * getDefaultProguardFile('proguard-android.txt'), que o AGP 9 recusa e
 * derruba o build. O plugin nem minifica (minifyEnabled = false): trocar pelo
 * arquivo "optimize" não muda o resultado. Remover quando o plugin corrigir.
 */
import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const ROOT = fileURLToPath(new URL('..', import.meta.url))
const PATCHES = [
  {
    file: 'node_modules/@capacitor-community/camera-preview/android/build.gradle',
    from: "getDefaultProguardFile('proguard-android.txt')",
    to: "getDefaultProguardFile('proguard-android-optimize.txt')",
  },
]

for (const { file, from, to } of PATCHES) {
  const path = ROOT + file
  if (!existsSync(path)) continue
  const text = readFileSync(path, 'utf8')
  if (!text.includes(from)) continue
  writeFileSync(path, text.split(from).join(to))
  console.log(`patch-native-plugins: ${file}`)
}
