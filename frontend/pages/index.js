import DashboardShell from "../components/DashboardShell";

export default function HomePage() {
  return (
    <DashboardShell>
      <h2>System status</h2>
      <ul>
        <li>API Gateway: ready</li>
        <li>Core Engine: ready</li>
        <li>AI Services: ready</li>
      </ul>
    </DashboardShell>
  );
}
