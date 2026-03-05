import { useEffect, useState } from 'react';
import { Plus, X } from 'lucide-react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';

export default function AttendancePage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ employee_id: '', date: '', check_in: '', check_out: '', status: 'present' });

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/hr/attendance').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function submit(e) {
    e.preventDefault();
    api.post('/hr/attendance', form)
      .then(() => { setShowForm(false); setForm({ employee_id: '', date: '', check_in: '', check_out: '', status: 'present' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'date', label: 'Date', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
    { key: 'employee_id', label: 'Employee', render: (v) => v ? v.slice(0, 8) + '…' : '—' },
    { key: 'check_in', label: 'Check In', render: (v) => v ? new Date(v).toLocaleTimeString() : '—' },
    { key: 'check_out', label: 'Check Out', render: (v) => v ? new Date(v).toLocaleTimeString() : '—' },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
  ];

  return (
    <Layout title="Attendance" breadcrumb="HR / Attendance">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-6 mb-4">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-900">Record Attendance</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
              <FormField label="Employee ID"><input className={inputClass} value={form.employee_id} onChange={(e) => setForm({ ...form, employee_id: e.target.value })} required /></FormField>
              <FormField label="Date"><input className={inputClass} type="date" value={form.date} onChange={(e) => setForm({ ...form, date: e.target.value })} required /></FormField>
              <FormField label="Status">
                <select className={inputClass} value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value })}>
                  <option value="present">Present</option>
                  <option value="absent">Absent</option>
                  <option value="late">Late</option>
                  <option value="half_day">Half Day</option>
                </select>
              </FormField>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <FormField label="Check In"><input className={inputClass} type="time" value={form.check_in} onChange={(e) => setForm({ ...form, check_in: e.target.value })} /></FormField>
              <FormField label="Check Out"><input className={inputClass} type="time" value={form.check_out} onChange={(e) => setForm({ ...form, check_out: e.target.value })} /></FormField>
            </div>
            <div className="flex items-center gap-2">
              <Btn type="submit">Record</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard
        title={`Attendance (${rows.length})`}
        action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> Record</Btn>}
      >
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No attendance records" searchable />
        }
      </PageCard>
    </Layout>
  );
}
