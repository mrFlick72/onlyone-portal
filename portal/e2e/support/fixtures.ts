import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { createBdd, test as base } from 'playwright-bdd';
import { ApiClient } from './api';
import { env } from './env';
import { waitUntilSignedIn } from './sign-in';
import { assertTokenUserName } from './token';

const PURGE_SCRIPT = join(__dirname, '..', 'purge', 'run.sh');

type Fixtures = {
  purge: void;
  accessToken: string;
  api: ApiClient;
};

/** Purges every backend context for the E2E Account; a failed Purge fails the Scenario. */
function purgeE2EAccount(): void {
  try {
    execFileSync(PURGE_SCRIPT, {
      env: { ...process.env, E2E_USERNAME: env.username },
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
      timeout: 180_000,
    });
  } catch (error) {
    const { stdout, stderr, message } = error as { stdout?: string; stderr?: string; message: string };
    throw new Error(`Purge failed: ${message}\n${stderr ?? ''}${stdout ?? ''}`);
  }
}

export const test = base.extend<Fixtures>({
  purge: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, use) => {
      purgeE2EAccount();
      await use();
    },
    { auto: true },
  ],

  accessToken: async ({ page }, use) => {
    await page.goto(env.shellUrl);
    const token = await waitUntilSignedIn(page);
    assertTokenUserName(token, env.username);
    await use(token);
  },

  api: async ({ request, accessToken }, use) => {
    await use(new ApiClient(request, accessToken));
  },
});

export const { Given, When, Then } = createBdd(test);
