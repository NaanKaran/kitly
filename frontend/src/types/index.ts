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

export interface User {
  id: string;
  email: string;
  name: string;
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
