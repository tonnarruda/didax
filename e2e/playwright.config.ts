import { defineConfig, devices } from '@playwright/test'
import type { SerenityFixtures, SerenityWorkerFixtures } from '@serenity-js/playwright-test'

export default defineConfig<SerenityFixtures, SerenityWorkerFixtures>({
  testDir: './spec',
  fullyParallel: false,
  workers: 1,
  timeout: 30_000,
  expect: { timeout: 10_000 },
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
    crew: [['@serenity-js/web:Photographer', { strategy: 'TakePhotosOfFailures' }]],
  },
  webServer: {
    command: 'npm run dev',
    cwd: '../frontend',
    url: 'http://127.0.0.1:5173',
    reuseExistingServer: true,
    timeout: 120_000,
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
})
