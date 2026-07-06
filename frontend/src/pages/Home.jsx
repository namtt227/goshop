import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { productApi, categoryApi } from "../api/products";
import ProductCard from "../components/ProductCard";
import { Spinner, ErrorBanner } from "../components/Feedback";
import YouTube from "react-youtube";
import { useRef } from "react";

export default function Home() {
  const [categories, setCategories] = useState([]);
  const [products, setProducts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    Promise.all([categoryApi.list(), productApi.list({ page: 1, limit: 8 })])
      .then(([cats, prodRes]) => {
        if (cancelled) return;
        setCategories(cats);
        setProducts(prodRes.products || []);
      })
      .catch((err) => !cancelled && setError(err.message))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, []);

  

  return (
    <div className="relative">
      {/* Hero */}
      <section className="border-b border-line bg-paper-dim/40">
        <div className="mx-auto max-w-6xl px-4 sm:px-6 py-16 sm:py-24 grid sm:grid-cols-[1.2fr_1fr] gap-10 items-center">
          <div>
            <span className="font-tag text-xs tracking-wide text-amber-dark uppercase">
              Mọi thứ, một mức giá rõ ràng
            </span>
            <h1 className="font-display text-4xl sm:text-5xl font-bold text-ink leading-[1.1] mt-3">
              Mua sắm nhanh,<br /> giá được dán rõ ràng.
            </h1>
            <p className="mt-4 text-ink-soft max-w-md">
              GoShop gom sản phẩm từ nhiều danh mục vào một nơi — không phí ẩn,
              không mặc cả, chỉ có một cái tag giá cho mỗi món hàng.
            </p>
            <Link
              to="/products"
              className="inline-flex items-center gap-2 mt-7 px-5 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors"
            >
              Khám phá sản phẩm →
            </Link>
          </div>
          <div className="relative flex justify-center">
            <div className="price-tag price-tag--lg rotate-[-4deg] shadow-lg">
              đ giá tốt mỗi ngày
            </div>
          </div>
        </div>
      </section>

      <div className="mx-auto max-w-6xl px-4 sm:px-6">
        
          

        {error && (
          <div className="pt-8">
            <ErrorBanner message={error} />
          </div>
        )}

        {/* Categories */}
        {!loading && categories.length > 0 && (
          <section className="py-12">
            <h2 className="font-display font-semibold text-xl text-ink mb-5">
              Danh mục
            </h2>
            <div className="flex flex-wrap gap-2.5">
              {categories.map((cat) => (
                <Link
                  key={cat.id}
                  to={`/products?category_id=${cat.id}`}
                  className="px-4 py-2 rounded-full border border-line text-sm font-medium text-ink-soft hover:border-ink hover:text-ink transition-colors"
                >
                  {cat.name}
                </Link>
              ))}
            </div>
          </section>
        )}

        {/* Featured products */}
        <section className="py-4 pb-20">
          <div className="flex items-center justify-between mb-5">
            <h2 className="font-display font-semibold text-xl text-ink">
              Sản phẩm mới
            </h2>
            <Link to="/products" className="text-sm font-medium text-amber-dark hover:underline">
              Xem tất cả
            </Link>
          </div>

          {loading ? (
            <Spinner label="Đang tải sản phẩm..." />
          ) : (
            <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4">
              {products.map((p) => (
                <ProductCard key={p.id} product={p} />
              ))}
            </div>
          )}
        </section>
      </div>
    </div>
  );
}