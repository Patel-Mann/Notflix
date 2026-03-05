import { useState, useEffect, useMemo } from 'react';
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

export const Home = () => {
  const [content, setContent] = useState([]);
  const [filter, setFilter] = useState('');
  const [loading, setLoading] = useState(true);
  const { logout } = useAuth();
  const navigate = useNavigate();
  const [searchQuery, setSearchQuery] = useState('');
  const [heroIndex, setHeroIndex] = useState(0);

  useEffect(() => {
    loadContent();
  }, [filter]);

  useEffect(() => {
    const timer = setInterval(() => {
      if (content.length > 0) {
        setHeroIndex((prev) => (prev + 1) % Math.min(6, content.length));
      }
    }, 7000);
    return () => clearInterval(timer);
  }, [content]);

  const loadContent = async () => {
    setLoading(true);
    try {
      const response = await api.getContent(filter);
      if (response.success) {
        setContent(response.data);
      }
    } catch (err) {
      console.error('Failed to load content:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = () => {
    if (confirm('Are you sure you want to logout?')) {
      logout();
      navigate('/login');
    }
  };

  const handleSearch = (e) => {
    if (e.key === 'Enter' && searchQuery.trim()) {
      navigate(`/search?q=${encodeURIComponent(searchQuery)}`);
    }
  };

  const genres = useMemo(() => {
    const genreMap = {};
    content.forEach((item) => {
      if (item.genres) {
        item.genres.forEach((g) => {
          if (!genreMap[g.id]) {
            genreMap[g.id] = { id: g.id, name: g.name, items: [] };
          }
          genreMap[g.id].items.push(item);
        });
      }
    });
    return Object.values(genreMap).slice(0, 6);
  }, [content]);

  const heroItem = content[heroIndex];
  const regular = content.slice(1);

  return (
    <div>
      {/* Nav */}
      <nav className="nav">
        <div className="nav-bg"></div>
        <div className="nav-links">
          <Link to="/" className={`nav-link ${filter === '' ? 'active' : ''}`} onClick={(e) => { e.preventDefault(); setFilter(''); }}>Home</Link>
          <a href="#" className={`nav-link ${filter === 'movie' ? 'active' : ''}`} onClick={(e) => { e.preventDefault(); setFilter('movie'); }}>Movies</a>
          <a href="#" className={`nav-link ${filter === 'series' ? 'active' : ''}`} onClick={(e) => { e.preventDefault(); setFilter('series'); }}>TV Shows</a>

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
        {/* Hero */}
        {heroItem && (
          <section className="hero">
            <div 
              className="hero-backdrop"
              style={{ backgroundImage: getBackdrop(heroItem, heroIndex) }}
            ></div>
            <div className="hero-content">
              <div className="hero-chips">
                <span className="chip">{heroItem.type === 'movie' ? 'Movie' : 'TV Show'}</span>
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
                <button className="btn-wish" title="Add to wishlist">
                  <svg viewBox="0 0 24 24"><path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/></svg>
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

        {/* Genre Sections */}
        {!loading && genres.length > 0 && (
          <>
            {genres.map((genre) => (
              <section key={genre.id} className="section">
                <div className="sec-head">
                  <h2 className="sec-title">{genre.name}</h2>
                </div>
                <div className="card-row">
                  {genre.items.slice(0, 8).map((item) => (
                    <div 
                      key={item.id} 
                      className="card"
                      onClick={() => navigate(`/content/${item.id}`)}
                    >
                      <div className="card-img">
                        {item.thumbnail_url ? (
                          <img src={api.getThumbnailUrl(item.thumbnail_url)} alt={item.title} />
                        ) : (
                          <div style={{ width: '100%', height: '100%', background: getBackdrop(item, item.id) }}></div>
                        )}
                      </div>
                      <div className="card-play-pill">
                        <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
                      </div>
                    </div>
                  ))}
                </div>
              </section>
            ))}
          </>
        )}

        {/* Content Sections - Fallback if no genres */}
        {!loading && content.length > 0 && genres.length === 0 && (
          <section className="section">
            <div className="sec-head">
              <h2 className="sec-title">
                {filter === 'movie' ? 'Movies' : filter === 'series' ? 'TV Shows' : 'Trending Now'}
              </h2>
              <span className="sec-more" onClick={() => setFilter('')}>See all</span>
            </div>
            <div className="card-row">
              {content.map((item) => (
                <div 
                  key={item.id} 
                  className="card"
                  onClick={() => navigate(`/content/${item.id}`)}
                >
                  <div className="card-img">
                    {item.thumbnail_url ? (
                      <img src={api.getThumbnailUrl(item.thumbnail_url)} alt={item.title} />
                    ) : (
                      <div style={{ width: '100%', height: '100%', background: getBackdrop(item, item.id) }}></div>
                    )}
                  </div>
                  <div className="card-play-pill">
                    <svg viewBox="0 0 24 24"><path d="M8 5v14l11-7z"/></svg>
                  </div>
                </div>
              ))}
            </div>
          </section>
        )}

        {loading && (
          <section className="section">
            <div className="sec-head">
              <h2 className="sec-title">Loading...</h2>
            </div>
            <div className="card-row">
              {[...Array(6)].map((_, i) => (
                <div key={i} className="card">
                  <div className="card-img" style={{ background: '#45475a' }}></div>
                </div>
              ))}
            </div>
          </section>
        )}
      </main>
    </div>
  );
};
