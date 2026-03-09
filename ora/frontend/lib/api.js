const BASE = process.env.NEXT_PUBLIC_API_URL || '/api/v1';

async function request(path, opts = {}) {
  const url = `${BASE}${path}`;
  const token = typeof window !== 'undefined' ? localStorage.getItem('ora_token') : null;
  const headers = { 'Content-Type': 'application/json', ...opts.headers };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(url, { headers, ...opts });
  if (!res.ok) {
    const text = await res.text().catch(() => '');
    throw new Error(`${res.status}: ${text || res.statusText}`);
  }
  return res.json();
}

export const api = {
  get: (path) => request(path),

  list: async (path) => {
    const res = await request(path);
    if (Array.isArray(res)) return res;
    if (res && Array.isArray(res.data)) return res.data;
    return [];
  },

  post: (path, body) =>
    request(path, { method: 'POST', body: JSON.stringify(body) }),

  put: (path, body) =>
    request(path, { method: 'PUT', body: JSON.stringify(body) }),

  del: (path) => request(path, { method: 'DELETE' }),

  // ── View Registry ─────────────────────────────
  getViews: () => request('/views'),
  getModels: () => request('/views/models'),
  getModelViews: (model) => request(`/views/${model}`),
  getView: (model, type) => request(`/views/${model}/${type}`),
  getMenus: () => request('/menus'),
};

