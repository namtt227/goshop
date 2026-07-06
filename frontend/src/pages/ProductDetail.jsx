import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import { productApi } from "../api/products";
import { useCart } from "../context/CartContext";
import { useAuth } from "../context/AuthContext";
import QuantityStepper from "../components/QuantityStepper";
import { Spinner, ErrorBanner } from "../components/Feedback";
import { formatVND } from "../utils/format";

export default function ProductDetail() {
  const { id } = useParams();
  const { isAuthenticated } = useAuth();
  const { addItem } = useCart();

  const [product, setProduct] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [qty, setQty] = useState(1);
  const [adding, setAdding] = useState(false);
  const [addedMsg, setAddedMsg] = useState("");

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setProduct(null);
    productApi
      .get(id)
      .then((p) => !cancelled && setProduct(p))
      .catch((err) => !cancelled && setError(err.message))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [id]);

  async function handleAddToCart() {
    setAdding(true);
    setAddedMsg("");
    try {
      await addItem(product.id, qty);
      setAddedMsg("Đã thêm vào giỏ hàng");
    } catch (err) {
      setError(err.message);
    } finally {
      setAdding(false);
    }
  }

  if (loading) return <Spinner label="Đang tải sản phẩm..." />;
  if (error && !product)
    return (
      <div className="mx-auto max-w-3xl px-4 py-16">
        <ErrorBanner message={error} />
      </div>
    );
  if (!product) return null;

  const outOfStock = product.stock <= 0;

  return (
    <div className="mx-auto max-w-5xl px-4 sm:px-6 py-10">
      <nav className="text-sm text-ink-soft mb-6">
        <Link to="/products" className="hover:text-ink">
          Sản phẩm
        </Link>
        {product.category?.name && (
          <>
            {" / "}
            <Link
              to={`/products?category_id=${product.category_id}`}
              className="hover:text-ink"
            >
              {product.category.name}
            </Link>
          </>
        )}
      </nav>

      <div className="grid sm:grid-cols-2 gap-10">
        <div className="aspect-square bg-paper-dim rounded-lg overflow-hidden">
          {product.image_url ? (
            <img
              src={product.image_url}
              alt={product.name}
              className="w-full h-full object-cover"
            />
          ) : (
            <div className="w-full h-full flex items-center justify-center text-ink-soft/50 font-display">
              GoShop
            </div>
          )}
        </div>

        <div>
          {product.category?.name && (
            <span className="text-xs font-tag uppercase tracking-wide text-ink-soft">
              {product.category.name}
            </span>
          )}
          <h1 className="font-display text-2xl sm:text-3xl font-bold text-ink mt-2">
            {product.name}
          </h1>

          <div className="mt-4">
            <span className="price-tag price-tag--lg">{formatVND(product.price)}</span>
          </div>

          <p className="mt-5 text-ink-soft leading-relaxed whitespace-pre-line">
            {product.description || "Chưa có mô tả cho sản phẩm này."}
          </p>

          <p className="mt-4 text-sm">
            {outOfStock ? (
              <span className="text-coral font-medium">Hết hàng</span>
            ) : (
              <span className="text-teal-dark font-medium">
                Còn {product.stock} sản phẩm trong kho
              </span>
            )}
          </p>

          {error && (
            <div className="mt-4">
              <ErrorBanner message={error} />
            </div>
          )}

          {isAuthenticated ? (
            <div className="mt-6 flex items-center gap-4">
              <QuantityStepper
                value={qty}
                max={product.stock || 1}
                onChange={setQty}
                disabled={outOfStock}
              />
              <button
                onClick={handleAddToCart}
                disabled={outOfStock || adding}
                className="px-6 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-40"
              >
                {adding ? "Đang thêm..." : "Thêm vào giỏ"}
              </button>
              {addedMsg && <span className="text-sm text-teal-dark">{addedMsg}</span>}
            </div>
          ) : (
            <Link
              to="/login"
              className="mt-6 inline-flex px-6 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors"
            >
              Đăng nhập để mua hàng
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}
