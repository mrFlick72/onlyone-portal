import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { parse } from 'dotenv';

export type Env = {
  username: string;
  password: string;
  shellUrl: string;
  tagApiUrl: string;
  budgetApiUrl: string;
  planApiUrl: string;
  analyticApiUrl: string;
  kubeContext: string;
  infraNamespace: string;
};

const DEFAULT_ENV_FILE = join(__dirname, '..', '.env');

/**
 * Reads the suite's configuration from `processEnv`, falling back to the git-ignored `.env` file for any variable
 * the environment does not set (real env vars win). Neither `processEnv` nor `process.env` is modified.
 */
export function loadEnv(
  processEnv: Record<string, string | undefined> = process.env,
  envFilePath: string = DEFAULT_ENV_FILE,
): Env {
  const fromFile = existsSync(envFilePath) ? parse(readFileSync(envFilePath)) : {};
  const value = (name: string, fallback = ''): string => processEnv[name] || fromFile[name] || fallback;

  const username = value('E2E_USERNAME');
  const password = value('E2E_PASSWORD');
  if (!username || !password) {
    throw new Error('Missing E2E_USERNAME / E2E_PASSWORD');
  }

  return {
    username,
    password,
    shellUrl: value('E2E_SHELL_URL', 'https://qa.onlyone-portal.com'),
    tagApiUrl: value('E2E_TAG_API_URL', 'https://qa.tag-api.onlyone-portal.com'),
    budgetApiUrl: value('E2E_BUDGET_API_URL', 'https://qa.budget-api.onlyone-portal.com'),
    planApiUrl: value('E2E_PLAN_API_URL', 'https://qa.plan-api.onlyone-portal.com'),
    analyticApiUrl: value('E2E_ANALYTIC_API_URL', 'https://qa.budget-analytic-api.onlyone-portal.com'),
    kubeContext: value('E2E_KUBE_CONTEXT', 'kind-kind'),
    infraNamespace: value('E2E_INFRA_NAMESPACE', 'qa-infra'),
  };
}

let loaded: Env | undefined;

/** The suite's configuration, loaded on first use so that importing this module never throws. */
export const env: Env = new Proxy({} as Env, {
  get: (_target, name) => {
    loaded ??= loadEnv();
    return loaded[name as keyof Env];
  },
});
