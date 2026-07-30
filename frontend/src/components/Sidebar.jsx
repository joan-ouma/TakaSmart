import React from 'react';

const Sidebar = ({ isOpen, onClose }) => {
  return (
    <>
      {/* Overlay for clicking outside to close */}
      <div 
        className={`sidebar-overlay ${isOpen ? 'open' : ''}`} 
        onClick={onClose}
      />
      
      {/* Off-canvas sidebar */}
      <aside className={`sidebar ${isOpen ? 'open' : ''}`}>
        <div className="sidebar-header">
          <div className="sidebar-logo text-gradient">TakaSmart</div>
          <button className="close-btn" onClick={onClose}>
            ✕
          </button>
        </div>
        <nav className="sidebar-nav">
          <div className="nav-item active">
            <span>📊</span> Dashboard
          </div>
          <div className="nav-item">
            <span>⚖️</span> Weighbridges
          </div>
          <div className="nav-item">
            <span>💰</span> Payouts
          </div>
          <div className="nav-item">
            <span>👥</span> Users
          </div>
          <div className="nav-item">
            <span>⚙️</span> Settings
          </div>
        </nav>
        <div style={{ marginTop: 'auto' }}>
          <div className="nav-item">
            <span>🚪</span> Logout
          </div>
        </div>
      </aside>
    </>
  );
};

export default Sidebar;
