import React, { useEffect, useState } from 'react';
import { Card, Col, Row, Select, Space, Statistic, Table, Alert, Button } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { DateField, List } from '@refinedev/antd';
import { ReportConfig } from '../resources';
import { API_URL } from '../../dataProvider';

interface ReportListTemplateProps<T> {
  config: ReportConfig<T>;
  extraParams?: Record<string, string>;
  extraFilterNode?: React.ReactNode;
}

export const ReportListTemplate = <T extends Record<string, any>>({
  config,
  extraParams,
  extraFilterNode,
}: ReportListTemplateProps<T>) => {
  const [data, setData] = useState<T[]>([]);
  const [totals, setTotals] = useState<Record<string, any> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [departments, setDepartments] = useState<{ value: string; label: string }[]>([]);
  const [deviceTypes, setDeviceTypes] = useState<{ value: string; label: string }[]>([]);
  const [departmentId, setDepartmentId] = useState<string | undefined>();
  const [deviceTypeId, setDeviceTypeId] = useState<string | undefined>();

  useEffect(() => {
    if (config.showDepartmentFilter) {
      fetch(`${API_URL}/departments?_start=0&_end=100`)
        .then((r) => r.json())
        .then((arr) => {
          const list = Array.isArray(arr) ? arr : arr?.data || [];
          setDepartments(list.map((d: any) => ({ value: d.id, label: d.name })));
        })
        .catch(() => {});
    }
    if (config.showDeviceTypeFilter) {
      fetch(`${API_URL}/device-types?_start=0&_end=100`)
        .then((r) => r.json())
        .then((arr) => {
          const list = Array.isArray(arr) ? arr : arr?.data || [];
          setDeviceTypes(list.map((dt: any) => ({ value: dt.id, label: dt.name })));
        })
        .catch(() => {});
    }
  }, [config.showDepartmentFilter, config.showDeviceTypeFilter]);

  const fetchReport = async () => {
    setLoading(true);
    setError(null);
    try {
      const params = new URLSearchParams();
      if (departmentId) params.set('department_id', departmentId);
      if (deviceTypeId) params.set('device_type_id', deviceTypeId);
      if (extraParams) {
        Object.entries(extraParams).forEach(([k, v]) => {
          if (v) params.set(k, v);
        });
      }
      const endpoint = config.apiResource ? `reports/${config.apiResource}` : config.name;
      const qs = params.toString();
      const resp = await fetch(`${API_URL}/${endpoint}${qs ? `?${qs}` : ''}`);
      if (!resp.ok) {
        throw new Error(`HTTP ${resp.status}`);
      }
      const json = await resp.json();
      setData(Array.isArray(json?.data) ? json.data : []);
      setTotals(json?.totals || null);
    } catch (e: any) {
      setError(e?.message || 'Не удалось загрузить отчёт');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchReport();
  }, [departmentId, deviceTypeId, JSON.stringify(extraParams || {})]);

  const renderValue = (field: any, value: any, record: T) => {
    if (field.render) return field.render(value, record);
    if (value === undefined || value === null || value === '') return '—';
    if (field.type === 'date') return <DateField value={value} format="DD.MM.YYYY" />;
    if (field.type === 'money') {
      return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' }).format(value);
    }
    if (field.type === 'percent') return `${value}%`;
    return value;
  };

  const columns = config.fields.map((field) => ({
    dataIndex: String(field.name),
    title: field.label,
    render: (value: any, record: T) => renderValue(field, value, record),
  }));

  return (
    <List
      title={config.label}
      headerButtons={() => (
        <Space wrap>
          {config.showDepartmentFilter && (
            <Select
              allowClear
              placeholder="Все отделения ЛПУ"
              style={{ width: 240 }}
              options={departments}
              value={departmentId}
              onChange={setDepartmentId}
            />
          )}
          {config.showDeviceTypeFilter && (
            <Select
              allowClear
              placeholder="Все типы мед. СИ"
              style={{ width: 230 }}
              options={deviceTypes}
              value={deviceTypeId}
              onChange={setDeviceTypeId}
            />
          )}
          {extraFilterNode}
          <Button icon={<ReloadOutlined />} onClick={fetchReport}>
            Обновить
          </Button>
        </Space>
      )}
    >
      {error && <Alert type="error" message="Ошибка загрузки отчёта" description={error} style={{ marginBottom: 16 }} />}

      <Table
        loading={loading}
        dataSource={data}
        rowKey={(record: any) => record.device_id || record.employee_id || record.department_id || record.id}
        columns={columns}
        pagination={{ pageSize: 12, showSizeChanger: true }}
        scroll={{ x: 'max-content' }}
        size="middle"
      />

      {totals && config.totalsConfig && config.totalsConfig.length > 0 && (
        <Card style={{ marginTop: 20 }} title="Итоговые показатели">
          <Row gutter={[16, 16]}>
            {config.totalsConfig.map((item) => (
              <Col key={item.key} xs={24} sm={12} md={item.span || 6}>
                <Statistic
                  title={item.label}
                  value={totals[item.key] ?? 0}
                  precision={item.type === 'money' ? 2 : 0}
                  valueStyle={item.color ? { color: item.color } : undefined}
                  suffix={item.type === 'money' ? '₽' : undefined}
                />
              </Col>
            ))}
          </Row>
        </Card>
      )}
    </List>
  );
};
