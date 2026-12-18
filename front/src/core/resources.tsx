import React from 'react';
import { FormItemProps, Tag, Progress } from 'antd';
import {
  Department,
  DepartmentReport,
  DepreciationReport,
  DeviceStatus,
  DeviceType,
  Employee,
  EmployeeReport,
  MaintenanceLog,
  MaintenanceReport,
  MedicalDevice,
  Person,
  VerificationDueReport,
  VerificationHistory,
} from './types';

export type FieldConfig<T> = {
  name: keyof T;
  label: string;
  type:
    | 'text'
    | 'textarea'
    | 'number'
    | 'select'
    | 'date'
    | 'radio'
    | 'uuid-select'
    | 'money'
    | 'percent'
    | 'array';
  required?: boolean;
  options?: { value: string; label: string }[];
  resource?: string;
  optionLabel?: string | ((item: any) => string);
  format?: string;
  rules?: FormItemProps['rules'];
  readOnly?: boolean;
  render?: (value: any, record: T) => React.ReactNode;
};

export type ResourceConfig<T> = {
  name: string;
  label: string;
  fields: FieldConfig<T>[];
  preload?: string[];
  listColumns?: (keyof T)[];
  apiResource?: string;
};

export interface TotalItemConfig {
  key: string;
  label: string;
  type?: 'money' | 'number';
  color?: string;
  span?: number;
}

export interface ReportConfig<T> extends ResourceConfig<T> {
  apiResource?: string;
  totalsConfig?: TotalItemConfig[];
  showDepartmentFilter?: boolean;
  showDeviceTypeFilter?: boolean;
}

export const RISK_CLASS_META: Record<string, { label: string; color: string }> = {
  '1': { label: 'Класс 1 (низкий)', color: 'green' },
  '2a': { label: 'Класс 2а (средний)', color: 'blue' },
  '2b': { label: 'Класс 2б (повышенный)', color: 'orange' },
  '3': { label: 'Класс 3 (высокий)', color: 'red' },
};

export const LIFECYCLE_STATUS_META: Record<string, { label: string; color: string }> = {
  in_use: { label: 'В эксплуатации', color: 'green' },
  on_verification: { label: 'На поверке', color: 'blue' },
  in_maintenance: { label: 'На ТО', color: 'cyan' },
  in_repair: { label: 'В ремонте', color: 'orange' },
  quarantine: { label: 'Карантин / Изолятор', color: 'magenta' },
  decommissioned: { label: 'Списано', color: 'default' },
};

export const MAINTENANCE_TYPE_LABELS: Record<string, string> = {
  commissioning: 'Ввод в эксплуатацию',
  scheduled_to: 'Плановое ТО',
  calibration: 'Калибровка / Юстировка',
  repair: 'Ремонт',
  software_update: 'Обновление ПО',
};

export function uuidSelect<T>(
  resource: string,
  optionLabel: keyof T | ((item: T) => string),
  label: string,
  options?: {
    fieldName?: string;
    required?: boolean;
  }
): FieldConfig<any> {
  const generateFieldName = (res: string): string => {
    let normalized = res.replace(/-/g, '_');
    if (normalized.endsWith('ies')) {
      normalized = normalized.slice(0, -3) + 'y';
    } else if (normalized.endsWith('ses')) {
      normalized = normalized.slice(0, -2);
    } else if (normalized.endsWith('s') && !normalized.endsWith('ss')) {
      normalized = normalized.slice(0, -1);
    }
    return `${normalized}_uuid`;
  };

  return {
    name: options?.fieldName || generateFieldName(resource),
    label,
    type: 'uuid-select',
    resource,
    optionLabel: typeof optionLabel === 'function' ? optionLabel : String(optionLabel),
    required: options?.required ?? true,
  };
}

export const departmentConfig: ResourceConfig<Department> = {
  name: 'departments',
  label: 'Отделения ЛПУ',
  fields: [
    { name: 'name', label: 'Название отделения', type: 'text', required: true },
    { name: 'code', label: 'Код', type: 'text', required: true },
    { name: 'building', label: 'Корпус / этаж', type: 'text' },
    { name: 'address', label: 'Адрес', type: 'text' },
    { name: 'head_phone', label: 'Телефон', type: 'text' },
  ],
};

export const personConfig: ResourceConfig<Person> = {
  name: 'persons',
  label: 'Физические лица',
  fields: [
    { name: 'last_name', label: 'Фамилия', type: 'text', required: true },
    { name: 'first_name', label: 'Имя', type: 'text', required: true },
    { name: 'middle_name', label: 'Отчество', type: 'text' },
    { name: 'birth_date', label: 'Дата рождения', type: 'date', format: 'DD.MM.YYYY' },
    { name: 'phone', label: 'Телефон', type: 'text' },
    { name: 'email', label: 'Email', type: 'text' },
  ],
};

export const employeeConfig: ResourceConfig<Employee> = {
  name: 'employees',
  label: 'Сотрудники',
  preload: ['Person', 'Department'],
  fields: [
    uuidSelect<Person>(
      'persons',
      (p) => `${p.last_name} ${p.first_name} ${p.middle_name || ''}`.trim(),
      'ФИО'
    ),
    uuidSelect<Department>('departments', 'name', 'Отделение ЛПУ'),
    { name: 'position', label: 'Должность', type: 'text', required: true },
    { name: 'qualification_cert', label: 'Удостоверение / допуск', type: 'text' },
    { name: 'hire_date', label: 'Дата приёма', type: 'date', required: true, format: 'DD.MM.YYYY' },
    {
      name: 'status',
      label: 'Статус',
      type: 'radio',
      required: true,
      options: [
        { value: 'active', label: 'Активен' },
        { value: 'on_leave', label: 'В отпуске' },
        { value: 'dismissed', label: 'Уволен' },
      ],
      render: (val: string) => {
        const map: Record<string, { t: string; c: string }> = {
          active: { t: 'Активен', c: 'green' },
          on_leave: { t: 'В отпуске', c: 'orange' },
          dismissed: { t: 'Уволен', c: 'red' },
        };
        const m = map[val] || { t: val, c: 'default' };
        return <Tag color={m.c}>{m.t}</Tag>;
      },
    },
  ],
};

export const deviceTypeConfig: ResourceConfig<DeviceType> = {
  name: 'device-types',
  label: 'Типы мед. СИ',
  fields: [
    { name: 'name', label: 'Наименование типа СИ', type: 'text', required: true },
    { name: 'gosreestr_number', label: '№ в Госреестре СИ', type: 'text', required: true },
    {
      name: 'risk_class',
      label: 'Класс риска (Приказ № 4н)',
      type: 'select',
      required: true,
      options: [
        { value: '1', label: 'Класс 1 (низкий)' },
        { value: '2a', label: 'Класс 2а (средний)' },
        { value: '2b', label: 'Класс 2б (повышенный)' },
        { value: '3', label: 'Класс 3 (высокий)' },
      ],
      render: (val: string) => {
        const m = RISK_CLASS_META[val] || { label: val, color: 'default' };
        return <Tag color={m.color}>{m.label}</Tag>;
      },
    },
    {
      name: 'verification_interval_months',
      label: 'МПИ (мес.)',
      type: 'number',
      required: true,
      rules: [{ type: 'number', min: 1, message: 'Должно быть > 0' }],
    },
    {
      name: 'maintenance_interval_months',
      label: 'Период ТО (мес.)',
      type: 'number',
      required: true,
      rules: [{ type: 'number', min: 1, message: 'Должно быть > 0' }],
    },
    { name: 'measurable_units', label: 'Единицы измерения', type: 'array' },
    { name: 'description', label: 'Назначение и описание', type: 'textarea' },
  ],
};

export const medicalDeviceConfig: ResourceConfig<MedicalDevice> = {
  name: 'medical-devices',
  label: 'Мед. измерительная техника',
  preload: ['DeviceType'],
  listColumns: [
    'inventory_number',
    'serial_number',
    'device_type_uuid',
    'manufacturer',
    'model_name',
    'reg_certificate',
    'accuracy_class',
    'purchase_date',
    'cost',
  ],
  fields: [
    { name: 'inventory_number', label: 'Инвентарный №', type: 'text', required: true },
    { name: 'serial_number', label: 'Заводской (серийный) №', type: 'text', required: true },
    uuidSelect<DeviceType>('device-types', (dt) => `${dt.name} (${dt.gosreestr_number})`, 'Тип мед. СИ'),
    { name: 'manufacturer', label: 'Производитель', type: 'text', required: true },
    { name: 'model_name', label: 'Модель / модификация', type: 'text', required: true },
    { name: 'reg_certificate', label: 'РУ Росздравнадзора', type: 'text', required: true },
    { name: 'measurement_range', label: 'Диапазон измерений', type: 'text', required: true },
    {
      name: 'accuracy_class',
      label: 'Класс точности / погр.',
      type: 'number',
      required: true,
      rules: [{ type: 'number', min: 0.001, message: 'Укажите > 0' }],
    },
    { name: 'purchase_date', label: 'Дата ввода / покупки', type: 'date', required: true, format: 'DD.MM.YYYY' },
    {
      name: 'cost',
      label: 'Стоимость',
      type: 'money',
      required: true,
      rules: [{ type: 'number', min: 1, message: 'Стоимость > 0' }],
    },
    {
      name: 'lifespan_years',
      label: 'Срок службы (лет)',
      type: 'number',
      required: true,
      rules: [{ type: 'number', min: 1, message: 'Должно быть > 0' }],
    },
  ],
};

export const deviceStatusConfig: ResourceConfig<DeviceStatus> = {
  name: 'device-statuses',
  label: 'Статусы и дислокация',
  preload: ['MedicalDevice', 'MedicalDevice.DeviceType', 'Department', 'ResponsibleEmployee', 'ResponsibleEmployee.Person'],
  fields: [
    uuidSelect<MedicalDevice>(
      'medical-devices',
      (d) => `${d.inventory_number} — ${d.model_name} (${d.serial_number})`,
      'Медицинский прибор'
    ),
    uuidSelect<Department>('departments', 'name', 'Отделение ЛПУ'),
    { name: 'room_number', label: 'Кабинет / палата', type: 'text' },
    uuidSelect<Employee>(
      'employees',
      (e) => `${e.person?.last_name || ''} ${e.person?.first_name || ''}`.trim() || e.position,
      'Ответственный сотрудник',
      { fieldName: 'responsible_employee_uuid', required: false }
    ),
    {
      name: 'status',
      label: 'Статус жизненного цикла',
      type: 'select',
      required: true,
      options: Object.entries(LIFECYCLE_STATUS_META).map(([value, m]) => ({ value, label: m.label })),
      render: (val: string) => {
        const m = LIFECYCLE_STATUS_META[val] || { label: val, color: 'default' };
        return <Tag color={m.color}>{m.label}</Tag>;
      },
    },
  ],
};

export const verificationHistoryConfig: ResourceConfig<VerificationHistory> = {
  name: 'verification-histories',
  label: 'Журнал поверок (Аршин)',
  preload: ['MedicalDevice', 'MedicalDevice.DeviceType', 'VerifiedByEmployee', 'VerifiedByEmployee.Person'],
  fields: [
    uuidSelect<MedicalDevice>(
      'medical-devices',
      (d) => `${d.inventory_number} — ${d.model_name} (${d.serial_number})`,
      'Медицинский прибор'
    ),
    { name: 'verification_date', label: 'Дата поверки', type: 'date', required: true, format: 'DD.MM.YYYY' },
    {
      name: 'verification_type',
      label: 'Вид поверки',
      type: 'select',
      required: true,
      options: [
        { value: 'primary', label: 'Первичная' },
        { value: 'periodic', label: 'Периодическая' },
        { value: 'extraordinary', label: 'Внеочередная' },
      ],
      render: (val: string) => {
        const map: Record<string, string> = {
          primary: 'Первичная',
          periodic: 'Периодическая',
          extraordinary: 'Внеочередная',
        };
        return map[val] || val;
      },
    },
    {
      name: 'result',
      label: 'Результат',
      type: 'radio',
      required: true,
      options: [
        { value: 'passed', label: 'Годен (пройдена)' },
        { value: 'failed', label: 'Непригоден (брак)' },
      ],
      render: (val: string) =>
        val === 'passed' ? <Tag color="green">Годен</Tag> : <Tag color="red">Непригоден</Tag>,
    },
    { name: 'certificate_number', label: '№ свидетельства / Аршин', type: 'text' },
    { name: 'verifying_organization', label: 'Орган поверки (ЦСМ)', type: 'text', required: true },
    uuidSelect<Employee>(
      'employees',
      (e) => `${e.person?.last_name || ''} ${e.person?.first_name || ''}`.trim() || e.position,
      'Сопровождающий сотрудник',
      { fieldName: 'verified_by_employee_uuid' }
    ),
    { name: 'notes', label: 'Примечание / протокол', type: 'textarea' },
  ],
};

export const maintenanceLogConfig: ResourceConfig<MaintenanceLog> = {
  name: 'maintenance-logs',
  label: 'Журнал ТО и ремонтов',
  preload: ['MedicalDevice', 'MedicalDevice.DeviceType', 'PerformedByEmployee', 'PerformedByEmployee.Person'],
  fields: [
    uuidSelect<MedicalDevice>(
      'medical-devices',
      (d) => `${d.inventory_number} — ${d.model_name} (${d.serial_number})`,
      'Медицинский прибор'
    ),
    { name: 'performed_date', label: 'Дата работ', type: 'date', required: true, format: 'DD.MM.YYYY' },
    {
      name: 'maintenance_type',
      label: 'Вид работ',
      type: 'select',
      required: true,
      options: Object.entries(MAINTENANCE_TYPE_LABELS).map(([value, label]) => ({ value, label })),
      render: (val: string) => <Tag color="blue">{MAINTENANCE_TYPE_LABELS[val] || val}</Tag>,
    },
    uuidSelect<Employee>(
      'employees',
      (e) => `${e.person?.last_name || ''} ${e.person?.first_name || ''}`.trim() || e.position,
      'Исполнитель / инженер',
      { fieldName: 'performed_by_employee_uuid' }
    ),
    { name: 'service_organization', label: 'Сервисная организация', type: 'text' },
    { name: 'work_description', label: 'Описание работ / дефектов', type: 'textarea', required: true },
    {
      name: 'cost',
      label: 'Затраты',
      type: 'money',
      required: true,
      rules: [{ type: 'number', min: 0, message: 'Не может быть < 0' }],
    },
    {
      name: 'result',
      label: 'Итог работ',
      type: 'select',
      required: true,
      options: [
        { value: 'completed', label: 'Выполнено' },
        { value: 'requires_parts', label: 'Требуются запчасти' },
        { value: 'unrepairable', label: 'Неремонтопригоден' },
      ],
      render: (val: string) => {
        const map: Record<string, { t: string; c: string }> = {
          completed: { t: 'Выполнено', c: 'green' },
          requires_parts: { t: 'Ожидает ЗИП', c: 'orange' },
          unrepairable: { t: 'Непригоден', c: 'red' },
        };
        const m = map[val] || { t: val, c: 'default' };
        return <Tag color={m.c}>{m.t}</Tag>;
      },
    },
  ],
};

// Конфигурации отчётов
export const verificationDueMonthConfig: ReportConfig<VerificationDueReport> = {
  name: 'reports/verifications/month',
  apiResource: 'verifications/this-month',
  label: 'План поверок на месяц (и просроченные)',
  showDepartmentFilter: true,
  showDeviceTypeFilter: true,
  fields: [
    { name: 'inventory_number', label: 'Инв. №', type: 'text' },
    { name: 'model_name', label: 'Модель', type: 'text' },
    { name: 'device_type_name', label: 'Тип СИ', type: 'text' },
    { name: 'gosreestr_number', label: 'Госреестр', type: 'text' },
    {
      name: 'risk_class',
      label: 'Риск',
      type: 'text',
      render: (val: string) => <Tag color={RISK_CLASS_META[val]?.color || 'default'}>{val}</Tag>,
    },
    { name: 'department_name', label: 'Отделение', type: 'text' },
    { name: 'last_verification', label: 'Посл. поверка', type: 'date' },
    { name: 'next_verification', label: 'След. поверка', type: 'date' },
    {
      name: 'days_remaining',
      label: 'Осталось дн.',
      type: 'number',
      render: (val: number) => (
        <Tag color={val < 0 ? 'red' : val <= 14 ? 'orange' : 'green'}>
          {val < 0 ? `Просрочено на ${Math.abs(val)} дн.` : `${val} дн.`}
        </Tag>
      ),
    },
    {
      name: 'status',
      label: 'Статус',
      type: 'text',
      render: (val: string) => {
        if (val === 'overdue') return <Tag color="red">Просрочена</Tag>;
        if (val === 'due_soon') return <Tag color="orange">Срочно</Tag>;
        return <Tag color="green">По плану</Tag>;
      },
    },
    { name: 'verifying_organization', label: 'ЦСМ', type: 'text' },
    { name: 'responsible_person', label: 'Ответственный', type: 'text' },
  ],
};

export const depreciationReportConfig: ReportConfig<DepreciationReport> = {
  name: 'reports/depreciation',
  apiResource: 'depreciation',
  label: 'Амортизация медицинской техники',
  showDepartmentFilter: true,
  showDeviceTypeFilter: true,
  fields: [
    { name: 'inventory_number', label: 'Инв. №', type: 'text' },
    { name: 'model_name', label: 'Модель', type: 'text' },
    { name: 'device_type_name', label: 'Тип СИ', type: 'text' },
    { name: 'department_name', label: 'Отделение', type: 'text' },
    { name: 'purchase_date', label: 'Дата ввода', type: 'date' },
    { name: 'original_cost', label: 'Балансовая ст-ть', type: 'money' },
    { name: 'lifespan_years', label: 'Срок (лет)', type: 'number' },
    { name: 'years_in_service', label: 'В работе (лет)', type: 'number' },
    { name: 'monthly_depreciation', label: 'Аморт. / мес.', type: 'money' },
    { name: 'accumulated_depr', label: 'Накопл. износ', type: 'money' },
    { name: 'residual_value', label: 'Остаточная ст-ть', type: 'money' },
    {
      name: 'depreciation_percent',
      label: 'Износ %',
      type: 'percent',
      render: (val: number) => (
        <Progress
          percent={Math.min(100, Math.round(val || 0))}
          size="small"
          status={val >= 85 ? 'exception' : 'active'}
          style={{ minWidth: 90 }}
        />
      ),
    },
  ],
  totalsConfig: [
    { key: 'total_original_cost', label: 'Первоначальная стоимость парка', type: 'money' },
    { key: 'total_accumulated_depr', label: 'Накопленная амортизация', type: 'money', color: '#cf1322' },
    { key: 'total_residual_value', label: 'Остаточная стоимость', type: 'money', color: '#3f8600' },
    { key: 'total_monthly_depr', label: 'Амортизация за месяц', type: 'money', color: '#1677ff' },
  ],
};

export const maintenanceReportConfig: ReportConfig<MaintenanceReport> = {
  name: 'reports/maintenance',
  apiResource: 'maintenance',
  label: 'График ТО и затраты на ремонты',
  showDepartmentFilter: true,
  showDeviceTypeFilter: true,
  fields: [
    { name: 'inventory_number', label: 'Инв. №', type: 'text' },
    { name: 'model_name', label: 'Модель', type: 'text' },
    { name: 'device_type_name', label: 'Тип СИ', type: 'text' },
    { name: 'department_name', label: 'Отделение', type: 'text' },
    { name: 'maintenance_interval_months', label: 'Период ТО (мес.)', type: 'number' },
    { name: 'total_works', label: 'Всего работ', type: 'number' },
    { name: 'repairs_count', label: 'Ремонтов', type: 'number' },
    { name: 'total_cost', label: 'Затраты на ТО/ремонт', type: 'money' },
    { name: 'last_maintenance_date', label: 'Последнее ТО', type: 'date' },
    { name: 'next_maintenance_date', label: 'Следующее ТО', type: 'date' },
    {
      name: 'maintenance_status',
      label: 'Состояние ТО',
      type: 'text',
      render: (val: string, record: MaintenanceReport) => {
        if (val === 'overdue') {
          return <Tag color="red">Просрочено ({Math.abs(record.days_remaining)} дн.)</Tag>;
        }
        if (val === 'due_soon') {
          return <Tag color="orange">Через {record.days_remaining} дн.</Tag>;
        }
        return <Tag color="green">Через {record.days_remaining} дн.</Tag>;
      },
    },
  ],
  totalsConfig: [
    { key: 'total_maintenance_cost', label: 'Суммарные затраты на ТО и ремонты', type: 'money', span: 8 },
    { key: 'total_repairs', label: 'Всего ремонтов', type: 'number', color: '#fa8c16', span: 8 },
    { key: 'overdue_to_count', label: 'Приборов с просроченным ТО', type: 'number', color: '#cf1322', span: 8 },
  ],
};

export const employeeReportConfig: ReportConfig<EmployeeReport> = {
  name: 'reports/employees',
  apiResource: 'employees',
  label: 'Нагрузка метрологов и инженеров',
  showDepartmentFilter: true,
  fields: [
    { name: 'full_name', label: 'ФИО сотрудника', type: 'text' },
    { name: 'position', label: 'Должность', type: 'text' },
    { name: 'department_name', label: 'Отделение', type: 'text' },
    { name: 'qualification_cert', label: 'Удостоверение', type: 'text' },
    { name: 'verifications_count', label: 'Сопровождено поверок', type: 'number' },
    { name: 'maintenance_count', label: 'Проведено ТО/ремонтов', type: 'number' },
    { name: 'last_activity_date', label: 'Последняя активность', type: 'date' },
  ],
};

export const departmentReportConfig: ReportConfig<DepartmentReport> = {
  name: 'reports/departments',
  apiResource: 'departments',
  label: 'Оснащённость отделений ЛПУ',
  showDepartmentFilter: true,
  fields: [
    { name: 'department_code', label: 'Код', type: 'text' },
    { name: 'department_name', label: 'Отделение ЛПУ', type: 'text' },
    { name: 'building', label: 'Корпус', type: 'text' },
    { name: 'device_count', label: 'Приборов', type: 'number' },
    { name: 'employee_count', label: 'Сотрудников', type: 'number' },
    { name: 'total_device_value', label: 'Стоимость парка', type: 'money' },
    { name: 'total_maintenance_cost', label: 'Затраты на ТО', type: 'money' },
    {
      name: 'overdue_verifications',
      label: 'Просрочено поверок',
      type: 'number',
      render: (val: number) => (val > 0 ? <Tag color="red">{val}</Tag> : <Tag color="green">0</Tag>),
    },
    {
      name: 'upcoming_verifications',
      label: 'Поверок за 30 дн.',
      type: 'number',
      render: (val: number) => (val > 0 ? <Tag color="orange">{val}</Tag> : <Tag>0</Tag>),
    },
  ],
};
