import { verificationHistoryConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const VerificationHistoriesList = () => <ListTemplate config={verificationHistoryConfig} />;
export const VerificationHistoriesCreate = () => <FormTemplate config={verificationHistoryConfig} action="create" />;
export const VerificationHistoriesEdit = () => <FormTemplate config={verificationHistoryConfig} action="edit" />;
export const VerificationHistoriesShow = () => <ShowTemplate config={verificationHistoryConfig} />;
