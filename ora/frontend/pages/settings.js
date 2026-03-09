import { useState } from 'react';
import Layout from '../components/Layout';
import { Btn } from '../components/UI';
import { Save, Database, Shield, Globe, Bell, Palette } from 'lucide-react';

const tabs = [
  { id: 'general', label: 'General', icon: Globe },
  { id: 'database', label: 'Database', icon: Database },
  { id: 'security', label: 'Security', icon: Shield },
  { id: 'notifications', label: 'Notifications', icon: Bell },
  { id: 'appearance', label: 'Appearance', icon: Palette },
];

export default function SettingsPage() {
  const [tab, setTab] = useState('general');

  return (
    <Layout title="Settings" breadcrumb="System / Settings">
      <div className="grid grid-cols-1 lg:grid-cols-4 gap-6">
        {/* Sidebar tabs */}
        <div className="lg:col-span-1">
          <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
            {tabs.map((t) => {
              const Icon = t.icon;
              return (
                <button
                  key={t.id}
                  onClick={() => setTab(t.id)}
                  className={`w-full flex items-center gap-3 px-4 py-3 text-sm text-left transition-colors border-l-[3px] ${
                    tab === t.id
                      ? 'bg-purple-50 border-[#714B67] text-[#714B67] font-medium'
                      : 'border-transparent text-gray-600 hover:bg-gray-50'
                  }`}
                >
                  <Icon size={16} />
                  {t.label}
                </button>
              );
            })}
          </div>
        </div>

        {/* Content */}
        <div className="lg:col-span-3">
          <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-6">
            {tab === 'general' && <GeneralSettings />}
            {tab === 'database' && <DatabaseSettings />}
            {tab === 'security' && <SecuritySettings />}
            {tab === 'notifications' && <NotificationSettings />}
            {tab === 'appearance' && <AppearanceSettings />}
          </div>
        </div>
      </div>
    </Layout>
  );
}

function SectionTitle({ title, desc }) {
  return (
    <div className="mb-6">
      <h3 className="text-base font-semibold text-gray-900">{title}</h3>
      {desc && <p className="text-sm text-gray-500 mt-1">{desc}</p>}
    </div>
  );
}

function Field({ label, children }) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 items-start mb-4">
      <label className="text-sm font-medium text-gray-700 pt-2">{label}</label>
      <div className="sm:col-span-2">{children}</div>
    </div>
  );
}

const inp = 'w-full rounded-lg border-gray-300 text-sm shadow-sm focus:border-purple-400 focus:ring focus:ring-purple-200 focus:ring-opacity-50';

function GeneralSettings() {
  return (
    <>
      <SectionTitle title="General Settings" desc="Configure the basic settings for your ORA instance." />
      <Field label="Company Name"><input className={inp} defaultValue="Demo Corp" /></Field>
      <Field label="Default Language">
        <select className={inp}><option>English</option><option>French</option><option>Spanish</option><option>German</option></select>
      </Field>
      <Field label="Default Currency">
        <select className={inp}><option>USD</option><option>EUR</option><option>GBP</option></select>
      </Field>
      <Field label="Timezone">
        <select className={inp}><option>UTC</option><option>US/Eastern</option><option>Europe/Paris</option></select>
      </Field>
      <div className="pt-4 border-t border-gray-100">
        <Btn><Save size={14} /> Save Changes</Btn>
      </div>
    </>
  );
}

function DatabaseSettings() {
  return (
    <>
      <SectionTitle title="Database" desc="Database connection details (read-only in production)." />
      <Field label="Host"><input className={inp} defaultValue="cockroachdb:26257" readOnly /></Field>
      <Field label="Database"><input className={inp} defaultValue="ora" readOnly /></Field>
      <Field label="SSL Mode"><input className={inp} defaultValue="disable" readOnly /></Field>
      <div className="mt-4 p-4 bg-gray-50 rounded-lg text-sm text-gray-500">
        Database settings are configured via environment variables. Edit <code className="bg-gray-200 px-1 rounded">COCKROACH_URL</code> in docker-compose.yml.
      </div>
    </>
  );
}

function SecuritySettings() {
  return (
    <>
      <SectionTitle title="Security" desc="Authentication and access control." />
      <Field label="Session Timeout">
        <select className={inp}><option>30 minutes</option><option>1 hour</option><option>4 hours</option><option>24 hours</option></select>
      </Field>
      <Field label="Two-Factor Auth">
        <label className="flex items-center gap-2">
          <input type="checkbox" className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]" />
          <span className="text-sm text-gray-700">Require 2FA for all users</span>
        </label>
      </Field>
      <Field label="Password Policy">
        <select className={inp}><option>Medium (8+ chars)</option><option>Strong (12+ chars, mixed)</option></select>
      </Field>
      <div className="pt-4 border-t border-gray-100">
        <Btn><Save size={14} /> Save Changes</Btn>
      </div>
    </>
  );
}

function NotificationSettings() {
  return (
    <>
      <SectionTitle title="Notifications" desc="Email and in-app notification preferences." />
      <Field label="Email Notifications">
        <label className="flex items-center gap-2">
          <input type="checkbox" defaultChecked className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]" />
          <span className="text-sm text-gray-700">Send email notifications</span>
        </label>
      </Field>
      <Field label="Low Stock Alerts">
        <label className="flex items-center gap-2">
          <input type="checkbox" defaultChecked className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]" />
          <span className="text-sm text-gray-700">Alert when stock below reorder level</span>
        </label>
      </Field>
      <Field label="Invoice Reminders">
        <label className="flex items-center gap-2">
          <input type="checkbox" defaultChecked className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]" />
          <span className="text-sm text-gray-700">Send overdue invoice reminders</span>
        </label>
      </Field>
      <div className="pt-4 border-t border-gray-100">
        <Btn><Save size={14} /> Save Changes</Btn>
      </div>
    </>
  );
}

function AppearanceSettings() {
  return (
    <>
      <SectionTitle title="Appearance" desc="Customize the look and feel of ORA." />
      <Field label="Theme">
        <select className={inp}><option>Light</option><option>Dark (coming soon)</option></select>
      </Field>
      <Field label="Accent Color">
        <div className="flex gap-2">
          {['#714B67', '#3B82F6', '#10B981', '#F59E0B', '#EF4444'].map((c) => (
            <button key={c} className="w-8 h-8 rounded-lg border-2 border-gray-200 hover:border-gray-400 transition-colors" style={{ backgroundColor: c }} />
          ))}
        </div>
      </Field>
      <Field label="Compact Mode">
        <label className="flex items-center gap-2">
          <input type="checkbox" className="rounded border-gray-300 text-[#714B67] focus:ring-[#714B67]" />
          <span className="text-sm text-gray-700">Reduce spacing for denser layout</span>
        </label>
      </Field>
      <div className="pt-4 border-t border-gray-100">
        <Btn><Save size={14} /> Save Changes</Btn>
      </div>
    </>
  );
}
