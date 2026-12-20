import { defineConfig } from '@playwright/test';

// Unit tests of the harness itself: no browser, no cluster, no global setup.
export default defineConfig({
  testDir: 'support',
  testMatch: /\.test\.ts$/,
  reporter: 'list',
});
