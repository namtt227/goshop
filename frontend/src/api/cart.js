import client from "./client";

export const cartApi = {
  get: () => client.get("/cart"), // -> { items, total }

  addItem: (product_id, quantity = 1) =>
    client.post("/cart/items", { product_id, quantity }),

  updateItem: (itemId, quantity) =>
    client.patch(`/cart/items/${itemId}`, { quantity }),

  removeItem: (itemId) => client.delete(`/cart/items/${itemId}`),

  clear: () => client.delete("/cart"),
};
