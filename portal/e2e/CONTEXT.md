# E2E

The end-to-end acceptance suite that validates the onlyone-portal product (Application Shell plus the backend
contexts it consumes) against the QA environment, before a merge or a release.

## Language

**E2E Account**:
The single user the suite logs in as and acts on behalf of. Its user name and password are supplied from
outside the suite, never committed, so the same suite can run against any environment that has such a user.
Everything the suite creates belongs to this account, and everything it purges is scoped to it. It must have MFA
disabled and its Locale set to English, because Scenarios read the product's English texts. The suite signs it in through the identity provider's login form once per run; every **Scenario** then
reuses that single sign-on session instead of logging in again.
_Avoid_: test user, admin user

**Section**:
One functional area of the product exercised by its own test suite: **Budget Expense**, **Analytics**,
**Tagging**, **Plan**, **Utility**. Each Section corresponds to one backend context in `CONTEXT-MAP.md` (the Budget
Expense Section covers revenue and scheduled expenses too). Utility (the PDF Joiner, backed by pdf-utils) keeps no data,
so it has nothing to Purge. Account is not a Section yet.
_Avoid_: module, page, service (a Section is the user-facing area, not the deployable)

**Purge**:
Deleting every piece of the **E2E Account**'s data owned by one context, directly in that context's storage,
so every **Scenario** starts from a known-empty account. A Purge of every context runs before each Section's
Scenario, and only once the signed-in token has proved to belong to the **E2E Account**. A Purge is always scoped to one user name and never touches other
users' data. Each context owns the Purge for its own data; the suite only asks every context to purge.
_Avoid_: cleanup, reset, truncate, wipe (a wipe or truncate would remove other users' data, which a Purge never does)

**Scenario**:
One Gherkin scenario: a concrete, user-visible behaviour of a Section, expressed in the product's ubiquitous
language and driven through the Application Shell. Data a Scenario needs up front is arranged through the
backend APIs as the **E2E Account**, not by clicking through the UI.
