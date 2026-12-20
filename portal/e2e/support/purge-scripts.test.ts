import { expect, test } from '@playwright/test';
import type { Env } from './env';
import { purgeScriptEnv } from './purge-scripts';

const env: Env = {
  username: 'someone',
  password: 'secret',
  shellUrl: 'https://shell.example',
  tagApiUrl: 'https://tag.example',
  budgetApiUrl: 'https://budget.example',
  planApiUrl: 'https://plan.example',
  analyticApiUrl: 'https://analytic.example',
  kubeContext: 'kind-other',
  infraNamespace: 'qa-other',
};

test('passes the loaded E2E Account and QA target to the purge scripts', () => {
  const scriptEnv = purgeScriptEnv(env, { PATH: '/bin', E2E_KUBE_CONTEXT: 'kind-kind' });

  expect(scriptEnv).toEqual({
    PATH: '/bin',
    E2E_USERNAME: 'someone',
    E2E_KUBE_CONTEXT: 'kind-other',
    E2E_INFRA_NAMESPACE: 'qa-other',
  });
});

test('never hands the password to the purge scripts', () => {
  const scriptEnv = purgeScriptEnv(env, { E2E_PASSWORD: 'secret' });

  expect(Object.values(scriptEnv)).not.toContain('secret');
});
