import { BrowserRouter, Navigate, Outlet, Route, Routes } from 'react-router';
import { notification } from 'antd';
import {
  ApartmentOutlined,
  AuditOutlined,
  BarChartOutlined,
  CalendarOutlined,
  ClockCircleOutlined,
  DashboardOutlined,
  DollarOutlined,
  FileTextOutlined,
  HistoryOutlined,
  MedicineBoxOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  TagsOutlined,
  TeamOutlined,
  ToolOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { ErrorComponent, ThemedLayout, ThemedTitle } from '@refinedev/antd';
import '@refinedev/antd/dist/reset.css';
import { NotificationProvider, Refine } from '@refinedev/core';
import { RefineKbar, RefineKbarProvider } from '@refinedev/kbar';
import routerBindings from '@refinedev/react-router';

import { dataProvider } from './dataProvider';
import { ColorModeContextProvider } from './contexts/color-mode';
import { Header } from './components';

import { DepartmentsCreate, DepartmentsEdit, DepartmentsList, DepartmentsShow } from './pages/departments';
import { PersonsCreate, PersonsEdit, PersonsList, PersonsShow } from './pages/persons';
import { EmployeesCreate, EmployeesEdit, EmployeesList, EmployeesShow } from './pages/employees';
import { DeviceTypesCreate, DeviceTypesEdit, DeviceTypesList, DeviceTypesShow } from './pages/device-types';
import { MedicalDevicesCreate, MedicalDevicesEdit, MedicalDevicesList, MedicalDevicesShow } from './pages/medical-devices';
import { DeviceStatusesCreate, DeviceStatusesEdit, DeviceStatusesList, DeviceStatusesShow } from './pages/device-statuses';
import {
  VerificationHistoriesCreate,
  VerificationHistoriesEdit,
  VerificationHistoriesList,
  VerificationHistoriesShow,
} from './pages/verification-histories';
import {
  MaintenanceLogsCreate,
  MaintenanceLogsEdit,
  MaintenanceLogsList,
  MaintenanceLogsShow,
} from './pages/maintenance-logs';
import {
  OperationLogsCreate,
  OperationLogsEdit,
  OperationLogsList,
  OperationLogsShow,
} from './pages/operation-logs';

import { SummaryReportPage } from './pages/summary-report';
import { OperatingTimeReportPage } from './pages/operating-time-report';
import { VerificationsDueMonthPage } from './pages/verifications-due-month';
import { VerificationsPeriodPage } from './pages/verifications-period';
import { DepreciationReportPage } from './pages/depreciation-report';
import { DeviceGroupsReportPage } from './pages/device-groups-report';
import { SpecificationsReportPage } from './pages/specifications-report';
import { InVerificationReportPage } from './pages/in-verification-report';
import { MaintenanceReportPage } from './pages/maintenance-report';
import { EmployeeReportPage } from './pages/employee-report';
import { DepartmentReportPage } from './pages/department-report';

const notificationProvider: NotificationProvider = {
  open: ({ message, description, type }) => {
    switch (type) {
      case 'success':
        notification.success({ message, description });
        break;
      case 'error':
        notification.error({ message, description });
        break;
      case 'progress':
        break;
      default:
        notification.info({ message, description });
    }
  },
  close: (key) => notification.destroy(key),
};

export default function App() {
  return (
    <BrowserRouter>
      <RefineKbarProvider>
        <ColorModeContextProvider>
          <Refine
            dataProvider={dataProvider}
            routerProvider={routerBindings}
            notificationProvider={notificationProvider}
            resources={[
              {
                name: 'reports',
                meta: { label: 'Аналитика CALS', icon: <BarChartOutlined /> },
              },
              {
                name: 'reports/summary',
                list: '/reports/summary',
                meta: { label: 'Сводная панель', parent: 'reports', icon: <DashboardOutlined /> },
              },
              {
                name: 'reports/operating-time',
                list: '/reports/operating-time',
                meta: { label: '1. Наработка приборов', parent: 'reports', icon: <ClockCircleOutlined /> },
              },
              {
                name: 'reports/verifications-month',
                list: '/reports/verifications/month',
                meta: { label: '2. Ресурс до поверки', parent: 'reports', icon: <CalendarOutlined /> },
              },
              {
                name: 'reports/depreciation',
                list: '/reports/depreciation',
                meta: { label: '3. Амортизация СИ', parent: 'reports', icon: <DollarOutlined /> },
              },
              {
                name: 'reports/device-groups',
                list: '/reports/device-groups',
                meta: { label: '4. По группам СИ', parent: 'reports', icon: <TagsOutlined /> },
              },
              {
                name: 'reports/departments',
                list: '/reports/departments',
                meta: { label: '5. По местам установки', parent: 'reports', icon: <ApartmentOutlined /> },
              },
              {
                name: 'reports/specifications',
                list: '/reports/specifications',
                meta: { label: '6. Тех. характеристики', parent: 'reports', icon: <FileTextOutlined /> },
              },
              {
                name: 'reports/employees',
                list: '/reports/employees',
                meta: { label: '7. Ответственные лица', parent: 'reports', icon: <TeamOutlined /> },
              },
              {
                name: 'reports/in-verification',
                list: '/reports/in-verification',
                meta: { label: '8. Находящиеся на поверке', parent: 'reports', icon: <SafetyCertificateOutlined /> },
              },
              {
                name: 'reports/verifications-period',
                list: '/reports/verifications/period',
                meta: { label: 'Поверки за период', parent: 'reports', icon: <CalendarOutlined /> },
              },
              {
                name: 'reports/maintenance',
                list: '/reports/maintenance',
                meta: { label: 'Контроль ТО', parent: 'reports', icon: <ToolOutlined /> },
              },
              {
                name: 'medical-devices',
                list: '/medical-devices',
                create: '/medical-devices/create',
                edit: '/medical-devices/edit/:id',
                show: '/medical-devices/show/:id',
                meta: { label: 'Мед. приборы', icon: <MedicineBoxOutlined /> },
              },
              {
                name: 'device-types',
                list: '/device-types',
                create: '/device-types/create',
                edit: '/device-types/edit/:id',
                show: '/device-types/show/:id',
                meta: { label: 'Типы мед. СИ', icon: <SafetyCertificateOutlined /> },
              },
              {
                name: 'device-statuses',
                list: '/device-statuses',
                create: '/device-statuses/create',
                edit: '/device-statuses/edit/:id',
                show: '/device-statuses/show/:id',
                meta: { label: 'Статусы и места', icon: <AuditOutlined /> },
              },
              {
                name: 'verification-histories',
                list: '/verification-histories',
                create: '/verification-histories/create',
                edit: '/verification-histories/edit/:id',
                show: '/verification-histories/show/:id',
                meta: { label: 'Журнал поверок', icon: <HistoryOutlined /> },
              },
              {
                name: 'operation-logs',
                list: '/operation-logs',
                create: '/operation-logs/create',
                edit: '/operation-logs/edit/:id',
                show: '/operation-logs/show/:id',
                meta: { label: 'Журнал наработки', icon: <ClockCircleOutlined /> },
              },
              {
                name: 'maintenance-logs',
                list: '/maintenance-logs',
                create: '/maintenance-logs/create',
                edit: '/maintenance-logs/edit/:id',
                show: '/maintenance-logs/show/:id',
                meta: { label: 'Журнал ТО и ремонта', icon: <SettingOutlined /> },
              },
              {
                name: 'departments',
                list: '/departments',
                create: '/departments/create',
                edit: '/departments/edit/:id',
                show: '/departments/show/:id',
                meta: { label: 'Отделения ЛПУ', icon: <ApartmentOutlined /> },
              },
              {
                name: 'employees',
                list: '/employees',
                create: '/employees/create',
                edit: '/employees/edit/:id',
                show: '/employees/show/:id',
                meta: { label: 'Сотрудники', icon: <TeamOutlined /> },
              },
              {
                name: 'persons',
                list: '/persons',
                create: '/persons/create',
                edit: '/persons/edit/:id',
                show: '/persons/show/:id',
                meta: { label: 'Физ. лица', icon: <UserOutlined /> },
              },
            ]}
            options={{
              syncWithLocation: true,
              warnWhenUnsavedChanges: true,
            }}
          >
            <Routes>
              <Route
                element={
                  <ThemedLayout
                    Header={() => <Header sticky />}
                    Title={({ collapsed }) => (
                      <ThemedTitle
                        collapsed={collapsed}
                        text="МедМетрология CALS"
                        icon={<MedicineBoxOutlined style={{ color: '#0ea5e9' }} />}
                      />
                    )}
                  >
                    <Outlet />
                  </ThemedLayout>
                }
              >
                <Route index element={<Navigate to="/reports/summary" replace />} />

                <Route path="reports">
                  <Route path="summary" element={<SummaryReportPage />} />
                  <Route path="operating-time" element={<OperatingTimeReportPage />} />
                  <Route path="verifications/month" element={<VerificationsDueMonthPage />} />
                  <Route path="verifications/period" element={<VerificationsPeriodPage />} />
                  <Route path="depreciation" element={<DepreciationReportPage />} />
                  <Route path="device-groups" element={<DeviceGroupsReportPage />} />
                  <Route path="departments" element={<DepartmentReportPage />} />
                  <Route path="specifications" element={<SpecificationsReportPage />} />
                  <Route path="employees" element={<EmployeeReportPage />} />
                  <Route path="in-verification" element={<InVerificationReportPage />} />
                  <Route path="maintenance" element={<MaintenanceReportPage />} />
                </Route>

                <Route path="operation-logs">
                  <Route index element={<OperationLogsList />} />
                  <Route path="create" element={<OperationLogsCreate />} />
                  <Route path="edit/:id" element={<OperationLogsEdit />} />
                  <Route path="show/:id" element={<OperationLogsShow />} />
                </Route>

                <Route path="medical-devices">
                  <Route index element={<MedicalDevicesList />} />
                  <Route path="create" element={<MedicalDevicesCreate />} />
                  <Route path="edit/:id" element={<MedicalDevicesEdit />} />
                  <Route path="show/:id" element={<MedicalDevicesShow />} />
                </Route>

                <Route path="device-types">
                  <Route index element={<DeviceTypesList />} />
                  <Route path="create" element={<DeviceTypesCreate />} />
                  <Route path="edit/:id" element={<DeviceTypesEdit />} />
                  <Route path="show/:id" element={<DeviceTypesShow />} />
                </Route>

                <Route path="device-statuses">
                  <Route index element={<DeviceStatusesList />} />
                  <Route path="create" element={<DeviceStatusesCreate />} />
                  <Route path="edit/:id" element={<DeviceStatusesEdit />} />
                  <Route path="show/:id" element={<DeviceStatusesShow />} />
                </Route>

                <Route path="verification-histories">
                  <Route index element={<VerificationHistoriesList />} />
                  <Route path="create" element={<VerificationHistoriesCreate />} />
                  <Route path="edit/:id" element={<VerificationHistoriesEdit />} />
                  <Route path="show/:id" element={<VerificationHistoriesShow />} />
                </Route>

                <Route path="maintenance-logs">
                  <Route index element={<MaintenanceLogsList />} />
                  <Route path="create" element={<MaintenanceLogsCreate />} />
                  <Route path="edit/:id" element={<MaintenanceLogsEdit />} />
                  <Route path="show/:id" element={<MaintenanceLogsShow />} />
                </Route>

                <Route path="departments">
                  <Route index element={<DepartmentsList />} />
                  <Route path="create" element={<DepartmentsCreate />} />
                  <Route path="edit/:id" element={<DepartmentsEdit />} />
                  <Route path="show/:id" element={<DepartmentsShow />} />
                </Route>

                <Route path="employees">
                  <Route index element={<EmployeesList />} />
                  <Route path="create" element={<EmployeesCreate />} />
                  <Route path="edit/:id" element={<EmployeesEdit />} />
                  <Route path="show/:id" element={<EmployeesShow />} />
                </Route>

                <Route path="persons">
                  <Route index element={<PersonsList />} />
                  <Route path="create" element={<PersonsCreate />} />
                  <Route path="edit/:id" element={<PersonsEdit />} />
                  <Route path="show/:id" element={<PersonsShow />} />
                </Route>

                <Route path="*" element={<ErrorComponent />} />
              </Route>
            </Routes>
            <RefineKbar />
          </Refine>
        </ColorModeContextProvider>
      </RefineKbarProvider>
    </BrowserRouter>
  );
}
