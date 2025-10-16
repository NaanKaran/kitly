export interface URL {
  id: string;
  original_url: string;
  short_code: string;
  short_url: string;
  custom_alias?: string;
  clicks: number;
  created_at: string;
  expires_at?: string;
}

export interface CreateURLRequest {
  original_url: string;
  custom_alias?: string;
  expires_in?: number;
}

export interface URLStats {
  short_code: string;
  original_url: string;
  clicks: number;
  created_at: string;
}

export type SubscriptionPlan = 'free' | 'starter' | 'professional' | 'enterprise';
export type UserRole = 'user' | 'admin';

export interface User {
  id: string;
  email: string;
  name: string;
  role: UserRole;
  subscription_plan: SubscriptionPlan;
  url_limit: number;
  clicks_limit: number;
  custom_domain: boolean;
  analytics_access: boolean;
  api_access: boolean;
  is_active: boolean;
}

export interface AuthResponse {
  user: User;
  token: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  name: string;
  email: string;
  password: string;
}

export interface ClickTrendData {
  date: string;
  clicks: number;
}

export interface LocationStats {
  country: string;
  engagements: number;
  percentage: number;
}

export interface CityStats {
  city: string;
  engagements: number;
}

export interface DeviceStats {
  device: string;
  engagements: number;
}

export interface ReferrerStats {
  referrer: string;
  engagements: number;
}

export interface AnalyticsSummary {
  total_engagements: number;
  location_stats: LocationStats[];
  city_stats?: CityStats[];
  device_stats: DeviceStats[];
  referrer_stats?: ReferrerStats[];
}

export interface UserListResponse {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  subscription_plan: SubscriptionPlan;
  is_active: boolean;
  url_count: number;
  total_clicks: number;
  created_at: string;
}

export interface UpdateUserRequest {
  name?: string;
  email?: string;
  subscription_plan?: SubscriptionPlan;
  is_active?: boolean;
}

export interface PlanFeatures {
  url_limit: number;
  clicks_limit: number;
  custom_domain: boolean;
  analytics_access: boolean;
  api_access: boolean;
}

export interface AdminStats {
  total_users: number;
  active_users: number;
  plan_stats: {
    [key: string]: number;
  };
  total_urls: number;
}
