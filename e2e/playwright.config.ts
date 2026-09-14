import { defineConfig, devices } from '@playwright/test'
import type { SerenityFixtures, SerenityWorkerFixtures } from '@serenity-js/playwright-test'

const isCI = !!process.env.CI

export default defineConfig<SerenityFixtures, SerenityWorkerFixtures>({
  testDir: './spec',
  fullyParallel: true,
  workers: isCI ? 2 : 2,
  timeout: 30_000,
  expect: { timeout: 10_000 },
  // Um retry em CI absorve flake raro de infra; não aumentar — falha recorrente = causa raiz.
  retries: isCI ? 1 : 0,
  reporter: [
    ['line'],
    ['@serenity-js/playwright-test', {
      crew: ['@serenity-js/console-reporter'],
    }],
  ],
  use: {
    baseURL: 'http://127.0.0.1:5173',
    defaultActorName: 'Usuário',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    crew: [['@serenity-js/web:Photographer', { strategy: 'TakePhotosOfFailures' }]],
  },
  webServer: {
    command: 'npm run dev',
    cwd: '../frontend',
    url: 'http://127.0.0.1:5173',
    reuseExistingServer: !isCI,
    timeout: 120_000,
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
})
