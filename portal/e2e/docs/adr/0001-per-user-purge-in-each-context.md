---
status: accepted
date: 2026-12-20
---

# Per-user Purge runs directly against each context's storage, owned by that context

Every e2e Scenario must start from an empty **E2E Account**. We purge that account's data directly in each
context's storage (DynamoDB and S3 on localstack, PostgreSQL), filtered by its `user_name`. Each context owns
its Purge as a separate entry point that reuses its own adapters: `cmd/purge` in tag-api, budget-api and
plan-api, and an `app.analytic.purge` module in analytic-api, run from source and left out of its image. The e2e suite only orchestrates them, through port-forwards
into QA's `qa-infra` namespace. The APIs can't do the job. Budget expenses are only searchable by month and
revenue only by year, so you can't list "everything this user owns". Analytics has no delete at all, because
it is a Projection.

## Considered Options

- **Sweep through the public APIs over a bounded date window.** No backend changes, but "everything" would
  only mean "everything inside the window". It also couldn't remove Analytics rows directly. Rejected.
- **A purge endpoint in every service, enabled only in QA.** Complete, but it puts a delete-everything path
  into the production code and images of four services, protected only by configuration. Rejected.
- **Truncate whole tables, buckets and Projections.** Simplest, but QA is shared with people trying out
  their own work, and a truncate would destroy their data. Rejected in favour of filtering by user.

## Consequences

- The Purge is coupled to each context's storage schema. It lives inside the context and reuses its
  adapters, so a schema change breaks the Purge in the same change rather than silently later.
- Budget Expense's Purge has to **scan** with a `user_name` filter instead of looking up by key: expense
  and revenue partition keys include the date, and attachment metadata is keyed by budget id. That's
  acceptable on QA's small localstack tables.
- The Purge bypasses budget-api, so it publishes no `DELETE` events. The Analytics Purge therefore waits
  until the Projection is **Drained** (the `analytic-api` consumer group has zero lag, checked with
  `kubectl exec` into Kafka) before deleting. Otherwise a late `CREATE` would bring a purged expense back.
- Every Purge entry point refuses non-local storage endpoints: the Go ones accept only `localhost`, `127.0.0.1`
  and `*.localhost.localstack.cloud`, the Analytics one only `localhost` and `127.0.0.1`. QA's storage is reached
  through port-forwards to those local addresses. The scripts that run the entry points also refuse a cluster
  context that is not a kind context and a namespace that does not start with `qa-`.
