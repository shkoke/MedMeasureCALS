import { depreciationReportConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const DepreciationReportPage = () => (
  <ReportListTemplate config={depreciationReportConfig} />
);
