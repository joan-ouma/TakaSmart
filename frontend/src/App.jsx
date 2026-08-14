import { useState, useEffect, useRef } from 'react';
import { ToastContainer, toast } from 'react-toastify';
import 'react-toastify/dist/ReactToastify.css';
import './index.css';

// Components
import { Sidebar, Header, StatCard, TransactionsTable, LiveWeighbridge, Weighbridges, TrendsChart } from './components';

function App() {
  const [isSidebarOpen, setIsSidebarOpen] = useState(false);
  const [activePage, setActivePage] = useState('Dashboard');
  
  const [stats, setStats] = useState({
    totalWaste: 0,
    totalPayout: 0,
    activeNodes: 1
  });

  const [transactions, setTransactions] = useState([]);
  const prevTxCountRef = useRef(0);


  // Welcome Toast on Mount
  useEffect(() => {
    toast.info("Welcome to TakaSmart! Systems are online.", {
      position: "top-right",
      autoClose: 3000,
      hideProgressBar: false,
      closeOnClick: true,
      pauseOnHover: true,
      draggable: true,
      theme: "dark",
    });
  }, []);

  // Simulate real-time updates for the overall stats
  useEffect(() => {
    const fetchData = async () => {
      try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
        const response = await fetch(`${apiUrl}/api/payouts`);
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
        
        // Trigger notification if new transactions are added
        if (prevTxCountRef.current > 0 && data.length > prevTxCountRef.current) {
          const latest = data[data.length - 1];
          toast.success(`New payout processed! ${latest.amount} TKA sent.`, {
            position: "bottom-right",
            theme: "dark",
          });
        }
        prevTxCountRef.current = data.length;
        
        // Reverse array to show newest first, take top 10
        const latestTx = [...data].reverse().slice(0, 10);
        setTransactions(latestTx);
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
      <ToastContainer toastClassName="glass-toast" />
      <Sidebar 
        isOpen={isSidebarOpen} 
        onClose={() => setIsSidebarOpen(false)} 
        activePage={activePage}
        setActivePage={setActivePage}
      />
      
      <main className="main-content">
        <Header onMenuClick={() => setIsSidebarOpen(true)} />

        {activePage === 'Dashboard' && (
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

            <div style={{ gridColumn: '1 / -1' }}>
              <TrendsChart />
            </div>

            <TransactionsTable transactions={transactions} />
          </div>
        )}

        {activePage === 'Weighbridges' && (
          <Weighbridges />
        )}

        {activePage === 'Payouts' && (
          <div className="glass-panel" style={{ padding: '2rem', marginTop: '2rem', textAlign: 'center' }}>
            <h2>Payouts Module</h2>
            <p style={{ color: 'var(--text-secondary)' }}>This module is currently under development.</p>
          </div>
        )}

        {activePage === 'Users' && (
          <div className="glass-panel" style={{ padding: '2rem', marginTop: '2rem', textAlign: 'center' }}>
            <h2>Users Management</h2>
            <p style={{ color: 'var(--text-secondary)' }}>This module is currently under development.</p>
          </div>
        )}

        {activePage === 'Settings' && (
          <div className="glass-panel" style={{ padding: '2rem', marginTop: '2rem', textAlign: 'center' }}>
            <h2>System Settings</h2>
            <p style={{ color: 'var(--text-secondary)' }}>This module is currently under development.</p>
          </div>
        )}
      </main>
    </>
  );
}

export default App;
