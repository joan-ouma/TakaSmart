import React from 'react';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts';

const data = [
  { name: 'Mon', waste: 4000, payout: 2400 },
  { name: 'Tue', waste: 3000, payout: 1398 },
  { name: 'Wed', waste: 2000, payout: 9800 },
  { name: 'Thu', waste: 2780, payout: 3908 },
  { name: 'Fri', waste: 1890, payout: 4800 },
  { name: 'Sat', waste: 2390, payout: 3800 },
  { name: 'Sun', waste: 3490, payout: 4300 },
];

const CustomTooltip = ({ active, payload, label }) => {
  if (active && payload && payload.length) {
    return (
      <div className="chart-tooltip glass-panel" style={{ padding: '1rem', border: '1px solid rgba(255,255,255,0.1)' }}>
        <p style={{ fontWeight: 600, marginBottom: '0.5rem', color: 'var(--text-primary)' }}>{label}</p>
        <p style={{ color: '#00ff88', fontSize: '0.875rem' }}>
          Waste: {payload[0].value} kg
        </p>
        <p style={{ color: '#00b8ff', fontSize: '0.875rem' }}>
          Payout: {payload[1].value} TKA
        </p>
      </div>
    );
  }
  return null;
};

const TrendsChart = () => {
  return null;
};
export default TrendsChart;
