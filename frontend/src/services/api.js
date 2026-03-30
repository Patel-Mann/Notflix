const BACKEND_NODES = [
  'http://localhost:8080',
  'http://localhost:8081',
  'http://localhost:8082',
  'http://localhost:8083',
];

const API_PATHS = {
  api: '/api',
  stream: '/stream',
  thumbnail: '/thumbnail',
};

let cachedLeader = null;
let leaderCacheTime = 0;
const LEADER_CACHE_TTL = 5000;

const findLeader = async () => {
  const now = Date.now();
  if (cachedLeader && (now - leaderCacheTime) < LEADER_CACHE_TTL) {
    return cachedLeader;
  }

  for (const baseUrl of BACKEND_NODES) {
    try {
      const response = await fetch(`${baseUrl}/cluster/info`, {
        method: 'GET',
        headers: { 'Content-Type': 'application/json' },
      });
      
      if (response.ok) {
        const data = await response.json();
        if (data.is_leader && data.leader_addr) {
          const leaderUrl = `http://${data.leader_addr}`;
          cachedLeader = leaderUrl;
          leaderCacheTime = now;
          setAvailableNode(leaderUrl);
          return leaderUrl;
        }
      }
    } catch (e) {
      continue;
    }
  }
  return null;
};

const invalidateLeaderCache = () => {
  cachedLeader = null;
  leaderCacheTime = 0;
};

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

const isNetworkError = (error) => {
  return error.name === 'TypeError' && 
         (error.message.includes('Failed to fetch') || 
          error.message.includes('NetworkError') ||
          error.message.includes('Network request failed'));
};

const fetchWithFailover = async (path, options = {}, depth = 0) => {
  if (depth > 5) {
    throw new Error('Too many redirects');
  }

  const errors = [];

  for (const baseUrl of BACKEND_NODES) {
    const url = `${baseUrl}${path}`;
    try {
      const response = await fetch(url, {
        ...options,
        headers: {
          ...(options.headers || {}),
        },
        redirect: 'manual',
      });

      if (response.status === 307 || response.status === 302) {
        const redirectUrl = response.headers.get('Location');
        if (redirectUrl) {
          const urlObj = new URL(redirectUrl);
          const newNode = `${urlObj.protocol}//${urlObj.host}`;
          setAvailableNode(newNode);
          const newPath = urlObj.pathname + urlObj.search;
          return fetchWithFailover(newPath, options, depth + 1);
        }
      }

      if (response.ok) {
        setAvailableNode(baseUrl);
      }
      return response;
    } catch (error) {
      if (isNetworkError(error)) {
        errors.push(`${baseUrl}: ${error.message}`);
        continue;
      }
      throw error;
    }
  }

  const errorMsg = `All nodes failed. Errors: ${errors.join('; ')}`;
  const error = new Error(errorMsg);
  error.name = 'AllNodesFailedError';
  throw error;
};

const getAvailableNode = () => {
  const savedNode = sessionStorage.getItem('availableNode');
  if (savedNode) {
    return savedNode;
  }
  return BACKEND_NODES[0];
};

const setAvailableNode = (nodeUrl) => {
  sessionStorage.setItem('availableNode', nodeUrl);
};

export const getStreamUrl = (id) => {
  const node = getAvailableNode();
  return `${node}${API_PATHS.stream}/${id}`;
};

export const getThumbnailUrl = (path) => {
  if (!path) return '';
  const node = getAvailableNode();
  return `${node}${API_PATHS.thumbnail}/${path}`;
};

const fetchJsonWithFailover = async (path, options = {}) => {
  const response = await fetchWithFailover(path, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers || {}),
    },
  });
  return handleResponse(response);
};

const getWithFailover = async (path) => {
  const response = await fetchWithFailover(path);
  return handleResponse(response);
};

const writeToLeader = async (path, body, method = 'POST') => {
  invalidateLeaderCache();
  const leader = await findLeader();
  
  if (leader) {
    try {
      const response = await fetch(`${leader}${path}`, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      });
      if (response.ok) {
        return response;
      }
    } catch (e) {
      invalidateLeaderCache();
    }
  }
  
  const response = await fetchWithFailover(path, {
    method,
    body: JSON.stringify(body),
  });
  return handleResponse(response);
};

const postWithFailover = async (path, body) => {
  const response = await writeToLeader(path, body, 'POST');
  return handleResponse(response);
};

const putWithFailover = async (path, body) => {
  const response = await writeToLeader(path, body, 'PUT');
  return handleResponse(response);
};

const deleteWithFailover = async (path) => {
  invalidateLeaderCache();
  const leader = await findLeader();
  
  if (leader) {
    try {
      const response = await fetch(`${leader}${path}`, {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
      });
      if (response.ok) {
        return response;
      }
    } catch (e) {
      invalidateLeaderCache();
    }
  }
  
  const response = await fetchWithFailover(path, { method: 'DELETE' });
  return handleResponse(response);
};

export const register = async (email, password, fullName) => {
  return postWithFailover(`${API_PATHS.api}/auth/register`, {
    email,
    password,
    full_name: fullName,
  });
};

export const login = async (email, password) => {
  return postWithFailover(`${API_PATHS.api}/auth/login`, {
    email,
    password,
  });
};

export const getUser = async (id) => {
  return getWithFailover(`${API_PATHS.api}/users/${id}`);
};

export const updateUser = async (id, data) => {
  return putWithFailover(`${API_PATHS.api}/users/${id}`, data);
};

export const getContent = async (limit = 50) => {
  return getWithFailover(`${API_PATHS.api}/content?limit=${limit}`);
};

export const getContentById = async (id) => {
  return getWithFailover(`${API_PATHS.api}/content/${id}`);
};

export const createContent = async (data) => {
  return postWithFailover(`${API_PATHS.api}/content`, data);
};

export const updateContent = async (id, data) => {
  return putWithFailover(`${API_PATHS.api}/content/${id}`, data);
};

export const deleteContent = async (id) => {
  return deleteWithFailover(`${API_PATHS.api}/content/${id}`);
};

export const incrementViewCount = async (id) => {
  return postWithFailover(`${API_PATHS.api}/content/${id}/view`, {});
};

export const getGenres = async () => {
  return getWithFailover(`${API_PATHS.api}/genres`);
};

export const createGenre = async (data) => {
  return postWithFailover(`${API_PATHS.api}/genres`, data);
};

export const addToFavorites = async (profileId, contentId) => {
  return postWithFailover(`${API_PATHS.api}/favorites`, {
    profile_id: profileId,
    content_id: contentId,
  });
};

export const getFavorites = async (profileId) => {
  return getWithFailover(`${API_PATHS.api}/favorites?profile_id=${profileId}`);
};

export const removeFromFavorites = async (id) => {
  return deleteWithFailover(`${API_PATHS.api}/favorites/${id}`);
};

export const addToWatchHistory = async (profileId, contentId, progress = 0, completed = false) => {
  return postWithFailover(`${API_PATHS.api}/watch-history`, {
    profile_id: profileId,
    content_id: contentId,
    progress_seconds: progress,
    completed,
  });
};

export const getWatchHistory = async (profileId) => {
  return getWithFailover(`${API_PATHS.api}/watch-history?profile_id=${profileId}`);
};

export const clearWatchHistory = async (profileId) => {
  return deleteWithFailover(`${API_PATHS.api}/watch-history?profile_id=${profileId}`);
};

export const searchContent = async (query) => {
  return getWithFailover(`${API_PATHS.api}/search?q=${encodeURIComponent(query)}`);
};

export const getStats = async () => {
  return getWithFailover(`${API_PATHS.api}/stats`);
};

export const getClusterInfo = async () => {
  return getWithFailover('/cluster/info');
};

export const getReplicationStatus = async () => {
  return getWithFailover('/replication/status');
};

export { BACKEND_NODES, fetchWithFailover, getAvailableNode, setAvailableNode, findLeader, invalidateLeaderCache };
