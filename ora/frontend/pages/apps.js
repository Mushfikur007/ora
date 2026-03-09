/**
 * Apps Store - Browse, install, and manage ORA ERP modules.
 *
 * Shows all available apps grouped by category with search and filtering.
 * Each app card shows its models and allows navigating to the module views.
 */
import { useState, useMemo, useEffect } from 'react';
import { useRouter } from 'next/router';
import Link from 'next/link';
import Layout from '../components/Layout';
import { Btn, Badge, Modal, EmptyState } from '../components/UI';
import { APPS, APP_CATEGORIES, prettifyModel, getModuleColor } from '../lib/registry';
import { api } from '../lib/api';
import {
  Search, Download, Trash2, Star, ExternalLink, Filter, Grid3X3,
  List, Check, Package, ArrowRight, ChevronRight, Eye, Database,
} from 'lucide-react';

export default function AppsPage() {
  const router = useRouter();
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('All');
  const [viewMode, setViewMode] = useState('grid'); // grid | list
  const [models, setModels] = useState([]);
  const [allViews, setAllViews] = useState([]);
  const [selectedApp, setSelectedApp] = useState(null);

  // Load models from backend
  useEffect(() => {
    api.getModels()
      .then((data) => setModels(Array.isArray(data) ? data : []))
      .catch(() => {});
    api.getViews()
      .then((data) => setAllViews(Array.isArray(data) ? data : data?.data || []))
      .catch(() => {});
  }, []);

  // Open app detail from URL query
  useEffect(() => {
    if (router.query.open && APPS[router.query.open]) {
      setSelectedApp(router.query.open);
    }
  }, [router.query.open]);

  // Group views by module
  const moduleViews = useMemo(() => {
    const map = {};
    allViews.forEach((v) => {
      if (!map[v.module]) map[v.module] = {};
      if (!map[v.module][v.model]) map[v.module][v.model] = [];
      map[v.module][v.model].push(v);
    });
    return map;
  }, [allViews]);

  // Build app list with status
  const apps = useMemo(() => {
    return Object.entries(APPS).map(([key, app]) => {
      const appModels = moduleViews[key] ? Object.keys(moduleViews[key]) : [];
      const modelCount = appModels.length;
      const viewCount = appModels.reduce((sum, m) => sum + (moduleViews[key]?.[m]?.length || 0), 0);
      return { key, ...app, models: appModels, modelCount, viewCount };
    });
  }, [moduleViews]);

  // Filter apps
  const filtered = useMemo(() => {
    return apps.filter((app) => {
      if (category !== 'All' && app.category !== category) return false;
      if (search) {
        const q = search.toLowerCase();
        return app.name.toLowerCase().includes(q) ||
               app.summary.toLowerCase().includes(q) ||
               app.key.includes(q);
      }
      return true;
    });
  }, [apps, category, search]);

  // Group by category
  const grouped = useMemo(() => {
    if (category !== 'All') return [{ category, apps: filtered }];
    const cats = {};
    filtered.forEach((app) => {
      if (!cats[app.category]) cats[app.category] = [];
      cats[app.category].push(app);
    });
    return Object.entries(cats).map(([cat, apps]) => ({ category: cat, apps }));
  }, [filtered, category]);

  const selectedAppData = selectedApp ? apps.find((a) => a.key === selectedApp) : null;

  return (
    <Layout title="Apps" breadcrumb="Apps Store">
      {/* Hero */}
      <div className="bg-gradient-to-br from-[#1B1B2F] to-[#2D2B55] rounded-2xl p-6 md:p-8 mb-6 text-white relative overflow-hidden">
        <div className="relative z-10">
          <h2 className="text-xl md:text-2xl font-bold mb-2">ORA App Store</h2>
          <p className="text-white/60 text-sm max-w-lg mb-5">
            Browse and manage all your business modules. Each app includes views, forms, and automation
            to help you manage your operations efficiently.
          </p>
          <div className="flex flex-wrap items-center gap-4">
            <div className="flex items-center gap-3 text-sm">
              <span className="flex items-center gap-1.5 px-3 py-1.5 bg-white/10 rounded-lg">
                <Package size={14} /> {apps.length} Apps
              </span>
              <span className="flex items-center gap-1.5 px-3 py-1.5 bg-white/10 rounded-lg">
                <Database size={14} /> {models.length} Models
              </span>
              <span className="flex items-center gap-1.5 px-3 py-1.5 bg-white/10 rounded-lg">
                <Eye size={14} /> {allViews.length} Views
              </span>
            </div>
          </div>
        </div>
        <div className="absolute -right-8 -top-8 w-48 h-48 bg-white/5 rounded-full" />
        <div className="absolute right-20 -bottom-12 w-32 h-32 bg-white/5 rounded-full" />
      </div>

      {/* Toolbar */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center gap-3 mb-6">
        {/* Search */}
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={16} />
          <input
            className="w-full pl-9 pr-4 py-2.5 text-sm bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-[#714B67]/20 focus:border-[#714B67] outline-none shadow-sm transition-all"
            placeholder="Search apps…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>

        {/* Category filter */}
        <div className="flex gap-1 bg-white rounded-lg border border-gray-200 p-1 shadow-sm overflow-x-auto">
          {['All', ...APP_CATEGORIES].map((cat) => (
            <button
              key={cat}
              onClick={() => setCategory(cat)}
              className={`px-3 py-1.5 text-xs font-medium rounded-md whitespace-nowrap transition-colors ${
                category === cat
                  ? 'bg-[#714B67] text-white'
                  : 'text-gray-600 hover:bg-gray-100'
              }`}
            >
              {cat}
            </button>
          ))}
        </div>

        {/* View toggle */}
        <div className="flex gap-0.5 bg-white rounded-lg border border-gray-200 p-0.5">
          <button
            onClick={() => setViewMode('grid')}
            className={`p-1.5 rounded-md transition-colors ${viewMode === 'grid' ? 'bg-gray-100 text-gray-900' : 'text-gray-400'}`}
          >
            <Grid3X3 size={16} />
          </button>
          <button
            onClick={() => setViewMode('list')}
            className={`p-1.5 rounded-md transition-colors ${viewMode === 'list' ? 'bg-gray-100 text-gray-900' : 'text-gray-400'}`}
          >
            <List size={16} />
          </button>
        </div>
      </div>

      {/* App Grid */}
      {!filtered.length ? (
        <EmptyState
          icon={Package}
          title="No apps found"
          description="Try a different search term or category filter"
        />
      ) : (
        grouped.map(({ category: cat, apps: catApps }) => (
          <div key={cat} className="mb-8">
            <h2 className="text-xs font-bold text-gray-500 uppercase tracking-wider mb-3 flex items-center gap-2">
              {cat}
              <span className="text-gray-300 font-normal">({catApps.length})</span>
            </h2>

            {viewMode === 'grid' ? (
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
                {catApps.map((app) => (
                  <AppCard
                    key={app.key}
                    app={app}
                    onClick={() => setSelectedApp(app.key)}
                  />
                ))}
              </div>
            ) : (
              <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden divide-y divide-gray-100">
                {catApps.map((app) => (
                  <AppListRow
                    key={app.key}
                    app={app}
                    onClick={() => setSelectedApp(app.key)}
                  />
                ))}
              </div>
            )}
          </div>
        ))
      )}

      {/* App Detail Modal */}
      <Modal
        open={!!selectedAppData}
        onClose={() => { setSelectedApp(null); router.replace('/apps', undefined, { shallow: true }); }}
        title={selectedAppData?.name || ''}
        size="lg"
      >
        {selectedAppData && (
          <AppDetail
            app={selectedAppData}
            views={moduleViews[selectedAppData.key] || {}}
          />
        )}
      </Modal>
    </Layout>
  );
}

/* ── App Card ────────────────────────────────────── */
function AppCard({ app, onClick }) {
  const Icon = app.icon;
  return (
    <div
      onClick={onClick}
      className="group bg-white rounded-xl border border-gray-200 shadow-sm hover:shadow-lg hover:border-gray-300 transition-all cursor-pointer overflow-hidden"
    >
      <div className="p-5">
        <div className="flex items-start gap-4">
          <div
            className="w-12 h-12 rounded-xl flex items-center justify-center text-white shrink-0 shadow-sm group-hover:shadow-md group-hover:scale-105 transition-all"
            style={{ backgroundColor: app.color }}
          >
            <Icon size={22} />
          </div>
          <div className="flex-1 min-w-0">
            <h3 className="font-semibold text-sm text-gray-900 group-hover:text-[#714B67] transition-colors">{app.name}</h3>
            <p className="text-xs text-gray-500 mt-0.5 line-clamp-2">{app.summary}</p>
          </div>
        </div>
      </div>
      <div className="px-5 py-3 border-t border-gray-100 bg-gray-50/50 flex items-center justify-between">
        <div className="flex items-center gap-3">
          {app.modelCount > 0 && (
            <span className="text-[10px] text-gray-400 font-medium">
              {app.modelCount} model{app.modelCount !== 1 ? 's' : ''}
            </span>
          )}
          {app.viewCount > 0 && (
            <span className="text-[10px] text-gray-400 font-medium">
              {app.viewCount} view{app.viewCount !== 1 ? 's' : ''}
            </span>
          )}
        </div>
        <Badge status={app.installed ? 'installed' : 'available'} size="xs" />
      </div>
    </div>
  );
}

/* ── App List Row ────────────────────────────────── */
function AppListRow({ app, onClick }) {
  const Icon = app.icon;
  return (
    <div
      onClick={onClick}
      className="flex items-center gap-4 px-5 py-4 hover:bg-gray-50 transition-colors cursor-pointer"
    >
      <div
        className="w-10 h-10 rounded-lg flex items-center justify-center text-white shrink-0"
        style={{ backgroundColor: app.color }}
      >
        <Icon size={18} />
      </div>
      <div className="flex-1 min-w-0">
        <h3 className="text-sm font-medium text-gray-900">{app.name}</h3>
        <p className="text-xs text-gray-500 truncate">{app.summary}</p>
      </div>
      <div className="flex items-center gap-4">
        {app.modelCount > 0 && (
          <span className="text-xs text-gray-400">{app.modelCount} models</span>
        )}
        <Badge status={app.installed ? 'installed' : 'available'} size="xs" />
        <ChevronRight size={16} className="text-gray-300" />
      </div>
    </div>
  );
}

/* ── App Detail ──────────────────────────────────── */
function AppDetail({ app, views }) {
  const Icon = app.icon;
  const modelList = Object.keys(views);

  return (
    <div>
      {/* App header */}
      <div className="flex items-start gap-5 mb-6">
        <div
          className="w-16 h-16 rounded-2xl flex items-center justify-center text-white shrink-0 shadow-lg"
          style={{ backgroundColor: app.color }}
        >
          <Icon size={28} />
        </div>
        <div>
          <h2 className="text-lg font-bold text-gray-900">{app.name}</h2>
          <p className="text-sm text-gray-500 mt-0.5">{app.summary}</p>
          <div className="flex items-center gap-3 mt-3">
            <Badge status={app.installed ? 'installed' : 'available'} />
            <span className="text-xs text-gray-400">{app.category}</span>
            {app.modelCount > 0 && (
              <span className="text-xs text-gray-400">{app.modelCount} models · {app.viewCount} views</span>
            )}
          </div>
        </div>
      </div>

      {/* Models & Views */}
      {modelList.length > 0 ? (
        <div>
          <h3 className="text-xs font-bold text-gray-500 uppercase tracking-wider mb-3">
            Models & Views
          </h3>
          <div className="space-y-2">
            {modelList.map((model) => {
              const modelViews = views[model] || [];
              return (
                <div
                  key={model}
                  className="bg-gray-50 rounded-xl border border-gray-200 p-4"
                >
                  <div className="flex items-center justify-between mb-2">
                    <h4 className="text-sm font-semibold text-gray-800">
                      {prettifyModel(model)}
                    </h4>
                    <Link
                      href={`/app/${model}`}
                      className="text-xs text-[#714B67] hover:underline font-medium flex items-center gap-1"
                    >
                      Open <ArrowRight size={12} />
                    </Link>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    {modelViews.map((v) => (
                      <Link
                        key={v.id || `${v.model}-${v.type}`}
                        href={`/app/${model}?view=${v.type}`}
                        className="inline-flex items-center gap-1.5 px-2.5 py-1 text-xs bg-white border border-gray-200 rounded-lg text-gray-600 hover:border-[#714B67] hover:text-[#714B67] transition-colors"
                      >
                        <Eye size={12} /> {v.type} view
                        {v.arch?.fields && (
                          <span className="text-gray-400">({v.arch.fields.length} fields)</span>
                        )}
                      </Link>
                    ))}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      ) : (
        <div className="text-center py-8 text-gray-400">
          <Database size={24} className="mx-auto mb-2 opacity-50" />
          <p className="text-sm">No views registered for this module yet.</p>
          <p className="text-xs mt-1">Views will appear here once the module is initialized.</p>
        </div>
      )}
    </div>
  );
}
