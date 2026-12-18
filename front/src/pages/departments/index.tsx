import { departmentConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const DepartmentsList = () => <ListTemplate config={departmentConfig} />;
export const DepartmentsCreate = () => <FormTemplate config={departmentConfig} action="create" />;
export const DepartmentsEdit = () => <FormTemplate config={departmentConfig} action="edit" />;
export const DepartmentsShow = () => <ShowTemplate config={departmentConfig} />;
