-- Миграция 002: журнал наработки (operation_logs) и 6 аналитических SQL-представлений (VIEW)

INSERT INTO operation_logs (id, medical_device_uuid, operation_date, operating_hours, operator_employee_uuid, notes, created_at, updated_at) VALUES
('31000000-0000-4000-8000-000000000001', 'e1000000-0000-4000-8000-000000000001', CURRENT_DATE - INTERVAL '25 days', 6.5, 'c1000000-0000-4000-8000-000000000004', 'Плановый амбулаторный приём ЭКГ (18 пациентов)', NOW(), NOW()),
('31000000-0000-4000-8000-000000000002', 'e1000000-0000-4000-8000-000000000001', CURRENT_DATE - INTERVAL '12 days', 7.0, 'c1000000-0000-4000-8000-000000000004', 'Диспансеризация, снятие ЭКГ покоя', NOW(), NOW()),
('31000000-0000-4000-8000-000000000003', 'e1000000-0000-4000-8000-000000000001', CURRENT_DATE - INTERVAL '3 days', 5.5, 'c1000000-0000-4000-8000-000000000004', 'Консультативные исследования в ОФД', NOW(), NOW()),
('31000000-0000-4000-8000-000000000004', 'e1000000-0000-4000-8000-000000000002', CURRENT_DATE - INTERVAL '40 days', 4.5, 'c1000000-0000-4000-8000-000000000004', 'ЭКГ-мониторинг перед направлением на поверку', NOW(), NOW()),
('31000000-0000-4000-8000-000000000005', 'e1000000-0000-4000-8000-000000000003', CURRENT_DATE - INTERVAL '18 days', 8.0, 'c1000000-0000-4000-8000-000000000007', 'Суточная регистрация кардиологических больных', NOW(), NOW()),
('31000000-0000-4000-8000-000000000006', 'e1000000-0000-4000-8000-000000000003', CURRENT_DATE - INTERVAL '5 days', 7.5, 'c1000000-0000-4000-8000-000000000007', 'Нагрузочные пробы в кардиологии', NOW(), NOW()),
('31000000-0000-4000-8000-000000000007', 'e1000000-0000-4000-8000-000000000004', CURRENT_DATE - INTERVAL '14 days', 3.5, 'c1000000-0000-4000-8000-000000000010', 'Утренний обход педиатрического отделения', NOW(), NOW()),
('31000000-0000-4000-8000-000000000008', 'e1000000-0000-4000-8000-000000000005', CURRENT_DATE - INTERVAL '9 days', 6.0, 'c1000000-0000-4000-8000-000000000007', 'Измерение АД на посту №1 кардиологии', NOW(), NOW()),
('31000000-0000-4000-8000-000000000009', 'e1000000-0000-4000-8000-000000000006', CURRENT_DATE - INTERVAL '7 days', 24.0, 'c1000000-0000-4000-8000-000000000005', 'Круглосуточный мониторинг SpO2 в ОРИТ', NOW(), NOW()),
('31000000-0000-4000-8000-000000000010', 'e1000000-0000-4000-8000-000000000006', CURRENT_DATE - INTERVAL '2 days', 24.0, 'c1000000-0000-4000-8000-000000000005', 'Суточное дежурство, палата 301', NOW(), NOW()),
('31000000-0000-4000-8000-000000000011', 'e1000000-0000-4000-8000-000000000008', CURRENT_DATE - INTERVAL '20 days', 24.0, 'c1000000-0000-4000-8000-000000000005', 'Непрерывный мониторинг послеоперационного пациента', NOW(), NOW()),
('31000000-0000-4000-8000-000000000012', 'e1000000-0000-4000-8000-000000000008', CURRENT_DATE - INTERVAL '10 days', 24.0, 'c1000000-0000-4000-8000-000000000005', 'Мониторинг жизненных показателей ОРИТ 302', NOW(), NOW()),
('31000000-0000-4000-8000-000000000013', 'e1000000-0000-4000-8000-000000000008', CURRENT_DATE - INTERVAL '1 day', 18.5, 'c1000000-0000-4000-8000-000000000005', 'Дневная и ночная смена ОРИТ', NOW(), NOW()),
('31000000-0000-4000-8000-000000000014', 'e1000000-0000-4000-8000-000000000009', CURRENT_DATE - INTERVAL '16 days', 24.0, 'c1000000-0000-4000-8000-000000000005', 'Инвазивный мониторинг гемодинамики', NOW(), NOW()),
('31000000-0000-4000-8000-000000000015', 'e1000000-0000-4000-8000-000000000011', CURRENT_DATE - INTERVAL '21 days', 9.0, 'c1000000-0000-4000-8000-000000000006', 'Биохимические панели (140 проб)', NOW(), NOW()),
('31000000-0000-4000-8000-000000000016', 'e1000000-0000-4000-8000-000000000011', CURRENT_DATE - INTERVAL '8 days', 8.5, 'c1000000-0000-4000-8000-000000000006', 'Срочные анализы КДЛ', NOW(), NOW()),
('31000000-0000-4000-8000-000000000017', 'e1000000-0000-4000-8000-000000000011', CURRENT_DATE - INTERVAL '2 days', 9.5, 'c1000000-0000-4000-8000-000000000012', 'Плановая смена КДЛ, контроль качества сывороток', NOW(), NOW()),
('31000000-0000-4000-8000-000000000018', 'e1000000-0000-4000-8000-000000000012', CURRENT_DATE - INTERVAL '15 days', 7.5, 'c1000000-0000-4000-8000-000000000012', 'Анализы липидного профиля', NOW(), NOW()),
('31000000-0000-4000-8000-000000000019', 'e1000000-0000-4000-8000-000000000013', CURRENT_DATE - INTERVAL '6 days', 4.0, 'c1000000-0000-4000-8000-000000000010', 'Термометрия в приёмном покое', NOW(), NOW()),
('31000000-0000-4000-8000-000000000020', 'e1000000-0000-4000-8000-000000000014', CURRENT_DATE - INTERVAL '11 days', 3.0, 'c1000000-0000-4000-8000-000000000009', 'Контроль температуры перед процедурами ФТО', NOW(), NOW()),
('31000000-0000-4000-8000-000000000021', 'e1000000-0000-4000-8000-000000000015', CURRENT_DATE - INTERVAL '13 days', 4.5, 'c1000000-0000-4000-8000-000000000010', 'Антропометрия детей в кабинете 201', NOW(), NOW()),
('31000000-0000-4000-8000-000000000022', 'e1000000-0000-4000-8000-000000000017', CURRENT_DATE - INTERVAL '19 days', 5.0, 'c1000000-0000-4000-8000-000000000004', 'Спирометрия пациентов пульмонологического профиля', NOW(), NOW()),
('31000000-0000-4000-8000-000000000023', 'e1000000-0000-4000-8000-000000000017', CURRENT_DATE - INTERVAL '4 days', 5.5, 'c1000000-0000-4000-8000-000000000004', 'Бронходилатационные тесты в ОФД', NOW(), NOW()),
('31000000-0000-4000-8000-000000000024', 'e1000000-0000-4000-8000-000000000019', CURRENT_DATE - INTERVAL '10 days', 6.5, 'c1000000-0000-4000-8000-000000000008', 'Дозиметрический контроль рентген-кабинета №1', NOW(), NOW()),
('31000000-0000-4000-8000-000000000025', 'e1000000-0000-4000-8000-000000000020', CURRENT_DATE - INTERVAL '5 days', 8.0, 'c1000000-0000-4000-8000-000000000008', 'Радиационный контроль КТ-исследований', NOW(), NOW()),
('31000000-0000-4000-8000-000000000026', 'e1000000-0000-4000-8000-000000000021', CURRENT_DATE - INTERVAL '12 days', 16.0, 'c1000000-0000-4000-8000-000000000005', 'Дозированная инфузия вазопрессоров в ОРИТ', NOW(), NOW()),
('31000000-0000-4000-8000-000000000027', 'e1000000-0000-4000-8000-000000000021', CURRENT_DATE - INTERVAL '3 days', 14.0, 'c1000000-0000-4000-8000-000000000005', 'Инфузионная терапия, палата 301', NOW(), NOW()),
('31000000-0000-4000-8000-000000000028', 'e1000000-0000-4000-8000-000000000023', CURRENT_DATE - INTERVAL '9 days', 4.5, 'c1000000-0000-4000-8000-000000000004', 'Тональная аудиометрия, 12 приёмов', NOW(), NOW()),
('31000000-0000-4000-8000-000000000029', 'e1000000-0000-4000-8000-000000000024', CURRENT_DATE - INTERVAL '14 days', 12.0, 'c1000000-0000-4000-8000-000000000007', 'Временная ЭКС в блоке интенсивной терапии', NOW(), NOW()),
('31000000-0000-4000-8000-000000000030', 'e1000000-0000-4000-8000-000000000024', CURRENT_DATE - INTERVAL '2 days', 10.5, 'c1000000-0000-4000-8000-000000000007', 'Послеоперационная стимуляция, 401 палата', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- 1. Полные сведения о приборах (с типом, статусом, отделением и ответственным)
CREATE OR REPLACE VIEW v_devices_full AS
SELECT
    md.id AS device_id,
    md.inventory_number,
    md.serial_number,
    md.manufacturer,
    md.model_name,
    md.reg_certificate,
    md.measurement_range,
    md.accuracy_class,
    md.purchase_date,
    md.cost,
    md.lifespan_years,
    dt.id AS device_type_id,
    dt.name AS device_type_name,
    dt.gosreestr_number,
    dt.risk_class,
    dt.verification_interval_months,
    dt.maintenance_interval_months,
    dt.measurable_units,
    ds.status AS lifecycle_status,
    ds.department_uuid AS department_id,
    d.name AS department_name,
    d.code AS department_code,
    ds.room_number,
    ds.responsible_employee_uuid AS responsible_employee_id,
    TRIM(CONCAT_WS(' ', p.last_name, p.first_name, p.middle_name)) AS responsible_person
FROM medical_devices md
JOIN device_types dt ON dt.id = md.device_type_uuid AND dt.deleted_at IS NULL
JOIN device_statuses ds ON ds.medical_device_uuid = md.id AND ds.deleted_at IS NULL
JOIN departments d ON d.id = ds.department_uuid AND d.deleted_at IS NULL
LEFT JOIN employees e ON e.id = ds.responsible_employee_uuid AND e.deleted_at IS NULL
LEFT JOIN people p ON p.id = e.person_uuid AND p.deleted_at IS NULL
WHERE md.deleted_at IS NULL;

-- 2. Суммарное время наработки каждого активного прибора
CREATE OR REPLACE VIEW v_devices_operating_time AS
SELECT
    v.device_id,
    v.inventory_number,
    v.serial_number,
    v.model_name,
    v.device_type_id,
    v.device_type_name,
    v.department_id,
    v.department_name,
    COUNT(ol.id) AS sessions_count,
    ROUND(COALESCE(SUM(ol.operating_hours), 0)::numeric, 2)::float8 AS total_hours,
    MIN(ol.operation_date) AS first_record_date,
    MAX(ol.operation_date) AS last_record_date
FROM v_devices_full v
LEFT JOIN operation_logs ol ON ol.medical_device_uuid = v.device_id AND ol.deleted_at IS NULL
WHERE v.lifecycle_status <> 'decommissioned'
GROUP BY
    v.device_id, v.inventory_number, v.serial_number, v.model_name,
    v.device_type_id, v.device_type_name, v.department_id, v.department_name;

-- 3. Сводные сведения о поверках
CREATE OR REPLACE VIEW v_devices_verifications AS
SELECT
    vh.id AS verification_id,
    v.device_id,
    v.inventory_number,
    v.serial_number,
    v.model_name,
    v.device_type_name,
    v.gosreestr_number,
    v.department_name,
    vh.verification_date,
    (vh.verification_date + (v.verification_interval_months || ' months')::interval)::timestamp AS next_verification_date,
    vh.verification_type,
    vh.result,
    vh.certificate_number,
    vh.verifying_organization,
    TRIM(CONCAT_WS(' ', p.last_name, p.first_name, p.middle_name)) AS verified_by_person
FROM verification_histories vh
JOIN v_devices_full v ON v.device_id = vh.medical_device_uuid
JOIN employees e ON e.id = vh.verified_by_employee_uuid AND e.deleted_at IS NULL
JOIN people p ON p.id = e.person_uuid AND p.deleted_at IS NULL
WHERE vh.deleted_at IS NULL;

-- 4. Приборы, находящиеся на поверке в данный момент
CREATE OR REPLACE VIEW v_devices_in_verification AS
SELECT
    v.device_id,
    v.inventory_number,
    v.serial_number,
    v.model_name,
    v.device_type_id,
    v.device_type_name,
    v.gosreestr_number,
    v.department_id,
    v.department_name,
    COALESCE(v.room_number, '') AS room_number,
    COALESCE(NULLIF(v.responsible_person, ''), 'Не назначен') AS responsible_person,
    MAX(vh.verification_date) AS last_verification_date
FROM v_devices_full v
LEFT JOIN verification_histories vh
    ON vh.medical_device_uuid = v.device_id AND vh.deleted_at IS NULL
WHERE v.lifecycle_status = 'on_verification'
GROUP BY
    v.device_id, v.inventory_number, v.serial_number, v.model_name,
    v.device_type_id, v.device_type_name, v.gosreestr_number,
    v.department_id, v.department_name, v.room_number, v.responsible_person;

-- 5. Оборудование в разрезе материально ответственных сотрудников
CREATE OR REPLACE VIEW v_devices_by_responsible AS
SELECT
    e.id AS employee_id,
    TRIM(CONCAT_WS(' ', p.last_name, p.first_name, p.middle_name)) AS full_name,
    e.position,
    d.id AS department_id,
    d.name AS department_name,
    e.qualification_cert,
    COUNT(v.device_id) AS assigned_devices_count,
    COALESCE(STRING_AGG(v.model_name || ' (' || v.inventory_number || ')', ', ' ORDER BY v.inventory_number), '—') AS assigned_devices
FROM employees e
JOIN people p ON p.id = e.person_uuid AND p.deleted_at IS NULL
JOIN departments d ON d.id = e.department_uuid AND d.deleted_at IS NULL
LEFT JOIN v_devices_full v ON v.responsible_employee_id = e.id
WHERE e.deleted_at IS NULL AND e.status = 'active'
GROUP BY e.id, p.last_name, p.first_name, p.middle_name, e.position, d.id, d.name, e.qualification_cert;

-- 6. Технические и метрологические характеристики приборов
CREATE OR REPLACE VIEW v_devices_specifications AS
SELECT
    v.device_id,
    v.inventory_number,
    v.serial_number,
    v.device_type_id,
    v.device_type_name,
    v.gosreestr_number,
    v.risk_class,
    v.manufacturer,
    v.model_name,
    v.reg_certificate,
    v.measurement_range,
    v.accuracy_class,
    ARRAY_TO_STRING(v.measurable_units, ', ') AS measurable_units,
    v.department_id,
    v.department_name
FROM v_devices_full v;
