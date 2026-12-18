import React, { useEffect, useState } from 'react';
import { DatePicker, Form, Input, InputNumber, Radio, Select, Spin } from 'antd';
import { Create, Edit, useForm } from '@refinedev/antd';
import dayjs from 'dayjs';
import { FieldConfig, ResourceConfig } from '../resources';
import { API_URL } from '../../dataProvider';

interface FormTemplateProps<T> {
  config: ResourceConfig<T>;
  action: 'create' | 'edit';
}

export const FormTemplate = <T extends { id?: string; [key: string]: any }>({
  config,
  action,
}: FormTemplateProps<T>) => {
  const { formProps, saveButtonProps, query } = useForm<T>({
    resource: config.name,
    action,
    redirect: 'list',
  });

  const [relationOptions, setRelationOptions] = useState<Record<string, { value: string; label: string }[]>>({});
  const [loadingRelations, setLoadingRelations] = useState(false);

  useEffect(() => {
    const uuidFields = config.fields.filter((f) => f.type === 'uuid-select' && f.resource);
    if (uuidFields.length === 0) return;

    let cancelled = false;
    const loadRelations = async () => {
      setLoadingRelations(true);
      const map: Record<string, { value: string; label: string }[]> = {};
      await Promise.all(
        uuidFields.map(async (f) => {
          try {
            const resp = await fetch(`${API_URL}/${f.resource}?_start=0&_end=200`);
            const items = await resp.json();
            const arr = Array.isArray(items) ? items : Array.isArray(items?.data) ? items.data : [];
            map[String(f.name)] = arr.map((item: any) => {
              const label =
                typeof f.optionLabel === 'function'
                  ? f.optionLabel(item)
                  : item[f.optionLabel || 'name'] || item.id;
              return { value: item.id, label: String(label) };
            });
          } catch {
            map[String(f.name)] = [];
          }
        })
      );
      if (!cancelled) {
        setRelationOptions(map);
        setLoadingRelations(false);
      }
    };

    loadRelations();
    return () => {
      cancelled = true;
    };
  }, [config]);

  const initialValues = React.useMemo(() => {
    const record = query?.data?.data as Record<string, any> | undefined;
    if (!record) return undefined;
    const values: Record<string, any> = { ...record };
    for (const field of config.fields) {
      if (field.type === 'date' && values[String(field.name)]) {
        values[String(field.name)] = dayjs(values[String(field.name)]);
      }
    }
    return values;
  }, [query?.data?.data, config.fields]);

  const renderControl = (field: FieldConfig<T>) => {
    switch (field.type) {
      case 'textarea':
        return <Input.TextArea rows={3} placeholder={field.label} />;
      case 'number':
        return <InputNumber style={{ width: '100%' }} placeholder={field.label} />;
      case 'money':
        return <InputNumber style={{ width: '100%' }} min={0} step={100} addonAfter="₽" />;
      case 'date':
        return <DatePicker style={{ width: '100%' }} format={field.format || 'DD.MM.YYYY'} />;
      case 'radio':
        return (
          <Radio.Group>
            {field.options?.map((opt) => (
              <Radio key={opt.value} value={opt.value}>
                {opt.label}
              </Radio>
            ))}
          </Radio.Group>
        );
      case 'select':
        return (
          <Select
            placeholder={`Выберите: ${field.label}`}
            options={field.options}
            allowClear={!field.required}
          />
        );
      case 'array':
        return (
          <Select
            mode="tags"
            placeholder="Введите значение и нажмите Enter (напр. мВ, мм рт. ст.)"
            tokenSeparators={[',']}
          />
        );
      case 'uuid-select':
        return (
          <Select
            showSearch
            allowClear={!field.required}
            loading={loadingRelations}
            placeholder={`Выберите: ${field.label}`}
            optionFilterProp="label"
            options={relationOptions[String(field.name)] || []}
          />
        );
      default:
        return <Input placeholder={field.label} />;
    }
  };

  const formNode = (
    <Form
      {...formProps}
      layout="vertical"
      initialValues={action === 'edit' ? initialValues : undefined}
      key={action === 'edit' && initialValues ? initialValues.id : 'create'}
    >
      {config.fields.map((field) => {
        const rules = [...(field.rules || [])];
        if (field.required) {
          rules.unshift({ required: true, message: `Поле «${field.label}» обязательно` });
        }
        return (
          <Form.Item
            key={String(field.name)}
            name={String(field.name)}
            label={field.label}
            rules={rules}
          >
            {renderControl(field)}
          </Form.Item>
        );
      })}
    </Form>
  );

  if (action === 'edit') {
    return (
      <Edit title={`Редактировать: ${config.label}`} saveButtonProps={saveButtonProps} isLoading={query?.isLoading}>
        {query?.isLoading ? <Spin /> : formNode}
      </Edit>
    );
  }

  return (
    <Create title={`Создать: ${config.label}`} saveButtonProps={saveButtonProps}>
      {formNode}
    </Create>
  );
};
