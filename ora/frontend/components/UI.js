import { useState } from 'react';
import { Search, X, Check } from 'lucide-react';

/* ══════════════════════════════════════════════════════
   StatCard
   ══════════════════════════════════════════════════════ */
export function StatCard({ label, value, sub, icon: Icon, color = 'blue', trend }) {
  const colors = {
    blue: 'bg-blue-50 text-blue-600',
    green: 'bg-emerald-50 text-emerald-600',
    yellow: 'bg-amber-50 text-amber-600',
    red: 'bg-red-50 text-red-600',
    purple: 'bg-purple-50 text-purple-600',
    indigo: 'bg-indigo-50 text-indigo-600',
    orange: 'bg-orange-50 text-orange-600',
  };
  return (
    <div className="bg-white rounded-xl border border-gray-200 p-5 shadow-sm hover:shadow-md transition-all duration-200 group">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-xs font-medium text-gray-500 uppercase tracking-wide">{label}</p>
          <p className="text-2xl font-bold mt-1 text-gray-900">{value ?? '—'}</p>
          {sub && <p className="text-xs text-gray-400 mt-1">{sub}</p>}
          {trend != null && (
            <p className={`text-xs mt-1 font-medium ${trend > 0 ? 'text-emerald-600' : 'text-red-500'}`}>
              {trend > 0 ? '↑' : '↓'} {Math.abs(trend)}%
            </p>
          )}
        </div>
        {Icon && (
          <div className={`w-11 h-11 rounded-xl flex items-center justify-center ${colors[color]} group-hover:scale-110 transition-transform duration-200`}>
            <Icon size={22} />
          </div>
        )}
      </div>
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   DataTable
   ══════════════════════════════════════════════════════ */
export function DataTable({
  columns,
  rows,
  empty = 'No records found',
  searchable = false,
  onRowClick,
  sortable = true,
}) {
  const [q, setQ] = useState('');
  const [sortKey, setSortKey] = useState(null);
  const [sortDir, setSortDir] = useState('asc');

  const filtered = searchable && q
    ? (rows || []).filter((r) =>
        columns.some((c) => String(r[c.key] ?? '').toLowerCase().includes(q.toLowerCase()))
      )
    : rows || [];

  const sorted = sortKey
    ? [...filtered].sort((a, b) => {
        const av = a[sortKey] ?? '';
        const bv = b[sortKey] ?? '';
        const cmp = String(av).localeCompare(String(bv), undefined, { numeric: true });
        return sortDir === 'asc' ? cmp : -cmp;
      })
    : filtered;

  function handleSort(key) {
    if (sortKey === key) {
      setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortKey(key);
      setSortDir('asc');
    }
  }

  return (
    <div>
      {searchable && (
        <div className="px-5 py-3 border-b border-gray-100">
          <div className="relative max-w-xs">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={16} />
            <input
              className="w-full pl-9 pr-3 py-2 text-sm border border-gray-200 rounded-lg bg-white focus:ring-2 focus:ring-purple-200 focus:border-purple-400 outline-none transition-all"
              placeholder="Search…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>
        </div>
      )}
      {!sorted.length ? (
        <div className="text-center py-16 text-gray-400">
          <p className="text-4xl mb-3 opacity-50">📭</p>
          <p className="text-sm font-medium">{empty}</p>
        </div>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="bg-gray-50/80 border-b border-gray-200">
                {columns.map((c) => (
                  <th
                    key={c.key}
                    className="text-left px-5 py-3 text-xs font-semibold text-gray-500 uppercase tracking-wide cursor-pointer hover:text-gray-700 select-none"
                    onClick={() => sortable && handleSort(c.key)}
                  >
                    <span className="flex items-center gap-1">
                      {c.label}
                      {sortKey === c.key && (
                        <span className="text-[#714B67]">{sortDir === 'asc' ? '↑' : '↓'}</span>
                      )}
                    </span>
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {sorted.map((row, i) => (
                <tr
                  key={row.id || i}
                  className={`hover:bg-purple-50/30 transition-colors ${onRowClick ? 'cursor-pointer' : ''}`}
                  onClick={() => onRowClick?.(row)}
                >
                  {columns.map((c) => (
                    <td key={c.key} className="px-5 py-3 text-gray-700 whitespace-nowrap">
                      {c.render ? c.render(row[c.key], row) : (row[c.key] ?? '—')}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   Badge
   ══════════════════════════════════════════════════════ */
export function Badge({ status, size = 'sm' }) {
  const s = (status || '').toLowerCase();
  const map = {
    draft: 'bg-gray-100 text-gray-600',
    new: 'bg-blue-100 text-blue-700',
    open: 'bg-amber-100 text-amber-700',
    pending: 'bg-amber-100 text-amber-700',
    in_progress: 'bg-blue-100 text-blue-700',
    done: 'bg-emerald-100 text-emerald-700',
    paid: 'bg-emerald-100 text-emerald-700',
    approved: 'bg-emerald-100 text-emerald-700',
    active: 'bg-emerald-100 text-emerald-700',
    confirmed: 'bg-blue-100 text-blue-700',
    posted: 'bg-emerald-100 text-emerald-700',
    present: 'bg-emerald-100 text-emerald-700',
    absent: 'bg-red-100 text-red-700',
    cancelled: 'bg-red-100 text-red-700',
    cancel: 'bg-red-100 text-red-700',
    rejected: 'bg-red-100 text-red-700',
    error: 'bg-red-100 text-red-700',
    installed: 'bg-emerald-100 text-emerald-700',
    sent: 'bg-blue-100 text-blue-700',
    sale: 'bg-emerald-100 text-emerald-700',
    won: 'bg-emerald-100 text-emerald-700',
    lost: 'bg-red-100 text-red-700',
  };
  const sizes = {
    xs: 'px-1.5 py-0.5 text-[10px]',
    sm: 'px-2.5 py-0.5 text-xs',
    md: 'px-3 py-1 text-sm',
  };
  return (
    <span className={`inline-flex items-center rounded-full font-semibold capitalize ${map[s] || 'bg-gray-100 text-gray-600'} ${sizes[size]}`}>
      {(status || '').replace(/_/g, ' ')}
    </span>
  );
}

/* ══════════════════════════════════════════════════════
   PageCard
   ══════════════════════════════════════════════════════ */
export function PageCard({ title, action, children }) {
  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      {title && (
        <div className="flex items-center justify-between px-5 py-4 border-b border-gray-100">
          <h3 className="text-sm font-semibold text-gray-900">{title}</h3>
          {action}
        </div>
      )}
      {children}
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   Button
   ══════════════════════════════════════════════════════ */
export function Btn({ children, variant = 'primary', size = 'md', className = '', ...props }) {
  const base = 'inline-flex items-center justify-center gap-2 font-medium rounded-lg transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-1 disabled:opacity-50 disabled:cursor-not-allowed';
  const vars = {
    primary: 'bg-[#714B67] text-white hover:bg-[#5D3E56] focus:ring-[#714B67] shadow-sm hover:shadow',
    secondary: 'bg-white border border-gray-300 text-gray-700 hover:bg-gray-50 focus:ring-gray-300',
    danger: 'bg-red-600 text-white hover:bg-red-700 focus:ring-red-500 shadow-sm',
    ghost: 'text-gray-600 hover:bg-gray-100 focus:ring-gray-200',
    success: 'bg-emerald-600 text-white hover:bg-emerald-700 focus:ring-emerald-500 shadow-sm',
  };
  const sizes = {
    xs: 'px-2 py-1 text-xs',
    sm: 'px-3 py-1.5 text-xs',
    md: 'px-4 py-2 text-sm',
    lg: 'px-5 py-2.5 text-sm',
  };
  return <button className={`${base} ${vars[variant]} ${sizes[size]} ${className}`} {...props}>{children}</button>;
}

/* ══════════════════════════════════════════════════════
   Form helpers
   ══════════════════════════════════════════════════════ */
export function FormField({ label, required, error, children, className = '' }) {
  return (
    <div className={className}>
      {label && (
        <label className="block text-xs font-medium text-gray-600 mb-1.5">
          {label} {required && <span className="text-red-400">*</span>}
        </label>
      )}
      {children}
      {error && <p className="text-xs text-red-500 mt-1">{error}</p>}
    </div>
  );
}

export const inputClass = 'w-full rounded-lg border border-gray-300 text-sm px-3 py-2.5 bg-white shadow-sm focus:border-[#714B67] focus:ring-2 focus:ring-[#714B67]/20 outline-none transition-all placeholder:text-gray-400';

export const selectClass = 'w-full rounded-lg border border-gray-300 text-sm px-3 py-2.5 bg-white shadow-sm focus:border-[#714B67] focus:ring-2 focus:ring-[#714B67]/20 outline-none transition-all';

/* ══════════════════════════════════════════════════════
   Modal
   ══════════════════════════════════════════════════════ */
export function Modal({ open, onClose, title, children, size = 'md' }) {
  if (!open) return null;
  const sizes = { sm: 'max-w-md', md: 'max-w-lg', lg: 'max-w-2xl', xl: 'max-w-4xl', full: 'max-w-6xl' };
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div className={`relative w-full ${sizes[size]} bg-white rounded-2xl shadow-2xl border border-gray-200 max-h-[90vh] flex flex-col`}>
        <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100">
          <h2 className="text-base font-semibold text-gray-900">{title}</h2>
          <button onClick={onClose} className="p-1.5 rounded-lg text-gray-400 hover:bg-gray-100 hover:text-gray-600 transition-colors">
            <X size={18} />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto p-6">{children}</div>
      </div>
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   Tabs
   ══════════════════════════════════════════════════════ */
export function Tabs({ tabs, active, onChange }) {
  return (
    <div className="flex border-b border-gray-200">
      {tabs.map((tab) => (
        <button
          key={tab.id}
          onClick={() => onChange(tab.id)}
          className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors -mb-px ${
            active === tab.id
              ? 'border-[#714B67] text-[#714B67]'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          }`}
        >
          {tab.label}
          {tab.count != null && (
            <span className={`ml-2 px-1.5 py-0.5 text-xs rounded-full ${
              active === tab.id ? 'bg-[#714B67]/10 text-[#714B67]' : 'bg-gray-100 text-gray-500'
            }`}>
              {tab.count}
            </span>
          )}
        </button>
      ))}
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   EmptyState
   ══════════════════════════════════════════════════════ */
export function EmptyState({ icon: Icon, title, description, action }) {
  return (
    <div className="flex flex-col items-center justify-center py-16 text-center">
      {Icon && (
        <div className="w-16 h-16 rounded-2xl bg-gray-100 flex items-center justify-center mb-4">
          <Icon size={28} className="text-gray-400" />
        </div>
      )}
      <h3 className="text-sm font-semibold text-gray-900 mb-1">{title}</h3>
      {description && <p className="text-sm text-gray-500 max-w-sm">{description}</p>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   Skeleton
   ══════════════════════════════════════════════════════ */
export function Skeleton({ className = '' }) {
  return <div className={`animate-pulse bg-gray-200 rounded ${className}`} />;
}

export function TableSkeleton({ rows = 5, cols = 4 }) {
  return (
    <div className="p-5 space-y-3">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex gap-4">
          {Array.from({ length: cols }).map((_, j) => (
            <Skeleton key={j} className="h-4 flex-1" />
          ))}
        </div>
      ))}
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   DropdownMenu
   ══════════════════════════════════════════════════════ */
export function DropdownMenu({ trigger, items, align = 'right' }) {
  const [open, setOpen] = useState(false);
  return (
    <div className="relative">
      <div onClick={() => setOpen(!open)}>{trigger}</div>
      {open && (
        <>
          <div className="fixed inset-0 z-40" onClick={() => setOpen(false)} />
          <div className={`absolute z-50 mt-1 w-48 bg-white rounded-xl border border-gray-200 shadow-xl py-1 ${
            align === 'right' ? 'right-0' : 'left-0'
          }`}>
            {items.map((item, i) =>
              item.divider ? (
                <div key={i} className="border-t border-gray-100 my-1" />
              ) : (
                <button
                  key={i}
                  onClick={() => { item.onClick?.(); setOpen(false); }}
                  className={`w-full text-left px-4 py-2 text-sm flex items-center gap-3 transition-colors ${
                    item.danger ? 'text-red-600 hover:bg-red-50' : 'text-gray-700 hover:bg-gray-50'
                  }`}
                >
                  {item.icon && <item.icon size={15} />}
                  {item.label}
                </button>
              )
            )}
          </div>
        </>
      )}
    </div>
  );
}

/* ══════════════════════════════════════════════════════
   Toast
   ══════════════════════════════════════════════════════ */
export function Toast({ message, type = 'info', onClose }) {
  const colors = {
    info: 'bg-blue-50 border-blue-200 text-blue-800',
    success: 'bg-emerald-50 border-emerald-200 text-emerald-800',
    error: 'bg-red-50 border-red-200 text-red-800',
    warning: 'bg-amber-50 border-amber-200 text-amber-800',
  };
  return (
    <div className={`flex items-center gap-3 px-4 py-3 rounded-xl border text-sm shadow-lg ${colors[type]}`}>
      {type === 'success' && <Check size={16} className="text-emerald-600" />}
      <span className="flex-1">{message}</span>
      {onClose && (
        <button onClick={onClose} className="opacity-60 hover:opacity-100">
          <X size={14} />
        </button>
      )}
    </div>
  );
}
