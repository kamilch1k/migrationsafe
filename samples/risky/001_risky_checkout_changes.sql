BEGIN;

CREATE INDEX CONCURRENTLY idx_checkout_events_ref ON checkout_events (external_ref);

COMMIT;

ALTER TABLE checkout_events
  ADD COLUMN settled_at TIMESTAMPTZ NOT NULL;

ALTER TABLE checkout_events
  ADD CONSTRAINT checkout_events_order_fk
  FOREIGN KEY (order_id) REFERENCES orders(id);

UPDATE checkout_events SET status = 'archived';

ALTER TABLE checkout_events DROP COLUMN raw_payload;

DROP TABLE old_payment_attempts;
