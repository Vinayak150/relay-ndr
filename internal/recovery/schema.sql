-- Schema is executed as one pgx batch. Serialize concurrent DDL across
-- processes without holding a lock after the initialization transaction.
SELECT pg_advisory_xact_lock(hashtext('relay'), hashtext('schema-init'));
-- Never reacquire table migration locks on an already migrated database.
-- Advance the version whenever the bootstrap schema below changes.
CREATE TABLE IF NOT EXISTS relay_schema_versions(version integer PRIMARY KEY);
DO $bootstrap$
BEGIN
IF EXISTS (SELECT 1 FROM relay_schema_versions WHERE version=10) THEN
 RETURN;
END IF;

CREATE TABLE IF NOT EXISTS relay_operations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 tenant text NOT NULL, ndr text NOT NULL, awb text NOT NULL,
 revision bigint NOT NULL CHECK(revision > 0),
 action text NOT NULL CHECK(action IN ('reattempt','address','payment-mode','rto','opt-out')),
 payload bytea NOT NULL,
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','sending','uncertain','accepted','rejected','review')),
 attempts integer NOT NULL DEFAULT 0,
 due timestamptz NOT NULL DEFAULT now(),
 UNIQUE(tenant,ndr,revision)
);
CREATE TABLE IF NOT EXISTS relay_events (
 seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 operation uuid NOT NULL REFERENCES relay_operations(id),
 state text NOT NULL, attempt integer NOT NULL, occurred timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE OR REPLACE FUNCTION relay_record_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO relay_events(operation,state,attempt) VALUES(NEW.id,NEW.state,NEW.attempts);
 RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER relay_history AFTER INSERT OR UPDATE OF state ON relay_operations
 FOR EACH ROW EXECUTE FUNCTION relay_record_event();

CREATE INDEX IF NOT EXISTS relay_due ON relay_operations(tenant,due,id)
 WHERE state IN ('pending','sending','uncertain');

-- Replace the old uniqueness rule atomically. A communication preference
-- must never wait behind a shipment under manual review.
DO $$
BEGIN
 IF to_regclass('relay_open_by_kind') IS NULL THEN
   CREATE UNIQUE INDEX relay_open_by_kind ON relay_operations(tenant,awb,(action='opt-out'))
     WHERE state IN ('pending','sending','uncertain','review');
   DROP INDEX IF EXISTS relay_one_open;
 END IF;
END $$;

CREATE TABLE IF NOT EXISTS relay_sessions (
 tenant text NOT NULL, ndr text NOT NULL, awb text NOT NULL,
 version bigint NOT NULL DEFAULT 0, snapshot jsonb NOT NULL,
 PRIMARY KEY(tenant,ndr)
);
CREATE TABLE IF NOT EXISTS relay_turns (
 tenant text NOT NULL, ndr text NOT NULL, event_id text NOT NULL,
 version bigint NOT NULL, operation uuid REFERENCES relay_operations(id),
 PRIMARY KEY(tenant,ndr,event_id),
 FOREIGN KEY(tenant,ndr) REFERENCES relay_sessions(tenant,ndr)
);

CREATE TABLE IF NOT EXISTS relay_checks (
 seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 operation uuid NOT NULL REFERENCES relay_operations(id),
 outcome text NOT NULL CHECK(outcome IN ('unknown','applied','conflict')),
 checked_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS relay_check_history ON relay_checks(operation,outcome);
CREATE INDEX IF NOT EXISTS relay_receipt_due ON relay_operations(tenant,due,id) WHERE state='accepted';

ALTER TABLE relay_sessions ADD COLUMN IF NOT EXISTS operator_id text NOT NULL DEFAULT '';
ALTER TABLE relay_operations ADD COLUMN IF NOT EXISTS held boolean NOT NULL DEFAULT false;
CREATE TABLE IF NOT EXISTS relay_handoffs (
 tenant text NOT NULL, ndr text NOT NULL, version bigint NOT NULL,
 operator_id text NOT NULL, claimed boolean NOT NULL,
 occurred timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(tenant,ndr,version),
 FOREIGN KEY(tenant,ndr) REFERENCES relay_sessions(tenant,ndr)
);
ALTER TABLE relay_sessions ADD COLUMN IF NOT EXISTS case_id uuid NOT NULL DEFAULT gen_random_uuid();
CREATE UNIQUE INDEX IF NOT EXISTS relay_case_id ON relay_sessions(case_id);

CREATE TABLE IF NOT EXISTS relay_dialogue(
 tenant text NOT NULL, ndr text NOT NULL, version bigint NOT NULL,
 role text NOT NULL CHECK(role IN ('customer','operator','assistant')),
 body text NOT NULL, sealed bytea, created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant,ndr,version,role),
 FOREIGN KEY(tenant,ndr) REFERENCES relay_sessions(tenant,ndr)
);
ALTER TABLE relay_sessions ADD COLUMN IF NOT EXISTS outreach_due timestamptz;
CREATE INDEX IF NOT EXISTS relay_outreach_due ON relay_sessions(tenant,outreach_due) WHERE outreach_due IS NOT NULL;
CREATE TABLE IF NOT EXISTS relay_notices(
 tenant text NOT NULL,ndr text NOT NULL,version bigint NOT NULL,kind text NOT NULL CHECK(kind IN ('remind','handoff')),
 body text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant,ndr,version), FOREIGN KEY(tenant,ndr) REFERENCES relay_sessions(tenant,ndr)
);
ALTER TABLE relay_sessions ADD COLUMN IF NOT EXISTS brand text NOT NULL DEFAULT '';
ALTER TABLE relay_sessions ADD COLUMN IF NOT EXISTS attempted_at timestamptz;
ALTER TABLE relay_sessions ADD COLUMN IF NOT EXISTS opened_at timestamptz NOT NULL DEFAULT now();
CREATE TABLE IF NOT EXISTS relay_voice(
 tenant text NOT NULL,ndr text NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),
 state text NOT NULL CHECK(state IN ('reserved','provider_accepted','uncertain')),
 PRIMARY KEY(tenant,ndr), FOREIGN KEY(tenant,ndr) REFERENCES relay_sessions(tenant,ndr)
);
CREATE TABLE IF NOT EXISTS relay_economics(
 tenant text NOT NULL,ndr text NOT NULL, cost_paise bigint NOT NULL CHECK(cost_paise>=0),
 delivered boolean NOT NULL, PRIMARY KEY(tenant,ndr),
 FOREIGN KEY(tenant,ndr) REFERENCES relay_sessions(tenant,ndr)
);
INSERT INTO relay_schema_versions VALUES(10);
END
$bootstrap$;
