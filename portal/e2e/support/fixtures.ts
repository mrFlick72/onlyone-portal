import { execFileSync } from 'node:child_process';
import { createBdd, test as base } from 'playwright-bdd';
import { ApiClient } from './api';
import { env } from './env';
import { purgeScript, purgeScriptEnv } from './purge-scripts';
import { waitUntilSignedIn } from './sign-in';
import { purgeAfterIdentityCheck } from './token';

// The Analytics Purge alone may wait 60 s for its Projection to be Drained.
const PURGE_TIMEOUT_MS = 180_000;
// The silent single sign-on that precedes the Purge.
const SIGN_IN_TIMEOUT_MS = 60_000;

type Options = {
  /** Set by the `sections` project only: sign in, verify the identity, then purge before every Scenario. */
  sectionScenario: boolean;
};

type Fixtures = {
  signedInAndPurged: string | undefined;
  accessToken: string;
  api: ApiClient;
};

/** Purges every backend context for the E2E Account; a failed Purge fails the Scenario. */
function purgeE2EAccount(): void {
  try {
    execFileSync(purgeScript('run.sh'), {
      env: purgeScriptEnv(env),
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
      timeout: PURGE_TIMEOUT_MS,
    });
  } catch (error) {
    const { status, signal, stdout, stderr } = error as {
      status: number | null;
      signal: string | null;
      stdout?: string;
      stderr?: string;
    };
    throw new Error(`Purge failed (${signal ?? `exit ${status}`}):\n${stderr ?? ''}${stdout ?? ''}`);
  }
}

export const test = base.extend<Options & Fixtures>({
  sectionScenario: [false, { option: true }],

  // Runs before every Scenario's first step. In a Section Scenario it signs in (token in sessionStorage, post-callback
  // navigation settled), proves the token's user_name is E2E_USERNAME, and only then purges. Elsewhere (the Login
  // Scenario) it does nothing: no sign-in, no Purge.
  signedInAndPurged: [
    async ({ page, sectionScenario }, use) => {
      if (!sectionScenario) {
        await use(undefined);
        return;
      }
      await page.goto(env.shellUrl);
      const token = await waitUntilSignedIn(page);
      purgeAfterIdentityCheck(token, env.username, purgeE2EAccount);
      await use(token);
    },
    // its own time budget, so a slow Purge does not eat into the Scenario's test timeout
    { auto: true, timeout: SIGN_IN_TIMEOUT_MS + PURGE_TIMEOUT_MS },
  ],

  accessToken: async ({ signedInAndPurged }, use) => {
    if (signedInAndPurged === undefined) {
      throw new Error('accessToken is only available in Section Scenarios (the sections project)');
    }
    await use(signedInAndPurged);
  },

  api: async ({ request, accessToken }, use) => {
    await use(new ApiClient(request, accessToken));
  },
});

export const { Given, When, Then } = createBdd(test);
