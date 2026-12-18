import { operationLogConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const OperationLogsList = () => <ListTemplate config={operationLogConfig} />;
export const OperationLogsCreate = () => <FormTemplate config={operationLogConfig} action="create" />;
export const OperationLogsEdit = () => <FormTemplate config={operationLogConfig} action="edit" />;
export const OperationLogsShow = () => <ShowTemplate config={operationLogConfig} />;
