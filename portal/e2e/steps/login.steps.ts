import { expect } from '@playwright/test';
import { Given, When } from '../support/fixtures';
import { env } from '../support/env';
import { submitLoginForm } from '../support/sign-in';

Given('I am not signed in', async ({ page }) => {
  await page.context().clearCookies();
  await page.goto(env.shellUrl);
  await expect(page.locator('#username')).toBeVisible();
});

When('I sign in with the E2E Account', async ({ page }) => {
  await submitLoginForm(page);
});
