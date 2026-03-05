import { useState } from 'react';
import Link from 'next/link';
import Layout from '../components/Layout';
import {
  FileText, CreditCard, BookOpen, Users, CalendarCheck, Palmtree,
  Package, BarChart3, Warehouse, ShoppingCart, Handshake, Puzzle,
  LayoutDashboard, Settings, BrainCircuit, Search as SearchIcon,
  Download, Trash2, RefreshCw,
} from 'lucide-react';

const allApps = [
  { id: 'dashboard', name: 'Dashboard', desc: 'KPIs, charts & overview', icon: LayoutDashboard, color: 'bg-blue-500', href: '/dashboard', installed: true, category: 'Main' },
  { id: 'invoices', name: 'Invoicing', desc: 'Create & manage invoices', icon: FileText, color: 'bg-[#714B67]', href: '/finance/invoices', installed: true, category: 'Finance' },
  { id: 'payments', name: 'Payments', desc: 'Track payments & receipts', icon: CreditCard, color: 'bg-emerald-500', href: '/finance/payments', installed: true, category: 'Finance' },
  { id: 'ledger', name: 'General Ledger', desc: 'Chart of accounts & journals', icon: BookOpen, color: 'bg-amber-500', href: '/finance/ledger', installed: true, category: 'Finance' },
  { id: 'employees', name: 'Employees', desc: 'Employee directory & records', icon: Users, color: 'bg-indigo-500', href: '/hr/employees', installed: true, category: 'HR' },
  { id: 'attendance', name: 'Attendance', desc: 'Check-in & time tracking', icon: CalendarCheck, color: 'bg-cyan-500', href: '/hr/attendance', installed: true, category: 'HR' },
  { id: 'leaves', name: 'Time Off', desc: 'Leave requests & approvals', icon: Palmtree, color: 'bg-teal-500', href: '/hr/leaves', installed: true, category: 'HR' },
  { id: 'products', name: 'Products', desc: 'Product catalog & pricing', icon: Package, color: 'bg-orange-500', href: '/inventory/products', installed: true, category: 'Inventory' },
  { id: 'stock', name: 'Stock', desc: 'Stock levels & reorder alerts', icon: BarChart3, color: 'bg-rose-500', href: '/inventory/stock', installed: true, category: 'Inventory' },
  { id: 'warehouses', name: 'Warehouses', desc: 'Warehouse management', icon: Warehouse, color: 'bg-slate-500', href: '/inventory/warehouses', installed: true, category: 'Inventory' },
  { id: 'orders', name: 'Sales Orders', desc: 'Quotations & sales orders', icon: ShoppingCart, color: 'bg-violet-500', href: '/sales/orders', installed: true, category: 'Sales' },
  { id: 'customers', name: 'Contacts', desc: 'Customers & suppliers', icon: Handshake, color: 'bg-pink-500', href: '/sales/customers', installed: true, category: 'Sales' },
  { id: 'extensions', name: 'Apps Store', desc: 'Install & manage modules', icon: Puzzle, color: 'bg-gray-600', href: '/extensions', installed: true, category: 'System' },
  { id: 'ai', name: 'AI Insights', desc: 'Predictions & anomaly detection', icon: BrainCircuit, color: 'bg-purple-600', href: '/ai', installed: false, category: 'AI' },
  { id: 'settings', name: 'Settings', desc: 'System configuration', icon: Settings, color: 'bg-gray-500', href: '/settings', installed: true, category: 'System' },
];

export default function AppsPage() {
  const [apps, setApps] = useState(allApps);
  const [search, setSearch] = useState('');
  const [filter, setFilter] = useState('all'); // all | installed | available

  const categories = [...new Set(apps.map((a) => a.category))];

  const filtered = apps.filter((a) => {
    if (filter === 'installed' && !a.installed) return false;
    if (filter === 'available' && a.installed) return false;
    if (search && !a.name.toLowerCase().includes(search.toLowerCase()) && !a.desc.toLowerCase().includes(search.toLowerCase())) return false;
    return true;
  });

  const grouped = categories
    .map((cat) => ({ cat, items: filtered.filter((a) => a.category === cat) }))
    .filter((g) => g.items.length > 0);

  function toggleInstall(id) {
    setApps((prev) => prev.map((a) => a.id === id ? { ...a, installed: !a.installed } : a));
  }

  return (
    <Layout title="Apps" breadcrumb="Home">
      {/* Toolbar */}
      <div className="flex flex-col sm:flex-row items-start sm:items-center gap-3 mb-6">
        <div className="relative flex-1 max-w-md">
          <SearchIcon className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" size={16} />
          <input
            className="w-full pl-9 pr-4 py-2.5 text-sm bg-white border border-gray-200 rounded-xl focus:ring-2 focus:ring-purple-200 focus:border-purple-400 outline-none shadow-sm"
            placeholder="Search apps…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
        <div className="flex gap-1 bg-white rounded-lg border border-gray-200 p-1 shadow-sm">
          {['all', 'installed', 'available'].map((f) => (
            <button
              key={f}
              onClick={() => setFilter(f)}
              className={`px-3 py-1.5 text-xs font-medium rounded-md capitalize transition-colors ${
                filter === f ? 'bg-[#714B67] text-white' : 'text-gray-600 hover:bg-gray-100'
              }`}
            >
              {f}
            </button>
          ))}
        </div>
      </div>

      {/* App grid by category */}
      {grouped.map(({ cat, items }) => (
        <div key={cat} className="mb-8">
          <h2 className="text-xs font-bold text-gray-500 uppercase tracking-wider mb-3">{cat}</h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
            {items.map((app) => {
              const Icon = app.icon;
              return (
                <div
                  key={app.id}
                  className="group bg-white rounded-xl border border-gray-200 shadow-sm hover:shadow-md transition-all p-5 flex flex-col"
                >
                  <div className="flex items-start gap-4">
                    <div className={`w-12 h-12 rounded-xl ${app.color} flex items-center justify-center text-white shrink-0`}>
                      <Icon size={22} />
                    </div>
                    <div className="flex-1 min-w-0">
                      <h3 className="font-semibold text-sm text-gray-900">{app.name}</h3>
                      <p className="text-xs text-gray-500 mt-0.5 line-clamp-2">{app.desc}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-2 mt-4 pt-3 border-t border-gray-100">
                    {app.installed ? (
                      <>
                        <Link
                          href={app.href}
                          className="flex-1 text-center px-3 py-1.5 text-xs font-medium bg-[#714B67] text-white rounded-lg hover:bg-[#5D3E56] transition-colors"
                        >
                          Open
                        </Link>
                        <button
                          onClick={() => toggleInstall(app.id)}
                          className="p-1.5 text-gray-400 hover:text-red-500 hover:bg-red-50 rounded-lg transition-colors"
                          title="Uninstall"
                        >
                          <Trash2 size={14} />
                        </button>
                        <button
                          className="p-1.5 text-gray-400 hover:text-blue-500 hover:bg-blue-50 rounded-lg transition-colors"
                          title="Update"
                        >
                          <RefreshCw size={14} />
                        </button>
                      </>
                    ) : (
                      <button
                        onClick={() => toggleInstall(app.id)}
                        className="flex-1 flex items-center justify-center gap-1.5 px-3 py-1.5 text-xs font-medium border border-[#714B67] text-[#714B67] rounded-lg hover:bg-[#714B67] hover:text-white transition-colors"
                      >
                        <Download size={13} /> Install
                      </button>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      ))}
    </Layout>
  );
}

