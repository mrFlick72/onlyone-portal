import { expect, type Page } from '@playwright/test';
import type { ApiClient } from '../support/api';
import { env } from '../support/env';
import { Given, Then, When } from '../support/fixtures';

// Texts are the shell's English bundle (message_bundle_en_en.yaml of analytics). The charts are SVG, so the values are
// read from the visually hidden list BarDiagram renders next to each chart: one item "label: value" per bar, named
// by the chart's title. Analytics is an eventually consistent Projection fed by Kafka: every assertion re-opens the
// page (re-applying the filters of the When step) until the Projection has caught up, never sleeping.

const PROJECTION_TIMEOUT_MS = 30_000;
const POLL_INTERVALS_MS = [500, 1_000, 2_000];

const MONTHS = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
];

/** The expense ids this Scenario's ApiClient created, by "tag:amount", so a later step can delete one. */
const expenseIds = new WeakMap<ApiClient, Map<string, string>>();

/** Re-opens Analytics with the filters of the Scenario's When step; replaced by each When step. */
const reopen = new WeakMap<Page, () => Promise<void>>();

const isTotalByTag = (response: { url(): string; request(): { method(): string } }) =>
  response.request().method() === 'PUT' && /\/api\/analytic\/budget\/expense\/total-by-tag$/.test(response.url());
const isTotalByYear = (response: { url(): string; request(): { method(): string } }) =>
  response.request().method() === 'PUT' && /\/api\/analytic\/budget\/expense\/total-by-year$/.test(response.url());

/** The year `offset` years from now (0 this year, -1 last year). */
const yearOf = (offset: number): number => new Date().getFullYear() + offset;

/** A budget-api date (DD/MM/YYYY) on the 15th of the month, so no timezone can move it into another month. */
const budgetDate = (month: string, year: number): string => {
  const index = MONTHS.indexOf(month);
  expect(index, `unknown month "${month}"`).toBeGreaterThanOrEqual(0);
  return `15/${String(index + 1).padStart(2, '0')}/${year}`;
};

async function spend(api: ApiClient, amount: string, tag: string, date: string): Promise<void> {
  const id = await api.createExpense({
    date,
    amount,
    note: `analytics ${tag} ${amount} ${date}`,
    tagKeys: [api.tagKey('expense', tag)],
  });
  const ids = expenseIds.get(api) ?? new Map<string, string>();
  ids.set(`${tag}:${amount}`, id);
  expenseIds.set(api, ids);
}

/** Opens the dashboard and waits for both charts' first totals. */
async function openDashboard(page: Page): Promise<void> {
  const byTag = page.waitForResponse(isTotalByTag);
  const byYear = page.waitForResponse(isTotalByYear);
  await page.goto(`${env.shellUrl}/analytics/index`);
  expect((await byTag).ok()).toBe(true);
  expect((await byYear).ok()).toBe(true);
  await expect(page.getByRole('heading', { name: 'Total amount by tag', exact: true })).toBeVisible();
}

/** The chart's items ("label: value"), in the order rendered; empty while loading or without data. */
const chartItems = (page: Page, title: string): Promise<string[]> =>
  page.getByRole('list', { name: title, exact: true }).getByRole('listitem').allTextContents();

// ---------------------------------------------------------------- Arrange

Given('I have the expense tags {string} and {string}', async ({ api }, first: string, second: string) => {
  await api.createTag('expense', first);
  await api.createTag('expense', second);
});

Given(
  /^I spent (\d+\.\d{2}) on "([^"]+)"(?: and (\d+\.\d{2}) on "([^"]+)")? in (\w+) of (this|last) year$/,
  async ({ api }, amount: string, tag: string, amount2: string | null | undefined, tag2: string | null | undefined, month: string, which: string) => {
    const date = budgetDate(month, yearOf(which === 'this' ? 0 : -1));
    await spend(api, amount, tag, date);
    // playwright-bdd passes null for the optional "and … on …" group when it does not match
    if (amount2 != null && tag2 != null) {
      await spend(api, amount2, tag2, date);
    }
  },
);

When(/^I delete the (\d+\.\d{2}) "([^"]+)" expense$/, async ({ api }, amount: string, tag: string) => {
  const id = expenseIds.get(api)?.get(`${tag}:${amount}`);
  expect(id, `no ${amount} "${tag}" expense was created in this Scenario`).toBeDefined();
  await api.deleteExpense(id!);
});

// ---------------------------------------------------------------- Open

When(/^I open Analytics for (\w+) of this year$/, async ({ page }, month: string) => {
  const open = async () => {
    await openDashboard(page);
    // the year defaults to this year; pick the month (react-select: wait for the option, then click it)
    await page.locator('#analyticsMonth input[role="combobox"]').fill(month);
    const option = page.getByRole('option', { name: month, exact: true });
    await expect(option).toBeVisible();
    const byTag = page.waitForResponse(isTotalByTag);
    await option.click();
    expect((await byTag).ok()).toBe(true);
    await expect(page.locator('#analyticsMonth').getByText(month, { exact: true })).toBeVisible();
  };
  reopen.set(page, open);
  await open();
});

When('I open the yearly totals from last year to this year', async ({ page }) => {
  const open = async () => {
    await openDashboard(page);
    // the range ends this year by default; start it last year
    const byYear = page.waitForResponse(isTotalByYear);
    await page.locator('#analyticsFromYear').fill(String(yearOf(-1)));
    expect((await byYear).ok()).toBe(true);
  };
  reopen.set(page, open);
  await open();
});

// ---------------------------------------------------------------- Assert

/**
 * Re-opens the dashboard until `read` settles on `expected`, tolerating the Projection's lag. One retrying block: a
 * transient failure while re-opening (a failed response, a slow render) is retried like a stale value, not fatal.
 */
async function pollAnalytics<T>(page: Page, read: () => Promise<T>, expected: T): Promise<void> {
  const open = reopen.get(page);
  expect(open, 'no When step opened Analytics in this Scenario').toBeDefined();
  await expect(async () => {
    await open!();
    const actual: unknown = await read();
    expect(actual).toEqual(expected);
  }).toPass({ timeout: PROJECTION_TIMEOUT_MS, intervals: POLL_INTERVALS_MS });
}

Then(/^the total for "([^"]+)" is (\d+\.\d{2})$/, async ({ page }, tag: string, total: string) => {
  await pollAnalytics(page, async () => (await chartItems(page, 'Total amount by tag')).filter((item) => item.startsWith(`${tag}: `)), [
    `${tag}: ${total}`,
  ]);
});

Then(
  /^the total for "([^"]+)" is 0\.00 or absent while "([^"]+)" is (\d+\.\d{2})$/,
  async ({ page }, tag: string, anchorTag: string, anchorTotal: string) => {
    // one retrying assertion; the anchor is the positive proof that the chart is loaded and just lacks the deleted amount
    await pollAnalytics(
      page,
      async () => {
        const items = await chartItems(page, 'Total amount by tag');
        const entry = items.find((item) => item.startsWith(`${tag}: `));
        return {
          anchor: items.filter((item) => item.startsWith(`${anchorTag}: `)),
          deleted: entry === undefined || entry === `${tag}: 0.00` ? 'zero or absent' : entry,
        };
      },
      { anchor: [`${anchorTag}: ${anchorTotal}`], deleted: 'zero or absent' },
    );
  },
);

Then(/^the total for (last|this) year is (\d+\.\d{2})$/, async ({ page }, which: string, total: string) => {
  const year = yearOf(which === 'this' ? 0 : -1);
  await pollAnalytics(page, async () => (await chartItems(page, 'Total amount by year')).filter((item) => item.startsWith(`${year}: `)), [
    `${year}: ${total}`,
  ]);
});
