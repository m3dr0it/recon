CREATE TABLE IF NOT EXISTS ipay_payments (
    id                BIGSERIAL PRIMARY KEY,
    created_at        TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ,
    deleted_at        TIMESTAMPTZ,
    payment_date      TIMESTAMPTZ,
    trans_id          VARCHAR(50),
    merchant_ref_no   VARCHAR(50),
    merchant_code     VARCHAR(20),
    merchant_name     VARCHAR(100),
    payment_method    VARCHAR(50),
    payment_category  VARCHAR(50),
    card_type         VARCHAR(50),
    user_name         VARCHAR(100),
    prod_desc         VARCHAR(255),
    remark            TEXT,
    terminal_id       VARCHAR(50),
    original_currency VARCHAR(10),
    forex_rate        NUMERIC(15, 6),
    original_amount   NUMERIC(15, 2),
    amount            NUMERIC(15, 2),
    discount          NUMERIC(15, 2),
    finance           NUMERIC(15, 2),
    gst               NUMERIC(15, 2),
    commission        NUMERIC(15, 2),
    total             NUMERIC(15, 2),
    status            VARCHAR(20),
    payment_notice    VARCHAR(255)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ipay_payments_trans_id ON ipay_payments (trans_id);
CREATE INDEX IF NOT EXISTS idx_ipay_payments_deleted_at ON ipay_payments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_ipay_payments_payment_date ON ipay_payments (payment_date);
CREATE INDEX IF NOT EXISTS idx_ipay_payments_merchant_ref_no ON ipay_payments (merchant_ref_no);
CREATE INDEX IF NOT EXISTS idx_ipay_payments_status ON ipay_payments (status);
