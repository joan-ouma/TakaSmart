import React, { useState, useEffect } from 'react';

const LiveWeighbridge = () => {
  const [liveWeight, setLiveWeight] = useState(0.0);

  // Simulate live data from ESP32 MQTT stream
  useEffect(() => {
    const interval = setInterval(() => {
      // Fluctuate weight between 0 and 5.5 kg to simulate placing items
      const newWeight = Math.random() > 0.3 ? (Math.random() * 5).toFixed(2) : 0.00;
      setLiveWeight(newWeight);
    }, 1500);
    return () => clearInterval(interval);
  }, []);

  const handlePayout = () => {
    alert(`Initiating payout for ${liveWeight} kg...`);
  };

  return (
    <div className="glass-panel" style={{ padding: '2rem', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', gap: '1.5rem', gridColumn: '1 / -1' }}>
      <h3 style={{ alignSelf: 'flex-start', margin: 0, fontSize: '1.25rem' }}>Live Scale Feed: Node #1</h3>
      
      <div style={{ 
        width: '250px', 
        height: '250px', 
        borderRadius: '50%', 
        border: '4px solid rgba(0, 255, 136, 0.3)',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        boxShadow: liveWeight > 0.5 ? '0 0 30px rgba(0, 255, 136, 0.4)' : 'none',
        transition: 'box-shadow 0.3s ease'
      }}>
        <div style={{ fontSize: '4rem', fontWeight: 700, color: 'var(--text-primary)', lineHeight: 1 }}>
          {liveWeight}
        </div>
        <div style={{ color: 'var(--text-secondary)', fontSize: '1.2rem', marginTop: '0.5rem' }}>
          kg
        </div>
      </div>

      <button 
        onClick={handlePayout}
        disabled={liveWeight <= 0}
        style={{
          background: liveWeight > 0 ? 'var(--accent-gradient)' : 'rgba(255,255,255,0.1)',
          color: liveWeight > 0 ? '#000' : 'var(--text-secondary)',
          border: 'none',
          padding: '1rem 2.5rem',
          borderRadius: '30px',
          fontSize: '1.1rem',
          fontWeight: 700,
          cursor: liveWeight > 0 ? 'pointer' : 'not-allowed',
          transition: 'all 0.2s',
          marginTop: '1rem'
        }}
      >
        Process Payout
      </button>
    </div>
  );
};

export default LiveWeighbridge;
