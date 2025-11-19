-- Create stocks table
CREATE TABLE IF NOT EXISTS stocks (
    stock_id BIGSERIAL PRIMARY KEY,
    stock_name VARCHAR(255) NOT NULL,
    stock_price NUMERIC(10, 2) NOT NULL,
    stock_quantity BIGINT NOT NULL,
    company VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create index on stock_name for faster lookups
CREATE INDEX IF NOT EXISTS idx_stocks_stock_name ON stocks(stock_name);

-- Create index on company for faster lookups
CREATE INDEX IF NOT EXISTS idx_stocks_company ON stocks(company);

