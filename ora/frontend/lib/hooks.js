import { useState, useEffect, useCallback } from 'react';
import { api } from './api';
import { resolveModelPath } from './registry';

/**
 * Fetch view definitions for a model (list, form, etc.)
 */
export function useViews(model) {
  const [views, setViews] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!model) return;
    setLoading(true);
    api.getModelViews(model)
      .then((data) => {
        const viewMap = {};
        const arr = Array.isArray(data) ? data : data?.data || [];
        arr.forEach((v) => { viewMap[v.type] = v; });
        setViews(viewMap);
        setError(null);
      })
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [model]);

  return { views, loading, error };
}

/**
 * Fetch records for a model with CRUD operations.
 */
export function useRecords(model) {
  const [records, setRecords] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const basePath = resolveModelPath(model);

  const load = useCallback(() => {
    if (!model) return;
    setLoading(true);
    api.list(basePath)
      .then((data) => { setRecords(data); setError(null); })
      .catch((e) => { setError(e.message); setRecords([]); })
      .finally(() => setLoading(false));
  }, [model, basePath]);

  useEffect(() => { load(); }, [load]);

  const create = async (data) => {
    const res = await api.post(basePath, data);
    load();
    return res;
  };

  const update = async (id, data) => {
    const res = await api.put(`${basePath}/${id}`, data);
    load();
    return res;
  };

  const remove = async (id) => {
    await api.del(`${basePath}/${id}`);
    load();
  };

  const getOne = async (id) => {
    return api.get(`${basePath}/${id}`);
  };

  return { records, loading, error, reload: load, create, update, remove, getOne };
}

/**
 * Fetch a single record by ID.
 */
export function useRecord(model, id) {
  const [record, setRecord] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const basePath = resolveModelPath(model);

  const load = useCallback(() => {
    if (!model || !id) return;
    setLoading(true);
    api.get(`${basePath}/${id}`)
      .then((data) => { setRecord(data); setError(null); })
      .catch((e) => { setError(e.message); setRecord(null); })
      .finally(() => setLoading(false));
  }, [model, id, basePath]);

  useEffect(() => { load(); }, [load]);

  return { record, loading, error, reload: load };
}

/**
 * Fetch all available models from the view registry.
 */
export function useModels() {
  const [models, setModels] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getModels()
      .then((data) => setModels(Array.isArray(data) ? data : []))
      .catch(() => setModels([]))
      .finally(() => setLoading(false));
  }, []);

  return { models, loading };
}

/**
 * Fetch all menus.
 */
export function useMenus() {
  const [menus, setMenus] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.getMenus()
      .then((data) => setMenus(Array.isArray(data) ? data : data?.data || []))
      .catch(() => setMenus([]))
      .finally(() => setLoading(false));
  }, []);

  return { menus, loading };
}
