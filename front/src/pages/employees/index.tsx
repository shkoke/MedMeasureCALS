import { employeeConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const EmployeesList = () => <ListTemplate config={employeeConfig} />;
export const EmployeesCreate = () => <FormTemplate config={employeeConfig} action="create" />;
export const EmployeesEdit = () => <FormTemplate config={employeeConfig} action="edit" />;
export const EmployeesShow = () => <ShowTemplate config={employeeConfig} />;
