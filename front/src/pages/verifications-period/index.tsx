import React, { useState } from 'react';
import { DatePicker } from 'antd';
import dayjs, { Dayjs } from 'dayjs';
import { verificationDueMonthConfig } from '../../core/resources';
import { ReportListTemplate } from '../../core/templates/ReportListTemplate';

const { RangePicker } = DatePicker;

const periodConfig = {
  ...verificationDueMonthConfig,
  name: 'reports/verifications/period',
  apiResource: 'verifications/period',
  pdfType: 'verifications-period',
  label: 'График поверок за произвольный период',
};

export const VerificationsPeriodPage: React.FC = () => {
  const [range, setRange] = useState<[Dayjs, Dayjs]>([
    dayjs().startOf('month'),
    dayjs().add(3, 'month').endOf('month'),
  ]);

  return (
    <ReportListTemplate
      config={periodConfig}
      extraParams={{
        date_from: range[0].format('YYYY-MM-DD'),
        date_to: range[1].format('YYYY-MM-DD'),
      }}
      extraFilterNode={
        <RangePicker
          value={range}
          format="DD.MM.YYYY"
          allowClear={false}
          onChange={(vals) => {
            if (vals && vals[0] && vals[1]) {
              setRange([vals[0], vals[1]]);
            }
          }}
        />
      }
    />
  );
};
