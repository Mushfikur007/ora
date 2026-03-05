export default function DashboardShell({ children }) {
  return (
    <main className="container">
      <header className="header">
        <h1>ORA ERP</h1>
        <p>Operations • Resources • Automation</p>
      </header>
      <section>{children}</section>
    </main>
  );
}
