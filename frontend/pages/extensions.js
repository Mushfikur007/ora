import { useEffect, useState } from 'react';
import { Download, Trash2, Search, Puzzle } from 'lucide-react';
import Layout from '../components/Layout';
import { Badge, Btn } from '../components/UI';
import { api } from '../lib/api';

export default function ExtensionsPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [q, setQ] = useState('');

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/extensions/modules').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function toggleModule(mod) {
    const action = mod.status === 'installed' ? api.del : api.post;
    const path = mod.status === 'installed'
      ? `/extensions/modules/${mod.id}`
      : '/extensions/modules';
    const body = mod.status === 'installed' ? undefined : { module_code: mod.module_code };
    (body ? action(path, body) : action(path))
      .then(() => load())
      .catch((err) => alert(err.message));
  }

  const filtered = q
    ? rows.filter((r) =>
        (r.module_name || '').toLowerCase().includes(q.toLowerCase()) ||
        (r.module_code || '').toLowerCase().includes(q.toLowerCase())
      )
    : rows;

  return (
    <Layout title="Apps Store" breadcrumb="System / Apps Store">
      {/* Search bar */}
      <div className="mb-4">
        <div className="relative max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={16} />
          <input
            className="w-full pl-9 pr-3 py-2.5 text-sm border border-gray-200 rounded-lg bg-white focus:ring-2 focus:ring-purple-200 focus:border-purple-400 outline-none"
            placeholder="Search apps…"
            value={q}
            onChange={(e) => setQ(e.target.value)}
          />
        </div>
      </div>

      {loading ? (
        <div className="py-20 text-center text-gray-400">Loading…</div>
      ) : !filtered.length ? (
        <div className="py-20 text-center text-gray-400">
          <p className="text-4xl mb-2">📦</p>
          <p className="text-sm">No apps found</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {filtered.map((mod) => (
            <div
              key={mod.id || mod.module_code}
              className="bg-white rounded-xl border border-gray-200 shadow-sm p-5 flex flex-col justify-between hover:shadow-md transition-shadow"
            >
              <div>
                <div className="flex items-center gap-3 mb-3">
                  <div className="w-10 h-10 rounded-lg bg-purple-50 text-[#714B67] flex items-center justify-center">
                    <Puzzle size={20} />
                  </div>
                  <div>
                    <h3 className="text-sm font-semibold text-gray-900">{mod.module_name || mod.module_code}</h3>
                    <p className="text-xs text-gray-400">{mod.module_code}</p>
                  </div>
                </div>
                <div className="flex items-center gap-2 mb-4">
                  {mod.version && <span className="text-xs text-gray-500">v{mod.version}</span>}
                  <Badge status={mod.status} />
                  {mod.created_at && (
                    <span className="text-xs text-gray-400 ml-auto">
                      {new Date(mod.created_at).toLocaleDateString()}
                    </span>
                  )}
                </div>
              </div>
              <div>
                {mod.status === 'installed' ? (
                  <Btn variant="danger" size="sm" onClick={() => toggleModule(mod)} className="w-full">
                    <Trash2 size={14} /> Uninstall
                  </Btn>
                ) : (
                  <Btn size="sm" onClick={() => toggleModule(mod)} className="w-full">
                    <Download size={14} /> Install
                  </Btn>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </Layout>
  );
}
