import { operatingTimeReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const OperatingTimeReportPage = () => (
  <ReportListTemplate config={operatingTimeReportConfig} />
);
