import { defineConfig, devices } from '@playwright/test';
import { defineBddConfig } from 'playwright-bdd';

const steps = ['steps/**/*.ts', 'support/fixtures.ts'];

export default defineConfig({
  globalSetup: './support/global-setup.ts',
  globalTeardown: './support/global-teardown.ts',
  workers: 1,
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  reporter: [['list'], ['html', { open: 'never' }], ['junit', { outputFile: 'test-results/junit.xml' }]],
  use: {
    ...devices['Desktop Chrome'],
    locale: 'en-US', // the shell's English message bundle, which the steps' texts rely on
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'auth',
      testDir: 'support',
      testMatch: /auth\.setup\.ts$/,
    },
    {
      name: 'login',
      testDir: defineBddConfig({
        features: 'features/login.feature',
        steps,
        outputDir: '.features-gen/login',
      }),
    },
    {
      name: 'sections',
      testDir: defineBddConfig({
        features: ['features/**/*.feature', '!features/login.feature'],
        steps,
        outputDir: '.features-gen/sections',
      }),
      use: { storageState: 'playwright/.auth/user.json' },
      dependencies: ['auth'],
    },
  ],
});
