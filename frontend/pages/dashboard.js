import { useEffect, useState } from 'react';
import Layout from '../components/Layout';
import { StatCard } from '../components/UI';
import { api } from '../lib/api';
import {
  FileText, DollarSign, AlertTriangle, Users,
  Package, ShoppingCart, Palmtree, TrendingUp,
} from 'lucide-react';

export default function DashboardPage() {
  const [stats, setStats] = useState(null);
  const [err, setErr] = useState(null);

  useEffect(() => {
    api.get('/dashboard/stats').then(setStats).catch((e) => setErr(e.message));
  }, []);

  return (
    <Layout title="Dashboard" breadcrumb="Home / Dashboard">
      {err && (
        <div className="mb-4 px-4 py-3 bg-red-50 border border-red-200 text-red-700 text-sm rounded-xl">
          API Error: {err}
        </div>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <StatCard label="Total Invoices" value={stats?.total_invoices ?? 0} icon={FileText} color="purple" />
        <StatCard label="Revenue" value={fmt(stats?.total_revenue)} icon={DollarSign} color="green" sub="Invoiced amount" />
        <StatCard label="Outstanding" value={fmt(stats?.outstanding_receivable)} icon={TrendingUp} color="yellow" sub="Unpaid receivable" />
        <StatCard label="Active Employees" value={stats?.active_employees ?? 0} icon={Users} color="blue" />
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <StatCard label="Products" value={stats?.active_products ?? 0} icon={Package} color="green" />
        <StatCard label="Low Stock" value={stats?.low_stock_alerts ?? 0} icon={AlertTriangle} color="red" sub="Below reorder" />
        <StatCard label="Open Orders" value={stats?.open_orders ?? 0} icon={ShoppingCart} color="yellow" />
        <StatCard label="Pending Leaves" value={stats?.pending_leaves ?? 0} icon={Palmtree} color="purple" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-5">
          <h3 className="text-sm font-semibold text-gray-900 mb-3">System Health</h3>
          <div className="space-y-2">
            <StatusRow label="API Gateway" ok />
            <StatusRow label="CockroachDB" ok={!err} />
            <StatusRow label="Redis Cache" ok />
            <StatusRow label="AI Service" ok />
          </div>
        </div>
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-5">
          <h3 className="text-sm font-semibold text-gray-900 mb-3">Quick Actions</h3>
          <div className="grid grid-cols-2 gap-2">
            <QuickAction href="/finance/invoices" label="New Invoice" />
            <QuickAction href="/hr/employees" label="Add Employee" />
            <QuickAction href="/inventory/products" label="Add Product" />
            <QuickAction href="/sales/orders" label="New Order" />
          </div>
        </div>
      </div>
    </Layout>
  );
}

function fmt(n) {
  if (n == null) return '—';
  return new Intl.NumberFormat('en', { style: 'currency', currency: 'USD', maximumFractionDigits: 0 }).format(n);
}

function StatusRow({ label, ok }) {
  return (
    <div className="flex items-center justify-between py-1.5 text-sm">
      <span className="text-gray-600">{label}</span>
      <span className={`flex items-center gap-1.5 text-xs font-medium ${ok ? 'text-emerald-600' : 'text-red-500'}`}>
        <span className={`w-2 h-2 rounded-full ${ok ? 'bg-emerald-500' : 'bg-red-500'}`} />
        {ok ? 'Online' : 'Offline'}
      </span>
    </div>
  );
}

function QuickAction({ href, label }) {
  return (
    <a
      href={href}
      className="block px-4 py-3 text-sm font-medium text-center bg-gray-50 hover:bg-[#714B67] hover:text-white text-gray-700 rounded-lg transition-colors border border-gray-200"
    >
      {label}
    </a>
  );
}
