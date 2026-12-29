-- Installations may start multiple processes at once.
SELECT pg_advisory_xact_lock(574920);
CREATE TABLE IF NOT EXISTS migrations (version integer PRIMARY KEY, applied_at timestamptz DEFAULT now());
CREATE TABLE IF NOT EXISTS workspaces (
 id text PRIMARY KEY, name text NOT NULL, config jsonb NOT NULL, revision integer NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS members (
 id text PRIMARY KEY, w text NOT NULL REFERENCES workspaces(id), email text NOT NULL, name text NOT NULL,
 role text NOT NULL CHECK(role IN ('admin','manager','rep')), team text NOT NULL,
 password text NOT NULL DEFAULT '', active boolean NOT NULL DEFAULT true, UNIQUE(w,email), UNIQUE(w,id)
);
CREATE TABLE IF NOT EXISTS tokens (
 digest text PRIMARY KEY, person text REFERENCES members ON DELETE CASCADE, purpose text NOT NULL,
 expires timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS token_subject ON tokens(person,purpose);
CREATE TABLE IF NOT EXISTS records (
 id text PRIMARY KEY, w text NOT NULL, kind text NOT NULL CHECK(kind IN ('contact','company','deal','task','activity')),
 owner text NOT NULL, archived boolean NOT NULL DEFAULT false, version integer NOT NULL DEFAULT 1,
 updated timestamptz NOT NULL DEFAULT now(), body jsonb NOT NULL, merged text, UNIQUE(w,id),
 FOREIGN KEY(w,owner) REFERENCES members(w,id), FOREIGN KEY(w,merged) REFERENCES records(w,id)
);
CREATE INDEX IF NOT EXISTS record_list ON records(w,kind,updated DESC);
CREATE INDEX IF NOT EXISTS record_owner ON records(w,owner);
CREATE INDEX IF NOT EXISTS record_links ON records USING gin((body->'links'));
CREATE UNIQUE INDEX IF NOT EXISTS source_keys ON records(w,kind,(body->>'external')) WHERE coalesce(body->>'external','')<>'' AND merged IS NULL;
CREATE INDEX IF NOT EXISTS record_mail ON records(w,lower(body->>'email'));
CREATE INDEX IF NOT EXISTS record_phone ON records(w,(body->>'digits'));
CREATE INDEX IF NOT EXISTS record_domain ON records(w,(body->>'domain'));
CREATE TABLE IF NOT EXISTS alias_keys (
 w text, kind text, external text, target text, PRIMARY KEY(w,kind,external), FOREIGN KEY(w,target) REFERENCES records(w,id)
);
CREATE TABLE IF NOT EXISTS events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, w text NOT NULL REFERENCES workspaces, actor text NOT NULL,
 subject text NOT NULL, action text NOT NULL, at timestamptz DEFAULT clock_timestamp(), detail jsonb NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS event_history ON events(w,subject,id DESC);
CREATE TABLE IF NOT EXISTS views (
 id text PRIMARY KEY, w text NOT NULL, person text NOT NULL, shared boolean NOT NULL, spec jsonb NOT NULL,
 FOREIGN KEY(w,person) REFERENCES members(w,id)
);
CREATE TABLE IF NOT EXISTS dismissed(w text, pair text, PRIMARY KEY(w,pair));
CREATE TABLE IF NOT EXISTS jobs (
 id text PRIMARY KEY, w text NOT NULL, person text NOT NULL, kind text NOT NULL, args jsonb NOT NULL,
 run_at timestamptz NOT NULL, tries int DEFAULT 0, status text NOT NULL DEFAULT 'ready',
 progress int NOT NULL DEFAULT 0, result jsonb NOT NULL DEFAULT '{}', created timestamptz DEFAULT now(),
 FOREIGN KEY(w,person) REFERENCES members(w,id)
);
CREATE INDEX IF NOT EXISTS job_ready ON jobs(run_at) WHERE status='ready';
CREATE TABLE IF NOT EXISTS inbox (
 id text PRIMARY KEY, w text NOT NULL, person text NOT NULL, task text NOT NULL, at timestamptz DEFAULT now(),
 FOREIGN KEY(w,task) REFERENCES records(w,id), FOREIGN KEY(w,person) REFERENCES members(w,id)
);
INSERT INTO migrations(version) VALUES(1) ON CONFLICT DO NOTHING;

-- The per-workspace stamp changes atomically with records and membership.
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS data_stamp text NOT NULL DEFAULT '';
CREATE OR REPLACE FUNCTION crm_stamp() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  UPDATE workspaces SET data_stamp=pg_current_xact_id()::text
  WHERE id=coalesce(NEW.w,OLD.w) AND data_stamp<>pg_current_xact_id()::text;
  RETURN NULL;
END
$$;
CREATE OR REPLACE TRIGGER stamp_records AFTER INSERT OR UPDATE OR DELETE ON records FOR EACH ROW EXECUTE FUNCTION crm_stamp();
CREATE OR REPLACE TRIGGER stamp_members AFTER INSERT OR UPDATE OR DELETE ON members FOR EACH ROW EXECUTE FUNCTION crm_stamp();
CREATE INDEX IF NOT EXISTS records_recent ON records(w,kind,updated DESC,id) WHERE NOT archived;
CREATE INDEX IF NOT EXISTS records_all_recent ON records(w,updated DESC,id) WHERE NOT archived;
UPDATE workspaces SET data_stamp=pg_current_xact_id()::text WHERE data_stamp='';

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE INDEX IF NOT EXISTS record_matching ON records USING gin
 (lower(coalesce(body->>'name','') || ' ' || coalesce(body->>'email','') || ' ' ||
 coalesce(body->>'digits','') || ' ' || coalesce(body->>'domain','')) public.gin_trgm_ops)
 WHERE NOT archived;

-- The issuer and subject of the person at the OpenID Connect provider.
ALTER TABLE members ADD COLUMN IF NOT EXISTS identity text;
CREATE UNIQUE INDEX IF NOT EXISTS member_identity ON members(w,identity);
