// src/services/api.js
import axios from 'axios'

const api = axios.create({
  baseURL: __API_URL__,
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json'
  }
});

// Interceptor per iniettare il Bearer Token
api.interceptors.request.use(config => {
  const token = localStorage.getItem('bearer_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export default api