import { expect, type Page } from '@playwright/test';
import { env } from '../support/env';
import { Given, Then, When } from '../support/fixtures';

// Texts are the shell's English bundle (message_bundle_en_en.yaml of plan, plan-detail and common).

const planRow = (page: Page, title: string) => page.getByRole('row').filter({ hasText: title });
const todoRow = (page: Page, content: string) => page.getByRole('row').filter({ hasText: content });

/** Opens the page menu drawer, then clicks the item (the drawer closes itself on click). */
async function clickMenuItem(page: Page, name: string): Promise<void> {
  await page.getByRole('button', { name: 'menu', exact: true }).click();
  await page.getByRole('button', { name, exact: true }).click();
}

Given('I have a plan {string}', async ({ api }, title: string) => {
  await api.createPlan(title);
});

Given('the plan {string} has a todo {string}', async ({ api }, planTitle: string, todo: string) => {
  await api.addTodo(await api.planIdByTitle(planTitle), todo);
});

When('I open the plan list', async ({ page }) => {
  // wait for the list request, so "empty" is never asserted before the list has loaded
  const listLoaded = page.waitForResponse(
    (response) => response.request().method() === 'GET' && /\/api\/plan(\?|$)/.test(response.url()),
  );
  await page.goto(`${env.shellUrl}/plan/index`);
  expect((await listLoaded).ok()).toBe(true);
  await expect(page.getByRole('columnheader', { name: 'Title' })).toBeVisible();
});

When('I create the plan {string}', async ({ page }, title: string) => {
  await clickMenuItem(page, 'New Plan');
  const dialog = page.getByRole('dialog', { name: 'Save a Plan' });
  await dialog.getByLabel('Title:').fill(title);
  await dialog.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(dialog).toBeHidden();
});

When('I open the plan {string}', async ({ page }, title: string) => {
  await planRow(page, title).getByRole('button', { name: 'Open', exact: true }).click();
  await expect(page).toHaveURL(/\/plan\/detail\?id=/);
  await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible();
});

When('I add the todo {string}', async ({ page }, content: string) => {
  await clickMenuItem(page, 'Add Todo');
  const dialog = page.getByRole('dialog', { name: 'Add a Todo' });
  await dialog.getByLabel('Content:').fill(content);
  await dialog.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(dialog).toBeHidden();
});

When('I change the status of the todo {string} to {string}', async ({ page }, content: string, status: string) => {
  await todoRow(page, content).getByRole('button', { name: 'change status' }).click();
  const dialog = page.getByRole('dialog', { name: 'Change Status' });
  await dialog.getByRole('button', { name: status, exact: true }).click();
  await expect(dialog).toBeHidden();
});

When('I delete the todo {string} confirming', async ({ page }, content: string) => {
  await todoRow(page, content).getByRole('button', { name: 'Delete', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Delete Todo' });
  await dialog.getByRole('button', { name: 'Yes', exact: true }).click();
  await expect(dialog).toBeHidden();
});

When('I delete the plan {string} confirming', async ({ page }, title: string) => {
  await planRow(page, title).getByRole('button', { name: 'Delete', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Delete Plan' });
  await dialog.getByRole('button', { name: 'Yes', exact: true }).click();
  await expect(dialog).toBeHidden();
});

Then('the plan list is empty', async ({ page }) => {
  // the header row is the only row left
  await expect(page.getByRole('row')).toHaveCount(1);
});

Then('the plan list shows the plan {string}', async ({ page }, title: string) => {
  await expect(planRow(page, title)).toHaveCount(1);
});

Then('the plan list does not show the plan {string}', async ({ page }, title: string) => {
  await expect(planRow(page, title)).toHaveCount(0);
});

Then('the todo {string} has the status {string}', async ({ page }, content: string, status: string) => {
  await expect(todoRow(page, content).getByText(status, { exact: true })).toBeVisible();
});

Then('the plan does not show the todo {string}', async ({ page }, content: string) => {
  await expect(page.getByText(content, { exact: true })).toHaveCount(0);
});
