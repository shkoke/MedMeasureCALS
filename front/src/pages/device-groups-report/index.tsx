import { deviceGroupsReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const DeviceGroupsReportPage = () => (
  <ReportListTemplate config={deviceGroupsReportConfig} />
);
