import client from "./client";

export const authApi = {
  register: (payload) => client.post("/auth/register", payload),
  // payload: { name, email, password, phone?, address? } -> { token, user }

  login: (payload) => client.post("/auth/login", payload),
  // payload: { email, password } -> { token, user }

  forgotPassword: (payload) => client.post("/auth/forgot-password", payload),
  // payload: { email } -> success message

  verifyOTP: (payload) => client.post("/auth/verify-otp", payload),
  // payload: { email, otp } -> success message

  resetPassword: (payload) => client.post("/auth/reset-password", payload),
  // payload: { email, otp, new_password } -> success message

  me: () => client.get("/auth/me"),
  // -> user

  updateProfile: (payload) => client.put("/auth/me", payload),
  // payload: { name?, phone?, address? } -> user
};
