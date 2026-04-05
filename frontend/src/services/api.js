const API_BASE = 'http://localhost:8090';

const getAuthHeaders = () => {
  const token = localStorage.getItem('token');
  return token ? { Authorization: `Bearer ${token}` } : {};
};

const handleResponse = async (response) => {
  if (!response.ok) {
    const contentType = response.headers.get('content-type');
    if (contentType && contentType.includes('application/json')) {
      const data = await response.json();
      throw new Error(data.error || 'An error occurred');
    }
    throw new Error(`HTTP error ${response.status}`);
  }
  const contentType = response.headers.get('content-type');
  if (contentType && contentType.includes('application/json')) {
    return response.json();
  }
  return response;
};

const request = async (path, options = {}) => {
  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...getAuthHeaders(),
      ...(options.headers || {}),
    },
  });
  return handleResponse(response);
};

export const register = async (email, password, fullName) => {
  return request('/api/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password, full_name: fullName }),
  });
};

export const login = async (email, password) => {
  return request('/api/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
};

export const getUser = async (id) => {
  return request(`/api/users/${id}`);
};

export const updateUser = async (id, data) => {
  return request(`/api/users/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  });
};

export const getContent = async (limit = 50) => {
  return request(`/api/content?limit=${limit}`);
};

export const getContentById = async (id) => {
  return request(`/api/content/${id}`);
};

export const createContent = async (data) => {
  return request('/api/content', {
    method: 'POST',
    body: JSON.stringify(data),
  });
};

export const updateContent = async (id, data) => {
  return request(`/api/content/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  });
};

export const deleteContent = async (id) => {
  return request(`/api/content/${id}`, { method: 'DELETE' });
};

export const incrementViewCount = async (id) => {
  return request(`/api/content/${id}/view`, { method: 'POST', body: '{}' });
};

export const getGenres = async () => {
  return request('/api/genres');
};

export const createGenre = async (data) => {
  return request('/api/genres', {
    method: 'POST',
    body: JSON.stringify(data),
  });
};

export const addToFavorites = async (profileId, contentId) => {
  return request('/api/favorites', {
    method: 'POST',
    body: JSON.stringify({ profile_id: profileId, content_id: contentId }),
  });
};

export const getFavorites = async (profileId) => {
  return request(`/api/favorites?profile_id=${profileId}`);
};

export const removeFromFavorites = async (id) => {
  return request(`/api/favorites/${id}`, { method: 'DELETE' });
};

export const addToWatchHistory = async (profileId, contentId, progress = 0, completed = false) => {
  return request('/api/watch-history', {
    method: 'POST',
    body: JSON.stringify({
      profile_id: profileId,
      content_id: contentId,
      progress_seconds: progress,
      completed,
    }),
  });
};

export const getWatchHistory = async (profileId) => {
  return request(`/api/watch-history?profile_id=${profileId}`);
};

export const clearWatchHistory = async (profileId) => {
  return request(`/api/watch-history?profile_id=${profileId}`, { method: 'DELETE' });
};

export const searchContent = async (query) => {
  return request(`/api/search?q=${encodeURIComponent(query)}`);
};

export const getStats = async () => {
  return request('/api/stats');
};

export const getStreamUrl = (id) => `${API_BASE}/stream/${id}`;

export const getThumbnailUrl = (path) => path ? `${API_BASE}/thumbnail/${path}` : '';

export const getClusterInfo = async () => request('/cluster/info');

export const getReplicationStatus = async () => request('/replication/status');

export { API_BASE };
