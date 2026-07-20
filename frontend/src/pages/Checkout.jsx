import { useState } from "react";
import { useNavigate, Navigate, Link } from "react-router-dom";
import { useCart } from "../context/CartContext";
import { useAuth } from "../context/AuthContext";
import { orderApi } from "../api/orders";
import { paymentApi } from "../api/payment";
import { formatVND } from "../utils/format";
import { ErrorBanner } from "../components/Feedback";

export default function Checkout() {
  const { items, total, clear } = useCart();
  const { user } = useAuth();
  const navigate = useNavigate();

  const [address, setAddress] = useState(user?.address || "");
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [error, setError] = useState(null);

  if (!items.length && !submitted) {
    return <Navigate to="/cart" replace />;
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      const order = await orderApi.create({ shipping_address: address, note });
      setSubmitted(true);
      await clear().catch(() => {});
      const { payment_url } = await paymentApi.createVNPayUrl(order.id);
      window.location.href = payment_url;
    } catch (err) {
      setError(err.message);
      setSubmitting(false);
    }
  }

  return (
    <div className="mx-auto max-w-3xl px-4 sm:px-6 py-10">
      <h1 className="font-display font-bold text-2xl sm:text-3xl text-ink mb-6">
        Đặt hàng
      </h1>

      <div className="grid sm:grid-cols-[1fr_260px] gap-10">
        <form onSubmit={handleSubmit} className="space-y-5">
          <div>
            <label className="text-sm font-medium text-ink">Địa chỉ giao hàng</label>
            <textarea
              required
              value={address}
              onChange={(e) => setAddress(e.target.value)}
              rows={3}
              placeholder="Số nhà, đường, phường/xã, quận/huyện, tỉnh/thành..."
              className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none resize-none"
            />
          </div>

          <div>
            <label className="text-sm font-medium text-ink">Ghi chú (tuỳ chọn)</label>
            <textarea
              value={note}
              onChange={(e) => setNote(e.target.value)}
              rows={2}
              placeholder="Ví dụ: giao giờ hành chính..."
              className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none resize-none"
            />
          </div>

          {error && <ErrorBanner message={error} />}

          <button
            type="submit"
            disabled={submitting}
            className="w-full py-3 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50"
          >
            {submitting ? "Đang đặt hàng..." : `Đặt hàng · ${formatVND(total)}`}
          </button>
        </form>

        <div className="border border-line rounded-lg p-4 h-fit">
          <h2 className="font-display font-semibold text-ink mb-3">Đơn hàng</h2>
          <ul className="space-y-2 text-sm">
            {items.map((item) => (
              <li key={item.id} className="flex justify-between gap-2 text-ink-soft">
                <span className="line-clamp-1">
                  {item.product?.name} × {item.quantity}
                </span>
                <span className="font-tag shrink-0">
                  {formatVND(item.product?.price * item.quantity)}
                </span>
              </li>
            ))}
          </ul>
          <div className="border-t border-line mt-3 pt-3 flex justify-between font-medium text-ink">
            <span>Tổng cộng</span>
            <span className="font-tag">{formatVND(total)}</span>
          </div>
        </div>
      </div>

      <Link to="/cart" className="inline-block mt-6 text-sm text-ink-soft hover:text-ink">
        ← Quay lại giỏ hàng
      </Link>
    </div>
  );
}
