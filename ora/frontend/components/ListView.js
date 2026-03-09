/**
 * ListView - Dynamic list view rendered from backend ViewDef.
 *
 * Fetches the view definition from /api/v1/views/{model}/list
 * and renders a sortable, searchable data table with all fields.
 */
import { useState, useMemo } from 'react';
import { useRouter } from 'next/router';
import { Plus, Search, List, LayoutGrid, Filter, Download, RefreshCw, ChevronLeft, ChevronRight } from 'lucide-react';
import { Badge, Btn, EmptyState, TableSkeleton } from './UI';
import { renderCellValue } from './FieldRenderer';

const PAGE_SIZE = 25;

export default function ListView({ model, viewDef, records, loading, onRefresh, onCreateClick }) {
  const router = useRouter();
  const [search, setSearch] = useState('');
  const [sortKey, setSortKey] = useState(null);
  const [sortDir, setSortDir] = useState('asc');
  const [page, setPage] = useState(0);
  const [selectedRows, setSelectedRows] = useState(new Set());

  // Get fields from view definition
  const fields = useMemo(() => {
    if (!viewDef?.arch?.fields) return [];
    return viewDef.arch.fields.filter((f) => !f.invisible && f.name !== 'id');
  }, [viewDef]);

  // Filter records by search
  const filtered = useMemo(() => {
    if (!search) return records;
    const q = search.toLowerCase();
    return records.filter((r) =>
      fields.some((f) => {
        const val = r[f.name];
        return val != null && String(val).toLowerCase().includes(q);
      })
    );
  }, [records, search, fields]);

  // Sort records
  const sorted = useMemo(() => {
    if (!sortKey) return filtered;
    return [...filtered].sort((a, b) => {
      const av = a[sortKey] ?? '';
      const bv = b[sortKey] ?? '';
      const cmp = String(av).localeCompare(String(bv), undefined, { numeric: true });
      return sortDir === 'asc' ? cmp : -cmp;
    });
  }, [filtered, sortKey, sortDir]);

  // Paginate
  const totalPages = Math.ceil(sorted.length / PAGE_SIZE);
  const paged = sorted.slice(page * PAGE_SIZE, (page + 1) * PAGE_SIZE);

  function handleSort(key) {
    if (sortKey === key) {
      setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortKey(key);
      setSortDir('asc');
    }
  }

  function handleRowClick(row) {
    if (row.id) {
      router.push(`/app/${model}/${row.id}`);
    }
  }

  function toggleSelect(id) {
    setSelectedRows((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function toggleSelectAll() {
    if (selectedRows.size === paged.length) {
      setSelectedRows(new Set());
    } else {
      setSelectedRows(new Set(paged.map((r) => r.id)));
    }
  }

  // Render cell based on field type
  function renderCell(field, row) {
    const value = row[field.name];

    // Handle status/state fields specially
    if (field.type === 'selection' || field.widget === 'statusbar' || field.widget === 'badge' ||
        field.name === 'status' || field.name === 'state') {
      return <Badge status={String(value || '')} size="xs" />;
    }

    // Handle boolean
    if (field.type === 'boolean') {
      return (
        <span className={`w-2 h-2 rounded-full inline-block ${value ? 'bg-emerald-500' : 'bg-gray-300'}`} />
      );
    }

    return <span className="truncate max-w-[200px] inline-block">{renderCellValue(field, value)}</span>;
  }

  if (loading) {
    return (
      <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
        <TableSkeleton rows={8} cols={fields.length || 5} />
      </div>
    );
  }

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      {/* Toolbar */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3 px-5 py-3 border-b border-gray-100">
        <div className="flex items-center gap-3 flex-1">
          {/* Search */}
          <div className="relative max-w-xs flex-1">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={15} />
            <input
              className="w-full pl-9 pr-3 py-2 text-sm border border-gray-200 rounded-lg bg-gray-50 focus:bg-white focus:ring-2 focus:ring-[#714B67]/20 focus:border-[#714B67] outline-none transition-all"
              placeholder="Search records…"
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(0); }}
            />
          </div>

          {/* Record count */}
          <span className="text-xs text-gray-400 font-medium whitespace-nowrap">
            {filtered.length} record{filtered.length !== 1 ? 's' : ''}
          </span>
        </div>

        <div className="flex items-center gap-2">
          <button onClick={onRefresh} className="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-colors" title="Refresh">
            <RefreshCw size={15} />
          </button>
          {onCreateClick && (
            <Btn size="sm" onClick={onCreateClick}>
              <Plus size={14} /> New
            </Btn>
          )}
        </div>
      </div>

      {/* Table */}
      {!paged.length ? (
        <EmptyState
          icon={List}
          title="No records found"
          description={search ? 'Try a different search term' : 'Create your first record to get started'}
          action={onCreateClick && <Btn size="sm" onClick={onCreateClick}><Plus size={14} /> Create</Btn>}
        />
      ) : (
        <>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="bg-gray-50/80 border-b border-gray-200">
                  <th className="w-10 px-3 py-3">
                    <input
                      type="checkbox"
                      checked={selectedRows.size === paged.length && paged.length > 0}
                      onChange={toggleSelectAll}
                      className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]/20"
                    />
                  </th>
                  {fields.map((f) => (
                    <th
                      key={f.name}
                      className="text-left px-4 py-3 text-xs font-semibold text-gray-500 uppercase tracking-wide cursor-pointer hover:text-gray-700 select-none whitespace-nowrap"
                      onClick={() => handleSort(f.name)}
                    >
                      <span className="flex items-center gap-1">
                        {f.label || f.name.replace(/_/g, ' ')}
                        {sortKey === f.name && (
                          <span className="text-[#714B67] text-[10px]">{sortDir === 'asc' ? '▲' : '▼'}</span>
                        )}
                      </span>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {paged.map((row, i) => (
                  <tr
                    key={row.id || i}
                    className={`transition-colors cursor-pointer ${
                      selectedRows.has(row.id) ? 'bg-purple-50/50' : 'hover:bg-gray-50'
                    }`}
                    onClick={() => handleRowClick(row)}
                  >
                    <td className="w-10 px-3 py-2.5" onClick={(e) => e.stopPropagation()}>
                      <input
                        type="checkbox"
                        checked={selectedRows.has(row.id)}
                        onChange={() => toggleSelect(row.id)}
                        className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]/20"
                      />
                    </td>
                    {fields.map((f) => (
                      <td key={f.name} className="px-4 py-2.5 text-gray-700 text-[13px]">
                        {renderCell(f, row)}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="flex items-center justify-between px-5 py-3 border-t border-gray-100 bg-gray-50/50">
              <span className="text-xs text-gray-500">
                Showing {page * PAGE_SIZE + 1}–{Math.min((page + 1) * PAGE_SIZE, sorted.length)} of {sorted.length}
              </span>
              <div className="flex items-center gap-1">
                <button
                  onClick={() => setPage((p) => Math.max(0, p - 1))}
                  disabled={page === 0}
                  className="p-1.5 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-200 disabled:opacity-30 transition-colors"
                >
                  <ChevronLeft size={16} />
                </button>
                {Array.from({ length: Math.min(totalPages, 5) }).map((_, i) => {
                  const pageNum = totalPages <= 5 ? i : Math.max(0, Math.min(page - 2, totalPages - 5)) + i;
                  return (
                    <button
                      key={pageNum}
                      onClick={() => setPage(pageNum)}
                      className={`w-8 h-8 rounded-lg text-xs font-medium transition-colors ${
                        page === pageNum
                          ? 'bg-[#714B67] text-white'
                          : 'text-gray-500 hover:bg-gray-200'
                      }`}
                    >
                      {pageNum + 1}
                    </button>
                  );
                })}
                <button
                  onClick={() => setPage((p) => Math.min(totalPages - 1, p + 1))}
                  disabled={page >= totalPages - 1}
                  className="p-1.5 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-200 disabled:opacity-30 transition-colors"
                >
                  <ChevronRight size={16} />
                </button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
