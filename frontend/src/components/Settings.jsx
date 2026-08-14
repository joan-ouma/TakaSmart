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
      </div>
    </div>
  );
};

export default Settings;
