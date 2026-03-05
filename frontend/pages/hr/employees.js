import { useEffect, useState } from 'react';
import { Plus, X } from 'lucide-react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, Btn, FormField, inputClass } from '../../components/UI';
import { api } from '../../lib/api';

export default function EmployeesPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ first_name: '', last_name: '', email: '', department_id: '', position: '' });

  useEffect(() => { load(); }, []);

  function load() {
    setLoading(true);
    api.list('/hr/employees').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }

  function submit(e) {
    e.preventDefault();
    api.post('/hr/employees', form)
      .then(() => { setShowForm(false); setForm({ first_name: '', last_name: '', email: '', department_id: '', position: '' }); load(); })
      .catch((err) => alert(err.message));
  }

  const columns = [
    { key: 'employee_number', label: 'Emp #' },
    { key: 'first_name', label: 'First Name' },
    { key: 'last_name', label: 'Last Name' },
    { key: 'email', label: 'Email' },
    { key: 'department_name', label: 'Department' },
    { key: 'position', label: 'Position' },
    { key: 'status', label: 'Status', render: (v) => <Badge status={v} /> },
  ];

  return (
    <Layout title="Employees" breadcrumb="HR / Employees">
      {showForm && (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-6 mb-4">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-900">Add Employee</h3>
            <button onClick={() => setShowForm(false)} className="text-gray-400 hover:text-gray-600"><X size={18} /></button>
          </div>
          <form onSubmit={submit}>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
              <FormField label="First Name"><input className={inputClass} value={form.first_name} onChange={(e) => setForm({ ...form, first_name: e.target.value })} required /></FormField>
              <FormField label="Last Name"><input className={inputClass} value={form.last_name} onChange={(e) => setForm({ ...form, last_name: e.target.value })} required /></FormField>
              <FormField label="Email"><input className={inputClass} type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required /></FormField>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <FormField label="Department ID"><input className={inputClass} value={form.department_id} onChange={(e) => setForm({ ...form, department_id: e.target.value })} /></FormField>
              <FormField label="Position"><input className={inputClass} value={form.position} onChange={(e) => setForm({ ...form, position: e.target.value })} /></FormField>
            </div>
            <div className="flex items-center gap-2">
              <Btn type="submit">Add</Btn>
              <Btn variant="secondary" type="button" onClick={() => setShowForm(false)}>Cancel</Btn>
            </div>
          </form>
        </div>
      )}
      <PageCard
        title={`Employees (${rows.length})`}
        action={<Btn size="sm" onClick={() => setShowForm(!showForm)}><Plus size={14} /> New Employee</Btn>}
      >
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No employees found" searchable />
        }
      </PageCard>
    </Layout>
  );
}
