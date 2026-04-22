-- +goose Up

-- =========================
-- ТРИГГЕР: контроль типа устройства при вписывании в журнал
-- =========================
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION check_device_matches_journal()
RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM journals j
        JOIN journal_type_device_type jdt ON jdt.journal_type = j.journal_type
        WHERE j.id = NEW.journal_id
          AND EXISTS (
              SELECT 1 FROM devices d
              WHERE d.id          = NEW.device_id
                AND d.device_type = jdt.device_type
          )
    ) THEN
        RAISE EXCEPTION
            'Тип устройства не соответствует типу журнала (journal_id=%, device_id=%)',
            NEW.journal_id, NEW.device_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
 
CREATE TRIGGER trg_check_device_journal_type
    BEFORE INSERT OR UPDATE ON journal_entries
    FOR EACH ROW EXECUTE FUNCTION check_device_matches_journal();

-- =========================
-- ФУНКЦИИ РЕГИСТРАЦИИ УСТРОЙСТВ
-- =========================
 
-- Регистрация МНИ. Возвращает id созданного устройства.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION register_mni(
    p_journal_id           INT,
    p_entry_number         INT,
    p_employee_id          INT,
    p_serial_number        TEXT,
    p_name                 TEXT,
    p_old_inventory_number TEXT DEFAULT NULL
) RETURNS INT AS $$
DECLARE
    v_device_id INT;
BEGIN
    INSERT INTO devices (device_type, serial_number)
    VALUES ('MNI', p_serial_number)
    RETURNING id INTO v_device_id;
 
    INSERT INTO mni_devices (device_id, name, old_inventory_number)
    VALUES (v_device_id, p_name, p_old_inventory_number);
 
    INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id)
    VALUES (p_journal_id, p_entry_number, v_device_id, p_employee_id);
 
    RETURN v_device_id;

EXCEPTION WHEN OTHERS THEN
    RAISE;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION register_zmni(
    p_journal_id     INT,
    p_entry_number   INT,
    p_employee_id    INT,
    p_serial_number  TEXT,
    p_factory_number TEXT DEFAULT NULL,
    p_pin            INT  DEFAULT NULL,
    p_password       TEXT DEFAULT NULL
) RETURNS INT AS $$
DECLARE
    v_device_id INT;
BEGIN
    INSERT INTO devices (device_type, serial_number)
    VALUES ('ZMNI', p_serial_number)
    RETURNING id INTO v_device_id;
 
    INSERT INTO zmni_devices (device_id, factory_number, pin, password)
    VALUES (v_device_id, p_factory_number, p_pin, p_password);
 
    INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id)
    VALUES (p_journal_id, p_entry_number, v_device_id, p_employee_id);
 
    RETURN v_device_id;
 
EXCEPTION WHEN OTHERS THEN
    RAISE;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION register_disk(
    p_journal_id    INT,
    p_entry_number  INT,
    p_employee_id   INT,
    p_serial_number TEXT,
    p_disk_type     TEXT,
    p_secrecy_level TEXT DEFAULT NULL
) RETURNS INT AS $$
DECLARE
    v_device_id INT;
BEGIN
    INSERT INTO devices (device_type, serial_number)
    VALUES ('DISK', p_serial_number)
    RETURNING id INTO v_device_id;
 
    INSERT INTO disk_devices (device_id, disk_type, secrecy_level)
    VALUES (v_device_id, p_disk_type, p_secrecy_level);
 
    INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id)
    VALUES (p_journal_id, p_entry_number, v_device_id, p_employee_id);
 
    RETURN v_device_id;
 
EXCEPTION WHEN OTHERS THEN
    RAISE;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down

DROP TRIGGER IF EXISTS trg_check_device_journal_type ON journal_entries;
DROP FUNCTION IF EXISTS check_device_matches_journal();
DROP FUNCTION IF EXISTS register_mni(INT, INT, INT, TEXT, TEXT, TEXT);
DROP FUNCTION IF EXISTS register_zmni(INT, INT, INT, TEXT, TEXT, INT, TEXT);
DROP FUNCTION IF EXISTS register_disk(INT, INT, INT, TEXT, TEXT, TEXT);
