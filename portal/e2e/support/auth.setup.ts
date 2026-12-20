import { test as setup } from '@playwright/test';
import { env } from './env';
import { submitLoginForm, waitUntilSignedIn } from './sign-in';

export const STORAGE_STATE = 'playwright/.auth/user.json';

// Signs the E2E Account in once per run. The saved state carries the identity provider's session cookie (not the
// shell's sessionStorage token), so every Section Scenario gets its token through a silent single sign-on.
setup('sign in the E2E Account', async ({ page }) => {
  await page.goto(env.shellUrl);
  await submitLoginForm(page);
  await waitUntilSignedIn(page);
  await page.context().storageState({ path: STORAGE_STATE });
});
