// Configuration Playwright Test de référence (protégée). BASE_URL est fourni par la CI (préproduction du candidat).
const { defineConfig } = require('@playwright/test');

module.exports = defineConfig({
  testDir: './tests-ui',
  timeout: 30000,
  retries: 0,
  workers: 1,
  use: {
    baseURL: process.env.BASE_URL,
    headless: true,
    launchOptions: { args: ['--no-sandbox'] },
    screenshot: 'on',
    trace: 'retain-on-failure',
  },
  reporter: [['line'], ['html', { open: 'never', outputFolder: '.mca/playwright/report' }], ['json', { outputFile: '.mca/playwright/results.json' }]],
});
