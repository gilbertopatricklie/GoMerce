-- +goose Up

CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL UNIQUE
        REFERENCES orders(id) ON DELETE RESTRICT,

    amount BIGINT NOT NULL CHECK (amount >= 0),

    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (
            status IN ('pending', 'success', 'failed', 'expired')
        ),

    payment_method VARCHAR(50) NOT NULL DEFAULT 'simulation',

    paid_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_status ON payments(status);


-- +goose Down

DROP TABLE IF EXISTS payments;