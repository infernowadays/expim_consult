-- The internal SKU belongs to the product. Vendor codes stay in product_codes.
ALTER TABLE products ADD COLUMN sku text, ADD COLUMN version bigint NOT NULL DEFAULT 0;
UPDATE products SET sku = 'EXP-' || id;
ALTER TABLE products
    ALTER COLUMN sku SET NOT NULL,
    ALTER COLUMN version SET DEFAULT 1,
    ADD CONSTRAINT valid_sku CHECK (char_length(btrim(sku)) BETWEEN 1 AND 48);

CREATE UNIQUE INDEX products_sku_unique ON products (lower(sku));
CREATE UNIQUE INDEX products_name_unique ON products (lower(name));
