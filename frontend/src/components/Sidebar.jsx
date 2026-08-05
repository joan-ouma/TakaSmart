import React from 'react';

const Sidebar = ({ isOpen, onClose, activePage, setActivePage }) => {
  const navItems = [
    { id: 'Dashboard', icon: '📊' },
    { id: 'Weighbridges', icon: '⚖️' },
    { id: 'Payouts', icon: '💰' },
    { id: 'Users', icon: '👥' },
    { id: 'Settings', icon: '⚙️' }
  ];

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
          {navItems.map(item => (
            <div 
              key={item.id}
              className={`nav-item ${activePage === item.id ? 'active' : ''}`}
              onClick={() => {
                setActivePage(item.id);
                // Optionally close sidebar on mobile after clicking
                if (window.innerWidth <= 768) onClose();
              }}
            >
              <span>{item.icon}</span> {item.id}
            </div>
          ))}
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
