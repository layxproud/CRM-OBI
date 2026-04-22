-- +goose Up

-- =========================
-- 0. БАЗОВЫЙ VIEW — все устройства
-- =========================
-- Используется как основа для остальных view.
-- Содержит полную информацию по каждой записи журнала.
 
CREATE VIEW v_devices AS
SELECT
    je.id                                              AS journal_entry_id,
    j.id                                               AS journal_id,
    j.name                                             AS journal_name,
    j.journal_number,
    j.journal_type,
    je.entry_number,
    j.journal_number || '/' || je.entry_number         AS accounting_number,
 
    d.id                                               AS device_id,
    d.device_type,
    d.serial_number,
    d.status,
    ds.description                                     AS status_description,
 
    e.id                                               AS employee_id,
    e.last_name,
    dep.id                                             AS department_id,
    dep.name                                           AS department_name,
 
    je.registered_at,
    je.signed,
 
    -- МНИ-поля (NULL для других типов)
    m.name                                             AS mni_name,
    m.old_inventory_number,
 
    -- ЗМНИ-поля (NULL для других типов)
    z.factory_number,
    z.pin,
    z.password,
 
    -- Диск-поля (NULL для других типов)
    dk.disk_type,
    dk.secrecy_level
 
FROM journal_entries je
JOIN journals      j   ON j.id     = je.journal_id
JOIN devices       d   ON d.id     = je.device_id
JOIN device_statuses ds ON ds.code = d.status
JOIN employees     e   ON e.id     = je.employee_id
JOIN departments   dep ON dep.id   = e.department_id
 
LEFT JOIN mni_devices  m  ON m.device_id  = d.id
LEFT JOIN zmni_devices z  ON z.device_id  = d.id
LEFT JOIN disk_devices dk ON dk.device_id = d.id;
 
 
-- =========================
-- 1. Активные устройства — главный экран
-- =========================
-- Устройства, которые сейчас на руках у сотрудников.
-- Основной view для пользователей (viewer).
 
CREATE VIEW v_active_devices AS
SELECT * FROM v_devices
WHERE status = 'ACTIVE';
 
 
-- =========================
-- 2. Устройства в ожидании выдачи
-- =========================
-- Зарегистрированы, но ещё не подписаны и не выданы.
-- Нужен администратору для контроля незакрытых регистраций.
 
CREATE VIEW v_ready_devices AS
SELECT * FROM v_devices
WHERE status = 'READY';
 
 
-- =========================
-- 3. Сводка по сотруднику
-- =========================
-- Сколько устройств у каждого сотрудника и в каком статусе.
-- Используется для поиска по фамилии и отделу.
 
CREATE VIEW v_employee_devices AS
SELECT
    employee_id,
    last_name,
    department_id,
    department_name,
    COUNT(*) FILTER (WHERE status = 'ACTIVE') AS active_count,
    COUNT(*) FILTER (WHERE status = 'READY')  AS ready_count,
    json_agg(
        json_build_object(
            'accounting_number', accounting_number,
            'device_type',       device_type,
            'status',            status,
            'status_description', status_description
        ) ORDER BY accounting_number
    ) AS devices
FROM v_devices
GROUP BY employee_id, last_name, department_id, department_name;
 
 
-- =========================
-- 4. Сводка по журналу
-- =========================
-- Список журналов с количеством записей.
-- Нужен администратору на странице управления журналами.
-- last_entry_number удобен для автоподстановки следующего номера.
 
CREATE VIEW v_journal_summary AS
SELECT
    j.id,
    j.name,
    j.journal_number,
    j.journal_type,
    jt.description                                              AS journal_type_description,
    COUNT(je.id)                                                AS total_entries,
    COUNT(je.id) FILTER (WHERE d.status = 'ACTIVE')            AS active_entries,
    COUNT(je.id) FILTER (WHERE d.status = 'READY')             AS ready_entries,
    COALESCE(MAX(je.entry_number), 0)                           AS last_entry_number
FROM journals j
JOIN journal_types jt     ON jt.code     = j.journal_type
LEFT JOIN journal_entries je ON je.journal_id = j.id
LEFT JOIN devices d          ON d.id          = je.device_id
GROUP BY j.id, j.name, j.journal_number, j.journal_type, jt.description;
 
 
-- =========================
-- 5. Устройства-сироты
-- =========================
-- Устройства, которые есть в таблице devices,
-- но не привязаны ни к одной записи журнала.
-- Сигнализирует об ошибке при импорте данных.
 
CREATE VIEW v_orphan_devices AS
SELECT d.*
FROM devices d
LEFT JOIN journal_entries je ON je.device_id = d.id
WHERE je.id IS NULL;
 
 
-- =========================
-- 6. Неподписанные активные записи
-- =========================
-- Устройства со статусом ACTIVE, но без подписи сотрудника.
-- Напоминание администратору о незавершённых операциях.
 
CREATE VIEW v_unsigned_entries AS
SELECT * FROM v_active_devices
WHERE signed = FALSE;

-- +goose Down

DROP VIEW IF EXISTS v_unsigned_entries;
DROP VIEW IF EXISTS v_orphan_devices;
DROP VIEW IF EXISTS v_journal_summary;
DROP VIEW IF EXISTS v_employee_devices;
DROP VIEW IF EXISTS v_ready_devices;
DROP VIEW IF EXISTS v_active_devices;
DROP VIEW IF EXISTS v_devices;
