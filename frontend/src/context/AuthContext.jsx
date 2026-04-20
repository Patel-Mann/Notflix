import { createContext, useContext, useState, useEffect } from 'react';
import * as api from '../services/api';

const AuthContext = createContext(null);

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const token = localStorage.getItem('token');
    const userId = localStorage.getItem('userId');
    
    if (token && userId) {
      api.getUser(userId)
        .then((response) => {
          if (response.success && response.data) {
            setUser(response.data);
          } else {
            localStorage.removeItem('token');
            localStorage.removeItem('userId');
          }
        })
        .catch(() => {
          localStorage.removeItem('token');
          localStorage.removeItem('userId');
        })
        .finally(() => setLoading(false));
    } else {
      setLoading(false);
    }
  }, []);

  const login = async (email, password) => {
    setError(null);
    try {
      const response = await api.login(email, password);
      if (response.success) {
        localStorage.setItem('token', response.data.token);
        localStorage.setItem('userId', response.data.user.id);
        const userResponse = await api.getUser(response.data.user.id);
        if (userResponse.success && userResponse.data) {
          setUser(userResponse.data);
          return { ...response.data, user: userResponse.data };
        }
        setUser(response.data.user);
        return response.data;
      }
    } catch (err) {
      setError(err.message);
      throw err;
    }
  };

  const register = async (email, password, fullName) => {
    setError(null);
    try {
      const response = await api.register(email, password, fullName);
      if (response.success) {
        localStorage.setItem('token', response.data.token);
        localStorage.setItem('userId', response.data.id);
        const userResponse = await api.getUser(response.data.id);
        if (userResponse.success && userResponse.data) {
          setUser(userResponse.data);
          return userResponse.data;
        }
        setUser(response.data);
        return response.data;
      }
    } catch (err) {
      setError(err.message);
      throw err;
    }
  };

  const logout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('userId');
    setUser(null);
  };

  const updateProfile = async (data) => {
    const response = await api.updateUser(user.id, data);
    if (response.success) {
      setUser({ ...user, ...data });
    }
    return response;
  };

  return (
    <AuthContext.Provider value={{ user, loading, error, login, register, logout, updateProfile }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
