import client from "./client";

export const paymentApi = {
  createVNPayUrl: (orderId) => client.post("/payment/vnpay-url", { order_id: orderId }),
};
