-- +goose Up
 
-- Отделы
INSERT INTO departments (name) VALUES
    ('Отдел информационной безопасности'),
    ('Отдел разработки'),
    ('Бухгалтерия');
 
-- Сотрудники
INSERT INTO employees (department_id, last_name) VALUES
    (1, 'Иванов'),
    (1, 'Петров'),
    (2, 'Сидоров'),
    (3, 'Козлова');
 
-- Журналы (по одному на каждый тип)
INSERT INTO journals (name, journal_number, journal_type) VALUES
    ('Журнал учёта НС МНИ',  '10/001', 'NS_MNI'),
    ('Журнал учёта ДСП МНИ', '10/002', 'DSP_MNI'),
    ('Журнал учёта ЗМНИ',    '10/003', 'ZMNI'),
    ('Журнал учёта дисков',  '10/004', 'DISK');
 
-- Администратор системы
-- Пароль: 'password' — сменить перед деплоем в продакшен
INSERT INTO users (username, password_hash, role)
VALUES ('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin');
 
-- =========================
-- Тестовые устройства
-- =========================
-- Паттерн: три CTE в одном запросе.
-- dev — вставляет в devices и возвращает id,
-- sub — вставляет в таблицу подтипа используя id из dev,
-- финальный INSERT — вставляет journal_entry.
-- Никаких хардкодов id и отдельных SELECT по serial_number.
 
-- МНИ #1: Иванов, ACTIVE, подписано → учётный номер 10/001/1
WITH dev AS (
    INSERT INTO devices (device_type, serial_number, status)
    VALUES ('MNI', 'SN-MNI-001', 'ACTIVE')
    RETURNING id
),
sub AS (
    INSERT INTO mni_devices (device_id, name, old_inventory_number)
    SELECT id, 'Флешка Kingston 32GB', 'ИНВ-2021-001' FROM dev
)
INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id, signed)
SELECT 1, 1, id, 1, TRUE FROM dev;
 
-- МНИ #2: Петров, READY, не подписано → учётный номер 10/001/2
WITH dev AS (
    INSERT INTO devices (device_type, serial_number, status)
    VALUES ('MNI', 'SN-MNI-002', 'READY')
    RETURNING id
),
sub AS (
    INSERT INTO mni_devices (device_id, name, old_inventory_number)
    SELECT id, 'Флешка SanDisk 64GB', NULL FROM dev
)
INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id, signed)
SELECT 1, 2, id, 2, FALSE FROM dev;
 
-- ЗМНИ #1: Сидоров, ACTIVE → учётный номер 10/003/1
WITH dev AS (
    INSERT INTO devices (device_type, serial_number, status)
    VALUES ('ZMNI', 'SN-ZMNI-001', 'ACTIVE')
    RETURNING id
),
sub AS (
    INSERT INTO zmni_devices (device_id, factory_number, pin, password)
    SELECT id, 'FACT-2023-042', 1234, 'secret' FROM dev
)
INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id, signed)
SELECT 3, 1, id, 3, TRUE FROM dev;
 
-- Диск #1: Козлова, ACTIVE, гриф ДСП → учётный номер 10/004/1
WITH dev AS (
    INSERT INTO devices (device_type, serial_number, status)
    VALUES ('DISK', 'SN-DISK-001', 'ACTIVE')
    RETURNING id
),
sub AS (
    INSERT INTO disk_devices (device_id, disk_type, secrecy_level)
    SELECT id, 'DVD-R', 'DSP' FROM dev
)
INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id, signed)
SELECT 4, 1, id, 4, TRUE FROM dev;
 
-- МНИ #3: Иванов, WRITTEN_OFF → учётный номер 10/001/3
-- Проверяет что поиск по учётному номеру (v_devices) находит любой статус,
-- а поиск по фамилии (v_active_devices) это устройство НЕ возвращает.
WITH dev AS (
    INSERT INTO devices (device_type, serial_number, status)
    VALUES ('MNI', 'SN-MNI-003', 'WRITTEN_OFF')
    RETURNING id
),
sub AS (
    INSERT INTO mni_devices (device_id, name, old_inventory_number)
    SELECT id, 'Флешка старая', 'ИНВ-2019-007' FROM dev
)
INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id, signed)
SELECT 1, 3, id, 1, TRUE FROM dev;
 
-- +goose Down
DELETE FROM journal_entries;
DELETE FROM mni_devices;
DELETE FROM zmni_devices;
DELETE FROM disk_devices;
DELETE FROM devices;
DELETE FROM journals;
DELETE FROM employees;
DELETE FROM departments;
DELETE FROM users;
