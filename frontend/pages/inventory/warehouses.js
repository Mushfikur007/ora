import { useEffect, useState } from 'react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard } from '../../components/UI';
import { api } from '../../lib/api';

export default function WarehousesPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.list('/inventory/warehouses').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }, []);

  const columns = [
    { key: 'code', label: 'Code' },
    { key: 'name', label: 'Name' },
    { key: 'address', label: 'Address' },
    { key: 'is_active', label: 'Active', render: (v) => v ? <Badge status="active" /> : <Badge status="cancelled" /> },
  ];

  return (
    <Layout title="Warehouses" breadcrumb="Inventory / Warehouses">
      <PageCard title={`Warehouses (${rows.length})`}>
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No warehouses" searchable />
        }
      </PageCard>
    </Layout>
  );
}
