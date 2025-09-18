ALTER TABLE purchase
ADD COLUMN amount REAL,
ADD COLUMN currency VARCHAR(255),
ADD COLUMN invoice_type VARCHAR(255),
ADD COLUMN crypto_invoice_id BIGINT,
ADD COLUMN crypto_invoice_url VARCHAR(255),
ADD COLUMN yookasa_url VARCHAR(255),
ADD COLUMN yookasa_id UUID;
