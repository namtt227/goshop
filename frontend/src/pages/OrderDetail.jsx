import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import { orderApi } from "../api/orders";
import { OrderStatusBadge, Spinner, ErrorBanner } from "../components/Feedback";
import { formatVND, formatDate } from "../utils/format";

export default function OrderDetail() {
  const { id } = useParams();
  const [order, setOrder] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [cancelling, setCancelling] = useState(false);

  function load() {
    setLoading(true);
    orderApi
      .get(id)
      .then(setOrder)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }

  useEffect(load, [id]);

  async function handleCancel() {
    if (!confirm("Bạn có chắc muốn huỷ đơn hàng này?")) return;
    setCancelling(true);
    try {
      await orderApi.cancel(id);
      load();
    } catch (err) {
      setError(err.message);
    } finally {
      setCancelling(false);
    }
  }

  if (loading) return <Spinner label="Đang tải đơn hàng..." />;
  if (error && !order)
    return (
      <div className="mx-auto max-w-3xl px-4 py-16">
        <ErrorBanner message={error} />
      </div>
    );
  if (!order) return null;

  return (
    <div className="mx-auto max-w-3xl px-4 sm:px-6 py-10">
      <Link to="/orders" className="text-sm text-ink-soft hover:text-ink">
        ← Đơn hàng của tôi
      </Link>

      <div className="flex items-center justify-between mt-4 mb-2">
        <h1 className="font-display font-bold text-2xl text-ink">Đơn #{order.id}</h1>
        <OrderStatusBadge status={order.status} />
      </div>
      <p className="text-sm text-ink-soft">{formatDate(order.created_at)}</p>

      {error && (
        <div className="mt-4">
          <ErrorBanner message={error} />
        </div>
      )}

      <div className="mt-8 grid sm:grid-cols-2 gap-6">
        <div>
          <h2 className="font-tag text-xs uppercase text-ink-soft mb-1">Giao đến</h2>
          <p className="text-sm text-ink">{order.shipping_address}</p>
          {order.note && <p className="text-sm text-ink-soft mt-1">Ghi chú: {order.note}</p>}
        </div>
      </div>

      <div className="mt-8 divide-y divide-line border-y border-line">
        {order.items?.map((item) => (
          <div key={item.id} className="flex items-center gap-4 py-4">
            <div className="h-16 w-16 rounded-md bg-paper-dim overflow-hidden shrink-0">
              {item.product?.image_url && (
                <img
                  src={item.product.image_url}
                  alt={item.product?.name}
                  className="w-full h-full object-cover"
                />
              )}
            </div>
            <div className="flex-1 min-w-0">
              <p className="font-display font-medium text-ink line-clamp-1">
                {item.product?.name}
              </p>
              <p className="text-sm text-ink-soft">
                {formatVND(item.unit_price)} × {item.quantity}
              </p>
            </div>
            <span className="font-tag text-sm">
              {formatVND(item.unit_price * item.quantity)}
            </span>
          </div>
        ))}
      </div>

      <div className="flex items-center justify-between mt-6">
        <span className="text-sm text-ink-soft">Tổng cộng</span>
        <span className="price-tag price-tag--lg">{formatVND(order.total_amount)}</span>
      </div>

      {order.status === "pending" && (
        <button
          onClick={handleCancel}
          disabled={cancelling}
          className="mt-8 text-sm font-medium text-coral hover:underline disabled:opacity-50"
        >
          {cancelling ? "Đang huỷ..." : "Huỷ đơn hàng"}
        </button>
      )}
    </div>
  );
}
