import Link from 'next/link';
import { useRouter } from 'next/router';
import { useState } from 'react';
import {
  LayoutDashboard, FileText, CreditCard, BookOpen,
  Users, CalendarCheck, Palmtree, Package, BarChart3,
  Warehouse, ShoppingCart, Handshake, Puzzle,
  Menu, X, Grid3X3, ChevronDown, ChevronRight, Settings, LogOut,
} from 'lucide-react';

const nav = [
  {
    section: 'MAIN',
    items: [
      { href: '/', label: 'Apps', icon: Grid3X3 },
      { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
    ],
  },
  {
    section: 'FINANCE',
    items: [
      { href: '/finance/invoices', label: 'Invoices', icon: FileText },
      { href: '/finance/payments', label: 'Payments', icon: CreditCard },
      { href: '/finance/ledger', label: 'Ledger', icon: BookOpen },
    ],
  },
  {
    section: 'HR',
    items: [
      { href: '/hr/employees', label: 'Employees', icon: Users },
      { href: '/hr/attendance', label: 'Attendance', icon: CalendarCheck },
      { href: '/hr/leaves', label: 'Leaves', icon: Palmtree },
    ],
  },
  {
    section: 'INVENTORY',
    items: [
      { href: '/inventory/products', label: 'Products', icon: Package },
      { href: '/inventory/stock', label: 'Stock', icon: BarChart3 },
      { href: '/inventory/warehouses', label: 'Warehouses', icon: Warehouse },
    ],
  },
  {
    section: 'SALES',
    items: [
      { href: '/sales/orders', label: 'Orders', icon: ShoppingCart },
      { href: '/sales/customers', label: 'Customers', icon: Handshake },
    ],
  },
  {
    section: 'SYSTEM',
    items: [
      { href: '/extensions', label: 'Apps Store', icon: Puzzle },
      { href: '/settings', label: 'Settings', icon: Settings },
    ],
  },
];

export default function Layout({ children, title, breadcrumb }) {
  const router = useRouter();
  const [sideOpen, setSideOpen] = useState(true);
  const [collapsed, setCollapsed] = useState({});

  const toggle = (s) => setCollapsed((p) => ({ ...p, [s]: !p[s] }));

  return (
    <div className="flex h-screen overflow-hidden bg-gray-100">
      {/* ── Sidebar ─────────────── */}
      <aside
        className={`${sideOpen ? 'w-60' : 'w-0 -ml-60'} md:w-60 md:ml-0 fixed md:relative z-30 h-full flex flex-col bg-[#1B1B2F] text-gray-300 transition-all duration-200`}
      >
        {/* Logo */}
        <div className="flex items-center gap-3 px-5 py-4 border-b border-white/10">
          <div className="w-8 h-8 rounded-lg bg-[#714B67] flex items-center justify-center text-white font-bold text-sm">O</div>
          <div>
            <p className="text-white font-semibold text-sm tracking-widest">ORA</p>
            <p className="text-[10px] text-gray-500 tracking-wide">ERP Platform</p>
          </div>
        </div>

        {/* Nav */}
        <nav className="flex-1 overflow-y-auto py-2">
          {nav.map((section) => (
            <div key={section.section} className="mb-1">
              <button
                onClick={() => toggle(section.section)}
                className="w-full flex items-center justify-between px-5 py-1.5 text-[10px] font-semibold text-gray-500 uppercase tracking-wider hover:text-gray-300"
              >
                {section.section}
                {collapsed[section.section] ? <ChevronRight size={12} /> : <ChevronDown size={12} />}
              </button>
              {!collapsed[section.section] && section.items.map((item) => {
                const Icon = item.icon;
                const active = router.pathname === item.href;
                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    className={`flex items-center gap-3 mx-2 px-3 py-2 rounded-lg text-[13px] transition-colors ${
                      active
                        ? 'bg-[#714B67] text-white font-medium'
                        : 'text-gray-400 hover:bg-white/5 hover:text-gray-200'
                    }`}
                  >
                    <Icon size={16} />
                    <span>{item.label}</span>
                  </Link>
                );
              })}
            </div>
          ))}
        </nav>

        {/* Bottom */}
        <div className="px-4 py-3 border-t border-white/10">
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded-full bg-[#714B67] flex items-center justify-center text-white text-xs font-bold">A</div>
            <div className="flex-1 min-w-0">
              <p className="text-xs font-medium text-gray-200 truncate">Admin</p>
              <p className="text-[10px] text-gray-500 truncate">Demo Corp</p>
            </div>
            <button className="text-gray-500 hover:text-gray-300" title="Logout">
              <LogOut size={14} />
            </button>
          </div>
        </div>
      </aside>

      {/* ── Main ──────────────── */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Top bar */}
        <header className="bg-white border-b border-gray-200 px-4 md:px-6 py-3 flex items-center gap-4 shrink-0">
          <button className="md:hidden text-gray-600" onClick={() => setSideOpen(!sideOpen)}>
            {sideOpen ? <X size={20} /> : <Menu size={20} />}
          </button>
          <div className="flex-1">
            {breadcrumb && <p className="text-xs text-gray-400 mb-0.5">{breadcrumb}</p>}
            <h1 className="text-base font-semibold text-gray-900">{title || 'ORA'}</h1>
          </div>
          <span className="text-xs text-gray-400 hidden sm:block">ORA v0.2</span>
        </header>

        {/* Content */}
        <main className="flex-1 overflow-y-auto p-4 md:p-6">
          {children}
        </main>
      </div>

      {/* Mobile overlay */}
      {sideOpen && (
        <div className="fixed inset-0 bg-black/40 z-20 md:hidden" onClick={() => setSideOpen(false)} />
      )}
    </div>
  );
}

