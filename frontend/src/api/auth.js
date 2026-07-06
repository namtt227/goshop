import client from "./client";

export const authApi = {
  register: (payload) => client.post("/auth/register", payload),
  // payload: { name, email, password, phone?, address? } -> { token, user }

  login: (payload) => client.post("/auth/login", payload),
  // payload: { email, password } -> { token, user }

  me: () => client.get("/auth/me"),
  // -> user

  updateProfile: (payload) => client.put("/auth/me", payload),
  // payload: { name?, phone?, address? } -> user
};
