import { defineConfig, loadEnv, type Plugin } from 'vite';
import react from '@vitejs/plugin-react';
import yaml from '@modyfi/vite-plugin-yaml';
import path from 'path';
import fs from 'fs';
import { telemetryTag } from './telemetry/telemetryTag';

// name: what telemetry calls the page, only a-z, 0-9 and spaces
const pages: Record<string, { html: string; entry: string; name: string }> = {
  home:          { html: 'index.html',                    entry: '/home/index.tsx', name: 'home' },
  callback:      { html: 'callback.html',                 entry: '/auth/Callback.tsx', name: 'callback' },
  logout:        { html: 'logout.html',                   entry: '/auth/Logout.tsx', name: 'logout' },
  budgetExpense: { html: 'budget/expense/index.html',     entry: '/budget/index.tsx', name: 'budget expense' },
  budgetRevenue: { html: 'budget/revenue/index.html',     entry: '/budget/index.tsx', name: 'budget revenue' },
  budgetTags:    { html: 'budget/search-tags/index.html', entry: '/budget/index.tsx', name: 'search tags' },
  scheduledExpense:       { html: 'budget/scheduled-expense/index.html',  entry: '/budget/index.tsx', name: 'scheduled expenses' },
  scheduledExpenseDetail: { html: 'budget/scheduled-expense/detail.html', entry: '/budget/index.tsx', name: 'scheduled expense' },
  account:       { html: 'account/index.html',            entry: '/account/index.tsx', name: 'account' },
  analytics:     { html: 'analytics/index.html',          entry: '/analytics/index.tsx', name: 'analytics' },
  plan:          { html: 'plan/index.html',               entry: '/plan/index.tsx', name: 'plans' },
  planDetail:    { html: 'plan/detail.html',              entry: '/plan/index.tsx', name: 'plan detail' },
  utilityPdf:    { html: 'utility/pdf-utils/index.html',  entry: '/utility/index.tsx', name: 'pdf joiner' },
};

function htmlTemplatePlugin(env: Record<string, string>): Plugin {
  const template = fs.readFileSync(path.resolve(__dirname, 'template.html'), 'utf-8');

  for (const { html: htmlPath, entry, name } of Object.values(pages)) {
    const fullPath = path.resolve(__dirname, htmlPath);
    fs.mkdirSync(path.dirname(fullPath), { recursive: true });
    fs.writeFileSync(
      fullPath,
      // in the head: Vite moves the page's own script to its end, and telemetry has to run first
      template
        .replace('</head>', () => `  ${telemetryTag(__dirname, env, name)}\n</head>`)
        .replace('</body>', `  <script type="module" src="${entry}"></script>\n</body>`),
    );
  }

  return {
    name: 'html-template',
    closeBundle() {
      for (const { html: htmlPath } of Object.values(pages)) {
        console.log("closeBundle called")
        try { fs.unlinkSync(path.resolve(__dirname, htmlPath)); } catch {}
      }
    },
  };
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, path.resolve(__dirname, '../environments'), '');

  return {
    root: __dirname,
    plugins: [htmlTemplatePlugin(env), react(), yaml()],
    define: {
      'import.meta.env.REDIRECT_URI':                  JSON.stringify(env.REDIRECT_URI),
      'import.meta.env.CLIENT_APPLICATION_ID':         JSON.stringify(env.CLIENT_APPLICATION_ID),
      'import.meta.env.IDP_BASE_URL':                  JSON.stringify(env.IDP_BASE_URL),
      'import.meta.env.AUTHENTICATION_CHECK_INTERVAL': JSON.stringify(env.AUTHENTICATION_CHECK_INTERVAL),
      'import.meta.env.BUDGET_API_BASE_URL':           JSON.stringify(env.BUDGET_API_BASE_URL),
      'import.meta.env.REVENUE_API_BASE_URL':          JSON.stringify(env.REVENUE_API_BASE_URL),
      'import.meta.env.ACCOUNT_API_BASE_URL':          JSON.stringify(env.ACCOUNT_API_BASE_URL),
      'import.meta.env.TAG_API_BASE_URL':              JSON.stringify(env.TAG_API_BASE_URL),
      'import.meta.env.PLAN_API_BASE_URL':             JSON.stringify(env.PLAN_API_BASE_URL),
      'import.meta.env.ANALYTIC_API_BASE_URL':         JSON.stringify(env.ANALYTIC_API_BASE_URL),
      'import.meta.env.PDF_UTILS_API_BASE_URL':        JSON.stringify(env.PDF_UTILS_API_BASE_URL),
    },
    build: {
      outDir: path.resolve(__dirname, '../dist'),
      emptyOutDir: true,
      rollupOptions: {
        input: Object.fromEntries(
          Object.entries(pages).map(([name, { html }]) => [
            name,
            path.resolve(__dirname, html),
          ]),
        ),
      },
    },
    server: { port: 3000 },
  };
});
