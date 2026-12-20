# onlyone-portal e2e

The end-to-end acceptance suite (playwright-bdd on `@playwright/test`) that validates the Application Shell and the
backend contexts it consumes against the kind QA environment. Vocabulary (E2E Account, Section, Purge, Scenario):
[CONTEXT.md](CONTEXT.md); why every context purges its own data: [ADR 0001](docs/adr/0001-per-user-purge-in-each-context.md).

## Prerequisites

- The kind QA environment is up and its host names (`qa.onlyone-portal.com`, `api.vauthenticator.com`, ...) resolve.
- `kubectl` with the `kind-kind` context, `go`, [`uv`](https://docs.astral.sh/uv/), `ss`, Node.js 20.18+.
- Nothing listening on local ports **4566** and **5432** (a local localstack/postgres): the Purge port-forwards QA's
  localstack and Postgres there, and refuses to start if the ports are taken.
- An E2E Account in QA's identity provider, with:
  - MFA disabled (the suite signs in through the login form only);
  - its Locale set to **English** (Scenarios read the shell's English texts);
  - the authorities the APIs require in QA (`user.required-role` in `kind/apps/onlyone-portal/qa/*-values.yml` of
    onlyone-portal.com): **`ROLE_USER`** (tag-api, plan-api, account-api) and **`ROLE_BUDGET`** (budget-api).
    analytic-api checks no authority.
- The QA Application Shell rebuilt and redeployed from this branch: the Analytics Scenarios read the visually hidden
  per-bar list that `BarDiagram` renders, so they fail against a shell built before that change.

## Run

```sh
npm ci
npx playwright install chromium
export E2E_USERNAME=... E2E_PASSWORD=...    # the E2E Account, from your secret store
npm test                                    # every project
npm test -- --project auth --project login  # only the Login scenario
E2E_USERNAME=... E2E_PASSWORD=... npm test  # or inline, for one run
npm run test:unit                           # harness unit tests, no cluster needed
```

Reports: `playwright-report/index.html` (HTML) and `test-results/junit.xml` (JUnit).

## Environment

| Variable | Default | |
|---|---|---|
| `E2E_USERNAME`, `E2E_PASSWORD` | — (required) | the E2E Account; the run fails before any browser opens without them |
| `E2E_SHELL_URL` | `https://qa.onlyone-portal.com` | Application Shell |
| `E2E_TAG_API_URL` | `https://qa.tag-api.onlyone-portal.com` | |
| `E2E_BUDGET_API_URL` | `https://qa.budget-api.onlyone-portal.com` | |
| `E2E_PLAN_API_URL` | `https://qa.plan-api.onlyone-portal.com` | |
| `E2E_ANALYTIC_API_URL` | `https://qa.budget-analytic-api.onlyone-portal.com` | |
| `E2E_KUBE_CONTEXT` | `kind-kind` | must start with `kind-` |
| `E2E_INFRA_NAMESPACE` | `qa-infra` | must start with `qa-` |

Settings come only from the process environment: no configuration file is read. The harness passes its resolved
`E2E_USERNAME`, `E2E_KUBE_CONTEXT` and `E2E_INFRA_NAMESPACE` to the `purge/*.sh` scripts, never the password.

## How a run works

- `globalSetup` runs `purge/prepare.sh`: builds the Go purge entry points of tag-api, budget-api and plan-api and an
  analytic-api virtualenv into `.purge/`, renders their configuration there (QA secrets read with `kubectl`, files
  mode 600) and port-forwards `svc/localstack` → `localhost:4566` and `svc/postgres-postgresql` → `localhost:5432`.
- The `auth` project signs the E2E Account in once, checks that the token's `user_name` is `E2E_USERNAME`, and only
  then saves `playwright/.auth/user.json` (the identity provider's session cookie). Both other projects depend on it.
- The `login` project starts signed out and never purges.
- Before **every** Section Scenario (the `sections` project) the auto `signedInAndPurged` fixture signs in through
  single sign-on, waits until the shell has its token and has left `/callback`, checks the token's `user_name` again,
  and only then runs `purge/run.sh`: Tagging, Plan and Budget Expense in parallel, then Analytics once its Projection
  is Drained. A wrong identity or a failed Purge fails the Scenario. No Purge ever runs before a token has proved to
  belong to `E2E_USERNAME`.
- `globalTeardown` runs `purge/stop.sh`, which stops the port-forwards.

## CI

[`.github/workflows/e2e.yml`](../../.github/workflows/e2e.yml) runs the harness unit tests and then the suite on
every pull request from a branch of this repository (fork PRs are skipped) and on demand (**Run workflow**). It is
not a required check, so it never blocks a merge. Runs are serialized (one QA environment, one E2E Account, fixed
ports). The report is uploaded as the `e2e-report-*` artifact, **without traces**: they record the password typed in
the login form.

It needs, once:

- A self-hosted runner on the machine that hosts the kind QA cluster, with the labels `self-hosted`, `linux`,
  `kind-qa` (repository **Settings → Actions → Runners → New self-hosted runner**, then
  `./config.sh --labels kind-qa` and `sudo ./svc.sh install && sudo ./svc.sh start`). Its user needs the
  `kind-kind` kube context and the Prerequisites above (`kubectl`, `ss`, Chromium's system libraries); Node.js, Go
  and uv are installed by the workflow.
- Repository secrets `E2E_USERNAME` and `E2E_PASSWORD` (the E2E Account).

While a local localstack or postgres holds port 4566 or 5432 on that machine, the run fails in `prepare.sh`. When the
runner is offline, PR runs wait in the queue (up to 24 hours) without blocking anything.

## Manual reset

```sh
E2E_USERNAME=... ./purge/run.sh     # purge E2E_USERNAME (or: E2E_USERNAME=... npm run purge)
./purge/run.sh --user <user name>   # purge another QA user
./purge/stop.sh                     # stop the port-forwards afterwards
```

`run.sh` prepares by itself when the port-forwards are not running. `stop.sh` only signals a recorded PID that is
still a `kubectl port-forward`, so a stale `.purge/pids` (e.g. after a reboot) never kills an unrelated process. It only ever talks to the kind QA environment:
it refuses non-`kind-` contexts and non-`qa-` namespaces, drops every inherited `AWS_*` and `PG*` setting, and each
entry point refuses non-local storage endpoints.
