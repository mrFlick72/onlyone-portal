import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { expect, type Download, type Page, type Request } from '@playwright/test';
import { env } from '../support/env';
import { Then, When } from '../support/fixtures';

// Texts are the shell's English bundle (message_bundle_en_en.yaml of utility).

const FIXTURES_DIR = join(__dirname, '..', 'fixtures');

const fileRows = (page: Page) => page.getByRole('listitem');
const fileRow = (page: Page, fileName: string) => fileRows(page).filter({ hasText: fileName });

type Merge = { request: Request; download?: Download };
const merges = new WeakMap<Page, Merge>();

When('I open the PDF Joiner page', async ({ page }) => {
  await page.goto(`${env.shellUrl}/utility/pdf-utils/index`);
  await expect(page.getByText('PDF Joiner', { exact: true })).toBeVisible();
});

When('I add the PDF {string}', async ({ page }, fileName: string) => {
  const before = await fileRows(page).count();
  await page.locator('input[type="file"]').setInputFiles(join(FIXTURES_DIR, fileName));
  await expect(fileRows(page)).toHaveCount(before + 1);
  await expect(fileRows(page).last()).toContainText(fileName);
});

When('I move the PDF {string} down', async ({ page }, fileName: string) => {
  await fileRow(page, fileName).getByRole('button', { name: 'Move down', exact: true }).click();
});

Then('the PDF list is {string}', async ({ page }, list: string) => {
  const expected = list.split(',').map((name) => name.trim());
  await expect(fileRows(page)).toHaveCount(expected.length);
  for (const [index, fileName] of expected.entries()) {
    await expect(fileRows(page).nth(index)).toContainText(fileName);
  }
});

When('I choose the compression {string}', async ({ page }, label: string) => {
  // react-select: open the menu from its combobox, then click the option
  await page.getByRole('combobox').click();
  await page.getByRole('option', { name: label, exact: true }).click();
  await expect(page.getByText(label, { exact: true })).toBeVisible();
});

When('I merge the PDFs', async ({ page }) => {
  const request = page.waitForRequest((r) => r.method() === 'POST' && /\/api\/merge(\?|$)/.test(r.url()));
  const response = page.waitForResponse((r) => r.request().method() === 'POST' && /\/api\/merge(\?|$)/.test(r.url()));
  const download = page.waitForEvent('download').catch(() => undefined);
  await page.getByRole('button', { name: /^Merge & download/ }).click();
  const merge: Merge = { request: await request };
  if ((await response).ok()) {
    merge.download = await download;
  }
  merges.set(page, merge);
});

/** The last merge of this Scenario: fails when no merge was requested. */
function lastMerge(page: Page): Merge {
  const merge = merges.get(page);
  expect(merge, 'no merge was requested in this Scenario').toBeDefined();
  return merge!;
}

Then('the PDFs were merged with the compression level {string}', async ({ page }, level: string) => {
  expect(new URL(lastMerge(page).request.url()).searchParams.get('level')).toBe(level);
});

Then(
  'the downloaded PDF is named {string} and reads {string}',
  async ({ page }, fileName: string, text: string) => {
    const { download } = lastMerge(page);
    expect(download, 'the merge did not download a file').toBeDefined();
    expect(download!.suggestedFilename()).toBe(fileName);
    expect(pdfText(await download!.path())).toBe(text);
  },
);

Then('the PDF Joiner shows the error {string}', async ({ page }, message: string) => {
  await expect(page.getByRole('alert')).toHaveText(message);
  expect(lastMerge(page).download, 'a rejected merge must not download a file').toBeUndefined();
});

/** The PDF's text in page order, words joined by single spaces (needs pdftotext, from poppler-utils). */
function pdfText(path: string): string {
  let text: string;
  try {
    text = execFileSync('pdftotext', [path, '-'], { encoding: 'utf8' });
  } catch (error) {
    throw new Error(`pdftotext failed (is poppler-utils installed?): ${(error as Error).message}`);
  }
  return text.split(/\s+/).filter(Boolean).join(' ');
}
