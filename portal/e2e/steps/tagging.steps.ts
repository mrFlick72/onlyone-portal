import { expect, type Page } from '@playwright/test';
import { env } from '../support/env';
import { Given, Then, When } from '../support/fixtures';

// Texts are the shell's English bundle (message_bundle_en_en.yaml of search-tags and common).
// The shell mounts both scope tabs; only the selected tab's panel is visible, so role queries see just that one.

const selectedPanel = (page: Page) => page.getByRole('tabpanel');
const tagRow = (page: Page, value: string) =>
  selectedPanel(page)
    .getByRole('row')
    .filter({ has: page.getByRole('cell', { name: value, exact: true }) });

/** Selects a scope tab and waits until it is the selected one. */
async function selectTab(page: Page, scope: 'Expense' | 'Revenue'): Promise<void> {
  const tab = page.getByRole('tab', { name: scope, exact: true });
  await tab.click();
  await expect(tab).toHaveAttribute('aria-selected', 'true');
  await expect(selectedPanel(page).getByRole('columnheader', { name: 'Description' })).toBeVisible();
}

Given('I have an expense tag {string}', async ({ api }, value: string) => {
  await api.createTag('expense', value);
});

Given('I have a revenue tag {string}', async ({ api }, value: string) => {
  await api.createTag('revenue', value);
});

When('I open the tag management page', async ({ page }) => {
  // wait for both scopes' catalogue requests, so "not listed" is never asserted before the lists have loaded
  const scopeLoaded = (scope: string) =>
    page.waitForResponse(
      (response) =>
        response.request().method() === 'GET' && new RegExp(`/api/tags/scope/${scope}$`).test(response.url()),
    );
  const expenseLoaded = scopeLoaded('expense');
  const revenueLoaded = scopeLoaded('revenue');
  await page.goto(`${env.shellUrl}/budget/search-tags/index`);
  expect((await expenseLoaded).ok()).toBe(true);
  expect((await revenueLoaded).ok()).toBe(true);
  await expect(page.getByRole('heading', { name: 'Tag management', exact: true })).toBeVisible();
  await expect(page.getByRole('tab', { name: 'Expense', exact: true })).toHaveAttribute('aria-selected', 'true');
});

When('I open the Revenue tags', async ({ page }) => {
  await selectTab(page, 'Revenue');
});

When('I rename the tag {string} to {string}', async ({ page }, value: string, newValue: string) => {
  await tagRow(page, value).getByRole('button', { name: 'Edit', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Edit Tag' });
  await dialog.getByLabel('Search Tag Value').fill(newValue);
  await dialog.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(dialog).toBeHidden();
});

When('I delete the tag {string} confirming', async ({ page }, value: string) => {
  await tagRow(page, value).getByRole('button', { name: 'Delete', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Delete Tag' });
  await dialog.getByRole('button', { name: 'Yes', exact: true }).click();
  await expect(dialog).toBeHidden();
});

Then('the Expense tags list the tag {string}', async ({ page }, value: string) => {
  await expect(page.getByRole('tab', { name: 'Expense', exact: true })).toHaveAttribute('aria-selected', 'true');
  await expect(tagRow(page, value)).toHaveCount(1);
});

Then('the Expense tags do not list the tag {string}', async ({ page }, value: string) => {
  await expect(page.getByRole('tab', { name: 'Expense', exact: true })).toHaveAttribute('aria-selected', 'true');
  await expect(tagRow(page, value)).toHaveCount(0);
});

Then('the Revenue tags list the tag {string}', async ({ page }, value: string) => {
  await expect(page.getByRole('tab', { name: 'Revenue', exact: true })).toHaveAttribute('aria-selected', 'true');
  await expect(tagRow(page, value)).toHaveCount(1);
});

Then('the Revenue tags do not list the tag {string}', async ({ page }, value: string) => {
  await expect(page.getByRole('tab', { name: 'Revenue', exact: true })).toHaveAttribute('aria-selected', 'true');
  await expect(tagRow(page, value)).toHaveCount(0);
});
