import React, { useState } from 'react';
import { toast } from 'react-toastify';
import StatCard from './StatCard';

const mockQueue = [
  { id: 'TX-8821', user: 'wallet...3f9a', waste: 45.2, amount: 135.6, date: '10 mins ago' },
  { id: 'TX-8822', user: 'wallet...7c2b', waste: 12.0, amount: 36.0, date: '25 mins ago' },
  { id: 'TX-8823', user: 'wallet...1a9f', waste: 104.5, amount: 313.5, date: '1 hr ago' },
  { id: 'TX-8824', user: 'wallet...9d4e', waste: 8.4, amount: 25.2, date: '2 hrs ago' },
];

const Payouts = () => {
  const [queue, setQueue] = useState(mockQueue);
  const [isProcessing, setIsProcessing] = useState(false);

  const totalPendingTKA = queue.reduce((sum, item) => sum + item.amount, 0);

  const handleProcessPayouts = () => {
    if (queue.length === 0) {
      toast.info("No pending payouts in the queue.", { theme: 'dark' });
      return;
    }

    setIsProcessing(true);
    
    // Simulate backend processing delay
    setTimeout(() => {
      setQueue([]);
      setIsProcessing(false);
      toast.success(`Successfully processed ${queue.length} payouts! (${totalPendingTKA.toFixed(1)} TKA distributed)`, {
        position: 'bottom-right',
        theme: 'dark'
      });
    }, 2000);
  };

  return (
    <div className="module-container">
      <div className="module-header flex-between">
        <div>
          <h2 className="text-gradient" style={{ fontSize: '1.75rem', marginBottom: '0.5rem' }}>Payouts Management</h2>
          <p style={{ color: 'var(--text-secondary)' }}>Monitor and process pending TKA token distributions.</p>
        </div>
        <button 
          className="primary-btn" 
          onClick={handleProcessPayouts}
          disabled={isProcessing || queue.length === 0}
          style={{ opacity: (isProcessing || queue.length === 0) ? 0.5 : 1 }}
        >
          {isProcessing ? 'Processing...' : 'Process Pending Payouts'}
        </button>
      </div>

      <div className="dashboard-grid" style={{ marginBottom: '1rem' }}>
        <StatCard 
          title="Total TKA Distributed" 
          value="1,245,800" 
          unit="TKA" 
          trend="5" 
          trendDirection="up" 
        />
        <StatCard 
          title="Tokens in Queue" 
          value={totalPendingTKA.toFixed(1)} 
          unit="TKA" 
          trend="12" 
          trendDirection="down" 
        />
        <StatCard 
          title="Next Auto-Batch Run" 
          value="04:15:00" 
          unit="hrs" 
          subtitle="Scheduled for 12:00 UTC"
        />
      </div>

      <div className="glass-panel transactions-panel">
        <div className="flex-between" style={{ marginBottom: '1.5rem' }}>
          <h3>Pending Payout Queue</h3>
          <span className="status-badge">
            <div className="glow-dot" style={{ backgroundColor: queue.length > 0 ? 'var(--warning-color)' : 'var(--text-secondary)' }}></div>
            {queue.length} Pending
          </span>
        </div>
        
        <div className="transaction-list">
          <div className="transaction-item" style={{ borderBottom: '2px solid var(--panel-border)', paddingBottom: '0.5rem', color: 'var(--text-secondary)', fontWeight: 600, fontSize: '0.875rem' }}>
            <span>Transaction ID</span>
            <span>Waste Processed</span>
            <span>TKA Amount</span>
            <span style={{ textAlign: 'right' }}>Time in Queue</span>
          </div>
          
          {queue.length > 0 ? (
            queue.map(tx => (
              <div key={tx.id} className="transaction-item">
                <span className="tx-id">{tx.id} <br/><span style={{fontSize: '0.75rem', opacity: 0.7}}>{tx.user}</span></span>
                <span style={{ color: 'var(--text-primary)' }}>{tx.waste} kg</span>
                <span className="tx-payout">+{tx.amount} TKA</span>
                <span style={{ textAlign: 'right', color: 'var(--text-secondary)', fontSize: '0.875rem' }}>{tx.date}</span>
              </div>
            ))
          ) : (
            <div style={{ padding: '2rem', textAlign: 'center', color: 'var(--text-secondary)' }}>
              No pending payouts in the queue.
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default Payouts;
