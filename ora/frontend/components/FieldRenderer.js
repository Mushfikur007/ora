/**
 * FieldRenderer - Renders form fields and display values based on ViewField type.
 *
 * Supports: char, text, integer, float, decimal, boolean, date, datetime,
 *           selection, many2one, one2many, json, status (widget)
 */
import { Badge, inputClass, selectClass } from './UI';

/**
 * Render a field value for display (read-only).
 */
export function FieldDisplay({ field, value }) {
  if (value == null || value === '') return <span className="text-gray-400">—</span>;

  switch (field.type) {
    case 'boolean':
      return (
        <span className={`inline-flex items-center gap-1.5 text-xs font-medium ${value ? 'text-emerald-600' : 'text-gray-400'}`}>
          <span className={`w-2 h-2 rounded-full ${value ? 'bg-emerald-500' : 'bg-gray-300'}`} />
          {value ? 'Yes' : 'No'}
        </span>
      );

    case 'date':
      try { return <span>{new Date(value).toLocaleDateString()}</span>; }
      catch { return <span>{String(value)}</span>; }

    case 'datetime':
      try { return <span>{new Date(value).toLocaleString()}</span>; }
      catch { return <span>{String(value)}</span>; }

    case 'float':
    case 'decimal':
      return <span>{Number(value).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>;

    case 'integer':
      return <span>{Number(value).toLocaleString()}</span>;

    case 'selection':
      return <Badge status={String(value)} />;

    case 'json':
      return (
        <pre className="text-xs bg-gray-50 rounded-lg p-2 overflow-auto max-w-xs max-h-20 text-gray-600">
          {typeof value === 'string' ? value : JSON.stringify(value, null, 2)}
        </pre>
      );

    case 'many2one':
      if (typeof value === 'string') {
        // UUID - show truncated
        return <span className="font-mono text-xs text-gray-500">{value.slice(0, 8)}…</span>;
      }
      return <span>{String(value)}</span>;

    case 'text':
      return <span className="line-clamp-2">{String(value)}</span>;

    default:
      // Handle widget overrides
      if (field.widget === 'monetary' || field.widget === 'currency') {
        return <span className="font-medium">${Number(value || 0).toFixed(2)}</span>;
      }
      if (field.widget === 'statusbar' || field.widget === 'badge') {
        return <Badge status={String(value)} />;
      }
      return <span>{String(value)}</span>;
  }
}

/**
 * Render a form input for editing.
 */
export function FieldInput({ field, value, onChange, disabled = false }) {
  const name = field.name;
  const isRequired = field.required;
  const isReadonly = field.readonly || disabled;

  switch (field.type) {
    case 'boolean':
      return (
        <label className="relative inline-flex items-center cursor-pointer">
          <input
            type="checkbox"
            checked={!!value}
            onChange={(e) => onChange(name, e.target.checked)}
            disabled={isReadonly}
            className="sr-only peer"
          />
          <div className="w-9 h-5 bg-gray-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-[#714B67]/30 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-[#714B67]" />
        </label>
      );

    case 'text':
      return (
        <textarea
          className={`${inputClass} min-h-[80px] resize-y`}
          value={value || ''}
          onChange={(e) => onChange(name, e.target.value)}
          required={isRequired}
          readOnly={isReadonly}
          placeholder={field.label}
        />
      );

    case 'integer':
      return (
        <input
          type="number"
          step="1"
          className={inputClass}
          value={value ?? ''}
          onChange={(e) => onChange(name, e.target.value === '' ? '' : parseInt(e.target.value, 10))}
          required={isRequired}
          readOnly={isReadonly}
          placeholder={field.label}
        />
      );

    case 'float':
    case 'decimal':
      return (
        <input
          type="number"
          step="0.01"
          className={inputClass}
          value={value ?? ''}
          onChange={(e) => onChange(name, e.target.value === '' ? '' : parseFloat(e.target.value))}
          required={isRequired}
          readOnly={isReadonly}
          placeholder={field.label}
        />
      );

    case 'date':
      return (
        <input
          type="date"
          className={inputClass}
          value={value ? value.slice(0, 10) : ''}
          onChange={(e) => onChange(name, e.target.value)}
          required={isRequired}
          readOnly={isReadonly}
        />
      );

    case 'datetime':
      return (
        <input
          type="datetime-local"
          className={inputClass}
          value={value ? value.slice(0, 16) : ''}
          onChange={(e) => onChange(name, e.target.value)}
          required={isRequired}
          readOnly={isReadonly}
        />
      );

    case 'selection':
      return (
        <select
          className={selectClass}
          value={value || ''}
          onChange={(e) => onChange(name, e.target.value)}
          required={isRequired}
          disabled={isReadonly}
        >
          <option value="">Select…</option>
          {/* Add options from field.widget or defaults */}
          {field.options?.map((opt) => (
            <option key={opt.value || opt} value={opt.value || opt}>
              {opt.label || opt}
            </option>
          ))}
        </select>
      );

    case 'json':
      return (
        <textarea
          className={`${inputClass} font-mono text-xs min-h-[120px]`}
          value={typeof value === 'string' ? value : JSON.stringify(value || {}, null, 2)}
          onChange={(e) => {
            try {
              onChange(name, JSON.parse(e.target.value));
            } catch {
              onChange(name, e.target.value);
            }
          }}
          required={isRequired}
          readOnly={isReadonly}
          placeholder="{}"
        />
      );

    case 'many2one':
    default:
      return (
        <input
          type="text"
          className={inputClass}
          value={value || ''}
          onChange={(e) => onChange(name, e.target.value)}
          required={isRequired}
          readOnly={isReadonly}
          placeholder={field.label || field.name}
        />
      );
  }
}

/**
 * Render a table cell value based on field definition.
 */
export function renderCellValue(field, value) {
  if (value == null || value === '') return '—';

  switch (field.type) {
    case 'boolean':
      return value ? '✓' : '—';

    case 'date':
      try { return new Date(value).toLocaleDateString(); }
      catch { return String(value); }

    case 'datetime':
      try { return new Date(value).toLocaleString(); }
      catch { return String(value); }

    case 'float':
    case 'decimal':
      if (field.widget === 'monetary' || field.widget === 'currency' ||
          field.name.includes('amount') || field.name.includes('price') ||
          field.name.includes('cost') || field.name.includes('total')) {
        return `$${Number(value).toFixed(2)}`;
      }
      return Number(value).toFixed(2);

    case 'integer':
      return Number(value).toLocaleString();

    case 'many2one':
      if (typeof value === 'string' && value.length > 12) {
        return value.slice(0, 8) + '…';
      }
      return String(value);

    default:
      return String(value);
  }
}
