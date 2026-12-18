import { maintenanceReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const MaintenanceReportPage = () => (
  <ReportListTemplate config={maintenanceReportConfig} />
);
