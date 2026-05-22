import axios from "axios";

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api",
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
  },
});

// Do NOT perform a global redirect here. The auth-provider is the single source of
// truth for session state — it checks /auth/me on every navigation and redirects to
// /login when needed. A global 401 interceptor that calls window.location.href causes
// jarring hard-reloads and false logouts when unrelated endpoints return 401/403.
api.interceptors.response.use(
  (response) => response,
  (error) => Promise.reject(error)
);

export default api;

export interface ApiResponse<T = unknown> {
  success: boolean;
  message: string;
  data?: T;
  errors?: Record<string, string>;
}
