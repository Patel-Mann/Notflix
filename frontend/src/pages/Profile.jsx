import { useState, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

export const Profile = () => {
  const { user, logout, updateProfile } = useAuth();
  const navigate = useNavigate();
  const [isEditing, setIsEditing] = useState(false);
  const [editForm, setEditForm] = useState({ full_name: '', email: '' });
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (user) {
      setEditForm({ full_name: user.full_name || '', email: user.email || '' });
    }
  }, [user]);

  const handleSaveProfile = async () => {
    setSaving(true);
    try {
      const response = await updateProfile(editForm);
      if (response.success) {
        setIsEditing(false);
      }
    } catch (err) {
      console.error('Failed to update profile:', err);
    } finally {
      setSaving(false);
    }
  };

  const handleLogout = () => {
    if (confirm('Are you sure you want to logout?')) {
      logout();
      navigate('/login');
    }
  };

  if (!user) {
    navigate('/login');
    return null;
  }

  return (
    <div>
      <nav className="nav">
        <div className="nav-bg"></div>
        <div className="nav-links">
          <Link to="/" className="nav-link active">Home</Link>
        </div>
        <div className="nav-right">
          <div className="nav-avatar" onClick={() => navigate('/profile')}>
            <svg viewBox="0 0 24 24"><path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
          </div>
        </div>
      </nav>

      <main style={{ paddingTop: '72px' }}>
        <div style={{ padding: '40px', borderBottom: '1px solid var(--border)' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '24px' }}>
            <div className="nav-avatar" style={{ width: '80px', height: '80px', fontSize: '2rem' }}>
              {user.full_name?.charAt(0).toUpperCase() || 'U'}
            </div>
            <div style={{ flex: 1 }}>
              {isEditing ? (
                <div style={{ display: 'flex', flexDirection: 'column', gap: '12px', maxWidth: '400px' }}>
                  <input
                    type="text"
                    value={editForm.full_name}
                    onChange={(e) => setEditForm({ ...editForm, full_name: e.target.value })}
                    placeholder="Full Name"
                    style={{
                      padding: '10px 14px',
                      borderRadius: '8px',
                      border: '1px solid var(--border)',
                      background: 'var(--surface)',
                      color: 'var(--text)',
                      fontSize: '1rem'
                    }}
                  />
                  <input
                    type="email"
                    value={editForm.email}
                    onChange={(e) => setEditForm({ ...editForm, email: e.target.value })}
                    placeholder="Email"
                    style={{
                      padding: '10px 14px',
                      borderRadius: '8px',
                      border: '1px solid var(--border)',
                      background: 'var(--surface)',
                      color: 'var(--text)',
                      fontSize: '1rem'
                    }}
                  />
                  <div style={{ display: 'flex', gap: '12px' }}>
                    <button
                      onClick={handleSaveProfile}
                      disabled={saving}
                      style={{
                        padding: '10px 24px',
                        borderRadius: '8px',
                        background: 'var(--blue)',
                        border: 'none',
                        color: 'white',
                        fontWeight: '600',
                        cursor: saving ? 'not-allowed' : 'pointer',
                        opacity: saving ? 0.7 : 1
                      }}
                    >
                      {saving ? 'Saving...' : 'Save'}
                    </button>
                    <button
                      onClick={() => { setIsEditing(false); setEditForm({ full_name: user.full_name, email: user.email }); }}
                      style={{
                        padding: '10px 24px',
                        borderRadius: '8px',
                        background: 'transparent',
                        border: '1px solid var(--border)',
                        color: 'var(--text)',
                        fontWeight: '600',
                        cursor: 'pointer'
                      }}
                    >
                      Cancel
                    </button>
                  </div>
                </div>
              ) : (
                <>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
                    <h1 style={{ fontSize: '1.75rem', fontWeight: '700', marginBottom: '4px' }}>{user.full_name}</h1>
                    <button
                      onClick={() => setIsEditing(true)}
                      style={{
                        padding: '6px 12px',
                        borderRadius: '6px',
                        background: 'var(--surface)',
                        border: '1px solid var(--border)',
                        color: 'var(--text-dim)',
                        fontSize: '0.875rem',
                        cursor: 'pointer'
                      }}
                    >
                      Edit Profile
                    </button>
                  </div>
                  <p style={{ color: 'var(--text-dim)' }}>{user.email}</p>
                </>
              )}
            </div>
          </div>
        </div>

        <div style={{ padding: '40px' }}>
          <button
            onClick={handleLogout}
            style={{
              padding: '10px 24px',
              borderRadius: '8px',
              background: 'transparent',
              border: '1px solid var(--border)',
              color: 'var(--text)',
              fontWeight: '600',
              cursor: 'pointer'
            }}
          >
            Sign Out
          </button>
        </div>
      </main>
    </div>
  );
};
