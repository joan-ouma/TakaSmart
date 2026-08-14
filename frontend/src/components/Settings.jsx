import React, { useState } from 'react';
import { toast } from 'react-toastify';

const Settings = () => {
  const [isSaving, setIsSaving] = useState(false);
  const [settings, setSettings] = useState({
    rewardRate: '3.0',
    minThreshold: '10.0',
    batchSchedule: 'Daily',
    maintenanceMode: false
  });

  const handleChange = (e) => {
    const { name, value, type, checked } = e.target;
    setSettings({
      ...settings,
      [name]: type === 'checkbox' ? checked : value
    });
  };

  const handleSave = () => {
    setIsSaving(true);
    
    // Simulate API delay
    setTimeout(() => {
      setIsSaving(false);
      toast.success("System settings updated successfully!", {
        position: 'top-right',
        theme: 'dark'
      });
    }, 1500);
  };

  return (
    <div className="module-container">
      <div className="module-header flex-between">
        <div>
          <h2 className="text-gradient" style={{ fontSize: '1.75rem', marginBottom: '0.5rem' }}>System Settings</h2>
          <p style={{ color: 'var(--text-secondary)' }}>Configure global protocol parameters and operational states.</p>
        </div>
        <button 
          className="primary-btn" 
          onClick={handleSave}
          disabled={isSaving}
          style={{ opacity: isSaving ? 0.7 : 1 }}
        >
          {isSaving ? 'Saving Changes...' : 'Save Configuration'}
        </button>
      </div>

      <div className="dashboard-grid" style={{ alignItems: 'start' }}>
        
        {/* Protocol Parameters Card */}
        <div className="glass-panel" style={{ padding: '2rem' }}>
          <h3 style={{ marginBottom: '1.5rem', color: 'var(--text-primary)' }}>Protocol Parameters</h3>
          
          <div className="form-group">
            <label className="form-label">Base TKA Reward Rate (TKA / kg)</label>
            <input 
              type="number" 
              name="rewardRate"
              className="glass-input" 
              value={settings.rewardRate}
              onChange={handleChange}
              step="0.1"
            />
          </div>

          <div className="form-group">
            <label className="form-label">Minimum Payout Threshold (kg)</label>
            <input 
              type="number" 
              name="minThreshold"
              className="glass-input" 
              value={settings.minThreshold}
              onChange={handleChange}
              step="1.0"
            />
          </div>
        </div>

        {/* System Operations Card */}
        <div className="glass-panel" style={{ padding: '2rem' }}>
          <h3 style={{ marginBottom: '1.5rem', color: 'var(--text-primary)' }}>System Operations</h3>
          
          <div className="form-group">
            <label className="form-label">Auto-Batch Schedule</label>
            <select 
              name="batchSchedule"
              className="glass-input" 
              value={settings.batchSchedule}
              onChange={handleChange}
            >
              <option value="Hourly">Hourly</option>
              <option value="Daily">Daily</option>
              <option value="Weekly">Weekly</option>
              <option value="Manual">Manual Trigger Only</option>
            </select>
          </div>

          <div className="form-group" style={{ marginTop: '2rem' }}>
            <label className="form-label" style={{ marginBottom: '1rem', display: 'block' }}>Danger Zone</label>
            <label className="toggle-container">
              <input 
                type="checkbox" 
                name="maintenanceMode"
                className="toggle-input" 
                checked={settings.maintenanceMode}
                onChange={handleChange}
              />
              <div className="toggle-switch"></div>
              <div>
                <span style={{ color: settings.maintenanceMode ? 'var(--danger-color)' : 'var(--text-primary)', fontWeight: 600 }}>
                  Maintenance Mode
                </span>
                <p style={{ color: 'var(--text-secondary)', fontSize: '0.8rem', marginTop: '0.25rem' }}>
                  Suspends all new deposits and node connections.
                </p>
              </div>
            </label>
          </div>
        </div>
        
      </div>
    </div>
  );
};

export default Settings;
