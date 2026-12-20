import { expect, type Page } from '@playwright/test';
import { env } from './env';

/** Submits the E2E Account's credentials on the identity provider's login form (the account has MFA disabled). */
export async function submitLoginForm(page: Page): Promise<void> {
  await page.locator('#username').fill(env.username);
  await page.locator('#password').fill(env.password);
  await page.locator('button[type="submit"]').click();
}

/** True on the shell origin and off /callback: where the shell lands once the sign-in has completed. */
export function isSignedInLocation(url: string, shellUrl: string): boolean {
  const location = new URL(url);
  return location.origin === new URL(shellUrl).origin && !location.pathname.startsWith('/callback');
}

/**
 * Signed in means: back on the shell origin, off /callback, with the shell's access token in sessionStorage.
 * Never an exact landing URL. Returns the access token.
 *
 * Both conditions together only hold once Callback's final `location.href = returnTo` navigation has committed: before
 * the single sign-on redirect there is no token, and while on /callback the URL does not match. One retrying block
 * checks both, so an evaluate that hits a navigation ("Execution context was destroyed") is retried, not fatal.
 */
export async function waitUntilSignedIn(page: Page): Promise<string> {
  let token = '';
  await expect(async () => {
    const url = page.url();
    expect(isSignedInLocation(url, env.shellUrl), `on the shell origin, off /callback (at ${url})`).toBe(true);
    token = (await page.evaluate(() => sessionStorage.getItem('ACCESS_TOKEN'))) ?? '';
    expect(token, 'sessionStorage.ACCESS_TOKEN is set').toBeTruthy();
    expect(page.url(), 'no navigation while reading the token').toBe(url);
  }).toPass({ timeout: 30_000 });
  await page.waitForLoadState('load');
  return token;
}
