import axios from "axios";
import type {
  URL,
  CreateURLRequest,
  URLStats,
  AuthResponse,
  LoginRequest,
  RegisterRequest,
  ClickTrendData,
  AnalyticsSummary,
  LocationStats,
  DeviceStats,
  ReferrerStats,
  UserListResponse,
  UpdateUserRequest,
  PlanFeatures,
  AdminStats,
  SubscriptionPlan,
} from "../types";

const API_BASE_URL = import.meta.env.VITE_API_URL;

console.log("API Base URL:", API_BASE_URL);

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    "Content-Type": "application/json",
  },
});

// Request interceptor for adding auth token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem("token");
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
      localStorage.removeItem("token");
      localStorage.removeItem("user");
      window.location.href = "/login";
    }
    return Promise.reject(error);
  }
);

export const authService = {
  // Register a new user
  register: async (data: RegisterRequest): Promise<AuthResponse> => {
    const response = await api.post<AuthResponse>("/api/auth/register", data);
    return response.data;
  },

  // Login user
  login: async (data: LoginRequest): Promise<AuthResponse> => {
    const response = await api.post<AuthResponse>("/api/auth/login", data);
    return response.data;
  },

  // Get user profile
  getProfile: async (): Promise<AuthResponse["user"]> => {
    const response = await api.get<AuthResponse["user"]>("/api/auth/profile");
    return response.data;
  },
};

export const urlService = {
  // Create a new short URL
  createURL: async (data: CreateURLRequest): Promise<URL> => {
    const response = await api.post<URL>("/api/urls", data);
    return response.data;
  },

  // Get all URLs
  getAllURLs: async (): Promise<URL[]> => {
    const response = await api.get<URL[]>("/api/urls");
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

export const analyticsService = {
  // Get click trends
  getClickTrends: async (days: number = 7): Promise<ClickTrendData[]> => {
    const response = await api.get<ClickTrendData[]>(
      `/api/analytics/trends?days=${days}`
    );
    return response.data;
  },

  // Get analytics summary
  getAnalyticsSummary: async (
    shortCode?: string
  ): Promise<AnalyticsSummary> => {
    const url = shortCode
      ? `/api/analytics/summary?shortCode=${shortCode}`
      : "/api/analytics/summary";
    const response = await api.get<AnalyticsSummary>(url);
    return response.data;
  },

  // Get location statistics
  getLocationStats: async (shortCode?: string): Promise<LocationStats[]> => {
    const url = shortCode
      ? `/api/analytics/locations?shortCode=${shortCode}`
      : "/api/analytics/locations";
    const response = await api.get<LocationStats[]>(url);
    return response.data;
  },

  // Get device statistics
  getDeviceStats: async (shortCode?: string): Promise<DeviceStats[]> => {
    const url = shortCode
      ? `/api/analytics/devices?shortCode=${shortCode}`
      : "/api/analytics/devices";
    const response = await api.get<DeviceStats[]>(url);
    return response.data;
  },

  // Get referrer statistics
  getReferrerStats: async (shortCode?: string): Promise<ReferrerStats[]> => {
    const url = shortCode
      ? `/api/analytics/referrers?shortCode=${shortCode}`
      : "/api/analytics/referrers";
    const response = await api.get<ReferrerStats[]>(url);
    return response.data;
  },
};

export const adminService = {
  // Get all users
  getAllUsers: async (): Promise<UserListResponse[]> => {
    const response = await api.get<UserListResponse[]>("/api/admin/users");
    return response.data;
  },

  // Get user by ID
  getUserById: async (userId: string): Promise<UserListResponse> => {
    const response = await api.get<UserListResponse>(
      `/api/admin/users/${userId}`
    );
    return response.data;
  },

  // Update user
  updateUser: async (
    userId: string,
    updates: UpdateUserRequest
  ): Promise<void> => {
    await api.put(`/api/admin/users/${userId}`, updates);
  },

  // Delete user
  deleteUser: async (userId: string): Promise<void> => {
    await api.delete(`/api/admin/users/${userId}`);
  },

  // Update user plan
  updateUserPlan: async (
    userId: string,
    plan: SubscriptionPlan
  ): Promise<void> => {
    await api.put(`/api/admin/users/${userId}/plan`, { plan });
  },

  // Get admin statistics
  getStats: async (): Promise<AdminStats> => {
    const response = await api.get<AdminStats>("/api/admin/stats");
    return response.data;
  },

  // Get plan features
  getPlanFeatures: async (): Promise<{ [key: string]: PlanFeatures }> => {
    const response = await api.get<{ [key: string]: PlanFeatures }>(
      "/api/admin/plans"
    );
    return response.data;
  },
};

export default api;
