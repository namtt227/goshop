import { createContext, useContext, useEffect, useReducer, useCallback } from "react";
import { authApi } from "../api/auth";

const AuthContext = createContext(null);

const initialState = {
  user: null,
  token: localStorage.getItem("goshop_token"),
  status: "idle", // idle | loading | ready | error
  error: null,
};

function reducer(state, action) {
  switch (action.type) {
    case "AUTH_START":
      return { ...state, status: "loading", error: null };
    case "AUTH_SUCCESS":
      return {
        ...state,
        status: "ready",
        user: action.user,
        token: action.token ?? state.token,
        error: null,
      };
    case "AUTH_ERROR":
      return { ...state, status: "error", error: action.error, user: null, token: null };
    case "LOGOUT":
      return { ...state, status: "ready", user: null, token: null };
    case "HYDRATE_DONE":
      return { ...state, status: "ready" };
    default:
      return state;
  }
}

export function AuthProvider({ children }) {
  const [state, dispatch] = useReducer(reducer, initialState);

  // Khi app khởi động: nếu có token cũ trong localStorage, thử lấy lại
  // thông tin user để giữ đăng nhập qua các lần reload.
  useEffect(() => {
    const token = localStorage.getItem("goshop_token");
    if (!token) {
      dispatch({ type: "HYDRATE_DONE" });
      return;
    }
    authApi
      .me()
      .then((user) => dispatch({ type: "AUTH_SUCCESS", user }))
      .catch(() => {
        localStorage.removeItem("goshop_token");
        localStorage.removeItem("goshop_user");
        dispatch({ type: "LOGOUT" });
      });
  }, []);

  const login = useCallback(async (email, password) => {
    dispatch({ type: "AUTH_START" });
    try {
      const { token, user } = await authApi.login({ email, password });
      localStorage.setItem("goshop_token", token);
      dispatch({ type: "AUTH_SUCCESS", user, token });
      return user;
    } catch (err) {
      dispatch({ type: "AUTH_ERROR", error: err.message });
      throw err;
    }
  }, []);

  const register = useCallback(async (payload) => {
    dispatch({ type: "AUTH_START" });
    try {
      const { token, user } = await authApi.register(payload);
      localStorage.setItem("goshop_token", token);
      dispatch({ type: "AUTH_SUCCESS", user, token });
      return user;
    } catch (err) {
      dispatch({ type: "AUTH_ERROR", error: err.message });
      throw err;
    }
  }, []);

  const updateProfile = useCallback(async (payload) => {
    const user = await authApi.updateProfile(payload);
    dispatch({ type: "AUTH_SUCCESS", user });
    return user;
  }, []);

  const logout = useCallback(() => {
    localStorage.removeItem("goshop_token");
    localStorage.removeItem("goshop_user");
    dispatch({ type: "LOGOUT" });
  }, []);

  const value = {
    user: state.user,
    isAuthenticated: !!state.user,
    isAdmin: state.user?.role === "admin",
    status: state.status,
    error: state.error,
    login,
    register,
    logout,
    updateProfile,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
