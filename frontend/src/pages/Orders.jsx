import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { orderApi } from "../api/orders";
import { OrderStatusBadge, Spinner, EmptyState, ErrorBanner, SuccessBanner } from "../components/Feedback";
import { formatVND, formatDate } from "../utils/format";

export default function Orders() {
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [searchParams] = useSearchParams();

  const payment = searchParams.get("payment");
  const paymentOrderId = searchParams.get("id");

  useEffect(() => {
    orderApi
      .listMine()
      .then(setOrders)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <Spinner label="Đang tải đơn hàng..." />;
  if (error)
    return (
      <div className="mx-auto max-w-3xl px-4 py-16">
        <ErrorBanner message={error} />
      </div>
    );

  const hasOrders = orders.length > 0;

  return (
    <div className="mx-auto max-w-3xl px-4 sm:px-6 py-10">
      <h1 className="font-display font-bold text-2xl sm:text-3xl text-ink mb-6">
        Đơn hàng của tôi
      </h1>

      {payment === "success" && (
        <div className="mb-6">
          <SuccessBanner message={`Thanh toán thành công cho đơn hàng #${paymentOrderId}!`} />
        </div>
      )}
      {payment === "failed" && (
        <div className="mb-6">
          <ErrorBanner message={`Thanh toán thất bại cho đơn hàng #${paymentOrderId}. Vui lòng thử lại.`} />
        </div>
      )}
      {payment === "error" && (
        <div className="mb-6">
          <ErrorBanner message="Có lỗi xảy ra khi xác thực thanh toán với VNPay." />
        </div>
      )}

      {!hasOrders ? (
        <EmptyState
          title="Chưa có đơn hàng nào"
          description="Đơn hàng của bạn sẽ xuất hiện ở đây sau khi đặt hàng."
          action={
            <Link
              to="/products"
              className="px-5 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors"
            >
              Bắt đầu mua sắm
            </Link>
          }
        />
      ) : (
        <div className="space-y-3">
          {orders.map((order) => (
            <Link
              key={order.id}
              to={`/orders/${order.id}`}
              className="flex items-center justify-between gap-4 border border-line rounded-lg p-4 hover:border-ink transition-colors"
            >
              <div>
                <p className="font-display font-medium text-ink">Đơn #{order.id}</p>
                <p className="text-sm text-ink-soft mt-0.5">{formatDate(order.created_at)}</p>
              </div>
              <div className="flex items-center gap-4">
                <span className="price-tag">{formatVND(order.total_amount)}</span>
                <OrderStatusBadge status={order.status} />
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
