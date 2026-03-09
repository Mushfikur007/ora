/**
 * ORA App & Model Registry
 *
 * Maps module names to their metadata (icons, colors, descriptions)
 * and model names to their API paths for CRUD operations.
 */
import {
  BookOpen, CreditCard, FileText, Users, CalendarCheck, Palmtree,
  Package, BarChart3, Warehouse, ShoppingCart, Handshake,
  LayoutDashboard, Settings, BrainCircuit, Puzzle, ClipboardList,
  Timer, Calendar, FolderOpen, Globe, Mail, Wrench, Factory, Truck,
  DollarSign, Target, BadgeCheck, HardHat, PenTool, ClipboardCheck,
  UtensilsCrossed, HelpCircle, Megaphone,
} from 'lucide-react';

// ── App Categories ──────────────────────────────────
export const APP_CATEGORIES = [
  'Sales', 'Finance', 'HR', 'Inventory & MRP', 'Services',
  'Marketing', 'Productivity', 'Customization',
];

// ── App Definitions ─────────────────────────────────
// Each app corresponds to a backend module
export const APPS = {
  account: {
    name: 'Accounting',
    summary: 'Invoicing, Payments, Ledger, Taxes',
    category: 'Finance',
    icon: BookOpen,
    color: '#714B67',
    installed: true,
  },
  sale: {
    name: 'Sales',
    summary: 'Quotations, Orders, Invoicing',
    category: 'Sales',
    icon: ShoppingCart,
    color: '#714B67',
    installed: true,
  },
  hr: {
    name: 'Employees',
    summary: 'Employee Directory, Contracts, Skills',
    category: 'HR',
    icon: Users,
    color: '#5B5EA6',
    installed: true,
  },
  contacts: {
    name: 'Contacts',
    summary: 'Contacts, Addresses, Companies',
    category: 'Sales',
    icon: Handshake,
    color: '#E8896E',
    installed: true,
  },
  stock: {
    name: 'Inventory',
    summary: 'Products, Warehouses, Stock',
    category: 'Inventory & MRP',
    icon: Package,
    color: '#EB7E3C',
    installed: true,
  },
  crm: {
    name: 'CRM',
    summary: 'Leads, Pipeline, Opportunities',
    category: 'Sales',
    icon: Target,
    color: '#714B67',
    installed: true,
  },
  purchase: {
    name: 'Purchase',
    summary: 'Purchase Orders, Vendor Bills',
    category: 'Inventory & MRP',
    icon: ClipboardList,
    color: '#714B67',
    installed: true,
  },
  project: {
    name: 'Project',
    summary: 'Tasks, Milestones, Planning',
    category: 'Services',
    icon: ClipboardCheck,
    color: '#714B67',
    installed: true,
  },
  helpdesk: {
    name: 'Helpdesk',
    summary: 'Tickets, SLA, Customer Support',
    category: 'Services',
    icon: HelpCircle,
    color: '#714B67',
    installed: true,
  },
  attendance: {
    name: 'Attendance',
    summary: 'Check-in, Time Tracking',
    category: 'HR',
    icon: Timer,
    color: '#5B5EA6',
    installed: true,
  },
  leave: {
    name: 'Time Off',
    summary: 'Leave Requests, Approvals',
    category: 'HR',
    icon: Palmtree,
    color: '#4CABA8',
    installed: true,
  },
  payroll: {
    name: 'Payroll',
    summary: 'Payslips, Salary Rules',
    category: 'HR',
    icon: DollarSign,
    color: '#5B5EA6',
    installed: true,
  },
  recruitment: {
    name: 'Recruitment',
    summary: 'Job Positions, Applications',
    category: 'HR',
    icon: HardHat,
    color: '#5B5EA6',
    installed: true,
  },
  expense: {
    name: 'Expenses',
    summary: 'Expense Reports, Approvals',
    category: 'HR',
    icon: CreditCard,
    color: '#5B5EA6',
    installed: true,
  },
  calendar: {
    name: 'Calendar',
    summary: 'Events, Meetings, Scheduling',
    category: 'Productivity',
    icon: Calendar,
    color: '#4CABA8',
    installed: true,
  },
  documents: {
    name: 'Documents',
    summary: 'File Management, Sharing',
    category: 'Productivity',
    icon: FolderOpen,
    color: '#4CABA8',
    installed: true,
  },
  mail: {
    name: 'Discuss',
    summary: 'Chat, Channels, Messaging',
    category: 'Productivity',
    icon: Mail,
    color: '#714B67',
    installed: true,
  },
  mrp: {
    name: 'Manufacturing',
    summary: 'BOMs, Work Orders, Planning',
    category: 'Inventory & MRP',
    icon: Factory,
    color: '#EB7E3C',
    installed: true,
  },
  fleet: {
    name: 'Fleet',
    summary: 'Vehicles, Contracts, Costs',
    category: 'HR',
    icon: Truck,
    color: '#5B5EA6',
    installed: true,
  },
  maintenance: {
    name: 'Maintenance',
    summary: 'Equipment, Requests, Planning',
    category: 'Inventory & MRP',
    icon: Wrench,
    color: '#EB7E3C',
    installed: true,
  },
  quality: {
    name: 'Quality',
    summary: 'Quality Checks, Alerts',
    category: 'Inventory & MRP',
    icon: BadgeCheck,
    color: '#EB7E3C',
    installed: true,
  },
  planning: {
    name: 'Planning',
    summary: 'Resource Planning, Shifts',
    category: 'Services',
    icon: CalendarCheck,
    color: '#4CABA8',
    installed: true,
  },
  event: {
    name: 'Events',
    summary: 'Event Management, Registration',
    category: 'Marketing',
    icon: Megaphone,
    color: '#E8896E',
    installed: true,
  },
  website: {
    name: 'Website',
    summary: 'Website Builder, Pages, Blog',
    category: 'Marketing',
    icon: Globe,
    color: '#714B67',
    installed: true,
  },
  ecommerce: {
    name: 'eCommerce',
    summary: 'Online Store, Payments',
    category: 'Marketing',
    icon: Globe,
    color: '#EB7E3C',
    installed: true,
  },
  pos: {
    name: 'Point of Sale',
    summary: 'POS Sessions, Orders',
    category: 'Sales',
    icon: BarChart3,
    color: '#714B67',
    installed: true,
  },
  survey: {
    name: 'Surveys',
    summary: 'Forms, Questionnaires',
    category: 'Marketing',
    icon: ClipboardList,
    color: '#E8896E',
    installed: true,
  },
  sign: {
    name: 'Sign',
    summary: 'Digital Signatures, Documents',
    category: 'Productivity',
    icon: PenTool,
    color: '#4CABA8',
    installed: true,
  },
  lunch: {
    name: 'Lunch',
    summary: 'Lunch Orders, Vendors',
    category: 'HR',
    icon: UtensilsCrossed,
    color: '#5B5EA6',
    installed: true,
  },
  approvals: {
    name: 'Approvals',
    summary: 'Approval Workflows, Requests',
    category: 'Productivity',
    icon: BadgeCheck,
    color: '#4CABA8',
    installed: true,
  },
  repair: {
    name: 'Repairs',
    summary: 'Repair Orders, Tracking',
    category: 'Inventory & MRP',
    icon: Wrench,
    color: '#EB7E3C',
    installed: true,
  },
};

// ── Model → API path mapping ─────────────────────────
// Maps DB table/model name to { module, resource } for API calls
const KNOWN_MODELS = {
  // Account
  account_journals: { module: 'account', resource: 'journals' },
  account_accounts: { module: 'account', resource: 'accounts' },
  account_moves: { module: 'account', resource: 'moves' },
  account_move_lines: { module: 'account', resource: 'move-lines' },
  account_payments: { module: 'account', resource: 'payments' },
  account_taxes: { module: 'account', resource: 'taxes' },
  account_fiscal_positions: { module: 'account', resource: 'fiscal-positions' },
  account_bank_statements: { module: 'account', resource: 'bank-statements' },
  account_bank_statement_lines: { module: 'account', resource: 'bank-statement-lines' },
  account_reconcile_models: { module: 'account', resource: 'reconcile-models' },
  account_payment_terms: { module: 'account', resource: 'payment-terms' },
  // Sale
  sale_orders: { module: 'sale', resource: 'orders' },
  sale_order_lines: { module: 'sale', resource: 'order-lines' },
  sale_order_templates: { module: 'sale', resource: 'templates' },
  sale_order_template_lines: { module: 'sale', resource: 'template-lines' },
  // HR
  hr_employees: { module: 'hr', resource: 'employees' },
  hr_departments: { module: 'hr', resource: 'departments' },
  hr_jobs: { module: 'hr', resource: 'jobs' },
  hr_work_locations: { module: 'hr', resource: 'work-locations' },
  hr_contracts: { module: 'hr', resource: 'contracts' },
  hr_skills: { module: 'hr', resource: 'skills' },
  hr_skill_types: { module: 'hr', resource: 'skill-types' },
  hr_employee_skills: { module: 'hr', resource: 'employee-skills' },
  hr_plans: { module: 'hr', resource: 'plans' },
  // Contacts
  res_partners: { module: 'contacts', resource: 'partners' },
  res_partner_addresses: { module: 'contacts', resource: 'addresses' },
  res_partner_banks: { module: 'contacts', resource: 'bank-accounts' },
  res_partner_categories: { module: 'contacts', resource: 'categories' },
  res_partner_titles: { module: 'contacts', resource: 'titles' },
  res_partner_industries: { module: 'contacts', resource: 'industries' },
  res_countries: { module: 'contacts', resource: 'countries' },
  res_country_states: { module: 'contacts', resource: 'states' },
  // Stock
  stock_products: { module: 'stock', resource: 'products' },
  stock_product_categories: { module: 'stock', resource: 'categories' },
  stock_warehouses: { module: 'stock', resource: 'warehouses' },
  stock_locations: { module: 'stock', resource: 'locations' },
  stock_pickings: { module: 'stock', resource: 'pickings' },
  stock_moves: { module: 'stock', resource: 'moves' },
  stock_lots: { module: 'stock', resource: 'lots' },
  stock_quants: { module: 'stock', resource: 'quants' },
  stock_uom: { module: 'stock', resource: 'uom' },
  stock_scrap: { module: 'stock', resource: 'scrap' },
  // CRM
  crm_leads: { module: 'crm', resource: 'leads' },
  crm_stages: { module: 'crm', resource: 'stages' },
  crm_teams: { module: 'crm', resource: 'teams' },
  crm_activities: { module: 'crm', resource: 'activities' },
  crm_tags: { module: 'crm', resource: 'tags' },
  // Purchase
  purchase_orders: { module: 'purchase', resource: 'orders' },
  purchase_order_lines: { module: 'purchase', resource: 'order-lines' },
  // Project
  project_projects: { module: 'project', resource: 'projects' },
  project_tasks: { module: 'project', resource: 'tasks' },
  project_stages: { module: 'project', resource: 'stages' },
  project_tags: { module: 'project', resource: 'tags' },
  project_milestones: { module: 'project', resource: 'milestones' },
  // Helpdesk
  helpdesk_tickets: { module: 'helpdesk', resource: 'tickets' },
  helpdesk_teams: { module: 'helpdesk', resource: 'teams' },
  helpdesk_stages: { module: 'helpdesk', resource: 'stages' },
  helpdesk_sla_policies: { module: 'helpdesk', resource: 'sla-policies' },
  // Attendance
  attendance_records: { module: 'attendance', resource: 'records' },
  // Leave
  leave_requests: { module: 'leave', resource: 'requests' },
  leave_types: { module: 'leave', resource: 'types' },
  leave_allocations: { module: 'leave', resource: 'allocations' },
  // Payroll
  payroll_payslips: { module: 'payroll', resource: 'payslips' },
  payroll_salary_rules: { module: 'payroll', resource: 'salary-rules' },
  payroll_structures: { module: 'payroll', resource: 'structures' },
  // Expense
  expense_reports: { module: 'expense', resource: 'reports' },
  expense_lines: { module: 'expense', resource: 'lines' },
  // MRP
  mrp_boms: { module: 'mrp', resource: 'boms' },
  mrp_productions: { module: 'mrp', resource: 'productions' },
  mrp_workcenters: { module: 'mrp', resource: 'workcenters' },
  // Fleet
  fleet_vehicles: { module: 'fleet', resource: 'vehicles' },
  fleet_contracts: { module: 'fleet', resource: 'contracts' },
  // Other modules follow similar patterns...
};

// Table prefix → module name mapping for heuristic resolution
const PREFIX_MAP = {
  res: 'contacts',
  // All others map directly (account_ → account, sale_ → sale, etc.)
};

/**
 * Resolve a model/table name to its API path.
 * First checks KNOWN_MODELS, then uses a heuristic.
 */
export function resolveModelPath(model) {
  if (!model) return '/';
  if (KNOWN_MODELS[model]) {
    const { module: mod, resource } = KNOWN_MODELS[model];
    return `/${mod}/${resource}`;
  }

  // Heuristic: split on first underscore
  const idx = model.indexOf('_');
  if (idx === -1) return `/${model}`;

  const prefix = model.substring(0, idx);
  const rest = model.substring(idx + 1);
  const moduleName = PREFIX_MAP[prefix] || prefix;
  const resource = rest.replace(/_/g, '-');

  return `/${moduleName}/${resource}`;
}

/**
 * Get the app (module) for a given model name.
 */
export function getAppForModel(model) {
  if (!model) return '';
  if (KNOWN_MODELS[model]) {
    return KNOWN_MODELS[model].module;
  }
  const prefix = model.split('_')[0];
  return PREFIX_MAP[prefix] || prefix;
}

/**
 * Prettify a model name for display.
 * e.g., "account_journals" → "Account Journals"
 */
export function prettifyModel(model) {
  return model
    .split('_')
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ');
}

/**
 * Get the icon component for a module.
 */
export function getModuleIcon(moduleName) {
  return APPS[moduleName]?.icon || Package;
}

/**
 * Get the color for a module.
 */
export function getModuleColor(moduleName) {
  return APPS[moduleName]?.color || '#714B67';
}
