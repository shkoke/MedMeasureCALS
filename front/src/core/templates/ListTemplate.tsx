import React, { useMemo, useState } from 'react';
import { Button, Input, Space, Table, Tag } from 'antd';
import { DeleteButton, EditButton, List, ShowButton, useTable, DateField } from '@refinedev/antd';
import { SearchOutlined } from '@ant-design/icons';
import { ResourceConfig } from '../resources';

interface ListTemplateProps<T> {
  config: ResourceConfig<T>;
}

const RELATION_LABEL_GETTERS: Record<string, (obj: any) => string> = {
  department_uuid: (o) => o?.name,
  person_uuid: (o) => [o?.last_name, o?.first_name, o?.middle_name].filter(Boolean).join(' '),
  device_type_uuid: (o) => (o ? `${o.name} (${o.gosreestr_number})` : ''),
  medical_device_uuid: (o) => (o ? `${o.inventory_number} — ${o.model_name}` : ''),
  responsible_employee_uuid: (o) =>
    o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position,
  verified_by_employee_uuid: (o) =>
    o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position,
  performed_by_employee_uuid: (o) =>
    o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position,
  operator_employee_uuid: (o) =>
    o?.person ? `${o.person.last_name} ${o.person.first_name}` : o?.position,
};

const RELATION_OBJECT_KEY: Record<string, string> = {
  department_uuid: 'department',
  person_uuid: 'person',
  device_type_uuid: 'device_type',
  medical_device_uuid: 'medical_device',
  responsible_employee_uuid: 'responsible_employee',
  verified_by_employee_uuid: 'verified_by_employee',
  performed_by_employee_uuid: 'performed_by_employee',
  operator_employee_uuid: 'operator_employee',
};

export const ListTemplate = <T extends { id: string; [key: string]: any }>({
  config,
}: ListTemplateProps<T>) => {
  const [searchText, setSearchText] = useState('');

  const { tableProps, setFilters } = useTable<T>({
    resource: config.name,
    syncWithLocation: true,
    pagination: { pageSize: 10 },
  });

  const handleSearch = (val: string) => {
    setSearchText(val);
    setFilters(
      val.trim() ? [{ field: 'q', operator: 'contains', value: val.trim() }] : [],
      'replace'
    );
  };

  const fieldsToShow = useMemo(() => {
    if (!config.listColumns) return config.fields;
    return config.listColumns
      .map((col) => config.fields.find((f) => f.name === col))
      .filter(Boolean) as typeof config.fields;
  }, [config]);

  const columns = [
    ...fieldsToShow.map((field) => ({
      dataIndex: String(field.name),
      title: field.label,
      render: (value: any, record: T) => {
        if (field.render) {
          return field.render(value, record);
        }
        if (field.type === 'uuid-select') {
          const objKey = RELATION_OBJECT_KEY[String(field.name)];
          const relatedObj = objKey ? record[objKey] : null;
          const getter = RELATION_LABEL_GETTERS[String(field.name)];
          const label = relatedObj && getter ? getter(relatedObj) : '';
          return label || value || '—';
        }
        if (field.type === 'date') {
          return value ? <DateField value={value} format={field.format || 'DD.MM.YYYY'} /> : '—';
        }
        if (field.type === 'money') {
          return value !== undefined && value !== null
            ? new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' }).format(value)
            : '—';
        }
        if (field.type === 'array' && Array.isArray(value)) {
          return (
            <Space size={[4, 4]} wrap>
              {value.map((v, idx) => (
                <Tag key={idx}>{v}</Tag>
              ))}
            </Space>
          );
        }
        if (value === undefined || value === null || value === '') return '—';
        return String(value);
      },
    })),
    {
      title: 'Действия',
      key: 'actions',
      fixed: 'right' as const,
      width: 140,
      render: (_: any, record: T) => (
        <Space size="small">
          <ShowButton hideText size="small" recordItemId={record.id} />
          <EditButton hideText size="small" recordItemId={record.id} />
          <DeleteButton hideText size="small" recordItemId={record.id} />
        </Space>
      ),
    },
  ];

  return (
    <List
      title={config.label}
      headerButtons={({ defaultButtons }) => (
        <Space wrap>
          <Input.Search
            placeholder="Поиск по текстовым полям..."
            allowClear
            value={searchText}
            onChange={(e) => {
              setSearchText(e.target.value);
              if (!e.target.value) handleSearch('');
            }}
            onSearch={handleSearch}
            style={{ width: 260 }}
            enterButton={<Button icon={<SearchOutlined />} />}
          />
          {defaultButtons}
        </Space>
      )}
    >
      <Table
        {...tableProps}
        rowKey="id"
        columns={columns}
        scroll={{ x: 'max-content' }}
        size="middle"
      />
    </List>
  );
};
