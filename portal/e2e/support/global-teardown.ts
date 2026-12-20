import { execFileSync } from 'node:child_process';
import { loadEnv } from './env';
import { purgeScript, purgeScriptEnv } from './purge-scripts';

export default function globalTeardown(): void {
  execFileSync(purgeScript('stop.sh'), { env: purgeScriptEnv(loadEnv()), stdio: 'inherit' });
}
