import { useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { productApi, categoryApi } from "../api/products";
import ProductCard from "../components/ProductCard";
import Pagination from "../components/Pagination";
import { Spinner, EmptyState, ErrorBanner } from "../components/Feedback";

const LIMIT = 12;

export default function ProductList() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [categories, setCategories] = useState([]);
  const [result, setResult] = useState({ products: [], total: 0 });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const search = searchParams.get("search") || "";
  const categoryId = searchParams.get("category_id") || "";
  const minPrice = searchParams.get("min_price") || "";
  const maxPrice = searchParams.get("max_price") || "";
  const page = Number(searchParams.get("page") || 1);

  const [searchInput, setSearchInput] = useState(search);
  const [minInput, setMinInput] = useState(minPrice);
  const [maxInput, setMaxInput] = useState(maxPrice);

  useEffect(() => {
    categoryApi.list().then(setCategories).catch(() => {});
  }, []);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    productApi
      .list({
        search: search || undefined,
        category_id: categoryId || undefined,
        min_price: minPrice || undefined,
        max_price: maxPrice || undefined,
        page,
        limit: LIMIT,
      })
      .then((res) => !cancelled && setResult(res))
      .catch((err) => !cancelled && setError(err.message))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [search, categoryId, minPrice, maxPrice, page]);

  function updateParams(next) {
    const params = new Map(searchParams);
    Object.entries(next).forEach(([k, v]) => {
      if (v === "" || v === null || v === undefined) params.delete(k);
      else params.set(k, v);
    });
    if (!("page" in next)) params.set("page", "1");
    setSearchParams(Object.fromEntries(params));
  }

  function applyFilters(e) {
    e.preventDefault();
    updateParams({ search: searchInput, min_price: minInput, max_price: maxInput });
  }

  return (
    <div className="mx-auto max-w-6xl px-4 sm:px-6 py-10">
      <h1 className="font-display font-bold text-2xl sm:text-3xl text-ink mb-6">
        Sản phẩm
      </h1>

      <div className="grid lg:grid-cols-[240px_1fr] gap-8">
        {/* Filters sidebar */}
        <aside className="space-y-6">
          <form onSubmit={applyFilters} className="space-y-4">
            <div>
              <label className="text-xs font-tag uppercase text-ink-soft">Tìm kiếm</label>
              <input
                type="text"
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                placeholder="Tên sản phẩm..."
                className="mt-1 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
              />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="text-xs font-tag uppercase text-ink-soft">Giá từ</label>
                <input
                  type="number"
                  min="0"
                  value={minInput}
                  onChange={(e) => setMinInput(e.target.value)}
                  className="mt-1 w-full rounded-md border border-line px-2 py-2 text-sm focus:border-ink outline-none"
                />
              </div>
              <div>
                <label className="text-xs font-tag uppercase text-ink-soft">Đến</label>
                <input
                  type="number"
                  min="0"
                  value={maxInput}
                  onChange={(e) => setMaxInput(e.target.value)}
                  className="mt-1 w-full rounded-md border border-line px-2 py-2 text-sm focus:border-ink outline-none"
                />
              </div>
            </div>
            <button
              type="submit"
              className="w-full py-2 rounded-full bg-ink text-paper text-sm font-medium hover:bg-ink-soft transition-colors"
            >
              Áp dụng
            </button>
          </form>

          <div>
            <span className="text-xs font-tag uppercase text-ink-soft">Danh mục</span>
            <div className="mt-2 flex flex-col gap-1">
              <button
                onClick={() => updateParams({ category_id: "" })}
                className={`text-left text-sm px-2 py-1.5 rounded-md transition-colors ${
                  !categoryId ? "bg-paper-dim font-medium text-ink" : "text-ink-soft hover:text-ink"
                }`}
              >
                Tất cả
              </button>
              {categories.map((cat) => (
                <button
                  key={cat.id}
                  onClick={() => updateParams({ category_id: String(cat.id) })}
                  className={`text-left text-sm px-2 py-1.5 rounded-md transition-colors ${
                    categoryId === String(cat.id)
                      ? "bg-paper-dim font-medium text-ink"
                      : "text-ink-soft hover:text-ink"
                  }`}
                >
                  {cat.name}
                </button>
              ))}
            </div>
          </div>
        </aside>

        {/* Results */}
        <div>
          {error && <ErrorBanner message={error} />}

          {loading ? (
            <Spinner />
          ) : result.products.length === 0 ? (
            <EmptyState
              title="Không tìm thấy sản phẩm"
              description="Thử đổi từ khoá tìm kiếm hoặc bỏ bớt bộ lọc giá."
            />
          ) : (
            <>
              <p className="text-sm text-ink-soft mb-4">{result.total} sản phẩm</p>
              <div className="grid grid-cols-2 sm:grid-cols-3 gap-4">
                {result.products.map((p) => (
                  <ProductCard key={p.id} product={p} />
                ))}
              </div>
              <Pagination
                page={page}
                limit={LIMIT}
                total={result.total}
                onChange={(p) => updateParams({ page: String(p) })}
              />
            </>
          )}
        </div>
      </div>
    </div>
  );
}
