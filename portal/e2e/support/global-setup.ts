import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { loadEnv } from './env';

// Fails fast on missing credentials, before any browser opens, then prepares the per-Scenario Purge.
export default function globalSetup(): void {
  loadEnv();
  execFileSync(join(__dirname, '..', 'purge', 'prepare.sh'), { stdio: ['ignore', 'inherit', 'inherit'] });
}
