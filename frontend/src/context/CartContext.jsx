import { createContext, useContext, useEffect, useReducer, useCallback } from "react";
import { cartApi } from "../api/cart";
import { useAuth } from "./AuthContext";

const CartContext = createContext(null);

const initialState = {
  items: [],
  total: 0,
  status: "idle", // idle | loading | ready | error
  error: null,
};

function reducer(state, action) {
  switch (action.type) {
    case "CART_START":
      return { ...state, status: "loading", error: null };
    case "CART_SET":
      return { ...state, status: "ready", items: action.items, total: action.total };
    case "CART_ERROR":
      return { ...state, status: "error", error: action.error };
    case "CART_RESET":
      return { ...initialState, status: "ready" };
    default:
      return state;
  }
}

export function CartProvider({ children }) {
  const [state, dispatch] = useReducer(reducer, initialState);
  const { isAuthenticated } = useAuth();

  const refresh = useCallback(async () => {
    dispatch({ type: "CART_START" });
    try {
      const { items, total } = await cartApi.get();
      dispatch({ type: "CART_SET", items, total });
    } catch (err) {
      dispatch({ type: "CART_ERROR", error: err.message });
    }
  }, []);

  // Chỉ tải giỏ hàng khi đã đăng nhập; khi logout thì xoá state local
  useEffect(() => {
    if (isAuthenticated) {
      refresh();
    } else {
      dispatch({ type: "CART_RESET" });
    }
  }, [isAuthenticated, refresh]);

  const addItem = useCallback(
    async (productId, quantity = 1) => {
      await cartApi.addItem(productId, quantity);
      await refresh();
    },
    [refresh]
  );

  const updateItem = useCallback(
    async (itemId, quantity) => {
      await cartApi.updateItem(itemId, quantity);
      await refresh();
    },
    [refresh]
  );

  const removeItem = useCallback(
    async (itemId) => {
      await cartApi.removeItem(itemId);
      await refresh();
    },
    [refresh]
  );

  const clear = useCallback(async () => {
    await cartApi.clear();
    await refresh();
  }, [refresh]);

  const itemCount = state.items.reduce((sum, i) => sum + i.quantity, 0);

  const value = {
    items: state.items,
    total: state.total,
    itemCount,
    status: state.status,
    error: state.error,
    refresh,
    addItem,
    updateItem,
    removeItem,
    clear,
  };

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>;
}

export function useCart() {
  const ctx = useContext(CartContext);
  if (!ctx) throw new Error("useCart must be used within CartProvider");
  return ctx;
}
