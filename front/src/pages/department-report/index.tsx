import { departmentReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const DepartmentReportPage = () => (
  <ReportListTemplate config={departmentReportConfig} />
);
