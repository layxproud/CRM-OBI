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

-- +goose Down

DROP TRIGGER IF EXISTS trg_check_device_journal_type ON journal_entries;
DROP FUNCTION IF EXISTS check_device_matches_journal();