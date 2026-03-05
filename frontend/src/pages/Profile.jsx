import { useState, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import * as api from '../services/api';

const getBackdrop = (item, index) => {
  if (item.thumbnail_url) return `url(${api.getThumbnailUrl(item.thumbnail_url)})`;
  const gradients = [
    'linear-gradient(145deg,#1a0a2e,#6b21a8)',
    'linear-gradient(145deg,#042f2e,#0d9488)',
    'linear-gradient(145deg,#0c1445,#3730a3)',
    'linear-gradient(145deg,#431407,#c2410c)',
    'linear-gradient(145deg,#0c2040,#0ea5e9)',
    'linear-gradient(145deg,#14213d,#0f766e)',
  ];
  return gradients[index % gradients.length];
};

export const Profile = () => {
  const { user, logout, updateProfile } = useAuth();
  const navigate = useNavigate();
  const [favorites, setFavorites] = useState([]);
  const [watchHistory, setWatchHistory] = useState([]);
  const [activeTab, setActiveTab] = useState('favorites');
  const [isEditing, setIsEditing] = useState(false);
  const [editForm, setEditForm] = useState({ full_name: '', email: '' });
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (user?.profiles?.[0]) {
      loadFavorites(user.profiles[0].id);
      loadWatchHistory(user.profiles[0].id);
    }
  }, [user]);

  useEffect(() => {
    if (user) {
      setEditForm({ full_name: user.full_name || '', email: user.email || '' });
    }
  }, [user]);

  const loadFavorites = async (profileId) => {
    try {
      const response = await api.getFavorites(profileId);
      if (response.success) {
        setFavorites(response.data);
      }
    } catch (err) {
      console.error('Failed to load favorites:', err);
    }
  };

  const loadWatchHistory = async (profileId) => {
    try {
      const response = await api.getWatchHistory(profileId);
      if (response.success) {
        setWatchHistory(response.data);
      }
    } catch (err) {
      console.error('Failed to load watch history:', err);
    }
  };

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
      {/* Nav */}
      <nav className="nav">
        <div className="nav-bg"></div>
        <div className="nav-links">
          <Link to="/" className="nav-link">Home</Link>
          <a href="#" className="nav-link" onClick={(e) => { e.preventDefault(); navigate('/?filter=movie'); }}>Movies</a>
          <a href="#" className="nav-link" onClick={(e) => { e.preventDefault(); navigate('/?filter=series'); }}>TV Shows</a>
        </div>
        <div className="nav-right">
          <div className="nav-search">
            <svg viewBox="0 0 24 24"><path d="M21.71 20.29l-5.01-5.01C17.54 13.68 18 11.91 18 10c0-4.41-3.59-8-8-8S2 5.59 2 10s3.59 8 8 8c1.91 0 3.68-.46 5.28-1.29l5.01 5.01c.39.39 1.02.39 1.41 0 .39-.39.39-1.02 0-1.41zM10 16c-3.31 0-6-2.69-6-6s2.69-6 6-6 6 2.69 6 6-2.69 6-6 6z"/></svg>
            <input 
              type="text" 
              placeholder="Search"
              onKeyDown={(e) => {
                if (e.key === 'Enter') navigate(`/search?q=${e.target.value}`);
              }}
            />
          </div>
          <div className="nav-avatar" onClick={() => navigate('/profile')}>
            <svg viewBox="0 0 24 24"><path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
          </div>
        </div>
      </nav>

      <main style={{ paddingTop: '72px' }}>
        {/* Profile Header */}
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
                  <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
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

        {/* Tabs */}
        <div style={{ padding: '0 40px', borderBottom: '1px solid var(--border)', display: 'flex', gap: '32px' }}>
          <button 
            style={{ 
              padding: '16px 0',
              fontWeight: activeTab === 'favorites' ? '700' : '500',
              color: activeTab === 'favorites' ? 'var(--text)' : 'var(--text-dim)',
              borderBottom: activeTab === 'favorites' ? '2px solid var(--blue)' : '2px solid transparent',
              transition: 'all 0.15s'
            }}
            onClick={() => setActiveTab('favorites')}
          >
            My List ({favorites.length})
          </button>
          <button 
            style={{ 
              padding: '16px 0',
              fontWeight: activeTab === 'history' ? '700' : '500',
              color: activeTab === 'history' ? 'var(--text)' : 'var(--text-dim)',
              borderBottom: activeTab === 'history' ? '2px solid var(--blue)' : '2px solid transparent',
              transition: 'all 0.15s'
            }}
            onClick={() => setActiveTab('history')}
          >
            Continue Watching ({watchHistory.length})
          </button>
        </div>

        {/* Content */}
        <div style={{ padding: '40px' }}>
          {activeTab === 'favorites' && (
            <>
              {favorites.length > 0 ? (
                <div className="card-row">
                  {favorites.map((fav, idx) => (
                    <div 
                      key={fav.id} 
                      className="card"
                      onClick={() => navigate(`/content/${fav.content?.id}`)}
                    >
                      <div className="card-img">
                        {fav.content?.thumbnail_url ? (
                          <img src={api.getThumbnailUrl(fav.content.thumbnail_url)} alt={fav.content?.title} />
                        ) : (
                          <div style={{ width: '100%', height: '100%', background: getBackdrop(fav.content, idx) }}></div>
                        )}
                      </div>
                      <div className="card-play-pill">
                        <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div style={{ textAlign: 'center', padding: '60px 0', color: 'var(--text-muted)' }}>
                  <p>Your list is empty</p>
                </div>
              )}
            </>
          )}

          {activeTab === 'history' && (
            <>
              {watchHistory.length > 0 ? (
                <div className="card-row">
                  {watchHistory.map((item, idx) => (
                    <div 
                      key={item.id} 
                      className="card"
                      onClick={() => navigate(`/content/${item.content?.id}`)}
                    >
                      <div className="card-img">
                        {item.content?.thumbnail_url ? (
                          <img src={api.getThumbnailUrl(item.content.thumbnail_url)} alt={item.content?.title} />
                        ) : (
                          <div style={{ width: '100%', height: '100%', background: getBackdrop(item.content, idx) }}></div>
                        )}
                      </div>
                      <div className="card-play-pill">
                        <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div style={{ textAlign: 'center', padding: '60px 0', color: 'var(--text-muted)' }}>
                  <p>No watch history yet</p>
                </div>
              )}
            </>
          )}
        </div>

        {/* Logout */}
        <div style={{ padding: '0 40px 40px' }}>
          <button 
            onClick={handleLogout}
            style={{ 
              padding: '12px 32px', 
              borderRadius: '10px',
              background: 'var(--surface)', 
              border: '1px solid var(--border)',
              color: 'var(--text)',
              fontWeight: '600',
              cursor: 'pointer',
              transition: 'background 0.15s'
            }}
          >
            Sign Out
          </button>
        </div>
      </main>
    </div>
  );
};
