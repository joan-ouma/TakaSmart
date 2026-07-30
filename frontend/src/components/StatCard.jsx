import React from 'react';

const StatCard = ({ title, value, unit, trend, trendDirection, subtitle }) => {
  return (
    <div className="stat-card glass-panel">
      <h3>{title}</h3>
      <div className="stat-value text-gradient">
        {value}
        {unit && <span className="stat-unit">{unit}</span>}
      </div>
      <div className="stat-footer">
        {trend && (
          <span className={trendDirection === 'up' ? 'trend-up' : ''}>
            {trendDirection === 'up' ? '↑' : '↓'} {trend}%
          </span>
        )}
        {trend && ' vs last month'}
        {!trend && subtitle && subtitle}
      </div>
    </div>
  );
};

export default StatCard;
