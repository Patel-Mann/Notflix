import { useState, useEffect } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import * as api from '../services/api';

const getBackdrop = (item) => {
  if (item.feature_image_url) return `url(${api.getThumbnailUrl(item.feature_image_url)})`;
  if (item.thumbnail_url) return `url(${api.getThumbnailUrl(item.thumbnail_url)})`;
  const gradients = [
    'linear-gradient(145deg,#1a0a2e,#6b21a8)',
    'linear-gradient(145deg,#042f2e,#0d9488)',
    'linear-gradient(145deg,#0c1445,#3730a3)',
    'linear-gradient(145deg,#431407,#c2410c)',
    'linear-gradient(145deg,#0c2040,#0ea5e9)',
    'linear-gradient(145deg,#14213d,#0f766e)',
  ];
  return gradients[item.id % gradients.length];
};

export const MovieDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();
  const [content, setContent] = useState(null);
  const [loading, setLoading] = useState(true);
  const [showVideo, setShowVideo] = useState(false);
  const [hasAddedToHistory, setHasAddedToHistory] = useState(false);
  const [isFavorite, setIsFavorite] = useState(false);
  const [favoriteId, setFavoriteId] = useState(null);

  useEffect(() => {
    loadContent();
  }, [id]);

  useEffect(() => {
    if (content && user?.profiles?.[0]) {
      checkFavorite();
    }
  }, [content, user]);

  const loadContent = async () => {
    try {
      const response = await api.getContentById(id);
      if (response.success) {
        setContent(response.data);
      }
    } catch (err) {
      console.error('Failed to load content:', err);
    } finally {
      setLoading(false);
    }
  };

  const checkFavorite = async () => {
    try {
      const response = await api.getFavorites(user.profiles[0].id);
      if (response.success) {
        const found = response.data.find(f => f.content_id === parseInt(id));
        setIsFavorite(!!found);
        setFavoriteId(found?.id || null);
      }
    } catch (err) {
      console.error('Failed to check favorite:', err);
    }
  };

  const handleToggleFavorite = async () => {
    if (!user?.profiles?.[0]) return;

    try {
      if (isFavorite && favoriteId) {
        await api.removeFromFavorites(favoriteId);
        setIsFavorite(false);
        setFavoriteId(null);
      } else {
        const response = await api.addToFavorites(user.profiles[0].id, parseInt(id));
        if (response.success && response.data?.id) {
          setIsFavorite(true);
          setFavoriteId(response.data.id);
        }
      }
    } catch (err) {
      console.error('Failed to toggle favorite:', err);
    }
  };

  const handlePlay = async () => {
    setShowVideo(true);
    
    if (hasAddedToHistory || !user?.profiles?.[0]) return;
    
    try {
      await api.addToWatchHistory(user.profiles[0].id, parseInt(id), 0, false);
      setHasAddedToHistory(true);
    } catch (err) {
      console.error('Failed to add to watch history:', err);
    }
  };

  if (loading) {
    return (
      <div className="loading">
        <div className="spinner"></div>
      </div>
    );
  }

  if (!content) {
    return (
      <div className="auth-page">
        <div className="auth-box">
          <div className="auth-title">Content not found</div>
          <Link to="/" className="auth-btn" style={{ textAlign: 'center', display: 'block' }}>Go back home</Link>
        </div>
      </div>
    );
  }

  return (
    <div className="movie-detail">
      {/* Nav */}
      <nav className="nav">
        <div className="nav-bg"></div>
        <button className="back-btn" onClick={() => navigate(-1)}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M19 12H5M12 5l-7 7 7 7"/></svg>
          Back
        </button>
        <div className="nav-links">
          <Link to="/" className="nav-link active">Home</Link>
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

      {/* Hero */}
      <div className="detail-hero">
        <div 
          className="detail-backdrop"
          style={{ backgroundImage: getBackdrop(content) }}
        ></div>
        <div className="detail-content">
          <div className="detail-info">
            <h1 className="detail-title">{content.title}</h1>
            <div className="detail-meta">
              {content.release_year && <span>{content.release_year}</span>}
              {content.duration_minutes && <><span className="hero-dot">•</span><span>{content.duration_minutes} min</span></>}
              {content.rating && <><span className="hero-dot">•</span><span>{content.rating}</span></>}
              {content.imdb_rating && <span className="detail-rating">★ {content.imdb_rating.toFixed(1)}</span>}
            </div>
            
            {content.genres && content.genres.length > 0 && (
              <div className="detail-genres">
                {content.genres.map((genre) => (
                  <span key={genre.id} className="detail-genre">{genre.name}</span>
                ))}
              </div>
            )}
            
            <p className="detail-desc">{content.description}</p>
            
            <div className="detail-actions">
              <button className="detail-play" onClick={handlePlay}>
                <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
                Play
              </button>
              <button 
                className={`detail-fav ${isFavorite ? 'active' : ''}`} 
                title={isFavorite ? 'Remove from favorites' : 'Add to favorites'}
                onClick={handleToggleFavorite}
              >
                <svg viewBox="0 0 24 24" fill={isFavorite ? 'var(--red)' : 'none'} stroke={isFavorite ? 'var(--red)' : 'currentColor'} strokeWidth="2"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Video Modal */}
      {showVideo && (
        <div className="video-modal">
          <div className="video-modal-header">
            <button className="video-modal-back" onClick={() => setShowVideo(false)}>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M19 12H5M12 5l-7 7 7 7"/></svg>
              Close
            </button>
            <span className="video-modal-title">{content.title}</span>
            <div style={{ width: 80 }}></div>
          </div>
          <div className="video-modal-content">
            {content.video_url ? (
              <video 
                controls 
                autoPlay
                src={api.getStreamUrl(content.id)}
              />
            ) : (
              <div className="video-not-available">
                <p>Video not available</p>
                <button className="video-modal-back" onClick={() => setShowVideo(false)}>
                  Go back
                </button>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
};
