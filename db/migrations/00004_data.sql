-- +goose Up

INSERT INTO departments (name) VALUES
    ('ИТ'),
    ('Безопасность')
ON CONFLICT (name) DO NOTHING;

-- сотрудники
INSERT INTO employees (department_id, last_name) VALUES
    (1, 'Иванов'),
    (1, 'Петров'),
    (2, 'Сидоров')
ON CONFLICT DO NOTHING;

-- журналы
INSERT INTO journals (name, journal_number, journal_type) VALUES
    ('НС флешки', '10/100', 'NS_MNI'),
    ('ЗМНИ', '10/200', 'ZMNI'),
    ('Диски', '10/300', 'DISK')
ON CONFLICT (journal_number) DO NOTHING;

-- +goose Down

DELETE FROM journals WHERE journal_number IN ('10/100', '10/200', '10/300');
DELETE FROM employees WHERE last_name IN ('Иванов', 'Петров', 'Сидоров');
DELETE FROM departments WHERE name IN ('ИТ', 'Безопасность');
