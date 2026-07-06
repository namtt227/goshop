import axios from "axios";

// Địa chỉ backend Go. Đổi qua biến môi trường khi deploy.
export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8082/api/v1";

const client = axios.create({
  baseURL: API_BASE_URL,
  headers: { "Content-Type": "application/json" },
});

// Gắn Bearer token vào mọi request nếu đã đăng nhập
client.interceptors.request.use((config) => {
  const token = localStorage.getItem("goshop_token");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
}); 

// Backend luôn trả { success, message, data, error }.
// Interceptor này bóc "data" ra cho gọn, và ném lỗi có message rõ ràng.
client.interceptors.response.use(
  (response) => response.data?.data,
  (error) => {
    const status = error.response?.status;
    const backendError =
      error.response?.data?.error ||
      error.response?.data?.message ||
      "Đã có lỗi xảy ra, vui lòng thử lại.";

    if (status === 401) {
      localStorage.removeItem("goshop_token");
      localStorage.removeItem("goshop_user");
      // Không force redirect cứng ở đây để tránh vòng lặp — AuthContext sẽ
      // phát hiện mất token ở lần load tiếp theo. Các trang cần bảo vệ dùng
      // <ProtectedRoute> để tự điều hướng về /login.
    }

    return Promise.reject({ status, message: backendError });
  }
);

export default client;
