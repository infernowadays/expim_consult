-- Older installations already have these rows from 002_demo.sql.
INSERT INTO markets(code, name) VALUES ('Ozon', 'Ozon'), ('WB', 'Wildberries')
ON CONFLICT (code) DO NOTHING;
