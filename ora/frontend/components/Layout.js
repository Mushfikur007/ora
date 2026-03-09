import Link from 'next/link';
import { useRouter } from 'next/router';
import { useState, useEffect } from 'react';
import {
  Menu, X, ChevronDown, ChevronRight, LogOut, Bell, Search, Grid3X3,
  Settings, HelpCircle, User,
} from 'lucide-react';
import { APPS } from '../lib/registry';

/* ── Sidebar Navigation ─────────────────────────────────── */
const NAV = [
  {
    section: 'MAIN',
    items: [
      { href: '/', label: 'Dashboard', key: 'dashboard' },
      { href: '/apps', label: 'Apps', key: 'apps' },
    ],
  },
  {
    section: 'FAVORITES',
    items: [
      { href: '/app/account_moves', label: 'Invoicing', key: 'account' },
      { href: '/app/sale_orders', label: 'Sales', key: 'sale' },
      { href: '/app/res_partners', label: 'Contacts', key: 'contacts' },
      { href: '/app/hr_employees', label: 'Employees', key: 'hr' },
      { href: '/app/stock_products', label: 'Inventory', key: 'stock' },
      { href: '/app/crm_leads', label: 'CRM', key: 'crm' },
    ],
  },
  {
    section: 'TOOLS',
    items: [
      { href: '/app/project_tasks', label: 'Projects', key: 'project' },
      { href: '/app/helpdesk_tickets', label: 'Helpdesk', key: 'helpdesk' },
      { href: '/app/purchase_orders', label: 'Purchase', key: 'purchase' },
    ],
  },
  {
    section: 'SYSTEM',
    items: [
      { href: '/settings', label: 'Settings', key: 'settings' },
    ],
  },
];

export default function Layout({ children, title, breadcrumb, actions }) {
  const router = useRouter();
  const [sideOpen, setSideOpen] = useState(true);
  const [collapsed, setCollapsed] = useState({});
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchQ, setSearchQ] = useState('');

  const toggle = (s) => setCollapsed((p) => ({ ...p, [s]: !p[s] }));

  // Keyboard shortcut: Ctrl/Cmd+K for search
  useEffect(() => {
    const handler = (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault();
        setSearchOpen(true);
      }
      if (e.key === 'Escape') setSearchOpen(false);
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, []);

  return (
    <div className="flex h-screen overflow-hidden bg-gray-50">
      {/* ── Sidebar ─────────────── */}
      <aside
        className={`${sideOpen ? 'w-[240px]' : 'w-0 -ml-[240px]'} md:w-[240px] md:ml-0 fixed md:relative z-30 h-full flex flex-col bg-[#1B1B2F] text-gray-300 transition-all duration-300 ease-in-out`}
      >
        {/* Logo */}
        <div className="flex items-center gap-3 px-5 h-14 border-b border-white/[0.06] shrink-0">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-[#714B67] to-[#9B6B8E] flex items-center justify-center text-white font-bold text-sm shadow-lg">
            O
          </div>
          <div>
            <p className="text-white font-semibold text-sm tracking-[0.2em]">ORA</p>
            <p className="text-[9px] text-gray-500 tracking-wider font-medium">ERP PLATFORM</p>
          </div>
        </div>

        {/* Nav */}
        <nav className="flex-1 overflow-y-auto py-3 ora-scrollbar">
          {NAV.map((section) => (
            <div key={section.section} className="mb-2">
              <button
                onClick={() => toggle(section.section)}
                className="w-full flex items-center justify-between px-5 py-1.5 text-[10px] font-bold text-gray-500 uppercase tracking-[0.15em] hover:text-gray-300 transition-colors"
              >
                {section.section}
                {collapsed[section.section] ? <ChevronRight size={11} /> : <ChevronDown size={11} />}
              </button>
              {!collapsed[section.section] && section.items.map((item) => {
                const appInfo = APPS[item.key];
                const Icon = appInfo?.icon || Grid3X3;
                const active = router.pathname === item.href || router.asPath.startsWith(item.href + '/');
                const isExact = router.asPath === item.href;
                const highlight = item.href === '/' ? router.pathname === '/' : active;

                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    className={`flex items-center gap-3 mx-2 px-3 py-2 rounded-lg text-[13px] transition-all duration-150 ${
                      highlight
                        ? 'bg-[#714B67]/80 text-white font-medium shadow-sm'
                        : 'text-gray-400 hover:bg-white/[0.04] hover:text-gray-200'
                    }`}
                  >
                    <Icon size={16} className={highlight ? 'text-white' : 'text-gray-500'} />
                    <span>{item.label}</span>
                  </Link>
                );
              })}
            </div>
          ))}
        </nav>

        {/* Bottom user */}
        <div className="px-3 py-3 border-t border-white/[0.06] shrink-0">
          <div className="flex items-center gap-3 px-2 py-2 rounded-lg hover:bg-white/[0.04] transition-colors cursor-pointer">
            <div className="w-8 h-8 rounded-full bg-gradient-to-br from-[#714B67] to-[#9B6B8E] flex items-center justify-center text-white text-xs font-bold shadow-sm">
              A
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-xs font-medium text-gray-200 truncate">Admin</p>
              <p className="text-[10px] text-gray-500 truncate">Demo Corp</p>
            </div>
            <button className="text-gray-500 hover:text-gray-300 transition-colors" title="Logout">
              <LogOut size={14} />
            </button>
          </div>
        </div>
      </aside>

      {/* ── Main ──────────────── */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Top bar */}
        <header className="bg-white border-b border-gray-200 h-14 flex items-center gap-4 px-4 md:px-6 shrink-0 shadow-sm">
          <button className="md:hidden text-gray-600 hover:text-gray-900 transition-colors" onClick={() => setSideOpen(!sideOpen)}>
            {sideOpen ? <X size={20} /> : <Menu size={20} />}
          </button>

          {/* Breadcrumb & Title */}
          <div className="flex-1 min-w-0">
            {breadcrumb && (
              <p className="text-[11px] text-gray-400 font-medium tracking-wide">{breadcrumb}</p>
            )}
            <h1 className="text-sm font-semibold text-gray-900 truncate">{title || 'ORA'}</h1>
          </div>

          {/* Actions slot */}
          {actions && <div className="flex items-center gap-2">{actions}</div>}

          {/* Search trigger */}
          <button
            onClick={() => setSearchOpen(true)}
            className="hidden sm:flex items-center gap-2 px-3 py-1.5 rounded-lg border border-gray-200 text-sm text-gray-400 hover:text-gray-600 hover:border-gray-300 transition-colors"
          >
            <Search size={14} />
            <span className="text-xs">Search…</span>
            <kbd className="ml-2 px-1.5 py-0.5 text-[10px] bg-gray-100 rounded text-gray-400 font-mono">⌘K</kbd>
          </button>

          {/* Notifications */}
          <button className="relative p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 transition-colors">
            <Bell size={18} />
            <span className="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full" />
          </button>

          {/* User avatar */}
          <div className="hidden sm:flex items-center gap-2 pl-2 border-l border-gray-200">
            <div className="w-8 h-8 rounded-full bg-gradient-to-br from-[#714B67] to-[#9B6B8E] flex items-center justify-center text-white text-xs font-bold">
              A
            </div>
          </div>
        </header>

        {/* Content */}
        <main className="flex-1 overflow-y-auto p-4 md:p-6 ora-scrollbar">
          {children}
        </main>
      </div>

      {/* Mobile overlay */}
      {sideOpen && (
        <div className="fixed inset-0 bg-black/40 z-20 md:hidden" onClick={() => setSideOpen(false)} />
      )}

      {/* ── Command Palette / Search ──── */}
      {searchOpen && (
        <CommandPalette
          onClose={() => setSearchOpen(false)}
          onNavigate={(href) => { router.push(href); setSearchOpen(false); }}
        />
      )}
    </div>
  );
}

/* ── Command Palette ───────────────────────────────────── */
function CommandPalette({ onClose, onNavigate }) {
  const [q, setQ] = useState('');

  const allItems = [
    { label: 'Dashboard', href: '/', category: 'Pages' },
    { label: 'Apps Store', href: '/apps', category: 'Pages' },
    { label: 'Settings', href: '/settings', category: 'Pages' },
    ...Object.entries(APPS).map(([key, app]) => ({
      label: app.name,
      href: `/apps?open=${key}`,
      category: 'Apps',
    })),
    ...NAV.flatMap((s) => s.items).map((item) => ({
      label: item.label,
      href: item.href,
      category: 'Navigation',
    })),
  ];

  const filtered = q
    ? allItems.filter((item) => item.label.toLowerCase().includes(q.toLowerCase()))
    : allItems.slice(0, 8);

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-[15vh] p-4">
      <div className="fixed inset-0 bg-black/50 backdrop-blur-sm" onClick={onClose} />
      <div className="relative w-full max-w-lg bg-white rounded-2xl shadow-2xl border border-gray-200 overflow-hidden">
        <div className="flex items-center gap-3 px-4 border-b border-gray-100">
          <Search size={18} className="text-gray-400 shrink-0" />
          <input
            autoFocus
            className="w-full py-4 text-sm outline-none placeholder:text-gray-400"
            placeholder="Search apps, pages, actions…"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Escape') onClose();
              if (e.key === 'Enter' && filtered.length) onNavigate(filtered[0].href);
            }}
          />
          <kbd className="px-2 py-1 text-[10px] bg-gray-100 rounded text-gray-400 font-mono shrink-0">ESC</kbd>
        </div>
        <div className="max-h-[300px] overflow-y-auto p-2">
          {filtered.map((item, i) => (
            <button
              key={i}
              onClick={() => onNavigate(item.href)}
              className="w-full text-left px-3 py-2.5 rounded-lg text-sm text-gray-700 hover:bg-purple-50 hover:text-[#714B67] transition-colors flex items-center justify-between"
            >
              <span>{item.label}</span>
              <span className="text-[10px] text-gray-400 font-medium">{item.category}</span>
            </button>
          ))}
          {!filtered.length && (
            <div className="py-8 text-center text-gray-400 text-sm">No results found</div>
          )}
        </div>
      </div>
    </div>
  );
}
