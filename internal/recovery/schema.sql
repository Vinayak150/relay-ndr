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
CREATE UNIQUE INDEX IF NOT EXISTS relay_one_open ON relay_operations(tenant,awb)
 WHERE state IN ('pending','sending','uncertain','review');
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
