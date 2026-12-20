import { defineConfig, devices } from '@playwright/test';
import { defineBddConfig } from 'playwright-bdd';

const steps = ['steps/**/*.ts', 'support/fixtures.ts'];

// sectionScenario: see support/fixtures.ts (declared here too, as the config must not import the step fixtures)
export default defineConfig<{ sectionScenario: boolean }>({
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
      // signs in through the login form itself and never purges; runs after auth proved the credentials' identity
      dependencies: ['auth'],
    },
    {
      name: 'sections',
      testDir: defineBddConfig({
        features: ['features/**/*.feature', '!features/login.feature'],
        steps,
        outputDir: '.features-gen/sections',
      }),
      // every Scenario signs in, proves the token is E2E_USERNAME's, then purges, before its first step
      use: { storageState: 'playwright/.auth/user.json', sectionScenario: true },
      dependencies: ['auth'],
    },
  ],
});
