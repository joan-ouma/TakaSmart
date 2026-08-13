import React, { useState, useEffect } from 'react';

const mockNodes = [
  { id: 'WB-001', location: 'Nairobi Hub - Zone A', status: 'online', uptime: '99.9%', firmware: 'v2.1.0', lastPing: '2s ago', battery: '85%' },
  { id: 'WB-002', location: 'Mombasa Port', status: 'online', uptime: '98.5%', firmware: 'v2.1.0', lastPing: '15s ago', battery: '62%' },
  { id: 'WB-003', location: 'Kisumu Central', status: 'offline', uptime: '75.0%', firmware: 'v2.0.1', lastPing: '4h ago', battery: '10%' },
  { id: 'WB-004', location: 'Nakuru Sorting', status: 'online', uptime: '100%', firmware: 'v2.1.1-beta', lastPing: '1s ago', battery: '99%' }
];

const Weighbridges = () => {
  const [nodes, setNodes] = useState([]);

  useEffect(() => {
    setNodes(mockNodes);
  }, []);

  return (
    <div className="module-container">
    </div>
  );
};

export default Weighbridges;
