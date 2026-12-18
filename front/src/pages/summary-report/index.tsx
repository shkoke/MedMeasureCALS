import React, { useEffect, useState } from 'react';
import {
  Alert,
  Card,
  Col,
  Progress,
  Row,
  Select,
  Space,
  Spin,
  Statistic,
  Table,
  Tag,
  Typography,
} from 'antd';
import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  DollarOutlined,
  MedicineBoxOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import { API_URL } from '../../dataProvider';
import { LIFECYCLE_STATUS_META, RISK_CLASS_META } from '../../core/resources';
import { DeviceSummaryReport } from '../../core/types';

const { Title, Text } = Typography;

export const SummaryReportPage: React.FC = () => {
  const [report, setReport] = useState<DeviceSummaryReport | null>(null);
  const [departments, setDepartments] = useState<{ value: string; label: string }[]>([]);
  const [departmentId, setDepartmentId] = useState<string | undefined>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch(`${API_URL}/departments?_start=0&_end=100`)
      .then((r) => r.json())
      .then((arr) => {
        const list = Array.isArray(arr) ? arr : arr?.data || [];
        setDepartments(list.map((d: any) => ({ value: d.id, label: d.name })));
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    const qs = departmentId ? `?department_id=${encodeURIComponent(departmentId)}` : '';
    fetch(`${API_URL}/reports/devices/summary${qs}`)
      .then((r) => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`);
        return r.json();
      })
      .then((json) => {
        if (!cancelled) {
          setReport(json.data);
          setError(null);
        }
      })
      .catch((err) => {
        if (!cancelled) setError(String(err));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [departmentId]);

  if (loading && !report) {
    return <Spin size="large" style={{ display: 'block', margin: '100px auto' }} />;
  }
  if (error) {
    return <Alert type="error" message="Ошибка загрузки сводного отчёта" description={error} />;
  }
  if (!report) {
    return <Alert type="warning" message="Нет данных для отображения" />;
  }

  const totalCount = Math.max(report.total_count, 1);

  return (
    <div style={{ padding: 16 }}>
      <Row justify="space-between" align="middle" style={{ marginBottom: 20 }} gutter={[12, 12]}>
        <Col>
          <Title level={3} style={{ margin: 0 }}>
            CALS-панель состояния медицинской измерительной техники
          </Title>
          <Text type="secondary">
            ГБУЗ «Самарская клиническая больница» — жизненный цикл, поверки, наработка, ТО и амортизация
          </Text>
        </Col>
        <Col>
          <Select
            allowClear
            placeholder="Фильтр: все отделения ЛПУ"
            style={{ width: 290 }}
            options={departments}
            value={departmentId}
            onChange={setDepartmentId}
          />
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginBottom: 20 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Всего мед. приборов (СИ)"
              value={report.total_count}
              prefix={<MedicineBoxOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Балансовая стоимость"
              value={report.total_value}
              precision={2}
              prefix={<DollarOutlined />}
              suffix="₽"
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Остаточная стоимость"
              value={report.total_residual_value}
              precision={2}
              valueStyle={{ color: '#3f8600' }}
              suffix="₽"
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Наработка парка"
              value={report.total_operating_hours || 0}
              precision={1}
              prefix={<ClockCircleOutlined />}
              suffix="ч."
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginBottom: 20 }}>
        <Col xs={24} lg={14}>
          <Card title="Метрологический контроль (ФГИС «Аршин»)">
            <Row gutter={[16, 16]}>
              <Col xs={12} sm={6}>
                <Statistic
                  title="Просрочено"
                  value={report.verification_stats.overdue_count}
                  valueStyle={{ color: '#cf1322' }}
                  prefix={<WarningOutlined />}
                />
              </Col>
              <Col xs={12} sm={6}>
                <Statistic
                  title="В этом месяце"
                  value={report.verification_stats.due_this_month}
                  valueStyle={{ color: '#fa8c16' }}
                />
              </Col>
              <Col xs={12} sm={6}>
                <Statistic
                  title="В след. месяце"
                  value={report.verification_stats.due_next_month}
                  valueStyle={{ color: '#1677ff' }}
                />
              </Col>
              <Col xs={12} sm={6}>
                <Statistic
                  title="Проведено за год"
                  value={report.verification_stats.verified_count}
                  valueStyle={{ color: '#3f8600' }}
                  prefix={<CheckCircleOutlined />}
                />
              </Col>
            </Row>
            <div style={{ marginTop: 16 }}>
              <Text type="secondary">Доля годных СИ по результатам поверок в этом году: </Text>
              <Progress
                percent={Math.round(report.verification_stats.pass_rate_percent)}
                status="active"
                style={{ maxWidth: 320, marginLeft: 8 }}
              />
            </div>
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <Card title="Техническое обслуживание и ремонты">
            <Row gutter={[16, 16]}>
              <Col span={8}>
                <Statistic title="Работ ТО за год" value={report.maintenance_stats.total_logs_this_year} />
              </Col>
              <Col span={8}>
                <Statistic
                  title="Ремонтов за год"
                  value={report.maintenance_stats.repairs_this_year}
                  valueStyle={{ color: '#fa8c16' }}
                />
              </Col>
              <Col span={8}>
                <Statistic
                  title="Просрочено ТО"
                  value={report.maintenance_stats.scheduled_to_overdue}
                  valueStyle={{ color: '#cf1322' }}
                />
              </Col>
            </Row>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginBottom: 20 }}>
        <Col xs={24} lg={12}>
          <Card title="Распределение по этапам жизненного цикла">
            <Space direction="vertical" style={{ width: '100%' }}>
              {Object.entries(report.by_status || {}).map(([status, count]) => {
                const meta = LIFECYCLE_STATUS_META[status] || { label: status, color: 'default' };
                const pct = Math.round((count / totalCount) * 100);
                return (
                  <div key={status}>
                    <Row justify="space-between">
                      <Tag color={meta.color}>{meta.label}</Tag>
                      <Text>
                        {count} шт. ({pct}%)
                      </Text>
                    </Row>
                    <Progress percent={pct} showInfo={false} size="small" />
                  </div>
                );
              })}
            </Space>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="Распределение по классам риска (Приказ Минздрава № 4н)">
            <Space direction="vertical" style={{ width: '100%' }}>
              {['1', '2a', '2b', '3'].map((rc) => {
                const count = report.by_risk_class?.[rc] || 0;
                const meta = RISK_CLASS_META[rc] || { label: rc, color: 'default' };
                const pct = Math.round((count / totalCount) * 100);
                return (
                  <div key={rc}>
                    <Row justify="space-between">
                      <Tag color={meta.color}>{meta.label}</Tag>
                      <Text>
                        {count} шт. ({pct}%)
                      </Text>
                    </Row>
                    <Progress percent={pct} showInfo={false} size="small" />
                  </div>
                );
              })}
            </Space>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]}>
        <Col xs={24} lg={12}>
          <Card title="Парк приборов по отделениям ЛПУ">
            <Table
              dataSource={report.by_department || []}
              rowKey="department_id"
              pagination={false}
              size="small"
              columns={[
                { title: 'Отделение', dataIndex: 'department_name' },
                { title: 'Шт.', dataIndex: 'device_count', align: 'right' },
                {
                  title: 'Стоимость',
                  dataIndex: 'total_value',
                  align: 'right',
                  render: (v: number) => `${(v || 0).toLocaleString('ru-RU')} ₽`,
                },
                {
                  title: 'Остаточная',
                  dataIndex: 'residual_value',
                  align: 'right',
                  render: (v: number) => `${(v || 0).toLocaleString('ru-RU')} ₽`,
                },
              ]}
            />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="Парк приборов по типам мед. СИ">
            <Table
              dataSource={report.by_type || []}
              rowKey="type_id"
              pagination={{ pageSize: 6 }}
              size="small"
              columns={[
                { title: 'Тип СИ', dataIndex: 'type_name' },
                { title: 'Госреестр', dataIndex: 'gosreestr_number' },
                {
                  title: 'Риск',
                  dataIndex: 'risk_class',
                  render: (v: string) => <Tag color={RISK_CLASS_META[v]?.color || 'default'}>{v}</Tag>,
                },
                { title: 'Шт.', dataIndex: 'device_count', align: 'right' },
              ]}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
};
