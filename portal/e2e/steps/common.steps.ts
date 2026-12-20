import { expect } from '@playwright/test';
import { Then } from '../support/fixtures';
import { env } from '../support/env';
import { waitUntilSignedIn } from '../support/sign-in';
import { assertTokenUserName } from '../support/token';

Then('I am on the home page', async ({ page }) => {
  const token = await waitUntilSignedIn(page);
  assertTokenUserName(token, env.username);
  for (const section of ['Budget Management Section', 'Revenue Management Section', 'Plan Management Section']) {
    await expect(page.getByText(section, { exact: true })).toBeVisible();
  }
});
