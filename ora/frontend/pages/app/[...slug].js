/**
 * Dynamic Module View Page
 *
 * Handles all module routes:
 *   /app/{model}         → List view
 *   /app/{model}/new     → Create form
 *   /app/{model}/{id}    → Edit/view form
 *
 * Fetches view definitions from the backend and renders the
 * appropriate view component (ListView, FormView, KanbanView).
 */
import { useState, useEffect, useMemo, useCallback } from 'react';
import { useRouter } from 'next/router';
import Layout from '../../components/Layout';
import ListView from '../../components/ListView';
import FormView from '../../components/FormView';
import KanbanView from '../../components/KanbanView';
import { Btn, EmptyState, Skeleton } from '../../components/UI';
import { useViews, useRecords, useRecord } from '../../lib/hooks';
import { resolveModelPath, prettifyModel, getAppForModel, APPS, getModuleColor, getModuleIcon } from '../../lib/registry';
import { api } from '../../lib/api';
import {
  List, LayoutGrid, Plus, AlertCircle, ArrowLeft, RefreshCw, Kanban,
} from 'lucide-react';

export default function ModulePage() {
  const router = useRouter();
  const { slug, view: viewQuery } = router.query;

  // Parse slug: /app/model or /app/model/id or /app/model/new
  const model = slug?.[0] || null;
  const recordId = slug?.[1] || null;
  const isNew = recordId === 'new';
  const isFormMode = !!recordId;

  // View type from query param or default
  const [viewType, setViewType] = useState(viewQuery || 'list');

  // Update viewType from query
  useEffect(() => {
    if (viewQuery && viewQuery !== viewType) {
      setViewType(viewQuery);
    }
  }, [viewQuery]);

  // Fetch view definitions for this model
  const { views, loading: viewsLoading, error: viewsError } = useViews(model);

  // Fetch records (for list/kanban)
  const {
    records,
    loading: recordsLoading,
    error: recordsError,
    reload,
    create,
    update,
    remove,
    getOne,
  } = useRecords(model);

  // Fetch single record (for form)
  const {
    record,
    loading: recordLoading,
    error: recordError,
    reload: reloadRecord,
  } = useRecord(model, isFormMode && !isNew ? recordId : null);

  // Module info
  const moduleKey = getAppForModel(model || '');
  const appInfo = APPS[moduleKey];
  const moduleColor = appInfo?.color || '#714B67';
  const ModuleIcon = appInfo?.icon || null;
  const pageTitle = prettifyModel(model || '');

  // Get available view defs
  const listView = views?.list || views?.tree || null;
  const formView = views?.form || null;
  const kanbanView = views?.kanban || null;

  // Available view types
  const availableViews = useMemo(() => {
    const avail = [];
    if (listView) avail.push('list');
    if (kanbanView) avail.push('kanban');
    return avail.length ? avail : ['list']; // fallback
  }, [listView, kanbanView]);

  // Handle view type switching
  const switchView = useCallback((type) => {
    setViewType(type);
    router.replace(`/app/${model}?view=${type}`, undefined, { shallow: true });
  }, [model, router]);

  // Handlers
  const handleCreate = () => {
    router.push(`/app/${model}/new`);
  };

  const handleSave = async (formData) => {
    try {
      if (isNew) {
        const res = await create(formData);
        const newId = res?.id || res?.ID;
        if (newId) {
          router.replace(`/app/${model}/${newId}`);
        } else {
          router.push(`/app/${model}`);
        }
      } else {
        await update(recordId, formData);
        reloadRecord();
      }
      return { success: true };
    } catch (err) {
      return { error: err.message };
    }
  };

  const handleDelete = async () => {
    try {
      await remove(recordId);
      router.push(`/app/${model}`);
    } catch (err) {
      return { error: err.message };
    }
  };

  // Breadcrumb
  const breadcrumbParts = [
    { label: appInfo?.name || moduleKey, href: `/apps?open=${moduleKey}` },
    { label: pageTitle, href: `/app/${model}` },
  ];
  if (isFormMode) {
    breadcrumbParts.push({
      label: isNew ? 'New' : (record?.name || record?.title || recordId?.slice(0, 8) || 'Details'),
    });
  }
  const breadcrumb = breadcrumbParts.map((p) => p.label).join(' / ');

  // Loading state
  if (!slug) return null;

  return (
    <Layout title={pageTitle} breadcrumb={breadcrumb}>
      {/* Form Mode */}
      {isFormMode ? (
        <FormMode
          model={model}
          viewDef={formView}
          record={isNew ? null : record}
          loading={isNew ? viewsLoading : (viewsLoading || recordLoading)}
          error={viewsError || recordError}
          isNew={isNew}
          onSave={handleSave}
          onDelete={handleDelete}
          moduleColor={moduleColor}
          pageTitle={pageTitle}
        />
      ) : (
        /* List / Kanban Mode */
        <CollectionMode
          model={model}
          viewType={viewType}
          listView={listView}
          kanbanView={kanbanView}
          records={records}
          loading={viewsLoading || recordsLoading}
          error={viewsError || recordsError}
          availableViews={availableViews}
          onSwitchView={switchView}
          onRefresh={reload}
          onCreate={handleCreate}
          moduleColor={moduleColor}
          ModuleIcon={ModuleIcon}
          pageTitle={pageTitle}
        />
      )}
    </Layout>
  );
}

/* ═══════════════════════════════════════════════════════
   Collection Mode: List or Kanban
   ═══════════════════════════════════════════════════════ */
function CollectionMode({
  model, viewType, listView, kanbanView, records, loading, error,
  availableViews, onSwitchView, onRefresh, onCreate, moduleColor,
  ModuleIcon, pageTitle,
}) {
  const activeView = viewType === 'kanban' ? kanbanView : listView;

  return (
    <div>
      {/* Module Header */}
      <div className="flex items-center justify-between mb-5">
        <div className="flex items-center gap-3">
          {ModuleIcon && (
            <div
              className="w-10 h-10 rounded-xl flex items-center justify-center text-white shadow-sm"
              style={{ backgroundColor: moduleColor }}
            >
              <ModuleIcon size={20} />
            </div>
          )}
          <div>
            <h1 className="text-lg font-bold text-gray-900">{pageTitle}</h1>
            {!loading && (
              <p className="text-xs text-gray-400">
                {records.length} record{records.length !== 1 ? 's' : ''}
              </p>
            )}
          </div>
        </div>

        <div className="flex items-center gap-2">
          {/* View Type Switcher */}
          {availableViews.length > 1 && (
            <div className="flex gap-0.5 bg-white rounded-lg border border-gray-200 p-0.5 mr-2">
              {availableViews.includes('list') && (
                <button
                  onClick={() => onSwitchView('list')}
                  title="List View"
                  className={`p-1.5 rounded-md transition-colors ${
                    viewType === 'list' ? 'bg-gray-100 text-gray-900' : 'text-gray-400 hover:text-gray-600'
                  }`}
                >
                  <List size={16} />
                </button>
              )}
              {availableViews.includes('kanban') && (
                <button
                  onClick={() => onSwitchView('kanban')}
                  title="Kanban View"
                  className={`p-1.5 rounded-md transition-colors ${
                    viewType === 'kanban' ? 'bg-gray-100 text-gray-900' : 'text-gray-400 hover:text-gray-600'
                  }`}
                >
                  <LayoutGrid size={16} />
                </button>
              )}
            </div>
          )}

          <Btn variant="ghost" size="sm" onClick={onRefresh} title="Refresh">
            <RefreshCw size={15} />
          </Btn>
          <Btn variant="primary" size="sm" onClick={onCreate}>
            <Plus size={15} className="mr-1" /> New
          </Btn>
        </div>
      </div>

      {/* Error State */}
      {error && (
        <div className="bg-red-50 border border-red-200 rounded-xl p-4 mb-4 flex items-start gap-3">
          <AlertCircle size={18} className="text-red-500 mt-0.5 shrink-0" />
          <div>
            <p className="text-sm font-medium text-red-800">Failed to load data</p>
            <p className="text-xs text-red-600 mt-0.5">{error}</p>
          </div>
        </div>
      )}

      {/* View Rendering */}
      {viewType === 'kanban' && kanbanView ? (
        <KanbanView
          model={model}
          viewDef={kanbanView}
          records={records}
          loading={loading}
          onCreateClick={onCreate}
        />
      ) : (
        <ListView
          model={model}
          viewDef={activeView}
          records={records}
          loading={loading}
          onRefresh={onRefresh}
          onCreateClick={onCreate}
        />
      )}
    </div>
  );
}

/* ═══════════════════════════════════════════════════════
   Form Mode: View / Edit / Create
   ═══════════════════════════════════════════════════════ */
function FormMode({
  model, viewDef, record, loading, error, isNew,
  onSave, onDelete, moduleColor, pageTitle,
}) {
  const router = useRouter();

  return (
    <div>
      {/* Back Link */}
      <button
        onClick={() => router.push(`/app/${model}`)}
        className="flex items-center gap-1.5 text-sm text-gray-500 hover:text-gray-700 transition-colors mb-4"
      >
        <ArrowLeft size={14} /> Back to {pageTitle}
      </button>

      {/* Error State */}
      {error && (
        <div className="bg-red-50 border border-red-200 rounded-xl p-4 mb-4 flex items-start gap-3">
          <AlertCircle size={18} className="text-red-500 mt-0.5 shrink-0" />
          <div>
            <p className="text-sm font-medium text-red-800">Error loading record</p>
            <p className="text-xs text-red-600 mt-0.5">{error}</p>
          </div>
        </div>
      )}

      <FormView
        model={model}
        viewDef={viewDef}
        record={record}
        loading={loading}
        isNew={isNew}
        onSave={onSave}
        onDelete={onDelete}
        error={error}
      />
    </div>
  );
}
