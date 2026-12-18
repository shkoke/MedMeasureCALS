import { deviceTypeConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const DeviceTypesList = () => <ListTemplate config={deviceTypeConfig} />;
export const DeviceTypesCreate = () => <FormTemplate config={deviceTypeConfig} action="create" />;
export const DeviceTypesEdit = () => <FormTemplate config={deviceTypeConfig} action="edit" />;
export const DeviceTypesShow = () => <ShowTemplate config={deviceTypeConfig} />;
