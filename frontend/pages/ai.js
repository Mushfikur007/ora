import { useEffect, useState } from 'react';
import Layout from '../components/Layout';
import { StatCard, PageCard, Badge } from '../components/UI';
import { api } from '../lib/api';
import { BrainCircuit, TrendingUp, AlertTriangle, Lightbulb, BarChart3, RefreshCw } from 'lucide-react';

export default function AIPage() {
  const [forecasts, setForecasts] = useState(null);
  const [anomalies, setAnomalies] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.allSettled([
      api.get('/ai/sales/forecast').catch(() => null),
      api.get('/ai/finance/anomalies').catch(() => null),
    ]).then(([f, a]) => {
      if (f.status === 'fulfilled') setForecasts(f.value);
      if (a.status === 'fulfilled') setAnomalies(a.value);
      setLoading(false);
    });
  }, []);

  return (
    <Layout title="AI Insights" breadcrumb="AI / Insights">
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <StatCard label="AI Models" value="5" icon={BrainCircuit} color="purple" sub="Active" />
        <StatCard label="Forecasts" value={forecasts?.predictions?.length ?? '—'} icon={TrendingUp} color="blue" />
        <StatCard label="Anomalies" value={anomalies?.anomalies?.length ?? '—'} icon={AlertTriangle} color="red" />
        <StatCard label="Suggestions" value="—" icon={Lightbulb} color="yellow" sub="Coming soon" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 mb-6">
        {/* AI Services */}
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-5">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-900">AI Microservices</h3>
            <button className="text-gray-400 hover:text-gray-600"><RefreshCw size={14} /></button>
          </div>
          <div className="space-y-3">
            <ServiceRow name="Sales Forecasting" desc="Prophet + LSTM" status="active" endpoint="/sales/forecast" />
            <ServiceRow name="Inventory Demand" desc="LightGBM + EOQ" status="active" endpoint="/inventory/demand" />
            <ServiceRow name="Financial Anomaly" desc="Isolation Forest" status="active" endpoint="/finance/anomalies" />
            <ServiceRow name="Workflow Suggestions" desc="ALS collaborative" status="active" endpoint="/workflow/suggestions" />
            <ServiceRow name="Smart Reporting" desc="KPI + NLG engine" status="active" endpoint="/reports/dashboard" />
          </div>
        </div>

        {/* Model Performance */}
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-5">
          <h3 className="text-sm font-semibold text-gray-900 mb-4">Model Performance</h3>
          <div className="space-y-4">
            <MetricBar label="Sales Forecast Accuracy" value={87} />
            <MetricBar label="Demand Prediction" value={82} />
            <MetricBar label="Anomaly Detection" value={94} />
            <MetricBar label="Workflow Relevance" value={76} />
          </div>
          <p className="text-xs text-gray-400 mt-4">Performance metrics are simulated. Connect real training data for actual metrics.</p>
        </div>
      </div>

      {/* Predictions table placeholder */}
      <PageCard title="Recent Predictions">
        {loading ? (
          <div className="p-8 text-center text-gray-400 text-sm">Loading AI data… (requires AI service at :8001)</div>
        ) : (
          <div className="p-8 text-center text-gray-400 text-sm">
            <BrainCircuit className="mx-auto mb-2 text-gray-300" size={32} />
            <p>AI predictions will appear here once the AI service generates data.</p>
            <p className="mt-1 text-xs">Start the AI service: <code className="bg-gray-100 px-2 py-0.5 rounded">docker compose up ai-service</code></p>
          </div>
        )}
      </PageCard>
    </Layout>
  );
}

function ServiceRow({ name, desc, status, endpoint }) {
  return (
    <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
      <div>
        <p className="text-sm font-medium text-gray-800">{name}</p>
        <p className="text-xs text-gray-500">{desc} · <code className="text-xs">{endpoint}</code></p>
      </div>
      <Badge status={status} />
    </div>
  );
}

function MetricBar({ label, value }) {
  const color = value > 90 ? 'bg-emerald-500' : value > 80 ? 'bg-blue-500' : value > 70 ? 'bg-amber-500' : 'bg-red-500';
  return (
    <div>
      <div className="flex items-center justify-between mb-1">
        <span className="text-sm text-gray-700">{label}</span>
        <span className="text-xs font-semibold text-gray-600">{value}%</span>
      </div>
      <div className="w-full h-2 bg-gray-100 rounded-full overflow-hidden">
        <div className={`h-full ${color} rounded-full transition-all`} style={{ width: `${value}%` }} />
      </div>
    </div>
  );
}
