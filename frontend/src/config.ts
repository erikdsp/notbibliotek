export const API_BASE_URL: string =
  import.meta.env.VITE_API_BASE_URL ??
  (import.meta.env.DEV
    ? "http://localhost:8080/api/v1/"
    : `${window.location.origin}/api/v1/`);