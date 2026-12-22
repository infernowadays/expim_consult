-- Для FIFO нужны предшествующие движения. Начало периода применяет аналитика.
SELECT o.id, to_char(o.day,'YYYY-MM-DD'), o.product_id, p.name,
       o.kind, COALESCE(o.market,''), o.qty, o.price,
       o.commission, o.logistics, o.ads
FROM operations o JOIN products p ON p.id=o.product_id
WHERE o.day <= $1::date
ORDER BY o.day, CASE o.kind WHEN 'receipt' THEN 0 ELSE 1 END, o.id;
