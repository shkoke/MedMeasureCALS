import React from 'react';
import { Descriptions, Space, Tag } from 'antd';
import { DateField, Show } from '@refinedev/antd';
import { useShow } from '@refinedev/core';
import { ResourceConfig } from '../resources';

interface ShowTemplateProps<T> {
  config: ResourceConfig<T>;
}

const RELATION_MAP: Record<string, { obj: string; fmt: (o: any) => string }> = {
  department_uuid: { obj: 'department', fmt: (o) => o?.name },
  person_uuid: { obj: 'person', fmt: (o) => [o?.last_name, o?.first_name, o?.middle_name].filter(Boolean).join(' ') },
  device_type_uuid: { obj: 'device_type', fmt: (o) => (o ? `${o.name} (Госреестр ${o.gosreestr_number})` : '') },
  medical_device_uuid: { obj: 'medical_device', fmt: (o) => (o ? `${o.inventory_number} — ${o.model_name} (${o.serial_number})` : '') },
  responsible_employee_uuid: { obj: 'responsible_employee', fmt: (o) => (o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position) },
  verified_by_employee_uuid: { obj: 'verified_by_employee', fmt: (o) => (o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position) },
  performed_by_employee_uuid: { obj: 'performed_by_employee', fmt: (o) => (o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position) },
  operator_employee_uuid: { obj: 'operator_employee', fmt: (o) => (o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position) },
};

export const ShowTemplate = <T extends { id: string; [key: string]: any }>({
  config,
}: ShowTemplateProps<T>) => {
  const { query } = useShow<T>({ resource: config.name });
  const record = query?.data?.data;

  const renderFieldValue = (field: any) => {
    if (!record) return '—';
    const val = record[String(field.name)];
    if (field.render) return field.render(val, record);

    if (field.type === 'uuid-select') {
      const rel = RELATION_MAP[String(field.name)];
      if (rel && record[rel.obj]) {
        return rel.fmt(record[rel.obj]) || val || '—';
      }
      return val || '—';
    }
    if (field.type === 'date') {
      return val ? <DateField value={val} format={field.format || 'DD.MM.YYYY'} /> : '—';
    }
    if (field.type === 'money') {
      return val !== undefined && val !== null
        ? new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' }).format(val)
        : '—';
    }
    if (field.type === 'array' && Array.isArray(val)) {
      return (
        <Space wrap>
          {val.map((v: string, i: number) => (
            <Tag key={i}>{v}</Tag>
          ))}
        </Space>
      );
    }
    return val !== undefined && val !== null && val !== '' ? String(val) : '—';
  };

  return (
    <Show title={`Карточка: ${config.label}`} isLoading={query?.isLoading}>
      <Descriptions bordered column={1} size="middle">
        <Descriptions.Item label="UUID">{record?.id || '—'}</Descriptions.Item>
        {config.fields.map((field) => (
          <Descriptions.Item key={String(field.name)} label={field.label}>
            {renderFieldValue(field)}
          </Descriptions.Item>
        ))}
      </Descriptions>
    </Show>
  );
};
