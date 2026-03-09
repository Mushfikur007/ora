import { useState } from 'react';
import { useRouter } from 'next/router';
import {
  Building2, Globe, Users, Package, CreditCard, Check, ChevronRight, ChevronLeft,
  Rocket, ArrowRight,
} from 'lucide-react';
import { Btn } from '../components/UI';

const STEPS = [
  { id: 'company', label: 'Company', icon: Building2 },
  { id: 'modules', label: 'Modules', icon: Package },
  { id: 'users', label: 'Users', icon: Users },
  { id: 'billing', label: 'Billing', icon: CreditCard },
  { id: 'done', label: 'Done', icon: Rocket },
];

const MODULES = [
  { id: 'finance', name: 'Finance', desc: 'Invoicing, payments, ledger', color: 'bg-[#714B67]' },
  { id: 'hr', name: 'Human Resources', desc: 'Employees, attendance, leaves', color: 'bg-indigo-500' },
  { id: 'inventory', name: 'Inventory', desc: 'Products, stock, warehouses', color: 'bg-orange-500' },
  { id: 'sales', name: 'Sales', desc: 'Orders, contacts, CRM', color: 'bg-emerald-500' },
  { id: 'ai', name: 'AI Insights', desc: 'Predictions, anomaly detection', color: 'bg-purple-600' },
];

const CURRENCIES = ['USD', 'EUR', 'GBP', 'INR', 'AED', 'SAR', 'JPY', 'CNY', 'CAD', 'AUD'];
const LANGUAGES = ['English', 'French', 'Spanish', 'Arabic', 'Hindi', 'German', 'Portuguese', 'Chinese', 'Japanese'];

export default function Onboarding() {
  const router = useRouter();
  const [step, setStep] = useState(0);
  const [company, setCompany] = useState({ name: '', industry: '', size: '1-10', currency: 'USD', language: 'English', country: '' });
  const [modules, setModules] = useState(['finance', 'sales']);
  const [users, setUsers] = useState([{ email: '', role: 'admin' }]);

  const current = STEPS[step];

  function toggleModule(id) {
    setModules((prev) => prev.includes(id) ? prev.filter((m) => m !== id) : [...prev, id]);
  }

  function addUser() {
    setUsers((prev) => [...prev, { email: '', role: 'user' }]);
  }

  function updateUser(i, field, val) {
    setUsers((prev) => prev.map((u, j) => j === i ? { ...u, [field]: val } : u));
  }

  function removeUser(i) {
    setUsers((prev) => prev.filter((_, j) => j !== i));
  }

  function finish() {
    // In production: POST to API with all onboarding data
    localStorage.setItem('ora_onboarded', 'true');
    router.push('/');
  }

  const inputCls = 'w-full rounded-lg border border-gray-300 px-3 py-2.5 text-sm focus:ring-2 focus:ring-purple-200 focus:border-purple-400 outline-none';
  const selectCls = 'w-full rounded-lg border border-gray-300 px-3 py-2.5 text-sm bg-white focus:ring-2 focus:ring-purple-200 focus:border-purple-400 outline-none';

  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-50 to-purple-50 flex items-center justify-center p-4">
      <div className="w-full max-w-2xl">
        {/* Logo */}
        <div className="text-center mb-8">
          <h1 className="text-3xl font-bold text-[#714B67]">ORA</h1>
          <p className="text-gray-500 text-sm mt-1">Setup your workspace in minutes</p>
        </div>

        {/* Progress bar */}
        <div className="flex items-center justify-center gap-1 mb-8">
          {STEPS.map((s, i) => {
            const Icon = s.icon;
            const done = i < step;
            const active = i === step;
            return (
              <div key={s.id} className="flex items-center">
                <div
                  className={`w-9 h-9 rounded-full flex items-center justify-center text-xs font-semibold transition-all ${
                    done ? 'bg-emerald-500 text-white' : active ? 'bg-[#714B67] text-white ring-4 ring-purple-100' : 'bg-gray-200 text-gray-500'
                  }`}
                >
                  {done ? <Check size={16} /> : <Icon size={16} />}
                </div>
                {i < STEPS.length - 1 && (
                  <div className={`w-12 h-0.5 mx-1 ${i < step ? 'bg-emerald-400' : 'bg-gray-200'}`} />
                )}
              </div>
            );
          })}
        </div>

        {/* Card */}
        <div className="bg-white rounded-2xl shadow-lg border border-gray-200 overflow-hidden">
          <div className="px-8 py-6 border-b border-gray-100">
            <h2 className="text-lg font-bold text-gray-900">{current.label}</h2>
            <p className="text-sm text-gray-500 mt-0.5">
              {step === 0 && 'Tell us about your company'}
              {step === 1 && 'Choose which modules to install'}
              {step === 2 && 'Invite your team members'}
              {step === 3 && 'Choose your plan'}
              {step === 4 && 'You\'re all set!'}
            </p>
          </div>

          <div className="px-8 py-6 min-h-[300px]">
            {/* Step 0: Company */}
            {step === 0 && (
              <div className="space-y-4">
                <div>
                  <label className="block text-xs font-medium text-gray-600 mb-1">Company Name *</label>
                  <input className={inputCls} placeholder="Acme Corp" value={company.name} onChange={(e) => setCompany({ ...company, name: e.target.value })} />
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-xs font-medium text-gray-600 mb-1">Industry</label>
                    <select className={selectCls} value={company.industry} onChange={(e) => setCompany({ ...company, industry: e.target.value })}>
                      <option value="">Select…</option>
                      <option>Technology</option>
                      <option>Retail</option>
                      <option>Manufacturing</option>
                      <option>Healthcare</option>
                      <option>Education</option>
                      <option>Consulting</option>
                      <option>Real Estate</option>
                      <option>Food & Beverage</option>
                    </select>
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-gray-600 mb-1">Company Size</label>
                    <select className={selectCls} value={company.size} onChange={(e) => setCompany({ ...company, size: e.target.value })}>
                      <option>1-10</option>
                      <option>11-50</option>
                      <option>51-200</option>
                      <option>201-500</option>
                      <option>500+</option>
                    </select>
                  </div>
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-xs font-medium text-gray-600 mb-1">Currency</label>
                    <select className={selectCls} value={company.currency} onChange={(e) => setCompany({ ...company, currency: e.target.value })}>
                      {CURRENCIES.map((c) => <option key={c}>{c}</option>)}
                    </select>
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-gray-600 mb-1">Language</label>
                    <select className={selectCls} value={company.language} onChange={(e) => setCompany({ ...company, language: e.target.value })}>
                      {LANGUAGES.map((l) => <option key={l}>{l}</option>)}
                    </select>
                  </div>
                </div>
                <div>
                  <label className="block text-xs font-medium text-gray-600 mb-1">Country</label>
                  <input className={inputCls} placeholder="United States" value={company.country} onChange={(e) => setCompany({ ...company, country: e.target.value })} />
                </div>
              </div>
            )}

            {/* Step 1: Modules */}
            {step === 1 && (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                {MODULES.map((mod) => {
                  const selected = modules.includes(mod.id);
                  return (
                    <button
                      key={mod.id}
                      onClick={() => toggleModule(mod.id)}
                      className={`text-left p-4 rounded-xl border-2 transition-all ${
                        selected
                          ? 'border-[#714B67] bg-purple-50 shadow-sm'
                          : 'border-gray-200 hover:border-gray-300 bg-white'
                      }`}
                    >
                      <div className="flex items-center gap-3">
                        <div className={`w-10 h-10 rounded-lg ${mod.color} flex items-center justify-center text-white`}>
                          {selected ? <Check size={18} /> : <Package size={18} />}
                        </div>
                        <div>
                          <p className="font-semibold text-sm text-gray-900">{mod.name}</p>
                          <p className="text-xs text-gray-500">{mod.desc}</p>
                        </div>
                      </div>
                    </button>
                  );
                })}
              </div>
            )}

            {/* Step 2: Users */}
            {step === 2 && (
              <div className="space-y-3">
                {users.map((u, i) => (
                  <div key={i} className="flex items-center gap-3">
                    <input
                      className={`${inputCls} flex-1`}
                      placeholder="email@company.com"
                      type="email"
                      value={u.email}
                      onChange={(e) => updateUser(i, 'email', e.target.value)}
                    />
                    <select
                      className={`${selectCls} w-32`}
                      value={u.role}
                      onChange={(e) => updateUser(i, 'role', e.target.value)}
                    >
                      <option value="admin">Admin</option>
                      <option value="manager">Manager</option>
                      <option value="user">User</option>
                      <option value="readonly">Read-only</option>
                    </select>
                    {users.length > 1 && (
                      <button onClick={() => removeUser(i)} className="text-gray-400 hover:text-red-500">×</button>
                    )}
                  </div>
                ))}
                <button onClick={addUser} className="text-sm text-[#714B67] hover:underline font-medium">
                  + Add another user
                </button>
                <p className="text-xs text-gray-400 mt-2">You can always invite more users from Settings later.</p>
              </div>
            )}

            {/* Step 3: Billing */}
            {step === 3 && (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                {[
                  { plan: 'Free', price: '$0', features: ['5 users', '1 company', 'Community support', 'Core modules'] },
                  { plan: 'Pro', price: '$29/mo', features: ['Unlimited users', 'Multi-company', 'Priority support', 'All modules', 'AI Insights', 'API access'], recommended: true },
                ].map((p) => (
                  <div
                    key={p.plan}
                    className={`p-6 rounded-xl border-2 transition-all ${
                      p.recommended ? 'border-[#714B67] bg-purple-50 shadow-md' : 'border-gray-200 bg-white'
                    }`}
                  >
                    {p.recommended && (
                      <span className="inline-block px-2 py-0.5 text-[10px] font-bold bg-[#714B67] text-white rounded-full mb-3 uppercase">
                        Recommended
                      </span>
                    )}
                    <h3 className="text-xl font-bold text-gray-900">{p.plan}</h3>
                    <p className="text-3xl font-black text-[#714B67] mt-1">{p.price}</p>
                    <ul className="mt-4 space-y-2">
                      {p.features.map((f) => (
                        <li key={f} className="flex items-center gap-2 text-sm text-gray-600">
                          <Check size={14} className="text-emerald-500 shrink-0" /> {f}
                        </li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            )}

            {/* Step 4: Done */}
            {step === 4 && (
              <div className="text-center py-8">
                <div className="w-20 h-20 bg-emerald-100 rounded-full flex items-center justify-center mx-auto mb-4">
                  <Rocket size={36} className="text-emerald-600" />
                </div>
                <h3 className="text-2xl font-bold text-gray-900 mb-2">You&apos;re all set!</h3>
                <p className="text-gray-500 max-w-md mx-auto">
                  Your workspace <span className="font-semibold text-gray-900">{company.name || 'ORA'}</span> is ready.
                  We&apos;ve installed {modules.length} modules and invited {users.filter((u) => u.email).length} team member(s).
                </p>
                <div className="mt-6">
                  <Btn onClick={finish}>
                    Launch ORA <ArrowRight size={16} />
                  </Btn>
                </div>
              </div>
            )}
          </div>

          {/* Footer */}
          {step < 4 && (
            <div className="px-8 py-4 border-t border-gray-100 flex items-center justify-between bg-gray-50">
              <button
                onClick={() => setStep((s) => Math.max(0, s - 1))}
                disabled={step === 0}
                className="flex items-center gap-1 text-sm text-gray-500 hover:text-gray-700 disabled:opacity-30"
              >
                <ChevronLeft size={16} /> Back
              </button>
              <div className="flex items-center gap-3">
                {step < 3 && (
                  <button onClick={() => setStep(4)} className="text-xs text-gray-400 hover:text-gray-600">
                    Skip setup
                  </button>
                )}
                <Btn onClick={() => setStep((s) => Math.min(STEPS.length - 1, s + 1))}>
                  {step === 3 ? 'Finish' : 'Next'} <ChevronRight size={16} />
                </Btn>
              </div>
            </div>
          )}
        </div>

        <p className="text-center text-xs text-gray-400 mt-6">
          ORA ERP &mdash; Open source enterprise resource planning
        </p>
      </div>
    </div>
  );
}
