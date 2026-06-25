CREATE TABLE IF NOT EXISTS recon_results (
    id                  BIGSERIAL PRIMARY KEY,
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    transid             VARCHAR(100),
    open_item_id        BIGINT,
    mpay_transaction_id BIGINT,
    open_item_amount    NUMERIC(15, 2),
    mpay_amount         NUMERIC(15, 2),
    amount_diff         NUMERIC(15, 2),
    status              VARCHAR(30),
    doc_date            TIMESTAMPTZ,
    payment_date        TIMESTAMPTZ,
    is_fixed            BOOLEAN     DEFAULT FALSE,
    notes               TEXT
);

CREATE INDEX IF NOT EXISTS idx_recon_results_status  ON recon_results (status);
CREATE INDEX IF NOT EXISTS idx_recon_results_transid ON recon_results (transid);
