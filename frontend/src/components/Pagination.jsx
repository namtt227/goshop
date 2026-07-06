export default function Pagination({ page, limit, total, onChange }) {
  const totalPages = Math.max(1, Math.ceil(total / limit));
  if (totalPages <= 1) return null;

  const pages = Array.from({ length: totalPages }, (_, i) => i + 1).filter(
    (p) => p === 1 || p === totalPages || Math.abs(p - page) <= 1
  );

  return (
    <div className="flex items-center justify-center gap-1.5 mt-10 font-tag text-sm">
      <button
        onClick={() => onChange(page - 1)}
        disabled={page <= 1}
        className="h-8 px-3 rounded-full border border-line disabled:opacity-30 hover:border-ink transition-colors"
      >
        ←
      </button>

      {pages.map((p, idx) => (
        <span key={p} className="flex items-center gap-1.5">
          {idx > 0 && pages[idx - 1] !== p - 1 && <span className="text-ink-soft px-1">…</span>}
          <button
            onClick={() => onChange(p)}
            className={`h-8 w-8 rounded-full transition-colors ${
              p === page ? "bg-ink text-paper" : "border border-line hover:border-ink"
            }`}
          >
            {p}
          </button>
        </span>
      ))}

      <button
        onClick={() => onChange(page + 1)}
        disabled={page >= totalPages}
        className="h-8 px-3 rounded-full border border-line disabled:opacity-30 hover:border-ink transition-colors"
      >
        →
      </button>
    </div>
  );
}
