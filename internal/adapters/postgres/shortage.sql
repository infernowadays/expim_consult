-- Поступления за день предшествуют всем продажам, поэтому достаточно
-- проверить остаток на конец каждого дня, в том числе после даты новой продажи.
WITH daily AS (
    SELECT day, sum(CASE kind WHEN 'receipt' THEN qty ELSE -qty END) AS delta
    FROM operations
    WHERE product_id = $1
    GROUP BY day
), balances AS (
    SELECT day, sum(delta) OVER (ORDER BY day) AS qty
    FROM daily
)
SELECT p.name, to_char(b.day, 'YYYY-MM-DD'), -b.qty
FROM balances b JOIN products p ON p.id = $1
WHERE b.qty < 0
ORDER BY b.day
LIMIT 1;
