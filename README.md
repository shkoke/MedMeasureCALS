# MedMeasureCALS — СУБД и CALS-система учёта медицинской измерительной техники

**MedMeasureCALS** — информационная система и реляционная база данных (PostgreSQL + Go + React/Refine) для сквозного сопровождения жизненного цикла (CALS / ИПИ) медицинской измерительной техники в лечебно-профилактическом учреждении (на примере условного **ГБУЗ «Самарская клиническая больница»**): от ввода в эксплуатацию и учёта регистрационных удостоверений до контроля межповерочных интервалов (МПИ), учёта времени наработки, технического обслуживания, ремонтов, расчёта амортизации и формирования PDF-отчётов.

## Нормативная база предметной области

- **Федеральный закон № 102-ФЗ** «Об обеспечении единства измерений» (отнесение медицинских приборов к средствам измерений и обязательность поверки, передача сведений во ФГИС «Аршин»).
- **Приказ Минздрава России № 81н** — перечень медицинских изделий, относящихся к средствам измерений в сфере государственного регулирования.
- **Приказ Минздрава России № 4н** — номенклатурная классификация медицинских изделий по классам потенциального риска применения (`1`, `2а`, `2б`, `3`).
- **ГОСТ Р 57501-2017** / стандарты CALS (ISO 10303 STEP) — единое информационное пространство сопровождения жизненного цикла изделий.

---

## Архитектура системы

Система построена по трёхзвенной архитектуре и полностью контейнеризирована через Docker Compose:

1. **База данных (`PostgreSQL 16`)**:
   - 9 взаимосвязанных таблиц в 3-й нормальной форме (3НФ) с первичными ключами `UUID` (`gen_random_uuid()`), внешними ключами, проверочными ограничениями (`CHECK`), поддержкой мягкого удаления (`deleted_at`) и **6 аналитическими SQL-представлениями (`VIEW`)**.
   - Автоматическая инициализация схемы (`GORM AutoMigrate`) и идемпотентное применение SQL-миграций (`schema_migrations` с контролем MD5-чексуммы).
2. **Бэкенд (`Go 1.24`, `Echo v4`, `GORM`, `go-pdf/fpdf`)**:
   - Обобщённые (generic) CRUD-обработчики с автоматической предзагрузкой связанных сущностей (`Preload`), серверной пагинацией (`X-Total-Count`, `Content-Range`), сортировкой и полнотекстовым поиском (`?q=...`).
   - Модуль аналитических отчётов (`reports`) и серверной генерации PDF-документов: наработка приборов, календарь поверок, амортизация, группы СИ, места установки, характеристики, ответственные лица, приборы на поверке, контроль просроченного ТО.
3. **Фронтенд (`React 19`, `TypeScript`, `Refine`, `Ant Design 5`, `Nginx`)**:
   - Административная панель с единой таблицей/формами CRUD для всех 8 сущностей, дашбордом CALS, светлой/тёмной темой и фильтрацией отчётов по отделениям ЛПУ, типам СИ и периодам.

---

## ER-диаграмма базы данных

```mermaid
erDiagram
    departments ||--o{ employees : "штат отделения"
    people ||--o{ employees : "физлицо -> должность"
    device_types ||--o{ medical_devices : "классификация СИ"
    medical_devices ||--|| device_statuses : "текущий статус и дислокация"
    departments ||--o{ device_statuses : "место эксплуатации"
    employees ||--o{ device_statuses : "материально ответственный"
    medical_devices ||--o{ verification_histories : "история поверок"
    employees ||--o{ verification_histories : "сопровождал поверку"
    medical_devices ||--o{ maintenance_logs : "журнал ТО и ремонтов"
    employees ||--o{ maintenance_logs : "исполнитель ТО"
    medical_devices ||--o{ operation_logs : "журнал наработки"
    employees ||--o{ operation_logs : "оператор СИ"

    departments {
        uuid id PK
        varchar name UK
        varchar code UK
        varchar building
        varchar address
        varchar head_phone
    }

    people {
        uuid id PK
        varchar last_name
        varchar first_name
        varchar middle_name
        timestamp birth_date
        varchar phone
        varchar email UK
    }

    employees {
        uuid id PK
        uuid person_uuid FK
        uuid department_uuid FK
        varchar position
        varchar qualification_cert
        timestamp hire_date
        varchar status "active | on_leave | dismissed"
    }

    device_types {
        uuid id PK
        varchar name UK
        varchar gosreestr_number "№ в Госреестре СИ"
        varchar risk_class "1 | 2a | 2b | 3"
        int verification_interval_months "МПИ (мес.)"
        int maintenance_interval_months "Период ТО (мес.)"
        text_array measurable_units
        text description
    }

    medical_devices {
        uuid id PK
        varchar serial_number UK
        varchar inventory_number UK
        uuid device_type_uuid FK
        varchar manufacturer
        varchar model_name
        varchar reg_certificate "РУ Росздравнадзора"
        varchar measurement_range
        float accuracy_class
        timestamp purchase_date
        float cost
        int lifespan_years
    }

    device_statuses {
        uuid id PK
        uuid medical_device_uuid UK_FK
        varchar status "in_use | on_verification | in_maintenance | in_repair | quarantine | decommissioned"
        uuid department_uuid FK
        varchar room_number
        uuid responsible_employee_uuid FK
    }

    verification_histories {
        uuid id PK
        uuid medical_device_uuid FK
        timestamp verification_date
        varchar verification_type "primary | periodic | extraordinary"
        varchar result "passed | failed"
        varchar certificate_number UK
        varchar verifying_organization
        uuid verified_by_employee_uuid FK
        text notes
    }

    maintenance_logs {
        uuid id PK
        uuid medical_device_uuid FK
        timestamp performed_date
        varchar maintenance_type "commissioning | scheduled_to | calibration | repair | software_update"
        uuid performed_by_employee_uuid FK
        varchar service_organization
        text work_description
        float cost
        varchar result "completed | requires_parts | unrepairable"
    }

    operation_logs {
        uuid id PK
        uuid medical_device_uuid FK
        timestamp operation_date
        float operating_hours
        uuid operator_employee_uuid FK
        text notes
    }
```

### Представления базы данных (SQL VIEW)

Для агрегации и ускорения аналитической отчётности в PostgreSQL создано 6 представлений ([`002_operation_logs_and_views.sql`](back/migrations/002_operation_logs_and_views.sql)):
- `v_devices_full` — сводный реестр приборов с типом, Госреестром, классом риска, статусом, отделением и ответственным;
- `v_devices_operating_time` — суммарная наработка (в часах) и количество рабочих смен по каждому активному прибору;
- `v_devices_verifications` — журнал поверок с вычисленной датой следующей поверки;
- `v_devices_in_verification` — приборы, находящиеся в статусе `on_verification`;
- `v_devices_by_responsible` — закреплённые приборы по материально ответственным сотрудникам;
- `v_devices_specifications` — технические и метрологические характеристики приборов (РУ Росздравнадзора, диапазон, класс точности, единицы измерения).

---

## Бизнес-логика и расчёты CALS

1. **Контроль межповерочных интервалов (МПИ)**:
   - Для каждого не списанного прибора берётся дата последней успешной поверки (`result = 'passed'`) из `verification_histories` (или дата ввода в эксплуатацию `purchase_date`, если поверок ещё не было).
   - К этой дате прибавляется `verification_interval_months` из `device_types`.
   - Приборы автоматически классифицируются на: `overdue` (просрочено), `due_soon` (≤ 14 дней), `ok` (в норме).
2. **Контроль периодичности технического обслуживания (ТО)**:
   - По последней записи в `maintenance_logs` (или `purchase_date`) и полю `maintenance_interval_months` вычисляется дата следующего ТО, количество ремонтов и суммарные эксплуатационные затраты.
3. **Линейная амортизация медицинского оборудования**:
   - Годовая норма: $\text{AnnualDepr} = \text{Cost} / \text{LifespanYears}$.
   - Накопленный износ: $\text{AccumulatedDepr} = \min(\text{AnnualDepr} \times \text{YearsInService}, \text{Cost})$.
   - Остаточная стоимость: $\text{ResidualValue} = \max(\text{Cost} - \text{AccumulatedDepr}, 0)$.

---

## REST API

### CRUD-ресурсы
Для каждого ресурса реализованы `GET /<resource>`, `POST /<resource>`, `GET /<resource>/:id`, `PUT /<resource>/:id`, `DELETE /<resource>/:id`:

| Ресурс | Назначение |
| :--- | :--- |
| `/departments` | Отделения и подразделения ЛПУ |
| `/persons` | Физические лица |
| `/employees` | Сотрудники (врачи, инженеры, метрологи) |
| `/device-types` | Типы мед. СИ (Госреестр СИ, класс риска, МПИ, период ТО) |
| `/medical-devices` | Паспорта экземпляров мед. измерительной техники |
| `/device-statuses` | Текущее местоположение, кабинет, ответственный и статус ЖЦ |
| `/verification-histories` | Журнал поверок (ФГИС «Аршин») |
| `/maintenance-logs` | Журнал ТО, калибровок и ремонтов |
| `/operation-logs` | Журнал времени наработки приборов (в часах) |

Поддерживаемые query-параметры списков: `_start`, `_end`, `_sort`, `_order`, `q` (поиск по строковым полям), а также фильтрация по полям модели.

### Аналитические отчёты и выгрузка в PDF

| Метод и URL | Описание |
| :--- | :--- |
| `GET /reports/devices/summary` | Сводная панель: стоимость, остаточная стоимость, наработка, статусы, классы риска, статистика поверок и ТО |
| `GET /reports/operating-time` | **Отчёт № 1.** Учёт времени наработки приборов (на базе `v_devices_operating_time`) |
| `GET /reports/verifications/this-month` | **Отчёт № 2.** Остаточный ресурс до поверки (на месяц и просроченные) |
| `GET /reports/depreciation` | **Отчёт № 3.** Ведомость линейной амортизации и итоговая оценка парка |
| `GET /reports/device-groups` | **Отчёт № 4.** Приборы по группам (типам средств измерений) |
| `GET /reports/departments` | **Отчёт № 5.** Приборы по местам установки (отделениям ЛПУ) |
| `GET /reports/specifications` | **Отчёт № 6.** Технические и метрологические характеристики (`v_devices_specifications`) |
| `GET /reports/employees` | **Отчёт № 7.** Приборы по закреплённым ответственным лицам (`v_devices_by_responsible`) |
| `GET /reports/in-verification` | **Отчёт № 8.** Приборы, находящиеся на поверке (`v_devices_in_verification`) |
| `GET /reports/verifications/period?date_from=...&date_to=...` | Поверки за произвольный период |
| `GET /reports/maintenance` | Контроль сроков ТО, число ремонтов и затраты по приборам |
| `GET /reports/pdf/:type` | Генерация и скачивание любого отчёта в формате **PDF** (UTF-8, кириллица) |

---

## Быстрый запуск (Docker Compose)

```bash
git clone https://github.com/shkoke/MedMeasureCALS.git
cd MedMeasureCALS
docker compose up --build -d
```

После запуска:
- **Веб-интерфейс (React + Nginx):** `http://localhost:3000`
- **REST API (Go Echo):** `http://localhost:8081` (проверка: `GET http://localhost:8081/health`)
- **PostgreSQL 16:** `localhost:5432` (БД `med_measure_cals`, пользователь `medadmin`, пароль `medadmin_pass`)

Тестовые данные (8 отделений ЛПУ, 12 сотрудников, 12 типов СИ, 24 медприбора, 28 поверок и 18 записей ТО) загружаются автоматически при первом старте из [`back/migrations/001_seed_medical_data.sql`](back/migrations/001_seed_medical_data.sql).

### Локальный запуск без Docker (при установленном PostgreSQL)

1. Создайте БД `med_measure_cals` и пользователя `medadmin` с паролем `medadmin_pass` (или задайте свои переменные `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`).
2. Запустите бэкенд:
   ```bash
   cd back
   go run ./cmd/main.go
   ```
3. Запустите фронтенд:
   ```bash
   cd front
   npm install
   npm run dev
   ```
