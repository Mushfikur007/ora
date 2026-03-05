import { useEffect, useState } from 'react';
import { Package, AlertTriangle } from 'lucide-react';
import Layout from '../../components/Layout';
import { DataTable, Badge, PageCard, StatCard } from '../../components/UI';
import { api } from '../../lib/api';

export default function StockPage() {
  const [rows, setRows] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.list('/inventory/stock').then(setRows).catch(() => setRows([])).finally(() => setLoading(false));
  }, []);

  const lowStock = rows.filter((r) => r.needs_reorder);

  const columns = [
    { key: 'product_id', label: 'Product', render: (v) => v ? v.slice(0, 8) + '…' : '—' },
    { key: 'warehouse_id', label: 'Warehouse', render: (v) => v ? v.slice(0, 8) + '…' : '—' },
    { key: 'quantity', label: 'Qty On Hand' },
    { key: 'reserved_qty', label: 'Reserved' },
    { key: 'reorder_level', label: 'Reorder Level' },
    { key: 'reorder_qty', label: 'Reorder Qty' },
    { key: 'needs_reorder', label: 'Alert', render: (v) => v ? <Badge status="cancelled" /> : <Badge status="active" /> },
  ];

  return (
    <Layout title="Stock Levels" breadcrumb="Inventory / Stock">
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-4">
        <StatCard label="Total Items" value={rows.length} color="blue" icon={Package} />
        <StatCard label="Low Stock" value={lowStock.length} color="red" sub="Needs reorder" icon={AlertTriangle} />
      </div>
      <PageCard title={`Stock (${rows.length})`}>
        {loading
          ? <div className="py-12 text-center text-gray-400">Loading…</div>
          : <DataTable columns={columns} rows={rows} empty="No stock data" searchable />
        }
      </PageCard>
    </Layout>
  );
}
