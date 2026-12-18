# MedMeasureCALS

Курсовая работа по CALS — система учёта и обслуживания медицинской измерительной техники (на примере больницы).

## Стек

- **Бэкенд:** Go (Echo + GORM) + `go-pdf/fpdf` для генерации PDF
- **База данных:** PostgreSQL 16 (9 таблиц + 6 `VIEW` + сиды в `back/migrations/`)
- **Фронтенд:** React + TypeScript + Refine + Ant Design
- **Запуск:** Docker Compose + Nginx

## Что реализовано

- **CRUD по 9 таблицам:** отделения, физ. лица, сотрудники, типы мед. СИ, приборы, статусы и места установки, журнал поверок, журнал ТО/ремонтов, журнал наработки (в часах).
- **Отчёты и экспорт в PDF:**
  1. Учёт времени наработки приборов
  2. Остаточный ресурс до поверки (текущий месяц / период / просроченные)
  3. Расчёт линейной амортизации
  4. Приборы по группам (типам СИ)
  5. Приборы по местам установки (отделениям)
  6. Технические и метрологические характеристики
  7. Закреплённые ответственные лица
  8. Приборы, находящиеся на поверке
  - Дополнительно: сводный дашборд и контроль сроков ТО.

## Схема БД

```mermaid
erDiagram
    departments ||--o{ employees : ""
    people ||--o{ employees : ""
    device_types ||--o{ medical_devices : ""
    medical_devices ||--|| device_statuses : ""
    departments ||--o{ device_statuses : ""
    employees ||--o{ device_statuses : ""
    medical_devices ||--o{ verification_histories : ""
    employees ||--o{ verification_histories : ""
    medical_devices ||--o{ maintenance_logs : ""
    employees ||--o{ maintenance_logs : ""
    medical_devices ||--o{ operation_logs : ""
    employees ||--o{ operation_logs : ""
```

## Запуск

```bash
git clone https://github.com/shkoke/MedMeasureCALS.git
cd MedMeasureCALS
docker compose up --build -d
```

После запуска:
- Фронтенд: `http://localhost:3000`
- Бэкенд API: `http://localhost:8081`
- PostgreSQL: `localhost:5432` (БД `med_measure_cals`, логин `medadmin`, пароль `medadmin_pass`)

Тестовые данные и `VIEW` накатываются автоматически при первом старте.
