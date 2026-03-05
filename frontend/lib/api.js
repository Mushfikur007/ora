const BASE = process.env.NEXT_PUBLIC_API_URL || '/api/v1';

async function request(path, opts = {}) {
  const url = `${BASE}${path}`;
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...opts.headers },
    ...opts,
  });
  if (!res.ok) {
    const text = await res.text().catch(() => '');
    throw new Error(`${res.status}: ${text || res.statusText}`);
  }
  return res.json();
}

export const api = {
  /** Raw GET – returns whatever the API sends */
  get: (path) => request(path),

  /** GET that unwraps { data: [...] } → [...].  Falls back to [] if no array. */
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
};

