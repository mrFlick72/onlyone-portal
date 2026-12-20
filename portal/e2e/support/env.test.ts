import { expect, test } from '@playwright/test';
import { loadEnv } from './env';

test('missing E2E_USERNAME throws', () => {
  expect(() => loadEnv({ E2E_PASSWORD: 'secret' })).toThrow('Missing E2E_USERNAME / E2E_PASSWORD');
});

test('missing E2E_PASSWORD throws', () => {
  expect(() => loadEnv({ E2E_USERNAME: 'someone' })).toThrow('Missing E2E_USERNAME / E2E_PASSWORD');
});

test('defaults point at the kind QA environment', () => {
  const env = loadEnv({ E2E_USERNAME: 'someone', E2E_PASSWORD: 'secret' });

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

test('optional variables in the environment override the defaults', () => {
  const env = loadEnv({
    E2E_USERNAME: 'someone',
    E2E_PASSWORD: 'secret',
    E2E_SHELL_URL: 'https://shell.example',
    E2E_KUBE_CONTEXT: 'kind-other',
    E2E_INFRA_NAMESPACE: 'qa-other',
  });

  expect(env.shellUrl).toBe('https://shell.example');
  expect(env.kubeContext).toBe('kind-other');
  expect(env.infraNamespace).toBe('qa-other');
});
