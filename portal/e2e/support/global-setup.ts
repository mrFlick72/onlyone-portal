import { execFileSync } from 'node:child_process';
import { loadEnv } from './env';
import { purgeScript, purgeScriptEnv } from './purge-scripts';

// Fails fast on missing credentials, before any browser opens, then prepares the per-Scenario Purge.
export default function globalSetup(): void {
  const env = loadEnv();
  execFileSync(purgeScript('prepare.sh'), { env: purgeScriptEnv(env), stdio: ['ignore', 'inherit', 'inherit'] });
}
