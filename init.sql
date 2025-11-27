-- Создаем таблицу, если она не существует
CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    fio VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    city VARCHAR(100)
    );

INSERT INTO employees (fio, phone, city)
VALUES
    ('Иванов Иван Иванович', '+79001112233', 'Москва'),
    ('Петров Петр Петрович', '+79004445566', 'Санкт-Петербург'),
    ('Саматова Алина', '+77011234567', 'Алматы')
    ON CONFLICT DO NOTHING;