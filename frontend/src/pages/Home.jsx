import { useState, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import * as api from '../services/api';

const getBackdrop = (item, index) => {
  if (item.feature_image_url) return `url(${api.getThumbnailUrl(item.feature_image_url)})`;
  if (item.thumbnail_url) return `url(${api.getThumbnailUrl(item.thumbnail_url)})`;
  if (item.content?.feature_image_url) return `url(${api.getThumbnailUrl(item.content.feature_image_url)})`;
  if (item.content?.thumbnail_url) return `url(${api.getThumbnailUrl(item.content.thumbnail_url)})`;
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

const ContentGrid = ({ items, title, loading }) => {
  const navigate = useNavigate();

  if (loading) {
    return (
      <section className="section">
        <div className="sec-head">
          <h2 className="sec-title">{title}</h2>
        </div>
        <div className="content-grid">
          {[...Array(8)].map((_, i) => (
            <div key={i} className="grid-card">
              <div className="card-img" style={{ background: '#45475a' }}></div>
            </div>
          ))}
        </div>
      </section>
    );
  }

  if (!items || items.length === 0) {
    return null;
  }

  return (
    <section className="section">
      <div className="sec-head">
        <h2 className="sec-title">{title}</h2>
      </div>
      <div className="content-grid">
        {items.map((item, idx) => {
          const contentItem = item.content || item;
          const itemId = item.content_id || contentItem.id;
          const itemTitle = contentItem.title || item.content_title || 'Untitled';
          const itemRating = contentItem.imdb_rating || item.imdb_rating || item.content_imdb_rating;
          const itemYear = contentItem.release_year || item.release_year || item.content_year;
          const itemRuntime = contentItem.duration_minutes || item.duration_minutes || item.content_runtime;
          const thumbnailUrl = contentItem.thumbnail_url || item.content_thumbnail_url || item.content_thumb_url;
          return (
            <div 
              key={item.id || itemId} 
              className="grid-card"
              onClick={() => navigate(`/content/${itemId}`)}
            >
              <div className="card-img">
                {thumbnailUrl ? (
                  <img 
                    src={api.getThumbnailUrl(thumbnailUrl)} 
                    alt={itemTitle} 
                  />
                ) : (
                  <div style={{ width: '100%', height: '100%', background: getBackdrop(contentItem, idx) }}></div>
                )}
              </div>
              <div className="card-play-pill">
                <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
              </div>
              <div className="grid-card-info">
                <div className="grid-card-details">
                  <span className="grid-card-title">{itemTitle}</span>
                  <div className="grid-card-meta">
                    {itemRating && <span className="grid-card-rating">★ {itemRating.toFixed(1)}</span>}
                    {itemYear && <span className="grid-card-year">{itemYear}</span>}
                    {itemRuntime && <span className="grid-card-runtime">{itemRuntime} min</span>}
                  </div>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
};

export const Home = () => {
  const [content, setContent] = useState([]);
  const [favorites, setFavorites] = useState([]);
  const [watchHistory, setWatchHistory] = useState([]);
  const [loading, setLoading] = useState(true);
  const [heroIndex, setHeroIndex] = useState(0);
  const { user } = useAuth();
  const navigate = useNavigate();
  const [searchQuery, setSearchQuery] = useState('');

  useEffect(() => {
    loadData();
  }, [user]);

  useEffect(() => {
    const handleFocus = () => {
      if (user?.profiles?.[0]) {
        const profileId = user.profiles[0].id;
        Promise.all([
          api.getFavorites(profileId),
          api.getWatchHistory(profileId)
        ]).then(([favRes, histRes]) => {
          if (favRes.success) setFavorites(favRes.data);
          if (histRes.success) setWatchHistory(histRes.data);
        }).catch(console.error);
      }
    };

    window.addEventListener('focus', handleFocus);
    return () => window.removeEventListener('focus', handleFocus);
  }, [user]);

  useEffect(() => {
    const timer = setInterval(() => {
      if (content.length > 0) {
        setHeroIndex((prev) => (prev + 1) % Math.min(6, content.length));
      }
    }, 7000);
    return () => clearInterval(timer);
  }, [content]);

  const loadData = async () => {
    setLoading(true);
    try {
      const response = await api.getContent();
      if (response.success) {
        setContent(response.data);
      }

      if (user?.profiles?.[0]) {
        const profileId = user.profiles[0].id;
        const [favRes, histRes] = await Promise.all([
          api.getFavorites(profileId),
          api.getWatchHistory(profileId)
        ]);
        if (favRes.success) setFavorites(favRes.data);
        if (histRes.success) setWatchHistory(histRes.data);
      }
    } catch (err) {
      console.error('Failed to load data:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = (e) => {
    if (e.key === 'Enter' && searchQuery.trim()) {
      navigate(`/search?q=${encodeURIComponent(searchQuery)}`);
    }
  };

  const heroItem = content[heroIndex];

  return (
    <div>
      <nav className="nav">
        <div className="nav-bg"></div>
        <div className="nav-links">
          <Link to="/" className="nav-link active">Home</Link>
        </div>
        <div className="nav-right">
          <div className="nav-search">
            <svg viewBox="0 0 24 24"><path d="M21.71 20.29l-5.01-5.01C17.54 13.68 18 11.91 18 10c0-4.41-3.59-8-8-8S2 5.59 2 10s3.59 8 8 8c1.91 0 3.68-.46 5.28-1.29l5.01 5.01c.39.39 1.02.39 1.41 0 .39-.39.39-1.02 0-1.41zM10 16c-3.31 0-6-2.69-6-6s2.69-6 6-6 6 2.69 6 6-2.69 6-6 6z"/></svg>
            <input 
              type="text" 
              placeholder="Search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyDown={handleSearch}
            />
          </div>
          <div className="nav-avatar" onClick={() => navigate('/profile')}>
            <svg viewBox="0 0 24 24"><path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
          </div>
        </div>
      </nav>

      <main>
        {heroItem && (
          <section className="hero">
            <div 
              className="hero-backdrop"
              style={{ backgroundImage: getBackdrop(heroItem, heroIndex) }}
            ></div>
            <div className="hero-content">
              <div className="hero-chips">
                <span className="chip">Movie</span>
                {heroItem.genres?.slice(0, 2).map((g) => (
                  <span key={g.id} className="chip">{g.name}</span>
                ))}
              </div>
              <h1 className="hero-title">{heroItem.title}</h1>
              <div className="hero-meta">
                <span className="hero-match">HD</span>
                <span className="hero-year">{heroItem.release_year}</span>
                {heroItem.duration_minutes && <><span className="hero-dot">•</span><span>{heroItem.duration_minutes} min</span></>}
                {heroItem.imdb_rating && <><span className="hero-dot">•</span><span>★ {heroItem.imdb_rating.toFixed(1)}</span></>}
              </div>
              <div className="hero-actions">
                <button className="btn-play" onClick={() => navigate(`/content/${heroItem.id}`)}>
                  <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
                  Play
                </button>
              </div>
            </div>
            <div className="hero-dots">
              {content.slice(0, 6).map((_, idx) => (
                <div 
                  key={idx} 
                  className={`hdot ${idx === heroIndex ? 'active' : ''}`}
                  onClick={() => setHeroIndex(idx)}
                ></div>
              ))}
            </div>
          </section>
        )}

        <ContentGrid 
          items={watchHistory} 
          title="Recently Watched" 
          loading={loading && watchHistory.length === 0}
        />

        <ContentGrid 
          items={favorites} 
          title="My Favorites" 
          loading={loading && favorites.length === 0}
        />

        <ContentGrid 
          items={content} 
          title="Trending Now" 
          loading={loading}
        />
      </main>
    </div>
  );
};
