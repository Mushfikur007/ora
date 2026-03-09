/**
 * KanbanView - Card-based view for visual record management.
 *
 * Groups records by a status/state field and displays them as cards.
 */
import { useState, useMemo } from 'react';
import { useRouter } from 'next/router';
import { Plus, MoreHorizontal, GripVertical } from 'lucide-react';
import { Badge, Btn, EmptyState } from './UI';
import { renderCellValue } from './FieldRenderer';

const STAGE_COLORS = [
  'border-t-blue-400',
  'border-t-amber-400',
  'border-t-emerald-400',
  'border-t-purple-400',
  'border-t-rose-400',
  'border-t-cyan-400',
  'border-t-orange-400',
  'border-t-indigo-400',
];

export default function KanbanView({ model, viewDef, records, loading, onCreateClick }) {
  const router = useRouter();

  // Determine the grouping field (state, status, or stage_id)
  const groupField = useMemo(() => {
    if (!viewDef?.arch?.fields) return 'state';
    const candidates = ['state', 'status', 'stage_id', 'stage'];
    const found = viewDef.arch.fields.find((f) => candidates.includes(f.name));
    return found?.name || 'state';
  }, [viewDef]);

  // Get display fields (exclude group field and id)
  const displayFields = useMemo(() => {
    if (!viewDef?.arch?.fields) return [];
    return viewDef.arch.fields
      .filter((f) => !f.invisible && f.name !== 'id' && f.name !== groupField)
      .slice(0, 4); // Show max 4 fields per card
  }, [viewDef, groupField]);

  // Title field
  const titleField = useMemo(() => {
    const candidates = ['name', 'display_name', 'number', 'title', 'subject'];
    const fields = viewDef?.arch?.fields || [];
    return fields.find((f) => candidates.includes(f.name))?.name || displayFields[0]?.name || 'name';
  }, [viewDef, displayFields]);

  // Group records by the group field
  const groups = useMemo(() => {
    const grouped = {};
    (records || []).forEach((r) => {
      const key = r[groupField] || 'Unassigned';
      if (!grouped[key]) grouped[key] = [];
      grouped[key].push(r);
    });

    // Sort groups by predefined order
    const order = ['draft', 'new', 'open', 'pending', 'in_progress', 'confirmed', 'done', 'paid', 'cancelled'];
    const keys = Object.keys(grouped).sort((a, b) => {
      const ai = order.indexOf(a.toLowerCase());
      const bi = order.indexOf(b.toLowerCase());
      if (ai === -1 && bi === -1) return a.localeCompare(b);
      if (ai === -1) return 1;
      if (bi === -1) return -1;
      return ai - bi;
    });

    return keys.map((key) => ({ key, records: grouped[key] }));
  }, [records, groupField]);

  function handleCardClick(row) {
    if (row.id) {
      router.push(`/app/${model}/${row.id}`);
    }
  }

  if (loading) {
    return (
      <div className="flex gap-4 overflow-x-auto pb-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="w-72 shrink-0 bg-gray-100 rounded-xl p-3 space-y-3 animate-pulse">
            <div className="h-4 bg-gray-200 rounded w-20" />
            {Array.from({ length: 3 }).map((_, j) => (
              <div key={j} className="bg-white rounded-lg p-4 space-y-2">
                <div className="h-3 bg-gray-200 rounded w-3/4" />
                <div className="h-3 bg-gray-200 rounded w-1/2" />
              </div>
            ))}
          </div>
        ))}
      </div>
    );
  }

  if (!groups.length) {
    return (
      <EmptyState
        title="No records"
        description="Create your first record to see the kanban board"
        action={onCreateClick && <Btn size="sm" onClick={onCreateClick}><Plus size={14} /> Create</Btn>}
      />
    );
  }

  return (
    <div className="flex gap-4 overflow-x-auto pb-4 -mx-2 px-2">
      {groups.map(({ key, records: groupRecords }, gi) => (
        <div
          key={key}
          className={`w-72 shrink-0 bg-gray-100/80 rounded-xl border-t-4 ${STAGE_COLORS[gi % STAGE_COLORS.length]}`}
        >
          {/* Column header */}
          <div className="flex items-center justify-between px-3 py-3">
            <div className="flex items-center gap-2">
              <h3 className="text-sm font-semibold text-gray-700 capitalize">
                {key.replace(/_/g, ' ')}
              </h3>
              <span className="px-1.5 py-0.5 text-[10px] font-bold bg-gray-200 text-gray-500 rounded-full">
                {groupRecords.length}
              </span>
            </div>
            {onCreateClick && (
              <button
                onClick={onCreateClick}
                className="p-1 rounded text-gray-400 hover:text-gray-600 hover:bg-gray-200 transition-colors"
              >
                <Plus size={14} />
              </button>
            )}
          </div>

          {/* Cards */}
          <div className="px-2 pb-3 space-y-2 max-h-[65vh] overflow-y-auto ora-scrollbar">
            {groupRecords.map((row) => (
              <div
                key={row.id}
                onClick={() => handleCardClick(row)}
                className="bg-white rounded-lg border border-gray-200 p-3.5 cursor-pointer hover:shadow-md hover:border-gray-300 transition-all group"
              >
                {/* Title */}
                <p className="text-sm font-medium text-gray-900 mb-2 group-hover:text-[#714B67] transition-colors">
                  {row[titleField] || row.name || row.number || 'Untitled'}
                </p>

                {/* Detail fields */}
                <div className="space-y-1.5">
                  {displayFields.slice(0, 3).map((f) => {
                    const val = row[f.name];
                    if (val == null || val === '') return null;

                    if (f.type === 'selection' || f.name === 'status' || f.name === 'state') {
                      return (
                        <span key={f.name}>
                          <Badge status={String(val)} size="xs" />
                        </span>
                      );
                    }

                    return (
                      <div key={f.name} className="flex items-center justify-between text-xs">
                        <span className="text-gray-400">{f.label || f.name.replace(/_/g, ' ')}</span>
                        <span className="text-gray-600 font-medium truncate ml-2">
                          {renderCellValue(f, val)}
                        </span>
                      </div>
                    );
                  })}
                </div>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
