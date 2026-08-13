import React, { useState, useEffect } from 'react';

const mockNodes = [
  {
    id: 'WB-001',
    location: 'Nairobi Hub - Zone A',
    status: 'online',
    uptime: '99.9%',
    firmware: 'v2.1.0',
    lastPing: '2s ago',
    battery: '85%',
  },
  {
    id: 'WB-002',
    location: 'Mombasa Port',
    status: 'online',
    uptime: '98.5%',
    firmware: 'v2.1.0',
    lastPing: '15s ago',
    battery: '62%',
  },
  {
    id: 'WB-003',
    location: 'Kisumu Central',
    status: 'offline',
    uptime: '75.0%',
    firmware: 'v2.0.1',
    lastPing: '4h ago',
    battery: '10%',
  },
  {
    id: 'WB-004',
    location: 'Nakuru Sorting',
    status: 'online',
    uptime: '100%',
    firmware: 'v2.1.1-beta',
    lastPing: '1s ago',
    battery: '99%',
  }
];

const Weighbridges = () => {
  const [nodes, setNodes] = useState([]);

  useEffect(() => {
    // In a real app, we would fetch from the backend here
    setNodes(mockNodes);
  }, []);

  return (
    <div className="module-container">
      <div className="module-header flex-between">
        <div>
          <h2>Weighbridges Module</h2>
          <p style={{ color: 'var(--text-secondary)' }}>Live view of all connected IoT scale nodes</p>
        </div>
        <button className="primary-btn">Add New Node</button>
      </div>

      <div className="node-grid">
        {nodes.map((node) => (
          <div key={node.id} className="node-card glass-panel">
            <div className="node-card-header flex-between">
              <div>
                <h3 className="node-id">{node.id}</h3>
                <p className="node-location">{node.location}</p>
              </div>
              <div className={`node-status-badge ${node.status}`}>
                <div className={`status-dot ${node.status}`}></div>
                {node.status.toUpperCase()}
              </div>
            </div>

            <div className="node-stats">
              <div className="node-stat">
                <span className="stat-label">Uptime</span>
                <span className="stat-value-sm">{node.uptime}</span>
              </div>
              <div className="node-stat">
                <span className="stat-label">Battery</span>
                <span className={`stat-value-sm ${parseInt(node.battery) < 20 ? 'danger-text' : ''}`}>{node.battery}</span>
              </div>
              <div className="node-stat">
                <span className="stat-label">Firmware</span>
                <span className="stat-value-sm">{node.firmware}</span>
              </div>
              <div className="node-stat">
                <span className="stat-label">Last Ping</span>
                <span className="stat-value-sm">{node.lastPing}</span>
              </div>
            </div>

            <div className="node-card-actions">
              <button className="action-btn">Configure</button>
              <button className="action-btn danger">Restart</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default Weighbridges;
