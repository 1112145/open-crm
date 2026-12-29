# Open CRM

A self-hosted sales workspace built with Vue 3, Go and PostgreSQL. The first pilot covers [milestones M0–M2](https://github.com/1112145/open-crm/issues/3).

## Run locally

Install Docker with the Compose plugin and OpenSSL, then run the following commands from a terminal.

```sh
git clone https://github.com/1112145/open-crm.git
cd open-crm
./start.sh
```

Open [localhost:8080](http://localhost:8080), enter the one-time setup key printed by the script, choose a workspace ID and create your own administrator account. Keep **Include sample customer data** checked for a tour or uncheck it for an empty workspace. The generated `.env` stays local. The setup endpoint closes once the first workspace exists. There is no default password.

### Language and regional formats

Use the globe on the sign-in screen or top bar to switch between English and Vietnamese.
The choice is saved in this browser. **Settings → Account** also lets you select a regional
date and number format independently. Switching languages preserves workspace currency,
time zone, record values, CSV keys and custom labels. Browser date pickers use the device locale.

English is the default. Keep Vietnamese translations in `web/src/locales/vi.json`.
Use `tr` for interface text, preserve named placeholders and keep stored option values
separate from translated labels.

The local [Mailpit inbox](http://localhost:8026) catches password reset emails. Invitations are private single-use links issued in **Settings → Team**. The default ports bind to the loopback interface. For different ports use `PORT=8181 MAIL_PORT=8126 ./start.sh` on first launch.

![Sales pipeline in Open CRM](docs/board.png)

## Try the pilot

1. In **Companies**, create a company and enter an external ID. In **Contacts**, add a buyer and find the company under **Linked records**.
2. Open the contact and select **Log call**, then **Add task**. Record what the buyer needs and schedule a follow-up.
3. Select **Deal**, enter an amount and choose a stage. Move the card on the board by dragging it or using the selector beside the date.
4. Close a deal as won, close another as lost and enter a reason. Open **Dashboard** and select a metric to see the rows that explain it.

Read the [pilot guide](docs/pilot.md) for CSV mapping, permissions and reporting. The [architecture decision](docs/adr/001-sales-workspace.md), [operations guide](docs/operations.md) and [release evidence](docs/release.md) describe the deployment and its limits.

## Development

Use Go 1.27, Node.js 22 and PostgreSQL 16 with the bundled `pg_trgm` extension. Provide a PostgreSQL URL in `DATABASE_URL`. Migrations run at startup.

```sh
(cd web && npm ci && npm run build)
export BASE_URL=http://localhost:8080
export ADMIN_EMAIL=demo@example.test
export ADMIN_PASSWORD="$(openssl rand -hex 20)"
go run . seed
go run . serve
```

The `seed` and `create-admin` commands only create a new workspace. Choose a different `WORKSPACE` for a second one. Use `EXTERNAL_WORKER=true` and a separate `go run . worker` for a dedicated worker. Otherwise the server runs one automatically. For Vite development start the API with `BASE_URL=http://localhost:5173` and run `npm run dev` inside `web`.

## Verify changes

```sh
go vet ./...
TEST_DATABASE_URL="$DATABASE_URL" go test -count=1 ./...
cd web
npm test
npx prettier --check src e2e
npx playwright install chromium
npm run e2e
```

Use an isolated test database and a seeded disposable workspace. The PostgreSQL tests create and drop their own schema. The browser tests use the credentials exported above and create records. GitHub Actions exercises the same flow on a clean runner. Run `docker compose down` to stop a local installation and retain its database volume.

This is a pilot release. Review the [limitations](docs/release.md) and verify your backup before onboarding a team.
