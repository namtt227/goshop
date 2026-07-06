import client from "./client";

export const orderApi = {
  // payload: { shipping_address, note? } -> order (tạo từ giỏ hàng hiện tại)
  create: (payload) => client.post("/orders", payload),

  listMine: () => client.get("/orders"),

  get: (id) => client.get(`/orders/${id}`),

  cancel: (id) => client.patch(`/orders/${id}/cancel`),
};

// Trạng thái đơn hàng khớp với enum bên Go (models.OrderStatus)
export const ORDER_STATUS_LABEL = {
  pending: "Chờ xử lý",
  processing: "Đang xử lý",
  shipping: "Đang giao",
  delivered: "Đã giao",
  cancelled: "Đã huỷ",
};
