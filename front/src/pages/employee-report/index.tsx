import { employeeReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const EmployeeReportPage = () => (
  <ReportListTemplate config={employeeReportConfig} />
);
