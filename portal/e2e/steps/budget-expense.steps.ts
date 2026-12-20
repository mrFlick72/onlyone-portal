import { statSync } from 'node:fs';
import { join } from 'node:path';
import { expect, type Download, type Locator, type Page } from '@playwright/test';
import { env } from '../support/env';
import { Given, Then, When } from '../support/fixtures';

// Texts are the shell's English bundle (message_bundle_en_en.yaml of budget-expense, budget-revenue,
// budget-scheduled-expense and common). Amounts are rendered as budget-api stringifies them ("12.50").
// New expenses and revenues are dated today (the form's default), so they fall in the page's default month and year.

const FIXTURES_DIR = join(__dirname, '..', 'fixtures');

/** Opens the page menu drawer, then clicks the item (the drawer closes itself on click). */
async function clickMenuItem(page: Page, name: string): Promise<void> {
  await page.getByRole('button', { name: 'menu', exact: true }).click();
  await page.getByRole('button', { name, exact: true }).click();
}

/** The table row holding a cell with exactly this text (budget rows are identified by their unique note). */
const rowWithCell = (page: Page, cellText: string): Locator =>
  page.getByRole('row').filter({ has: page.getByRole('cell', { name: cellText, exact: true }) });

/** Picks a tag in the tag select of a dialog: react-select has no label, so type the value and click the offered option. */
async function pickTag(dialog: Locator, select: Locator, tag: string): Promise<void> {
  await select.fill(tag);
  // the catalogue may still be loading (the page remounts once after its first render): wait for the option, which
  // react-select portals to the body, so it is looked up on the page rather than in the dialog
  const option = dialog.page().getByRole('option', { name: tag, exact: true });
  await expect(option).toBeVisible();
  await option.click();
  await expect(dialog.getByText(tag, { exact: true })).toBeVisible();
}

const isExpenseSearch = (response: { url(): string; request(): { method(): string } }) =>
  response.request().method() === 'PUT' && /\/api\/budget\/expense$/.test(response.url());
const isTagCatalogue = (scope: string) => (response: { url(): string; request(): { method(): string } }) =>
  response.request().method() === 'GET' && new RegExp(`/api/tags/scope/${scope}$`).test(response.url());

// ---------------------------------------------------------------- Budget Expense

Given(
  'I have an expense of {string} noted {string} tagged {string} today',
  async ({ api }, amount: string, note: string, tag: string) => {
    await api.createExpense({ amount, note, tagKeys: [api.tagKey('expense', tag)] });
  },
);

When('I open the Budget Expense page', async ({ page }) => {
  // wait for the search and the tag catalogue, so lists are never asserted before they have loaded
  const searched = page.waitForResponse(isExpenseSearch);
  const catalogue = page.waitForResponse(isTagCatalogue('expense'));
  await page.goto(`${env.shellUrl}/budget/expense/index`);
  expect((await searched).ok()).toBe(true);
  expect((await catalogue).ok()).toBe(true);
  await expect(page.getByRole('tab', { name: 'Daily View', exact: true })).toHaveAttribute('aria-selected', 'true');
  await expect(page.getByRole('columnheader', { name: 'Note', exact: true })).toBeVisible();
});

When(
  'I add an expense of {string} noted {string} tagged {string}',
  async ({ page }, amount: string, note: string, tag: string) => {
    await clickMenuItem(page, 'New Budget Expense');
    const dialog = page.getByRole('dialog', { name: 'Save a Budget Expense' });
    await dialog.getByLabel('Amount:').fill(amount);
    await pickTag(dialog, dialog.locator('input[role="combobox"]'), tag);
    await dialog.getByLabel('Note:').fill(note);
    await dialog.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(dialog).toBeHidden();
  },
);

When(
  'I change the expense {string} to the amount {string} and the note {string}',
  async ({ page }, note: string, amount: string, newNote: string) => {
    await rowWithCell(page, note).getByRole('button', { name: 'Edit', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Save a Budget Expense' });
    await dialog.getByLabel('Amount:').fill(amount);
    await dialog.getByLabel('Note:').fill(newNote);
    await dialog.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(dialog).toBeHidden();
  },
);

When('I delete the expense {string} confirming', async ({ page }, note: string) => {
  await rowWithCell(page, note).getByRole('button', { name: 'Delete', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Delete Budget Expense Attachments' }); // the bundle's title
  await dialog.getByRole('button', { name: 'Yes', exact: true }).click();
  await expect(dialog).toBeHidden();
});

When('I filter the expenses by the tag {string}', async ({ page }, tag: string) => {
  await clickMenuItem(page, 'Search');
  const dialog = page.getByRole('dialog', { name: 'Filter by tag' });
  // the dialog's selects are: tags, then month
  await pickTag(dialog, dialog.locator('input[role="combobox"]').first(), tag);
  const searched = page.waitForResponse(isExpenseSearch);
  await dialog.getByRole('button', { name: 'Save', exact: true }).click();
  expect((await searched).ok()).toBe(true);
  await expect(dialog).toBeHidden();
});

Then(
  'the expense list shows the expense {string} of {string} tagged {string}',
  async ({ page }, note: string, amount: string, tag: string) => {
    const row = rowWithCell(page, note);
    await expect(row).toHaveCount(1);
    await expect(row.getByRole('cell', { name: amount, exact: true })).toBeVisible();
    await expect(row.getByRole('cell', { name: tag, exact: true })).toBeVisible();
  },
);

Then('the expense list does not show the expense {string}', async ({ page }, note: string) => {
  // the table's header is the positive anchor: the list is rendered, just without this expense
  await expect(page.getByRole('columnheader', { name: 'Note', exact: true })).toBeVisible();
  await expect(rowWithCell(page, note)).toHaveCount(0);
});

Then('the month total is {string}', async ({ page }, total: string) => {
  await expect(page.getByRole('banner').getByText(`Total: ${total}`, { exact: true })).toBeVisible();
});

// ---------------------------------------------------------------- Attachment

const downloads = new WeakMap<Page, Download>();

When('I attach the file {string} to the expense {string}', async ({ page }, fileName: string, note: string) => {
  await rowWithCell(page, note).getByRole('button', { name: 'Attach', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Load Attachments' });
  await expect(dialog.getByText('No attachments yet')).toBeVisible();
  await dialog.locator('input[type="file"]').setInputFiles(join(FIXTURES_DIR, fileName));
  await expect(dialog.getByText(fileName, { exact: true })).toBeVisible(); // the chosen file's name
  await dialog.getByRole('button', { name: 'Upload', exact: true }).click();
});

Then('the attachment list shows {string}', async ({ page }, fileName: string) => {
  const dialog = page.getByRole('dialog', { name: 'Load Attachments' });
  await expect(dialog.getByRole('listitem').filter({ hasText: fileName })).toHaveCount(1);
  await expect(dialog.getByText('No attachments yet')).toHaveCount(0);
});

When('I download the attachment {string}', async ({ page }, fileName: string) => {
  const dialog = page.getByRole('dialog', { name: 'Load Attachments' });
  const download = page.waitForEvent('download');
  await dialog
    .getByRole('listitem')
    .filter({ hasText: fileName })
    .getByRole('button', { name: 'Download attachment', exact: true })
    .click();
  downloads.set(page, await download);
});

Then(
  'the downloaded file is named {string} and has the size of the fixture {string}',
  async ({ page }, fileName: string, fixture: string) => {
    const download = downloads.get(page);
    expect(download, 'no attachment was downloaded in this Scenario').toBeDefined();
    expect(download!.suggestedFilename()).toBe(fileName);
    const path = await download!.path();
    expect(statSync(path).size).toBe(statSync(join(FIXTURES_DIR, fixture)).size);
  },
);

// ---------------------------------------------------------------- Revenue

Given(
  'I have a revenue of {string} noted {string} tagged {string} today',
  async ({ api }, amount: string, note: string, tag: string) => {
    await api.createRevenue({ amount, note, tagKeys: [api.tagKey('revenue', tag)] });
  },
);

When('I open the Revenue page', async ({ page }) => {
  const listed = page.waitForResponse(
    (response) => response.request().method() === 'GET' && /\/api\/budget\/revenue\?/.test(response.url()),
  );
  const catalogue = page.waitForResponse(isTagCatalogue('revenue'));
  await page.goto(`${env.shellUrl}/budget/revenue/index`);
  expect((await listed).ok()).toBe(true);
  expect((await catalogue).ok()).toBe(true);
  await expect(page.getByRole('columnheader', { name: 'Note', exact: true })).toBeVisible();
});

When(
  'I add a revenue of {string} noted {string} tagged {string}',
  async ({ page }, amount: string, note: string, tag: string) => {
    await clickMenuItem(page, 'New Budget Revenue');
    const dialog = page.getByRole('dialog', { name: 'Save a Budget Revenue' });
    await dialog.getByLabel('Amount:').fill(amount);
    await pickTag(dialog, dialog.locator('input[role="combobox"]'), tag);
    await dialog.getByLabel('Note:').fill(note);
    await dialog.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(dialog).toBeHidden();
  },
);

When('I delete the revenue {string} confirming', async ({ page }, note: string) => {
  await rowWithCell(page, note).getByRole('button', { name: 'Delete', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Delete Budget Revenue' });
  await dialog.getByRole('button', { name: 'Yes', exact: true }).click();
  await expect(dialog).toBeHidden();
});

Then(
  'the revenue list shows the revenue {string} of {string} tagged {string}',
  async ({ page }, note: string, amount: string, tag: string) => {
    const row = rowWithCell(page, note);
    await expect(row).toHaveCount(1);
    await expect(row.getByRole('cell', { name: amount, exact: true })).toBeVisible();
    await expect(row.getByRole('cell', { name: tag, exact: true })).toBeVisible();
  },
);

Then('the revenue list does not show the revenue {string}', async ({ page }, note: string) => {
  await expect(page.getByRole('columnheader', { name: 'Note', exact: true })).toBeVisible();
  await expect(rowWithCell(page, note)).toHaveCount(0);
});

Then('the revenue total is {string}', async ({ page }, total: string) => {
  const totalRow = rowWithCell(page, 'Total:');
  await expect(totalRow.getByRole('cell', { name: total, exact: true })).toBeVisible();
});

// ---------------------------------------------------------------- Scheduled Expense

const isScheduledExpenseList = (response: { url(): string; request(): { method(): string } }) =>
  response.request().method() === 'GET' && /\/api\/budget\/scheduled-expense$/.test(response.url());

When('I open the Scheduled Expense list', async ({ page }) => {
  const listed = page.waitForResponse(isScheduledExpenseList);
  await page.goto(`${env.shellUrl}/budget/scheduled-expense/index`);
  expect((await listed).ok()).toBe(true);
  await expect(page.getByRole('columnheader', { name: 'Description', exact: true })).toBeVisible();
});

When(
  'I create the scheduled expense {string} of {string} on day {string}',
  async ({ page }, description: string, amount: string, day: string) => {
    await clickMenuItem(page, 'New Scheduled Expense');
    await expect(page).toHaveURL(/\/budget\/scheduled-expense\/detail/);
    await expect(page.getByRole('heading', { name: 'New Scheduled Expense', exact: true })).toBeVisible();
    await page.getByLabel('Description:').fill(description);
    await page.getByLabel('Amount:').fill(amount);
    await page.getByLabel('Day (1-31):').fill(day);
    await page.getByRole('button', { name: 'Save', exact: true }).click();
    await expect(page.getByRole('alert').filter({ hasText: 'Scheduled expense saved' })).toBeVisible();
  },
);

When('I go back to the Scheduled Expense list', async ({ page }) => {
  const listed = page.waitForResponse(isScheduledExpenseList);
  await page.getByRole('link', { name: 'Back to List', exact: true }).click();
  expect((await listed).ok()).toBe(true);
  await expect(page.getByRole('columnheader', { name: 'Description', exact: true })).toBeVisible();
});

Then(
  'the Scheduled Expense list shows {string} on day {string} as {string} of {string} and {string}',
  async ({ page }, description: string, day: string, month: string, amount: string, status: string) => {
    const row = rowWithCell(page, description);
    await expect(row).toHaveCount(1);
    for (const text of [day, month, amount, status]) {
      await expect(row.getByRole('cell', { name: text, exact: true })).toBeVisible();
    }
  },
);
