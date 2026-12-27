# 0003 — The shell reports browser telemetry with VAuthenticator's script

- Status: Accepted
- Date: 2026-12-27

## Context

Every API sends traces, but nothing shows what happened in the browser: which page was opened, which calls it made, and the failures that never reached a server. VAuthenticator already has a script for this, which reports known names only, never an address, a text or an error message (its [ADR 0005](https://github.com/mrFlick72/vauthenticator/blob/main/docs/adr/0005-browser-telemetry-reports-known-names-only.md)).

## Decision

The shell uses that script, in production and in QA. One trace is one Page View: the page, with its load, clicks, uncaught errors and API calls below it, and each call continues into the API and its database.

- **The script is a copy of a released version, committed here.** A command fetches the version we name and checks its checksum. We do not load it from VAuthenticator: our own scripts run after it, so a VAuthenticator that hangs would leave the portal blank.
- **The page's name is reported, not its address**: `plan detail`, without the plan's id. The shell gives the script the list of its pages and of its API calls, and the build fails when the code makes a call the list does not have.
- **The portal has a Visit of its own**, which ties the pages opened within 30 minutes together through a random id in a cookie. It is on.
- **QA reports as `onlyone-portal-qa`**, production as `onlyone-portal`. The visit cookie's domain in QA is `qa.onlyone-portal.com`, so it does not reach production.

**The APIs go first.** The calls carry a `traceparent` header, which a browser sends only if the API allows it. The Go framework's CORS list must have it, and every Go API must be deployed with it, before a shell with telemetry is: otherwise the browser blocks the portal's calls.

## Considered Options

- **Load the script from VAuthenticator** — rejected: see above, and each VAuthenticator deployment would change the portal.
- **An npm package** — set aside: a registry and a publishing step for one consumer.
- **One Visit across the portal and the login** — rejected: the two are on different domains, so the id would have to travel in the OAuth redirect.
- **Production only** — rejected: the CORS change would be tried first on the live portal.

## Consequences

- A login from the portal is a separate Visit on VAuthenticator's side: the two are matched by time.
- A fix in the script reaches the portal only when we take the new version and deploy it.
- The Ingest Key, a public value the collector asks for, is in the built pages: replacing it takes a build and a deployment.
- An uncaught error shows its position in the built file, not in the source: the portal does not publish source maps yet.
- A page or call missing from the lists is reported as `unknown`.
