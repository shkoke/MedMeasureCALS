import { DataProvider, HttpError } from '@refinedev/core';
import dayjs from 'dayjs';

export const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

function normalizePayload(variables: Record<string, any>): Record<string, any> {
  const result: Record<string, any> = {};
  for (const [key, value] of Object.entries(variables || {})) {
    if (value === undefined) continue;
    if (dayjs.isDayjs(value)) {
      result[key] = value.format('YYYY-MM-DD') + 'T00:00:00Z';
    } else if (value instanceof Date) {
      result[key] = value.toISOString();
    } else {
      result[key] = value;
    }
  }
  return result;
}

async function parseResponse(response: Response) {
  const text = await response.text();
  let json: any = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = null;
  }

  if (!response.ok) {
    const error: HttpError = {
      message: json?.error || response.statusText || 'Ошибка сервера',
      statusCode: response.status,
    };
    throw error;
  }

  return json;
}

export const dataProvider: DataProvider = {
  getList: async ({ resource, pagination, filters, sorters }) => {
    const currentPage = (pagination as any)?.currentPage ?? (pagination as any)?.current ?? 1;
    const pageSize = (pagination as any)?.pageSize ?? 10;

    const start = (currentPage - 1) * pageSize;
    const end = start + pageSize;

    const params = new URLSearchParams();
    params.append('_start', String(start));
    params.append('_end', String(end));

    if (sorters && sorters.length > 0) {
      params.append('_sort', sorters[0].field);
      params.append('_order', sorters[0].order);
    }

    if (filters) {
      filters.forEach((filter: any) => {
        if ('field' in filter && filter.value !== undefined && filter.value !== '') {
          params.append(filter.field, String(filter.value));
        }
      });
    }

    const response = await fetch(`${API_URL}/${resource}?${params.toString()}`);
    const json = await parseResponse(response);

    if (json && typeof json === 'object' && 'data' in json && Array.isArray(json.data)) {
      return {
        data: json.data,
        total: json.total ?? json.data.length,
        ...json,
      } as any;
    }

    if (Array.isArray(json)) {
      const totalStr = response.headers.get('X-Total-Count');
      const total = totalStr ? parseInt(totalStr, 10) : json.length;
      return {
        data: json,
        total,
      };
    }

    return {
      data: [],
      total: 0,
    };
  },

  getOne: async ({ resource, id }) => {
    const response = await fetch(`${API_URL}/${resource}/${id}`);
    const data = await parseResponse(response);
    return { data };
  },

  getMany: async ({ resource, ids }) => {
    if (!ids || ids.length === 0) return { data: [] };
    const params = ids.map((id) => `id=${encodeURIComponent(String(id))}`).join('&');
    const response = await fetch(`${API_URL}/${resource}?${params}`);
    const json = await parseResponse(response);

    const result = Array.isArray(json?.data)
      ? json.data
      : Array.isArray(json)
        ? json
        : [];
    return { data: result };
  },

  create: async ({ resource, variables }) => {
    const response = await fetch(`${API_URL}/${resource}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(normalizePayload(variables as Record<string, any>)),
    });
    const data = await parseResponse(response);
    return { data };
  },

  update: async ({ resource, id, variables }) => {
    const response = await fetch(`${API_URL}/${resource}/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(normalizePayload(variables as Record<string, any>)),
    });
    const data = await parseResponse(response);
    return { data };
  },

  deleteOne: async ({ resource, id }) => {
    const response = await fetch(`${API_URL}/${resource}/${id}`, {
      method: 'DELETE',
    });
    await parseResponse(response);
    return { data: { id } as any };
  },

  getApiUrl: () => API_URL,
};
