import { expect, type Page } from '@playwright/test';
import { env } from './env';

/** Submits the E2E Account's credentials on the identity provider's login form (the account has MFA disabled). */
export async function submitLoginForm(page: Page): Promise<void> {
  await page.locator('#username').fill(env.username);
  await page.locator('#password').fill(env.password);
  await page.locator('button[type="submit"]').click();
}

/**
 * Signed in means: back on the shell origin, off /callback, with the shell's access token in sessionStorage.
 * Never an exact landing URL. Returns the access token.
 */
export async function waitUntilSignedIn(page: Page): Promise<string> {
  const shellOrigin = new URL(env.shellUrl).origin;
  await page.waitForURL((url) => url.origin === shellOrigin && !url.pathname.startsWith('/callback'));
  await expect
    .poll(() => page.evaluate(() => sessionStorage.getItem('ACCESS_TOKEN')), {
      message: 'sessionStorage.ACCESS_TOKEN is set',
    })
    .toBeTruthy();
  return (await page.evaluate(() => sessionStorage.getItem('ACCESS_TOKEN'))) as string;
}
