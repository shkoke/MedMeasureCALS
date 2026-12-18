import { specificationsReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const SpecificationsReportPage = () => (
  <ReportListTemplate config={specificationsReportConfig} />
);
