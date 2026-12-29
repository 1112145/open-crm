# 001 · A modular Go application with Vue 3 and PostgreSQL

The pilot ships one application image. Go serves the Vue 3 build and a same-origin JSON API. PostgreSQL handles transactional changes, search, jobs and recovery. The first installation runs the worker in the web process. Additional workers claim jobs with row locks and skip busy rows. Imports commit batches of 50 records with their progress. Each reminder has an ID derived from the task, owner and scheduled time. The audit event and record write commit in the same transaction.

| Option | Deployment | Maintenance | Build implications |
| --- | --- | --- | --- |
| Go, Vue 3 and PostgreSQL | Web image and database, with a local mail catcher for development | One backend with shared policies and transactional migrations | Go binary and Vite bundle. Node is absent at runtime. |
| Node.js, Vue 3, PostgreSQL and Redis | Web image, separate queue service and database | Shared language but two stateful systems and a synchronization boundary | Vite and server compilation plus production Node dependencies |

The Go option keeps job recovery and CRM writes together. No comparative build-speed claim is assumed. Keep role checks on the server. The client uses a scoped working set for search, joins, filters, lists and reports. A repeatable-read snapshot and database-issued change stamp allow clients to reuse rows on unchanged refreshes. Server cache keys include workspace, user, role, team and stamp. Apply server pagination across all views before treating this as a large-scale deployment.

## Model

```text
workspace 1 ── * member 1 ── * session / invite / reset token
     │              └── owns records, saved views, jobs and notifications
     ├── record (contact, company, deal, activity, task)
     │      contact ── * companies, including a primary company
     │      deal ── * companies and contacts
     │      activity or task ── * deals, companies and contacts
     └── event (actor, subject, operation, timestamp, change detail)
```

A workspace has a unique slug. Two independent workspaces can use the same email without sharing an identity or session. Random IDs identify members and records. Indexed columns hold the workspace, owner, version, kind, archive flag and modification time. Typed properties and labeled outgoing links live in JSONB. For example, one contact can be a buyer at one company and an advisor at another. Reverse links are derived from accessible records. Merges move associations and preserve external aliases. Optimistic version checks prevent silent concurrent updates.

Amounts are integer minor units in one workspace currency. Dates without a time are calendar dates. Instants use RFC 3339 and PostgreSQL time zone aware timestamps. Application writes serialize on a workspace advisory lock. Use additive migrations and rehearse a restore before destructive changes. See [operations](../operations.md).

## Contributions and licensing

Use English for code, UI and docs. Include tests for denied access, invalid input and a successful workflow. Keep synthetic fixtures free of private customer data. The proposed project license is Apache-2.0, pending owner approval. No project license has been granted by this proposal.
