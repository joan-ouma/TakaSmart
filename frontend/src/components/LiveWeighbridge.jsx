import React, { useState, useEffect } from 'react';
import mqtt from 'mqtt';

const LiveWeighbridge = () => {
  const [liveWeight, setLiveWeight] = useState(0.0);
  const [isConnected, setIsConnected] = useState(false);

  useEffect(() => {
    // Assuming the MQTT broker is configured to accept WebSockets on port 9001
    const mqttUrl = import.meta.env.VITE_MQTT_URL || 'ws://localhost:9001';
    const client = mqtt.connect(mqttUrl);

    client.on('connect', () => {
      console.log('Connected to MQTT broker via WS');
      setIsConnected(true);
      client.subscribe('weighbridge/weight');
    });

    client.on('message', (topic, message) => {
      if (topic === 'weighbridge/weight') {
        const weight = parseFloat(message.toString());
        if (!isNaN(weight)) {
          setLiveWeight(weight.toFixed(2));
        }
      }
    });

    return () => {
      if (client) {
        client.end();
      }
    };
  }, []);

  return (
    <div className="glass-panel" style={{ padding: '2rem', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', gap: '1.5rem', gridColumn: '1 / -1' }}>
      <h3 style={{ alignSelf: 'flex-start', margin: 0, fontSize: '1.25rem' }}>
        Live Scale Feed: Node #1 
        <span style={{ fontSize: '0.8rem', marginLeft: '10px', color: isConnected ? '#00ff88' : '#ff4444' }}>
          {isConnected ? '● Connected' : '○ Disconnected'}
        </span>
      </h3>
      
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

      <div style={{ color: 'var(--text-secondary)', fontSize: '0.9rem', marginTop: '1rem', textAlign: 'center' }}>
        Payouts are processed automatically by the edge node.
      </div>
    </div>
  );
};

export default LiveWeighbridge;
