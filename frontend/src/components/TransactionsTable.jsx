import React from 'react';

const TransactionsTable = ({ transactions }) => {
  return (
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
            <div className="tx-id">TX-{tx.id}</div>
            <div>Collector #{tx.collector_id}</div>
            <div className="tx-amount">
              {tx.weight.toFixed(2)} <span style={{ color: 'var(--text-secondary)', fontSize: '0.875rem' }}>→</span> <span className="tx-payout">{tx.amount.toFixed(2)} TKA</span>
            </div>
            <div>
              <div className={`tx-status ${tx.status}`}>{tx.status.toUpperCase()}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default TransactionsTable;
