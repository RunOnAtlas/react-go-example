export const BASE_BACKEND_URL = import.meta.env.VITE_BACKEND_URL;
export const BACKEND_API_URL = BASE_BACKEND_URL + "/api";

if (!BASE_BACKEND_URL) {
  throw new Error("VITE_BACKEND_URL is not set");
}
