import { useState, useEffect } from 'react';
import './index.css';

// Components
import { Sidebar, Header, StatCard, TransactionsTable, LiveWeighbridge } from './components';

function App() {
  const [isSidebarOpen, setIsSidebarOpen] = useState(false);
  
  const [stats, setStats] = useState({
    totalWaste: 0,
    totalPayout: 0,
    activeNodes: 1
  });

  const [transactions, setTransactions] = useState([
    { id: 'TX-9938-A', user: 'User 402', amount: '45.2', payout: '180.80', status: 'completed' },
    { id: 'TX-9939-B', user: 'User 119', amount: '12.5', payout: '50.00', status: 'completed' },
    { id: 'TX-9940-C', user: 'User 882', amount: '105.0', payout: '420.00', status: 'pending' },
    { id: 'TX-9941-D', user: 'User 334', amount: '8.4', payout: '33.60', status: 'completed' }
  ]);

  // Simulate real-time updates for the overall stats
  useEffect(() => {
    const fetchData = async () => {
      try {
        const response = await fetch('http://localhost:8080/api/payouts');
        if (!response.ok) throw new Error('Network response was not ok');
        const data = await response.json();
        
        // Calculate stats
        const totalW = data.reduce((sum, tx) => sum + tx.weight, 0);
        const totalP = data.reduce((sum, tx) => sum + tx.amount, 0);
        
        setStats({
          totalWaste: totalW,
          totalPayout: totalP,
          activeNodes: 1 // Single active node (ESP32)
        });
        
        // TODO: Update transactions
      } catch (error) {
        console.error('Failed to fetch payouts:', error);
      }
    };

    fetchData(); // Initial fetch
    const interval = setInterval(fetchData, 5000); // Poll every 5s
    return () => clearInterval(interval);
  }, []);

  return (
    <>
      <Sidebar isOpen={isSidebarOpen} onClose={() => setIsSidebarOpen(false)} />
      
      <main className="main-content">
        <Header onMenuClick={() => setIsSidebarOpen(true)} />

        <div className="dashboard-grid">
          <StatCard 
            title="Total Waste Processed" 
            value={stats.totalWaste.toLocaleString()} 
            unit="kg" 
            trend="12" 
            trendDirection="up" 
          />
          <StatCard 
            title="Total Value Distributed" 
            value={stats.totalPayout.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} 
            unit="TKA" 
            trend="8" 
            trendDirection="up" 
          />
          <StatCard 
            title="Active Weighbridges" 
            value={stats.activeNodes} 
            unit="nodes" 
            subtitle="100% operational uptime"
          />
          
          <LiveWeighbridge />

          <TransactionsTable transactions={transactions} />
        </div>
      </main>
    </>
  );
}

export default App;
