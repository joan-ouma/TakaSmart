import React, { useState } from 'react';
import { toast } from 'react-toastify';
import StatCard from './StatCard';

const mockUsers = [
  { id: 'USR-001', wallet: '0x3f9...a812', joined: '2025-10-12', waste: 1250.4, status: 'Active' },
  { id: 'USR-002', wallet: '0x7c2...b99x', joined: '2025-11-05', waste: 840.0, status: 'Active' },
  { id: 'USR-003', wallet: '0x1a9...f44c', joined: '2026-01-20', waste: 15.2, status: 'Pending' },
  { id: 'USR-004', wallet: '0x9d4...e111', joined: '2024-05-18', waste: 5400.8, status: 'Suspended' },
  { id: 'USR-005', wallet: '0x5b3...c77d', joined: '2026-02-01', waste: 112.5, status: 'Active' },
];

const Users = () => {
  const [users, setUsers] = useState(mockUsers);
  const [isInviting, setIsInviting] = useState(false);

  const activeUsersCount = users.filter(u => u.status === 'Active').length;
  const totalWaste = users.reduce((sum, u) => sum + u.waste, 0);
  const avgWaste = users.length > 0 ? (totalWaste / users.length).toFixed(1) : 0;

  const handleInviteUser = () => {
    setIsInviting(true);
    
    // Simulate API delay for sending invite
    setTimeout(() => {
      setIsInviting(false);
      toast.success("Invitation link sent successfully to the new operator!", {
        position: 'top-right',
        theme: 'dark'
      });
    }, 1500);
  };

  const getStatusColor = (status) => {
    switch(status) {
      case 'Active': return 'var(--accent-color)';
      case 'Suspended': return 'var(--danger-color)';
      case 'Pending': return 'var(--warning-color)';
      default: return 'var(--text-secondary)';
    }
  };

  return (
    <div className="module-container">
      <div className="module-header flex-between">
        <div>
          <h2 className="text-gradient" style={{ fontSize: '1.75rem', marginBottom: '0.5rem' }}>Users Management</h2>
          <p style={{ color: 'var(--text-secondary)' }}>Manage node operators, view activity, and track waste contributions.</p>
        </div>
        <button 
          className="primary-btn" 
          onClick={handleInviteUser}
          disabled={isInviting}
          style={{ opacity: isInviting ? 0.7 : 1 }}
        >
          {isInviting ? 'Sending Invite...' : '+ Invite New Operator'}
        </button>
      </div>

      <div className="dashboard-grid" style={{ marginBottom: '1rem' }}>
        <StatCard 
          title="Total Registered Users" 
          value={users.length} 
          unit="users" 
          trend="2" 
          trendDirection="up" 
        />
        <StatCard 
          title="Active Users (30 Days)" 
          value={activeUsersCount} 
          unit="users" 
          trend="0" 
          trendDirection="up" 
        />
        <StatCard 
          title="Average Waste per User" 
          value={avgWaste} 
          unit="kg" 
        />
      </div>

      <div className="glass-panel transactions-panel">
        <div className="flex-between" style={{ marginBottom: '1.5rem' }}>
          <h3>User Directory</h3>
          <span className="status-badge">
            <div className="glow-dot" style={{ backgroundColor: 'var(--info-color)' }}></div>
            {users.length} Records
          </span>
        </div>
        
        <div className="transaction-list">
          <div className="transaction-item" style={{ gridTemplateColumns: '2fr 1.5fr 1.5fr 1fr', borderBottom: '2px solid var(--panel-border)', paddingBottom: '0.5rem', color: 'var(--text-secondary)', fontWeight: 600, fontSize: '0.875rem' }}>
            <span>User / Wallet ID</span>
            <span>Joined Date</span>
            <span>Total Waste Deposited</span>
            <span style={{ textAlign: 'right' }}>Status</span>
          </div>
          
          {users.map(user => (
            <div key={user.id} className="transaction-item" style={{ gridTemplateColumns: '2fr 1.5fr 1.5fr 1fr' }}>
              <span className="tx-id">{user.id} <br/><span style={{fontSize: '0.75rem', opacity: 0.7}}>{user.wallet}</span></span>
              <span style={{ color: 'var(--text-secondary)' }}>{user.joined}</span>
              <span style={{ color: 'var(--text-primary)', fontWeight: 600 }}>{user.waste.toLocaleString()} kg</span>
              <span style={{ textAlign: 'right', fontWeight: 600, color: getStatusColor(user.status) }}>
                {user.status}
              </span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

export default Users;
