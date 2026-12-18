import { verificationDueMonthConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

export const VerificationsDueMonthPage = () => (
  <ReportListTemplate config={verificationDueMonthConfig} />
);
