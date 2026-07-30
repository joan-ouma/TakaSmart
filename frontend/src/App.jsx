import { useState, useEffect } from 'react';
import './index.css';

function App() {
  const [stats, setStats] = useState({
    totalWaste: 1245.8,
    totalPayout: 5420.50,
    activeNodes: 12
  });

  const [transactions, setTransactions] = useState([
    { id: 'TX-9938-A', user: 'User 402', amount: '45.2', payout: '180.80', status: 'completed' },
    { id: 'TX-9939-B', user: 'User 119', amount: '12.5', payout: '50.00', status: 'completed' },
    { id: 'TX-9940-C', user: 'User 882', amount: '105.0', payout: '420.00', status: 'pending' },
    { id: 'TX-9941-D', user: 'User 334', amount: '8.4', payout: '33.60', status: 'completed' }
  ]);

  // Simulate real-time updates
  useEffect(() => {
    const interval = setInterval(() => {
      setStats(prev => ({
        ...prev,
        totalWaste: +(prev.totalWaste + Math.random() * 2).toFixed(1),
        totalPayout: +(prev.totalPayout + Math.random() * 8).toFixed(2)
      }));
    }, 5000);
    return () => clearInterval(interval);
  }, []);

  return (
    <>
      <header className="app-header glass-panel flex-between">
        <div>
          <h1 className="text-gradient">TakaSmart Node</h1>
          <p style={{ color: 'var(--text-secondary)', marginTop: '0.5rem' }}>Decentralized Waste-to-Value Protocol</p>
        </div>
        <div className="status-badge">
          <div className="glow-dot"></div>
          System Online
        </div>
      </header>

      <div className="dashboard-grid">
        <div className="stat-card glass-panel">
          <h3>Total Waste Processed</h3>
          <div className="stat-value text-gradient">
            {stats.totalWaste.toLocaleString()}
            <span className="stat-unit">kg</span>
          </div>
          <div className="stat-footer">
            <span className="trend-up">↑ 12%</span> vs last month
          </div>
        </div>

        <div className="stat-card glass-panel">
          <h3>Total Value Distributed</h3>
          <div className="stat-value">
            {stats.totalPayout.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
            <span className="stat-unit">TKA</span>
          </div>
          <div className="stat-footer">
            <span className="trend-up">↑ 8%</span> vs last month
          </div>
        </div>

        <div className="stat-card glass-panel">
          <h3>Active Weighbridges</h3>
          <div className="stat-value">
            {stats.activeNodes}
            <span className="stat-unit">nodes</span>
          </div>
          <div className="stat-footer">
            100% operational uptime
          </div>
        </div>

        <div className="transactions-panel glass-panel">
          <h3>Recent Transactions</h3>
          <div className="transaction-list">
            <div className="transaction-item" style={{ color: 'var(--text-secondary)', borderBottom: '2px solid var(--panel-border)', fontWeight: 600 }}>
              <div>Transaction ID</div>
              <div>User</div>
              <div>Weight (kg)</div>
              <div>Status</div>
            </div>
            {transactions.map(tx => (
              <div key={tx.id} className="transaction-item">
                <div className="tx-id">{tx.id}</div>
                <div>{tx.user}</div>
                <div className="tx-amount">{tx.amount} <span style={{ color: 'var(--text-secondary)', fontSize: '0.875rem' }}>→</span> <span className="tx-payout">{tx.payout} TKA</span></div>
                <div><div className={`tx-status ${tx.status}`}>{tx.status.toUpperCase()}</div></div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </>
  );
}

export default App;
