// src/services/api.js
import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:3000', // Punta al tuo server Go
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json'
  }
});

// Interceptor per iniettare il Bearer Token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('bearer_token');
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response && error.response.status === 401) {
      console.warn("Token non valido. Pulizia in corso...");
      localStorage.removeItem('bearer_token');
      localStorage.removeItem('username');
    }
    return Promise.reject(error);
  }
);

export default api;