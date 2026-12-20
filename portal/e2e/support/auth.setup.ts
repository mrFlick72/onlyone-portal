import { test as setup } from '@playwright/test';
import { env } from './env';
import { submitLoginForm, waitUntilSignedIn } from './sign-in';
import { assertTokenUserName } from './token';

export const STORAGE_STATE = 'playwright/.auth/user.json';

// Signs the E2E Account in once per run. The saved state carries the identity provider's session cookie (not the
// shell's sessionStorage token), so every Section Scenario gets its token through a silent single sign-on.
// It never purges, and saves no state unless the credentials authenticate as E2E_USERNAME.
setup('sign in the E2E Account', async ({ page }) => {
  await page.goto(env.shellUrl);
  await submitLoginForm(page);
  assertTokenUserName(await waitUntilSignedIn(page), env.username);
  await page.context().storageState({ path: STORAGE_STATE });
});
