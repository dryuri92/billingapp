CREATE EXTENSION IF NOT EXISTS "pgcrypto";
-- Billing table
CREATE TABLE billing (
    billing_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    activity_id TEXT NOT NULL,
    account_name TEXT NOT NULL,
    is_open BOOLEAN NOT NULL DEFAULT TRUE,
    is_total_amount_charged BOOLEAN NOT NULL DEFAULT FALSE,
    close_datetime TIMESTAMPTZ,
    total_amount NUMERIC(12,2) DEFAULT 0.00,
    currency CHAR(3) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Billing Items table
CREATE TABLE billing_item (
    item_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    billing_id UUID NOT NULL REFERENCES billing(billing_id) ON DELETE CASCADE,
    item_name TEXT NOT NULL,
    currency CHAR(3) NOT NULL,
    add_datetime TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    currency_rate NUMERIC(12,4) NOT NULL,
    value NUMERIC(12,2) NOT NULL
);

CREATE OR REPLACE FUNCTION on_update()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_billing_updated
BEFORE UPDATE ON billing
FOR EACH ROW
EXECUTE FUNCTION on_update();

CREATE OR REPLACE FUNCTION recalc_billing_total()
RETURNS TRIGGER AS $$
DECLARE
    target_billing UUID;
BEGIN
    
    target_billing := NEW.billing_id;
    
    -- Update the billing total
    UPDATE billing
    SET total_amount = (
        SELECT COALESCE(SUM(ROUND(value * currency_rate, 2)), 0)
        FROM billing_item
        WHERE billing_id = target_billing
    ),
    is_total_amount_charged = FALSE,
    updated_at = NOW()
    WHERE billing_id = target_billing;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_item_change
AFTER INSERT OR UPDATE OR DELETE ON billing_item
FOR EACH ROW
EXECUTE FUNCTION recalc_billing_total();
