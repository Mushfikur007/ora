import { useEffect, useState } from 'react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';
import { Plus, X } from 'lucide-react';

export default function PaymentsPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ invoice_id: '', amount: '', method: 'bank_transfer' });

  useEffect(() => { load(); }, []);
  function load() {
    setLoading(true);
    api.list('/finance/payments').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }
  function submit(e) {
    e.preventDefault();
    api.post('/finance/payments', { invoice_id: form.invoice_id, amount: parseFloat(form.amount) || 0, method: form.method })
      .then(() => { setShowForm(false); setForm({ invoice_id: '', amount: '', method: 'bank_transfer' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'payment_date', label: 'Date', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
    { key: 'invoice_number', label: 'Invoice' },
    { key: 'amount', label: 'Amount', render: (v) => `$${Number(v || 0).toFixed(2)}` },
    { key: 'method', label: 'Method' },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
  ];

  return (
    <Layout title="Payments" breadcrumb="Finance / Payments">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm mb-4 p-5">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold">Record Payment</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-4">
              <FormField label="Invoice ID"><input className={inputClass} value={form.invoice_id} onChange={(e) => setForm({ ...form, invoice_id: e.target.value })} required /></FormField>
              <FormField label="Amount"><input type="number" step="0.01" className={inputClass} value={form.amount} onChange={(e) => setForm({ ...form, amount: e.target.value })} required /></FormField>
              <FormField label="Method">
                <select className={inputClass} value={form.method} onChange={(e) => setForm({ ...form, method: e.target.value })}>
                  <option value="bank_transfer">Bank Transfer</option>
                  <option value="cash">Cash</option>
                  <option value="credit_card">Credit Card</option>
                  <option value="check">Check</option>
                </select>
              </FormField>
            </div>
            <div className="flex gap-2">
              <Btn type="submit">Record</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard title={`Payments (${rows.length})`} action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> Record</Btn>}>
        {loading ? <div className="p-8 text-center text-gray-400 text-sm">Loading…</div> : <DataTable columns={columns} rows={rows} searchable empty="No payments recorded yet" />}
      </PageCard>
    </Layout>
  );
}

