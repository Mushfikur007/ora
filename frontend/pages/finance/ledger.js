import { useEffect, useState } from 'react';
import Layout from '../../components/Layout';
import { DataTable, PageCard } from '../../components/UI';
import { api } from '../../lib/api';

export default function LedgerPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.list('/finance/ledger').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }, []);

  const columns = [
    { key: 'created_at', label: 'Date', render: (v) => v ? new Date(v).toLocaleDateString() : '—' },
    { key: 'account_id', label: 'Account', render: (v) => v ? v.slice(0, 8) + '…' : '—' },
    { key: 'debit', label: 'Debit', render: (v) => v > 0 ? `$${Number(v).toFixed(2)}` : '' },
    { key: 'credit', label: 'Credit', render: (v) => v > 0 ? `$${Number(v).toFixed(2)}` : '' },
    { key: 'balance', label: 'Balance', render: (v) => `$${Number(v).toFixed(2)}` },
  ];

  return (
    <Layout title="General Ledger" breadcrumb="Finance / Ledger">
      <PageCard title={`Ledger Entries (${rows.length})`}>
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No ledger entries" searchable />
        }
      </PageCard>
    </Layout>
  );
}
