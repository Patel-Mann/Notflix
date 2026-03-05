const API_BASE = 'http://localhost:8080/api';
const API_HOST = 'http://localhost:8080';

export const getStreamUrl = (id) => `${API_HOST}/stream/${id}`;
export const getThumbnailUrl = (path) => path ? `${API_HOST}/thumbnail${path}` : '';

const getAuthHeaders = () => {
  const token = localStorage.getItem('token');
  return token ? { Authorization: `Bearer ${token}` } : {};
};

const handleResponse = async (response) => {
  const data = await response.json();
  if (!response.ok) {
    throw new Error(data.error || 'An error occurred');
  }
  return data;
};

// Auth
export const register = async (email, password, fullName) => {
  const response = await fetch(`${API_BASE}/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password, full_name: fullName }),
  });
  return handleResponse(response);
};

export const login = async (email, password) => {
  const response = await fetch(`${API_BASE}/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  });
  return handleResponse(response);
};

export const getUser = async (id) => {
  const response = await fetch(`${API_BASE}/users/${id}`, {
    headers: { ...getAuthHeaders() },
  });
  return handleResponse(response);
};

export const updateUser = async (id, data) => {
  const response = await fetch(`${API_BASE}/users/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(data),
  });
  return handleResponse(response);
};

// Content
export const getContent = async (filter = '', limit = 50) => {
  const params = new URLSearchParams();
  if (filter) params.append('filter', filter);
  params.append('limit', limit);
  
  const response = await fetch(`${API_BASE}/content?${params}`);
  return handleResponse(response);
};

export const getContentById = async (id) => {
  const response = await fetch(`${API_BASE}/content/${id}`);
  return handleResponse(response);
};

export const createContent = async (data) => {
  const response = await fetch(`${API_BASE}/content`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(data),
  });
  return handleResponse(response);
};

export const updateContent = async (id, data) => {
  const response = await fetch(`${API_BASE}/content/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(data),
  });
  return handleResponse(response);
};

export const deleteContent = async (id) => {
  const response = await fetch(`${API_BASE}/content/${id}`, {
    method: 'DELETE',
    headers: { ...getAuthHeaders() },
  });
  return handleResponse(response);
};

export const incrementViewCount = async (id) => {
  const response = await fetch(`${API_BASE}/content/${id}/view`, {
    method: 'POST',
    headers: { ...getAuthHeaders() },
  });
  return handleResponse(response);
};

// Genres
export const getGenres = async () => {
  const response = await fetch(`${API_BASE}/genres`);
  return handleResponse(response);
};

export const getContentByGenre = async (genreId, limit = 20) => {
  const response = await fetch(`${API_BASE}/content?genre_id=${genreId}&limit=${limit}`);
  return handleResponse(response);
};

export const createGenre = async (data) => {
  const response = await fetch(`${API_BASE}/genres`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(data),
  });
  return handleResponse(response);
};

// Seasons
export const getSeasons = async (contentId) => {
  const response = await fetch(`${API_BASE}/content/${contentId}/seasons`);
  return handleResponse(response);
};

export const createSeason = async (contentId, data) => {
  const response = await fetch(`${API_BASE}/content/${contentId}/seasons`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(data),
  });
  return handleResponse(response);
};

// Episodes
export const getEpisodes = async (seasonId) => {
  const response = await fetch(`${API_BASE}/seasons/${seasonId}/episodes`);
  return handleResponse(response);
};

export const createEpisode = async (seasonId, data) => {
  const response = await fetch(`${API_BASE}/seasons/${seasonId}/episodes`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify(data),
  });
  return handleResponse(response);
};

// Favorites
export const addToFavorites = async (profileId, contentId) => {
  const response = await fetch(`${API_BASE}/favorites`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({ profile_id: profileId, content_id: contentId }),
  });
  return handleResponse(response);
};

export const getFavorites = async (profileId) => {
  const response = await fetch(`${API_BASE}/favorites?profile_id=${profileId}`);
  return handleResponse(response);
};

export const removeFromFavorites = async (id) => {
  const response = await fetch(`${API_BASE}/favorites/${id}`, {
    method: 'DELETE',
    headers: { ...getAuthHeaders() },
  });
  return handleResponse(response);
};

// Watch History
export const addToWatchHistory = async (profileId, contentId, episodeId = null, progress = 0, completed = false) => {
  const response = await fetch(`${API_BASE}/watch-history`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
    body: JSON.stringify({
      profile_id: profileId,
      content_id: contentId,
      episode_id: episodeId,
      progress_seconds: progress,
      completed,
    }),
  });
  return handleResponse(response);
};

export const getWatchHistory = async (profileId) => {
  const response = await fetch(`${API_BASE}/watch-history?profile_id=${profileId}`);
  return handleResponse(response);
};

export const clearWatchHistory = async (profileId) => {
  const response = await fetch(`${API_BASE}/watch-history?profile_id=${profileId}`, {
    method: 'DELETE',
    headers: { ...getAuthHeaders() },
  });
  return handleResponse(response);
};

// Search
export const searchContent = async (query) => {
  const response = await fetch(`${API_BASE}/search?q=${encodeURIComponent(query)}`);
  return handleResponse(response);
};

// Stats
export const getStats = async () => {
  const response = await fetch(`${API_BASE}/stats`);
  return handleResponse(response);
};
