import axios from 'axios';
import type { URL, CreateURLRequest, URLStats, AuthResponse, LoginRequest, RegisterRequest } from '../types';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor for adding auth token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor for handling errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export const authService = {
  // Register a new user
  register: async (data: RegisterRequest): Promise<AuthResponse> => {
    const response = await api.post<AuthResponse>('/api/auth/register', data);
    return response.data;
  },

  // Login user
  login: async (data: LoginRequest): Promise<AuthResponse> => {
    const response = await api.post<AuthResponse>('/api/auth/login', data);
    return response.data;
  },

  // Get user profile
  getProfile: async (): Promise<AuthResponse['user']> => {
    const response = await api.get<AuthResponse['user']>('/api/auth/profile');
    return response.data;
  },
};

export const urlService = {
  // Create a new short URL
  createURL: async (data: CreateURLRequest): Promise<URL> => {
    const response = await api.post<URL>('/api/urls', data);
    return response.data;
  },

  // Get all URLs
  getAllURLs: async (): Promise<URL[]> => {
    const response = await api.get<URL[]>('/api/urls');
    return response.data;
  },

  // Get URL statistics
  getURLStats: async (shortCode: string): Promise<URLStats> => {
    const response = await api.get<URLStats>(`/api/urls/${shortCode}/stats`);
    return response.data;
  },

  // Delete URL
  deleteURL: async (shortCode: string): Promise<void> => {
    await api.delete(`/api/urls/${shortCode}`);
  },
};

export default api;
