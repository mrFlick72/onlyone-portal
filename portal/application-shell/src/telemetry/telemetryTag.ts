import {createHash} from 'crypto';
import fs from 'fs';
import path from 'path';

type Environment = Record<string, string | undefined>

const SCRIPT = 'telemetry/vauthenticator-telemetry.js';

// Every address the shell calls. The script adds the trace to the calls to these, and to no other.
const SERVERS = [
  'IDP_BASE_URL', 'ACCOUNT_API_BASE_URL', 'ANALYTIC_API_BASE_URL', 'BUDGET_API_BASE_URL', 'PDF_UTILS_API_BASE_URL',
  'PLAN_API_BASE_URL', 'REVENUE_API_BASE_URL', 'TAG_API_BASE_URL',
];

/** The tag that loads VAuthenticator's telemetry script in a page (docs/adr/0003). Nothing without a collector. */
export function telemetryTag(srcFolder: string, env: Environment, page: string): string {
  if (!env.TELEMETRY_COLLECTOR_URL) {
    return '';
  }
  const read = (file: string) => fs.readFileSync(path.resolve(srcFolder, file), 'utf-8');
  const settings = {
    collector: env.TELEMETRY_COLLECTOR_URL,
    service: env.TELEMETRY_SERVICE,
    version: JSON.parse(read('package.json')).version,
    visitDomain: env.TELEMETRY_VISIT_DOMAIN ?? '',
    ingestKey: env.TELEMETRY_INGEST_KEY ?? '',
    page,
    servers: [...new Set(SERVERS.map((name) => env[name]).filter(Boolean))],
    calls: JSON.parse(read('telemetry/calls.json')),
  };
  if (!settings.service) {
    throw new Error('TELEMETRY_SERVICE is required with TELEMETRY_COLLECTOR_URL');
  }
  const json = JSON.stringify(settings).replace(/&/g, '&amp;').replace(/'/g, '&#39;').replace(/</g, '&lt;');
  // a new script has a new address, so no browser keeps the old one
  const version = createHash('sha256').update(read(`public/${SCRIPT}`)).digest('hex').slice(0, 12);
  return `<script defer src="/${SCRIPT}?v=${version}" data-telemetry='${json}'></script>`;
}
