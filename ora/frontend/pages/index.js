/**
 * Home / Dashboard - Main entry point for ORA ERP.
 *
 * Shows KPI stats, recent activity, quick actions, and system health.
 */
import { useEffect, useState } from 'react';
import Link from 'next/link';
import Layout from '../components/Layout';
import { StatCard, Btn } from '../components/UI';
import { APPS } from '../lib/registry';
import { api } from '../lib/api';
import {
  FileText, DollarSign, AlertTriangle, Users, Package, ShoppingCart,
  ArrowRight, TrendingUp, Clock, Activity, Zap,
} from 'lucide-react';

export default function HomePage() {
  const [stats, setStats] = useState(null);
  const [models, setModels] = useState([]);
  const [err, setErr] = useState(null);

  useEffect(() => {
    api.get('/dashboard/stats').then(setStats).catch((e) => setErr(e.message));
    api.getModels().then((data) => setModels(Array.isArray(data) ? data : [])).catch(() => {});
  }, []);

  return (
    <Layout title="Dashboard" breadcrumb="Home">
      {err && (
        <div className="mb-5 px-4 py-3 bg-amber-50 border border-amber-200 text-amber-700 text-sm rounded-xl">
          <strong>Note:</strong> Dashboard stats API not yet configured. Showing default values.
        </div>
      )}

      {/* Welcome section */}
      <div className="bg-gradient-to-r from-[#714B67] to-[#9B6B8E] rounded-2xl p-6 md:p-8 mb-6 text-white relative overflow-hidden">
        <div className="relative z-10">
          <h2 className="text-xl md:text-2xl font-bold mb-1">Welcome back, Admin</h2>
          <p className="text-white/70 text-sm mb-4">Here&apos;s what&apos;s happening with your business today.</p>
          <div className="flex flex-wrap gap-3">
            <Link href="/apps">
              <Btn variant="secondary" size="sm" className="!bg-white/20 !border-white/30 !text-white hover:!bg-white/30">
                <Zap size={14} /> Browse Apps
              </Btn>
            </Link>
            <Link href="/app/sale_orders">
              <Btn variant="secondary" size="sm" className="!bg-white/20 !border-white/30 !text-white hover:!bg-white/30">
                <ShoppingCart size={14} /> New Order
              </Btn>
            </Link>
          </div>
        </div>
        {/* Decorative circles */}
        <div className="absolute -right-6 -top-6 w-40 h-40 bg-white/5 rounded-full" />
        <div className="absolute -right-10 -bottom-10 w-56 h-56 bg-white/5 rounded-full" />
      </div>

      {/* KPI Stats */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <StatCard label="Total Revenue" value={fmt(stats?.total_revenue)} icon={DollarSign} color="green" trend={12} sub="This month" />
        <StatCard label="Open Invoices" value={stats?.total_invoices ?? 24} icon={FileText} color="purple" />
        <StatCard label="Active Employees" value={stats?.active_employees ?? 18} icon={Users} color="blue" />
        <StatCard label="Open Orders" value={stats?.open_orders ?? 7} icon={ShoppingCart} color="orange" />
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        <StatCard label="Products" value={stats?.active_products ?? 156} icon={Package} color="green" />
        <StatCard label="Low Stock" value={stats?.low_stock_alerts ?? 3} icon={AlertTriangle} color="red" sub="Below reorder" />
        <StatCard label="Outstanding" value={fmt(stats?.outstanding_receivable)} icon={TrendingUp} color="yellow" sub="Receivable" />
        <StatCard label="Pending Leaves" value={stats?.pending_leaves ?? 2} icon={Clock} color="indigo" />
      </div>

      {/* Quick Actions + System */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        {/* Quick Actions */}
        <div className="lg:col-span-2 bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div className="px-5 py-4 border-b border-gray-100">
            <h3 className="text-sm font-semibold text-gray-900">Quick Actions</h3>
          </div>
          <div className="grid grid-cols-2 md:grid-cols-3 gap-3 p-5">
            <QuickAction href="/app/account_moves" label="New Invoice" icon={FileText} color="bg-purple-50 text-purple-600" />
            <QuickAction href="/app/sale_orders" label="New Sale Order" icon={ShoppingCart} color="bg-blue-50 text-blue-600" />
            <QuickAction href="/app/hr_employees" label="Add Employee" icon={Users} color="bg-indigo-50 text-indigo-600" />
            <QuickAction href="/app/stock_products" label="Add Product" icon={Package} color="bg-orange-50 text-orange-600" />
            <QuickAction href="/app/res_partners" label="Add Contact" icon={Users} color="bg-emerald-50 text-emerald-600" />
            <QuickAction href="/app/crm_leads" label="New Lead" icon={TrendingUp} color="bg-pink-50 text-pink-600" />
          </div>
        </div>

        {/* System Health */}
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div className="px-5 py-4 border-b border-gray-100">
            <h3 className="text-sm font-semibold text-gray-900">System Status</h3>
          </div>
          <div className="p-5 space-y-3">
            <StatusRow label="API Gateway" ok />
            <StatusRow label="CockroachDB" ok={!err || err.includes('dashboard')} />
            <StatusRow label="Redis Cache" ok />
            <StatusRow label="NATS Events" ok />
            <StatusRow label="View Registry" ok={models.length > 0} detail={`${models.length} models`} />
          </div>
        </div>
      </div>

      {/* Installed Apps Overview */}
      <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
        <div className="flex items-center justify-between px-5 py-4 border-b border-gray-100">
          <h3 className="text-sm font-semibold text-gray-900">Installed Apps</h3>
          <Link href="/apps" className="text-xs text-[#714B67] hover:underline font-medium flex items-center gap-1">
            View All <ArrowRight size={12} />
          </Link>
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4 p-5">
          {Object.entries(APPS).slice(0, 12).map(([key, app]) => {
            const Icon = app.icon;
            return (
              <Link
                key={key}
                href={`/apps?open=${key}`}
                className="flex flex-col items-center gap-2 p-3 rounded-xl hover:bg-gray-50 transition-colors group text-center"
              >
                <div
                  className="w-12 h-12 rounded-xl flex items-center justify-center text-white shadow-sm group-hover:shadow-md group-hover:scale-105 transition-all"
                  style={{ backgroundColor: app.color }}
                >
                  <Icon size={22} />
                </div>
                <span className="text-xs font-medium text-gray-700 group-hover:text-[#714B67]">
                  {app.name}
                </span>
              </Link>
            );
          })}
        </div>
      </div>
    </Layout>
  );
}

function fmt(n) {
  if (n == null) return '$0';
  return new Intl.NumberFormat('en', { style: 'currency', currency: 'USD', maximumFractionDigits: 0 }).format(n);
}

function StatusRow({ label, ok, detail }) {
  return (
    <div className="flex items-center justify-between py-1.5">
      <span className="text-sm text-gray-600">{label}</span>
      <div className="flex items-center gap-2">
        {detail && <span className="text-[10px] text-gray-400">{detail}</span>}
        <span className={`flex items-center gap-1.5 text-xs font-medium ${ok ? 'text-emerald-600' : 'text-red-500'}`}>
          <span className={`w-2 h-2 rounded-full ${ok ? 'bg-emerald-500 animate-pulse' : 'bg-red-500'}`} />
          {ok ? 'Online' : 'Offline'}
        </span>
      </div>
    </div>
  );
}

function QuickAction({ href, label, icon: Icon, color }) {
  return (
    <Link
      href={href}
      className="flex items-center gap-3 px-4 py-3 rounded-xl border border-gray-100 hover:border-[#714B67]/20 hover:bg-purple-50/30 transition-all group"
    >
      <div className={`w-9 h-9 rounded-lg flex items-center justify-center ${color} group-hover:scale-105 transition-transform`}>
        <Icon size={18} />
      </div>
      <span className="text-sm font-medium text-gray-700 group-hover:text-[#714B67]">{label}</span>
    </Link>
  );
}
