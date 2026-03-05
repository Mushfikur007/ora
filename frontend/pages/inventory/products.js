import { useEffect, useState } from 'react';
import { Plus, X } from 'lucide-react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';

export default function ProductsPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ name: '', sku: '', category_id: '', unit_price: '', cost_price: '' });

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/inventory/products').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function submit(e) {
    e.preventDefault();
    api.post('/inventory/products', {
      ...form,
      unit_price: parseFloat(form.unit_price) || 0,
      cost_price: parseFloat(form.cost_price) || 0,
    }).then(() => { setShowForm(false); setForm({ name: '', sku: '', category_id: '', unit_price: '', cost_price: '' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'sku', label: 'SKU' },
    { key: 'name', label: 'Name' },
    { key: 'category_name', label: 'Category' },
    { key: 'unit_price', label: 'Price', render: (v) => `$${Number(v).toFixed(2)}` },
    { key: 'cost_price', label: 'Cost', render: (v) => `$${Number(v).toFixed(2)}` },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
  ];

  return (
    <Layout title="Products" breadcrumb="Inventory / Products">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-6 mb-4">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-900">Add Product</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
              <FormField label="Name"><input className={inputClass} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required /></FormField>
              <FormField label="SKU"><input className={inputClass} value={form.sku} onChange={(e) => setForm({ ...form, sku: e.target.value })} required /></FormField>
              <FormField label="Category ID"><input className={inputClass} value={form.category_id} onChange={(e) => setForm({ ...form, category_id: e.target.value })} /></FormField>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <FormField label="Unit Price"><input className={inputClass} type="number" step="0.01" value={form.unit_price} onChange={(e) => setForm({ ...form, unit_price: e.target.value })} required /></FormField>
              <FormField label="Cost Price"><input className={inputClass} type="number" step="0.01" value={form.cost_price} onChange={(e) => setForm({ ...form, cost_price: e.target.value })} /></FormField>
            </div>
            <div className="flex items-center gap-2">
              <Btn type="submit">Add</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard
        title={`Products (${rows.length})`}
        action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> New Product</Btn>}
      >
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No products found" searchable />
        }
      </PageCard>
    </Layout>
  );
}
