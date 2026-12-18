import { maintenanceLogConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const MaintenanceLogsList = () => <ListTemplate config={maintenanceLogConfig} />;
export const MaintenanceLogsCreate = () => <FormTemplate config={maintenanceLogConfig} action="create" />;
export const MaintenanceLogsEdit = () => <FormTemplate config={maintenanceLogConfig} action="edit" />;
export const MaintenanceLogsShow = () => <ShowTemplate config={maintenanceLogConfig} />;
