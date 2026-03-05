import { useEffect, useState } from 'react';
import { Plus, X } from 'lucide-react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';

export default function LeavesPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ employee_id: '', leave_type_id: '', start_date: '', end_date: '', reason: '' });

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/hr/leaves').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function submit(e) {
    e.preventDefault();
    api.post('/hr/leaves', form)
      .then(() => { setShowForm(false); setForm({ employee_id: '', leave_type_id: '', start_date: '', end_date: '', reason: '' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'employee_id', label: 'Employee', render: (v) => v ? v.slice(0, 8) + '…' : '—' },
    { key: 'leave_type_name', label: 'Type' },
    { key: 'start_date', label: 'Start', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
    { key: 'end_date', label: 'End', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
    { key: 'days', label: 'Days' },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
    { key: 'reason', label: 'Reason' },
  ];

  return (
    <Layout title="Leave Requests" breadcrumb="HR / Leave Requests">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-6 mb-4">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-900">New Leave Request</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <FormField label="Employee ID"><input className={inputClass} value={form.employee_id} onChange={(e) => setForm({ ...form, employee_id: e.target.value })} required /></FormField>
              <FormField label="Leave Type ID"><input className={inputClass} value={form.leave_type_id} onChange={(e) => setForm({ ...form, leave_type_id: e.target.value })} required /></FormField>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <FormField label="Start Date"><input className={inputClass} type="date" value={form.start_date} onChange={(e) => setForm({ ...form, start_date: e.target.value })} required /></FormField>
              <FormField label="End Date"><input className={inputClass} type="date" value={form.end_date} onChange={(e) => setForm({ ...form, end_date: e.target.value })} required /></FormField>
            </div>
            <div className="mb-4">
              <FormField label="Reason"><input className={inputClass} value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></FormField>
            </div>
            <div className="flex items-center gap-2">
              <Btn type="submit">Submit</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard
        title={`Leave Requests (${rows.length})`}
        action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> New Request</Btn>}
      >
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No leave requests" searchable />
        }
      </PageCard>
    </Layout>
  );
}
