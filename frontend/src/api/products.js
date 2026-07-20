import client from "./client";

export const productApi = {
  // params: { search?, category_id?, min_price?, max_price?, page?, limit? }
  // -> { products, total, page, limit }
  list: (params) => client.get("/products", { params }),

  get: (id) => client.get(`/products/${id}`),

  // Full-text search in PostgreSQL: { q, limit? } -> { query, results, total, matched }
  search: (q, limit = 10) =>
    client.get("/products/search", { params: { q, limit } }),
};

export const categoryApi = {
  list: () => client.get("/categories"),
  get: (id) => client.get(`/categories/${id}`),
};
