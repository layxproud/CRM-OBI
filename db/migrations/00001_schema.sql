-- +goose Up

-- =========================
-- СПРАВОЧНИКИ
-- =========================

-- Типы устройств
CREATE TABLE device_types (
	code        TEXT PRIMARY KEY,
	description TEXT NOT NULL
);

INSERT INTO device_types VALUES
    ('MNI', 'МНИ'),
    ('ZMNI', 'ЗМНИ'),
    ('DISK', 'Оптические диски');

-- Типы журналов
CREATE TABLE journal_types (
	code        TEXT PRIMARY KEY,
	description TEXT NOT NULL
);

INSERT INTO journal_types VALUES
    ('MNI', 'МНИ'),
    ('ZMNI', 'ЗМНИ'),
    ('DISK', 'Оптические диски');

-- Типы дисков
CREATE TABLE disk_types (
	code        TEXT PRIMARY KEY,
	description TEXT NOT NULL
);

INSERT INTO disk_types VALUES
    ('CD-R',   'CD-R'),
    ('CD-RW',  'CD-RW'),
    ('DVD-R',  'DVD-R'),
    ('DVD-RW', 'DVD-RW');

-- Соответствие журнал-устройство
CREATE TABLE journal_type_device_type (
    journal_type    TEXT REFERENCES journal_types(code),
    device_type     TEXT REFERENCES device_types(code),
    PRIMARY KEY (journal_type, device_type)
);

INSERT INTO journal_type_device_type VALUES
    ('MNI',  'MNI'),
    ('ZMNI', 'ZMNI'),
    ('DISK', 'DISK');

-- Гриф секретности диска
CREATE TABLE secrecy_levels (
	code        TEXT PRIMARY KEY,
	description TEXT NOT NULL
);

INSERT INTO secrecy_levels VALUES
    ('NS', 'Несекретно'),
    ('DSP', 'Для служебного пользования');

-- Словарь статусов устройства
CREATE TABLE device_statuses (
    code        TEXT PRIMARY KEY,
    description TEXT NOT NULL
);

INSERT INTO device_statuses VALUES
    ('READY',        'Готово к выдаче'),
    ('ACTIVE',       'На руках'),
    ('DESTROYED',    'Уничтожено'),
    ('RETURNED',     'Сдано'),
    ('TRANSFERRED',  'Переучтено за другим номером'),
    ('WRITTEN_OFF',  'Списано');

-- =========================
-- ОСНОВНЫЕ СУЩНОСТИ
-- =========================

CREATE TABLE departments (
    id      SERIAL PRIMARY KEY,
    name    TEXT UNIQUE NOT NULL
);

CREATE TABLE employees (
    id              SERIAL PRIMARY KEY,
    department_id   INT NOT NULL REFERENCES departments(id),
    last_name       TEXT NOT NULL
);

-- Пользователи веб-приложения (не PostgreSQL-роли).
-- role: 'admin' — полный доступ, 'viewer' — только чтение.
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,           -- bcrypt
    role          TEXT NOT NULL CHECK (role IN ('admin', 'viewer')),
    -- Связь с сотрудником. NULL = системный пользователь без привязки к employee.
    employee_id   INT UNIQUE REFERENCES employees(id) ON DELETE SET NULL,
    created_at    TIMESTAMP DEFAULT now()
);

CREATE TABLE journals (
    id              SERIAL PRIMARY KEY,
    name            TEXT NOT NULL,
    journal_number  TEXT UNIQUE NOT NULL, -- например 10/123
    journal_type    TEXT NOT NULL REFERENCES journal_types(code)
);

-- Устройства — общие поля для всех типов носителей.
-- Специфичные поля вынесены в отдельные таблицы ниже.
CREATE TABLE devices (
    id              SERIAL PRIMARY KEY,
    device_type     TEXT NOT NULL REFERENCES device_types(code),
    serial_number   TEXT,
    status          TEXT REFERENCES device_statuses(code) DEFAULT 'READY',
    created_at      TIMESTAMP DEFAULT now()
);

-- Записи в журнале.
-- Одна запись = одно устройство, закреплённое за одним сотрудником.
-- При переписке на другого сотрудника employee_id просто обновляется
CREATE TABLE journal_entries (
    id              SERIAL PRIMARY KEY,
    journal_id      INT NOT NULL REFERENCES journals(id),
    entry_number    INT NOT NULL, -- порядковый номер внутри журнала
    device_id       INT NOT NULL REFERENCES devices(id),
    employee_id     INT NOT NULL REFERENCES employees(id),
    registered_at   TIMESTAMP NOT NULL DEFAULT now(),
    signed          BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (journal_id, entry_number)
);

-- =========================
-- ТИПО-СПЕЦИФИЧНЫЕ ПОЛЯ НОСИТЕЛЕЙ
-- =========================

CREATE TABLE mni_devices (
    device_id               INT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
    name                    TEXT NOT NULL,
    old_inventory_number    TEXT
);

CREATE TABLE zmni_devices (
    device_id      INT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
    factory_number TEXT,
    pin            INT,
    password       TEXT
);
 
CREATE TABLE disk_devices (
    device_id     INT PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
    disk_type     TEXT NOT NULL REFERENCES disk_types(code),
    secrecy_level TEXT REFERENCES secrecy_levels(code)
);

-- =========================
-- ДАННЫЕ ДЛЯ ПОРТАЛА
-- =========================

CREATE TABLE portal_news (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    excerpt TEXT,
    content TEXT,
    created_at TIMESTAMP DEFAULT now()
);

CREATE TABLE portal_documents (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    type TEXT CHECK (type IN ('view', 'download')) NOT NULL,
    link TEXT NOT NULL
);

-- =========================
-- АУДИТ ДАННЫХ
-- =========================
CREATE TABLE audit_log(
    id SERIAL PRIMARY KEY,
    entity TEXT NOT NULL, -- 'device', 'journal_entry'
    entity_id INT NOT NULL, -- id устройства или записи
    action TEXT NOT NULL, -- 'status_changed', 'employee_changed', 'registered', 'signed'
    old_value TEXT,
    new_value TEXT,
    user_id INT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

-- =========================
-- ИНДЕКСЫ
-- =========================
CREATE INDEX idx_journal_entries_journal ON journal_entries(journal_id);
CREATE INDEX idx_journal_entries_employee ON journal_entries(employee_id);
CREATE INDEX idx_journal_entries_device ON journal_entries(device_id);
CREATE INDEX idx_devices_type ON devices(device_type);
CREATE INDEX idx_devices_serial ON devices(serial_number);
CREATE INDEX idx_devices_status ON devices(status);
CREATE INDEX idx_employees_last_name ON employees(last_name);
CREATE INDEX idx_employees_department ON employees(department_id);
CREATE INDEX idx_audit_entity ON audit_log(entity, entity_id);
CREATE INDEX idx_audit_user ON audit_log(user_id);
CREATE INDEX idx_audit_time ON audit_log(created_at);

-- +goose Down
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS portal_documents;
DROP TABLE IF EXISTS portal_news;
DROP TABLE IF EXISTS disk_devices;
DROP TABLE IF EXISTS zmni_devices;
DROP TABLE IF EXISTS mni_devices;
DROP TABLE IF EXISTS journal_entries;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS journals;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;
DROP TABLE IF EXISTS device_statuses;
DROP TABLE IF EXISTS secrecy_levels;
DROP TABLE IF EXISTS disk_types;
DROP TABLE IF EXISTS journal_type_device_type;
DROP TABLE IF EXISTS journal_types;
DROP TABLE IF EXISTS device_types;