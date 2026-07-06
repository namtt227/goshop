import { Link } from "react-router-dom";
import { formatVND } from "../utils/format";

export default function ProductCard({ product }) {
  const outOfStock = product.stock <= 0;

  return (
    <Link
      to={`/products/${product.id}`}
      className="group flex flex-col rounded-lg border border-line bg-white/60 overflow-hidden hover:border-ink transition-colors"
    >
      <div className="aspect-square bg-paper-dim overflow-hidden relative">
        {product.image_url ? (
          <img
            src={product.image_url}
            alt={product.name}
            className="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-300"
            loading="lazy"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center text-ink-soft/50 font-display text-sm">
            GoShop
          </div>
        )}
        {outOfStock && (
          <span className="absolute top-2 left-2 bg-coral text-paper text-[11px] font-tag font-bold px-2 py-0.5 rounded">
            HẾT HÀNG
          </span>
        )}
      </div>

      <div className="flex flex-col gap-1.5 p-3.5">
        {product.category?.name && (
          <span className="text-[11px] uppercase tracking-wide text-ink-soft font-tag">
            {product.category.name}
          </span>
        )}
        <h3 className="font-display font-semibold text-ink leading-snug line-clamp-2">
          {product.name}
        </h3>
        <div className="mt-1">
          <span className="price-tag">{formatVND(product.price)}</span>
        </div>
      </div>
    </Link>
  );
}
