import { personConfig } from '../../core/resources';
import { ListTemplate } from '../../core/templates/ListTemplate';
import { FormTemplate } from '../../core/templates/FormTemplate';
import { ShowTemplate } from '../../core/templates/ShowTemplate';

export const PersonsList = () => <ListTemplate config={personConfig} />;
export const PersonsCreate = () => <FormTemplate config={personConfig} action="create" />;
export const PersonsEdit = () => <FormTemplate config={personConfig} action="edit" />;
export const PersonsShow = () => <ShowTemplate config={personConfig} />;
