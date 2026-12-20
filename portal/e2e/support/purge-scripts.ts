import { join } from 'node:path';
import type { Env } from './env';

/** Absolute path of one of the purge/*.sh scripts. */
export function purgeScript(name: 'prepare.sh' | 'run.sh' | 'stop.sh'): string {
  return join(__dirname, '..', 'purge', name);
}

/**
 * The environment the purge scripts run with: the suite's loaded configuration (env vars or .env) for the E2E
 * Account and the QA target, so TS and bash never disagree. The password is not needed there and is never passed.
 */
export function purgeScriptEnv(
  env: Env,
  base: Record<string, string | undefined> = process.env,
): Record<string, string | undefined> {
  const { E2E_PASSWORD: _password, ...rest } = base;
  return {
    ...rest,
    E2E_USERNAME: env.username,
    E2E_KUBE_CONTEXT: env.kubeContext,
    E2E_INFRA_NAMESPACE: env.infraNamespace,
  };
}
