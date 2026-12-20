import { execFileSync } from 'node:child_process';
import { join } from 'node:path';

export default function globalTeardown(): void {
  execFileSync(join(__dirname, '..', 'purge', 'stop.sh'), { stdio: 'inherit' });
}
