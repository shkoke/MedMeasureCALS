import { deviceStatusConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const DeviceStatusesList = () => <ListTemplate config={deviceStatusConfig} />;
export const DeviceStatusesCreate = () => <FormTemplate config={deviceStatusConfig} action="create" />;
export const DeviceStatusesEdit = () => <FormTemplate config={deviceStatusConfig} action="edit" />;
export const DeviceStatusesShow = () => <ShowTemplate config={deviceStatusConfig} />;
