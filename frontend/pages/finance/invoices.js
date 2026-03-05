import { useEffect, useState } from 'react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';
import { Plus, X } from 'lucide-react';

export default function InvoicesPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ partner_id: '', due_date: '', total_amount: '' });

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/finance/invoices').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function submit(e) {
    e.preventDefault();
    api.post('/finance/invoices', {
      partner_id: form.partner_id,
      due_date: form.due_date,
      total_amount: parseFloat(form.total_amount) || 0,
    }).then(() => { setShowForm(false); setForm({ partner_id: '', due_date: '', total_amount: '' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'number', label: 'Number' },
    { key: 'type', label: 'Type' },
    { key: 'partner_name', label: 'Partner' },
    { key: 'total_amount', label: 'Amount', render: (v) => `$${Number(v || 0).toFixed(2)}` },
    { key: 'paid_amount', label: 'Paid', render: (v) => `$${Number(v || 0).toFixed(2)}` },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
    { key: 'due_date', label: 'Due', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
  ];

  return (
    <Layout title="Invoices" breadcrumb="Finance / Invoices">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm mb-4 p-5">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold">New Invoice</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-4">
              <FormField label="Partner ID"><input className={inputClass} value={form.partner_id} onChange={(e) => setForm({ ...form, partner_id: e.target.value })} required /></FormField>
              <FormField label="Due Date"><input type="date" className={inputClass} value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} required /></FormField>
              <FormField label="Total Amount"><input type="number" step="0.01" className={inputClass} value={form.total_amount} onChange={(e) => setForm({ ...form, total_amount: e.target.value })} required /></FormField>
            </div>
            <div className="flex gap-2">
              <Btn type="submit">Create Invoice</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard
        title={`Invoices (${rows.length})`}
        action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> New</Btn>}
      >
        {loading ? <div className="p-8 text-center text-gray-400 text-sm">Loading…</div> : <DataTable columns={columns} rows={rows} searchable empty="No invoices yet. Click + New to create one." />}
      </PageCard>
    </Layout>
  );
}

