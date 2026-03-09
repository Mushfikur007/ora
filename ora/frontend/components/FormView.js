/**
 * FormView - Dynamic form view rendered from backend ViewDef.
 *
 * Supports create and edit modes.
 * Auto-generates form fields from ViewDef.arch.fields.
 */
import { useState, useMemo, useEffect } from 'react';
import { useRouter } from 'next/router';
import { ArrowLeft, Save, Trash2, X, Edit3, Check } from 'lucide-react';
import { Btn, Badge, Skeleton } from './UI';
import { FieldInput, FieldDisplay } from './FieldRenderer';
import { prettifyModel } from '../lib/registry';

export default function FormView({
  model,
  viewDef,
  record,
  loading,
  isNew = false,
  onSave,
  onDelete,
  error,
}) {
  const router = useRouter();
  const [formData, setFormData] = useState({});
  const [editMode, setEditMode] = useState(isNew);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState(null);

  // Initialize form data from record
  useEffect(() => {
    if (record) {
      setFormData({ ...record });
    }
  }, [record]);

  // Get fields from view definition
  const fields = useMemo(() => {
    if (!viewDef?.arch?.fields) return [];
    return viewDef.arch.fields.filter((f) => !f.invisible);
  }, [viewDef]);

  // Group fields into sections
  const { requiredFields, optionalFields, readonlyFields } = useMemo(() => {
    const required = fields.filter((f) => f.required && !f.readonly);
    const readonly = fields.filter((f) => f.readonly || f.name === 'id' || f.name === 'created_at' || f.name === 'updated_at');
    const optional = fields.filter((f) => !f.required && !f.readonly && f.name !== 'id' && f.name !== 'created_at' && f.name !== 'updated_at');
    return { requiredFields: required, optionalFields: optional, readonlyFields: readonly };
  }, [fields]);

  function handleChange(name, value) {
    setFormData((prev) => ({ ...prev, [name]: value }));
  }

  async function handleSave() {
    if (!onSave) return;
    setSaving(true);
    setSaveError(null);
    try {
      // Build the save data - exclude readonly/system fields
      const data = {};
      fields.forEach((f) => {
        if (f.name === 'id' || f.name === 'created_at' || f.name === 'updated_at') return;
        if (f.readonly && !isNew) return;
        const val = formData[f.name];
        if (val !== undefined && val !== '') {
          data[f.name] = val;
        }
      });
      await onSave(data);
      setEditMode(false);
    } catch (e) {
      setSaveError(e.message);
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete() {
    if (!onDelete) return;
    if (!confirm('Are you sure you want to delete this record?')) return;
    try {
      await onDelete();
      router.push(`/app/${model}`);
    } catch (e) {
      setSaveError(e.message);
    }
  }

  const title = isNew
    ? `New ${prettifyModel(model).replace(/s$/, '')}`
    : formData.name || formData.number || formData.display_name || prettifyModel(model);

  if (loading) {
    return (
      <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-8">
        <div className="space-y-4">
          <Skeleton className="h-6 w-48" />
          <Skeleton className="h-4 w-32" />
          <div className="grid grid-cols-2 gap-4 mt-8">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i}>
                <Skeleton className="h-3 w-20 mb-2" />
                <Skeleton className="h-10 w-full" />
              </div>
            ))}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
        <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100">
          <div className="flex items-center gap-4">
            <button
              onClick={() => router.push(`/app/${model}`)}
              className="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-colors"
            >
              <ArrowLeft size={18} />
            </button>
            <div>
              <h2 className="text-base font-semibold text-gray-900">{title}</h2>
              {!isNew && formData.state && (
                <Badge status={formData.state} size="xs" />
              )}
            </div>
          </div>

          <div className="flex items-center gap-2">
            {editMode ? (
              <>
                <Btn variant="secondary" size="sm" onClick={() => {
                  if (isNew) router.back();
                  else { setFormData({ ...record }); setEditMode(false); }
                }}>
                  <X size={14} /> Discard
                </Btn>
                <Btn size="sm" onClick={handleSave} disabled={saving}>
                  <Save size={14} /> {saving ? 'Saving…' : 'Save'}
                </Btn>
              </>
            ) : (
              <>
                <Btn variant="secondary" size="sm" onClick={() => setEditMode(true)}>
                  <Edit3 size={14} /> Edit
                </Btn>
                {onDelete && (
                  <Btn variant="danger" size="sm" onClick={handleDelete}>
                    <Trash2 size={14} /> Delete
                  </Btn>
                )}
              </>
            )}
          </div>
        </div>

        {/* Error */}
        {(saveError || error) && (
          <div className="mx-6 mt-4 px-4 py-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700">
            {saveError || error}
          </div>
        )}

        {/* Form body */}
        <div className="p-6">
          {/* Required fields */}
          {requiredFields.length > 0 && (
            <div className="mb-8">
              <h3 className="text-xs font-bold text-gray-500 uppercase tracking-wider mb-4">Required Information</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-x-6 gap-y-4">
                {requiredFields.map((field) => (
                  <FieldGroup
                    key={field.name}
                    field={field}
                    value={formData[field.name]}
                    onChange={handleChange}
                    editMode={editMode}
                  />
                ))}
              </div>
            </div>
          )}

          {/* Optional fields */}
          {optionalFields.length > 0 && (
            <div className="mb-8">
              <h3 className="text-xs font-bold text-gray-500 uppercase tracking-wider mb-4">Details</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-x-6 gap-y-4">
                {optionalFields.map((field) => (
                  <FieldGroup
                    key={field.name}
                    field={field}
                    value={formData[field.name]}
                    onChange={handleChange}
                    editMode={editMode}
                  />
                ))}
              </div>
            </div>
          )}

          {/* Readonly / System fields */}
          {!isNew && readonlyFields.length > 0 && (
            <div className="pt-6 border-t border-gray-100">
              <h3 className="text-xs font-bold text-gray-400 uppercase tracking-wider mb-4">System Information</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-x-6 gap-y-3">
                {readonlyFields.map((field) => (
                  <FieldGroup
                    key={field.name}
                    field={field}
                    value={formData[field.name]}
                    onChange={handleChange}
                    editMode={false}
                  />
                ))}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

/* ── Field Group (label + input/display) ─────────────── */
function FieldGroup({ field, value, onChange, editMode }) {
  const label = field.label || field.name.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());

  return (
    <div>
      <label className="block text-xs font-medium text-gray-500 mb-1.5">
        {label}
        {field.required && editMode && <span className="text-red-400 ml-0.5">*</span>}
      </label>
      {editMode && !field.readonly && field.name !== 'id' && field.name !== 'created_at' && field.name !== 'updated_at' ? (
        <FieldInput field={field} value={value} onChange={onChange} />
      ) : (
        <div className="py-2 px-1 text-sm text-gray-900 min-h-[36px]">
          <FieldDisplay field={field} value={value} />
        </div>
      )}
    </div>
  );
}
