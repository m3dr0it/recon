CREATE TABLE IF NOT EXISTS mpay_transactions (
    id                BIGSERIAL PRIMARY KEY,
    created_at        TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ,
    deleted_at        TIMESTAMPTZ,
    transaction_type  VARCHAR(50),
    payment_type      VARCHAR(100),
    billing_name      VARCHAR(255),
    invoice_no        VARCHAR(100),
    approval_code     VARCHAR(255),
    payment_status    VARCHAR(50),
    payment_date      TIMESTAMPTZ,
    currency          VARCHAR(10),
    amount            NUMERIC(15, 2),
    m_pay_reference_no VARCHAR(100)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_mpay_transactions_invoice_no ON mpay_transactions (invoice_no);
CREATE INDEX IF NOT EXISTS idx_mpay_transactions_deleted_at ON mpay_transactions (deleted_at);
