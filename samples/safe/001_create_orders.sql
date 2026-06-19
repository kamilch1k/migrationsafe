CREATE TABLE orders (
  id BIGSERIAL PRIMARY KEY,
  external_ref TEXT NOT NULL,
  amount_minor BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX CONCURRENTLY idx_orders_external_ref ON orders (external_ref);

ALTER TABLE orders
  ADD CONSTRAINT orders_external_ref_unique UNIQUE (external_ref);
