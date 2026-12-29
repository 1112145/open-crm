# Open CRM 0.1.0 · Sales pilot

This release implements the core sales journey in [M0–M2](https://github.com/1112145/open-crm/issues/3). It includes contacts, companies, tasks, record history, a configurable deal pipeline, activity logging, typed properties, saved views, CSV tools, duplicate review, team access controls and reports. See the [operator runbook](operations.md) for recovery steps and the [pilot guide](pilot.md) for the walkthrough.

## Verification

- The Go integration suite uses PostgreSQL in a temporary schema. It covers repeated migrations, first-admin creation, single-use invitations, role and workspace boundaries, reassignment, disabling a member, concurrent edits, CSV preview and replay, merge references, reopening a deal and reminder deduplication.
- The Vue store tests cover normalization, amount formatting, time zone boundaries, task selection, dismissed duplicates and priority for exact search results.
- The Playwright suite runs a CSV with valid and invalid rows, resolves a duplicate, verifies the company link, logs a call, schedules work and traces won and lost deals to the dashboard. A second test exercises keyboard search, Escape and settings at a width of 390 pixels.
- Supplemental local checks covered an invalid custom number, a stale configuration revision, removal of a populated stage, a revoked invite, multiple successful logins, cache invalidation, export scope, bulk reassignment and a shared view.

## Recovery rehearsal

Both Chromium scenarios passed on a clean Docker installation seeded with synthetic data. After exercising the application, the backup contained 102 records. A fresh Compose project restored the database and became healthy in 12.9 seconds. Counts of records and records carrying links matched by type. Both browser scenarios passed on the restored installation. A repeated restore against a running installation was refused. A deliberately failing DDL transaction on the disposable source database left the test table absent and all 102 records intact.

## Load check

On a shared Linux host with two logical CPUs, Go 1.27.5, Node.js 22 and PostgreSQL 16, a disposable workspace contained 10,000 contacts and 1,000 deals. A single admin session with ten concurrent readers requested each endpoint over loopback. The two runs below measure elapsed HTTP time including the body transfer after one warm-up request. It excludes browser rendering. Other builds on this host caused substantial timing variation.

| Request | Samples per run | p95 under background load | p95 with less contention |
| --- | ---: | ---: | ---: |
| Search for a partial contact name | 100 | 440 ms | 281 ms |
| First 50 contacts | 100 | 301 ms | 238 ms |
| First 50 deals | 100 | 401 ms | 191 ms |
| Full authorized workspace, about 3.2 MB | 30 | 921 ms | 459 ms |

The paged reads met the provisional 500 ms goal in both runs. The full transfer exceeded it under background load. Vue uses the full working set to calculate board totals, reports and reverse links. Subsequent unchanged polls omit the records. An earlier run under concurrent compilation exceeded the target on every endpoint. Repeat the measurements on the intended host before expanding the pilot. Move these joins, aggregates and pagination to the server for larger installations.

To reproduce on an isolated development database, use the environment variables from the README and a fresh workspace ID. Start the server before the measurement.

```sh
export WORKSPACE=load-test
BENCHMARK_FIXTURES=true go run . seed
node scripts/measure.mjs
```

## Limits

- This pilot uses one currency per workspace. Owners must be active members. Sharing follows the record owner, including task and activity records. A browser switches identities by signing out.
- CSV import is limited to 2,000 rows at a time. Historical edits and activity logs are kept in PostgreSQL. Retention automation and a full customer erasure workflow are outside this release.
- Reset mail uses SMTP, and reminders use the in-app inbox. Outbound sales email, two-way calendar sync, campaign automation, customer support and AI remain on the [roadmap](https://github.com/1112145/open-crm/issues/3).
- Automated tests and synthetic data do not establish production readiness. The system still needs pilot user feedback, operational monitoring and an independent security review.
