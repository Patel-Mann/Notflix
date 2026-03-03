import { useState, useEffect } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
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

export const Search = () => {
  const [searchParams] = useSearchParams();
  const [query, setQuery] = useState(searchParams.get('q') || '');
  const [results, setResults] = useState([]);
  const [loading, setLoading] = useState(false);
  const [content, setContent] = useState([]);
  const { logout } = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    const q = searchParams.get('q');
    if (q) {
      setQuery(q);
      searchContent(q);
    }
    loadCategories();
  }, [searchParams]);

  const loadCategories = async () => {
    try {
      const response = await api.getContent('');
      if (response.success) {
        setContent(response.data);
      }
    } catch (err) {
      console.error('Failed to load content:', err);
    }
  };

  useEffect(() => {
    const delayDebounce = setTimeout(() => {
      if (query.length >= 2) {
        navigate(`/search?q=${encodeURIComponent(query)}`, { replace: true });
        searchContent(query);
      } else {
        setResults([]);
      }
    }, 300);

    return () => clearTimeout(delayDebounce);
  }, [query]);

  const searchContent = async (q) => {
    setLoading(true);
    try {
      const response = await api.searchContent(q);
      if (response.success) {
        setResults(response.data);
      }
    } catch (err) {
      console.error('Search failed:', err);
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
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              autoFocus
            />
          </div>
          <div className="nav-avatar" onClick={handleLogout}>
            <svg viewBox="0 0 24 24"><path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z"/></svg>
          </div>
        </div>
      </nav>

      <main style={{ paddingTop: '72px' }}>
        {loading && (
          <section className="section">
            <div className="sec-head">
              <h2 className="sec-title">Searching...</h2>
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

        {!loading && query.length >= 2 && results.length > 0 && (
          <section className="section">
            <div className="sec-head">
              <h2 className="sec-title">Results for "{query}"</h2>
            </div>
            <div className="card-row">
              {results.map((item) => (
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

        {!loading && query.length >= 2 && results.length === 0 && (
          <section className="section">
            <div className="sec-head">
              <h2 className="sec-title">No results for "{query}"</h2>
            </div>
            <div style={{ padding: '0 40px' }}>
              <p style={{ color: 'var(--text-dim)' }}>Try searching with different keywords</p>
            </div>
          </section>
        )}

        {!loading && query.length < 2 && content.length > 0 && (
          <section className="section">
            <div className="sec-head">
              <h2 className="sec-title">Browse All</h2>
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
      </main>
    </div>
  );
};
