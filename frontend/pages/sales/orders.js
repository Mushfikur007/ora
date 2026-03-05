import { useEffect, useState } from 'react';
import { Plus, X } from 'lucide-react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';

export default function OrdersPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ partner_id: '', total_amount: '' });

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/sales/orders').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function submit(e) {
    e.preventDefault();
    api.post('/sales/orders', {
      partner_id: form.partner_id,
      total_amount: parseFloat(form.total_amount) || 0,
    }).then(() => { setShowForm(false); setForm({ partner_id: '', total_amount: '' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'number', label: 'Order #' },
    { key: 'partner_name', label: 'Customer' },
    { key: 'order_date', label: 'Date', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
    { key: 'total_amount', label: 'Amount', render: (v) => `$${Number(v).toFixed(2)}` },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
  ];

  return (
    <Layout title="Sales Orders" breadcrumb="Sales / Orders">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-6 mb-4">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-900">New Order</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <FormField label="Partner ID"><input className={inputClass} value={form.partner_id} onChange={(e) => setForm({ ...form, partner_id: e.target.value })} required /></FormField>
              <FormField label="Total Amount"><input className={inputClass} type="number" step="0.01" value={form.total_amount} onChange={(e) => setForm({ ...form, total_amount: e.target.value })} required /></FormField>
            </div>
            <div className="flex items-center gap-2">
              <Btn type="submit">Create</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard
        title={`Orders (${rows.length})`}
        action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> New Order</Btn>}
      >
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No orders yet" searchable />
        }
      </PageCard>
    </Layout>
  );
}
