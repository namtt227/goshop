import { Link, useNavigate } from "react-router-dom";
import { useCart } from "../context/CartContext";
import QuantityStepper from "../components/QuantityStepper";
import { Spinner, EmptyState, ErrorBanner } from "../components/Feedback";
import { formatVND } from "../utils/format";
import { useState } from "react";

export default function Cart() {
  const { items, total, status, error, updateItem, removeItem } = useCart();
  const navigate = useNavigate();
  const [pendingId, setPendingId] = useState(null);

  async function handleQtyChange(itemId, qty) {
    setPendingId(itemId);
    try {
      await updateItem(itemId, qty);
    } finally {
      setPendingId(null);
    }
  }

  async function handleRemove(itemId) {
    setPendingId(itemId);
    try {
      await removeItem(itemId);
    } finally {
      setPendingId(null);
    }
  }

  if (status === "loading" && items.length === 0) return <Spinner label="Đang tải giỏ hàng..." />;

  if (!items.length) {
    return (
      <EmptyState
        title="Giỏ hàng đang trống"
        description="Thêm vài sản phẩm để bắt đầu đơn hàng của bạn."
        action={
          <Link
            to="/products"
            className="px-5 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors"
          >
            Xem sản phẩm
          </Link>
        }
      />
    );
  }

  return (
    <div className="mx-auto max-w-4xl px-4 sm:px-6 py-10">
      <h1 className="font-display font-bold text-2xl sm:text-3xl text-ink mb-6">
        Giỏ hàng
      </h1>

      {error && (
        <div className="mb-4">
          <ErrorBanner message={error} />
        </div>
      )}

      <div className="divide-y divide-line border-y border-line">
        {items.map((item) => (
          <div key={item.id} className="flex items-center gap-4 py-5">
            <div className="h-20 w-20 rounded-md bg-paper-dim overflow-hidden shrink-0">
              {item.product?.image_url && (
                <img
                  src={item.product.image_url}
                  alt={item.product?.name}
                  className="w-full h-full object-cover"
                />
              )}
            </div>

            <div className="flex-1 min-w-0">
              <Link
                to={`/products/${item.product_id}`}
                className="font-display font-medium text-ink hover:text-amber-dark line-clamp-1"
              >
                {item.product?.name}
              </Link>
              <div className="mt-1">
                <span className="price-tag">{formatVND(item.product?.price)}</span>
              </div>
            </div>

            <QuantityStepper
              value={item.quantity}
              max={item.product?.stock || 99}
              disabled={pendingId === item.id}
              onChange={(q) => handleQtyChange(item.id, q)}
            />

            <button
              onClick={() => handleRemove(item.id)}
              disabled={pendingId === item.id}
              className="text-sm text-coral hover:underline disabled:opacity-40 shrink-0"
            >
              Xoá
            </button>
          </div>
        ))}
      </div>

      <div className="flex items-center justify-between mt-8">
        <div>
          <p className="text-sm text-ink-soft">Tổng cộng</p>
          <span className="price-tag price-tag--lg">{formatVND(total)}</span>
        </div>
        <button
          onClick={() => navigate("/checkout")}
          className="px-6 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors"
        >
          Tiến hành đặt hàng →
        </button>
      </div>
    </div>
  );
}
