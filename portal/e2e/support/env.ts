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

/** Reads the suite's configuration from the process environment only; no .env file is read. */
export function loadEnv(processEnv: Record<string, string | undefined> = process.env): Env {
  const value = (name: string, fallback = ''): string => processEnv[name] || fallback;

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
