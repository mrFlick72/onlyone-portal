import { mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { expect, test } from '@playwright/test';
import { loadEnv } from './env';

const noEnvFile = join(tmpdir(), 'e2e-env-test-does-not-exist', '.env');

function envFile(content: string): string {
  const path = join(mkdtempSync(join(tmpdir(), 'e2e-env-test-')), '.env');
  writeFileSync(path, content);
  return path;
}

test('missing E2E_USERNAME throws', () => {
  expect(() => loadEnv({ E2E_PASSWORD: 'secret' }, noEnvFile)).toThrow('Missing E2E_USERNAME / E2E_PASSWORD');
});

test('missing E2E_PASSWORD throws', () => {
  expect(() => loadEnv({ E2E_USERNAME: 'someone' }, noEnvFile)).toThrow('Missing E2E_USERNAME / E2E_PASSWORD');
});

test('defaults point at the kind QA environment', () => {
  const env = loadEnv({ E2E_USERNAME: 'someone', E2E_PASSWORD: 'secret' }, noEnvFile);

  expect(env).toEqual({
    username: 'someone',
    password: 'secret',
    shellUrl: 'https://qa.onlyone-portal.com',
    tagApiUrl: 'https://qa.tag-api.onlyone-portal.com',
    budgetApiUrl: 'https://qa.budget-api.onlyone-portal.com',
    planApiUrl: 'https://qa.plan-api.onlyone-portal.com',
    analyticApiUrl: 'https://qa.budget-analytic-api.onlyone-portal.com',
    kubeContext: 'kind-kind',
    infraNamespace: 'qa-infra',
  });
});

test('values come from the .env file when the environment lacks them', () => {
  const path = envFile('E2E_USERNAME=from-file\nE2E_PASSWORD=file-secret\nE2E_SHELL_URL=https://shell.example\n');

  const env = loadEnv({}, path);

  expect(env.username).toBe('from-file');
  expect(env.password).toBe('file-secret');
  expect(env.shellUrl).toBe('https://shell.example');
});

test('an existing environment variable beats the .env file', () => {
  const path = envFile('E2E_USERNAME=from-file\nE2E_PASSWORD=file-secret\nE2E_KUBE_CONTEXT=kind-file\n');

  const env = loadEnv({ E2E_USERNAME: 'from-env', E2E_KUBE_CONTEXT: 'kind-env' }, path);

  expect(env.username).toBe('from-env');
  expect(env.password).toBe('file-secret');
  expect(env.kubeContext).toBe('kind-env');
});

test('loading does not modify the given environment', () => {
  const processEnv = { E2E_PASSWORD: 'secret' };
  const path = envFile('E2E_USERNAME=from-file\n');

  loadEnv(processEnv, path);

  expect(processEnv).toEqual({ E2E_PASSWORD: 'secret' });
});
