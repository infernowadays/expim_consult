INSERT INTO products(name, sku, version)
VALUES ('Товар А', 'EXP-1', 0), ('Товар Б', 'EXP-2', 0);

INSERT INTO product_codes(source, sku, product_id)
SELECT codes.source, codes.external_sku, p.id
FROM (VALUES
    ('ozon', 'OZ-A', 'EXP-1'), ('ozon', 'OZ-B', 'EXP-2'),
    ('wb',   'WB-A', 'EXP-1'), ('wb',   'WB-B', 'EXP-2'),
    ('1c', 'ERP-A', 'EXP-1'), ('1c', 'ERP-B', 'EXP-2'),
    ('moysklad', 'ERP-A', 'EXP-1'), ('moysklad', 'ERP-B', 'EXP-2'),
    ('custom-erp', 'ERP-A', 'EXP-1'), ('custom-erp', 'ERP-B', 'EXP-2')
) AS codes(source, external_sku, sku)
JOIN products p ON p.sku = codes.sku;
