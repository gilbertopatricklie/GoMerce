
-- +goose Up
CREATE TABLE payment_webhook_events (
    id BIGSERIAL PRIMARY KEY,
    event_id VARCHAR(255) NOT NULL UNIQUE,
    event_type VARCHAR(100) NOT NULL,
    order_id BIGINT NOT NULL REFERENCES orders(id),
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'processing' CHECK (status IN ('processing', 'completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE INDEX idx_payment_webhook_order_id
    ON payment_webhook_events(order_id);


-- +goose Down
DROP TABLE IF EXISTS payment_webhook_events;
