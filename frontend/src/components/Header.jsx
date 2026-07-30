import React from 'react';

const Header = ({ onMenuClick }) => {
  return (
    <header className="app-header glass-panel flex-between">
      <div className="header-left">
        <button className="menu-toggle" onClick={onMenuClick}>
          ☰
        </button>
        <div>
          <h1 className="text-gradient">Dashboard Overview</h1>
          <p style={{ color: 'var(--text-secondary)', marginTop: '0.25rem' }}>Decentralized Waste-to-Value Protocol</p>
        </div>
      </div>
      <div className="status-badge">
        <div className="glow-dot"></div>
        System Online
      </div>
    </header>
  );
};

export default Header;
