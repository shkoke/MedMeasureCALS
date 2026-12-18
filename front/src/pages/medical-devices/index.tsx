import { medicalDeviceConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const MedicalDevicesList = () => <ListTemplate config={medicalDeviceConfig} />;
export const MedicalDevicesCreate = () => <FormTemplate config={medicalDeviceConfig} action="create" />;
export const MedicalDevicesEdit = () => <FormTemplate config={medicalDeviceConfig} action="edit" />;
export const MedicalDevicesShow = () => <ShowTemplate config={medicalDeviceConfig} />;
