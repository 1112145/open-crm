# Pilot operations

## Installation

The Compose stack uses an application running as a non-root user, PostgreSQL 16 with a named volume and Mailpit for local reset messages. The frontend and API have a single origin. Set `BASE_URL` to the exact public origin including the scheme and optional port. For a reverse proxy, terminate HTTPS at the proxy and forward to the loopback app port. Keep the database and test mailbox private. The app sends secure session cookies when `BASE_URL` begins with `https://`. Configure SMTP with `SMTP_ADDR`, `SMTP_FROM`, `SMTP_USER` and `SMTP_PASSWORD` before relying on password recovery. Mailpit is a development service.

`./start.sh` creates `.env` with private random values only if the file does not already exist. If configuring it manually, use a random hexadecimal database password and setup key. A blank setup key disables web bootstrap. A fresh server can instead be initialized through the CLI with a new password in the environment.

```sh
export ADMIN_EMAIL=owner@example.test
read -rs -p 'Initial password: ' ADMIN_PASSWORD
export ADMIN_PASSWORD
docker compose exec -T -e ADMIN_EMAIL -e ADMIN_PASSWORD app open-crm create-admin
unset ADMIN_PASSWORD
```

Use at least 12 characters and at most 72 bytes. To create another isolated workspace, pass `-e WORKSPACE=another-team -e WORKSPACE_NAME="Another Team"` before `app`. IDs are lowercase letters, numbers and hyphens. The CLI refuses to replace an existing workspace. Separate accounts sign in using their workspace IDs.

## Inspect and recover

- Run `docker compose ps` and check `GET /ready` for an HTTP 200 response. Check `docker compose logs --tail 100 app` and `docker compose logs --tail 100 db` after a failure.
- Watch overdue work, import progress, failed jobs, free disk space and backup age. Jobs use row locks, bounded retries and a failed state. Owners can retry failed imports from Import history after correcting access. The following query omits payloads.

```sh
docker compose exec -T db psql -U crm -d crm -c "select kind,status,count(*) from jobs group by kind,status"
```

- Store backups outside the checkout with restricted access. Run `scripts/backup.sh /private/path/pilot.dump` for a consistent custom-format dump. It includes customer data, password hashes, token digests, audit history and pending jobs. Protect a separate copy of the deployment settings. CRM records and job data all live in PostgreSQL. There is no user attachment store in this version. Test mail is disposable.
- For a pilot, take a daily backup and an additional backup before each upgrade. Choose retention according to the organization's needs. Store an encrypted off-host copy and rehearse restores. A daily schedule can lose changes since the last successful backup.

## Restore into a fresh project

Use a new Compose project name and unused ports. Set the image to the version used for the backup. Confirm the target uses a different volume. The restore script refuses a running app and a populated database. It invalidates sessions and one-time links. Use test SMTP until you have inspected restored jobs.

```sh
export COMPOSE_PROJECT_NAME=opencrm-recovery
export PORT=8188 BASE_URL=http://localhost:8188 MAIL_PORT=8128
export IMAGE=open-crm:0.1.0
scripts/restore.sh /private/path/pilot.dump
docker compose ps
```

Sign in, compare record and relationship counts by type, inspect open tasks and check dashboard totals. Keep only one live installation processing the same business data. Switch traffic after verifying restored access. To stop a rehearsal, run `docker compose down` in the rehearsal environment. Keep the original volume until recovery is verified.

## Upgrade and roll back

1. Record the running image ID and source revision. Tag the old image with a unique local rollback tag. Back up the database and configuration.
2. Build the new revision under a distinct `IMAGE` tag. Run the upgrade on a restored copy first. Startup applies schema changes inside a transaction with an advisory lock.
3. Run `docker compose up -d --wait` on the intended project. Check health, login, a record edit and job progress.
4. If a migration or smoke test fails, stop the new application. Start the previous image against a separate restore of the pre-upgrade dump. Never assume an older application can read a newer schema. Document the recovery point and reconcile later writes before returning traffic.
