import { ORDER_STATUS_LABEL } from "../api/orders";

const STATUS_STYLE = {
  pending: "bg-amber/20 text-amber-dark",
  processing: "bg-blue-100 text-blue-700",
  shipping: "bg-teal/15 text-teal-dark",
  delivered: "bg-teal text-paper",
  cancelled: "bg-coral/15 text-coral",
};

export function OrderStatusBadge({ status }) {
  return (
    <span
      className={`inline-flex items-center px-2.5 py-1 rounded-full text-xs font-tag font-medium ${
        STATUS_STYLE[status] || "bg-paper-dim text-ink-soft"
      }`}
    >
      {ORDER_STATUS_LABEL[status] || status}
    </span>
  );
}

export function Spinner({ label = "Đang tải..." }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-20 text-ink-soft">
      <div className="h-6 w-6 rounded-full border-2 border-line border-t-amber-dark animate-spin" />
      <span className="text-sm">{label}</span>
    </div>
  );
}

export function EmptyState({ title, description, action }) {
  return (
    <div className="flex flex-col items-center justify-center text-center gap-2 py-24 px-4">
      <h3 className="font-display font-semibold text-lg text-ink">{title}</h3>
      {description && <p className="text-sm text-ink-soft max-w-sm">{description}</p>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

export function ErrorBanner({ message }) {
  if (!message) return null;
  return (
    <div className="rounded-md border border-coral/30 bg-coral/10 text-coral text-sm px-4 py-3">
      {message}
    </div>
  );
}

export function SuccessBanner({ message }) {
  if (!message) return null;
  return (
    <div className="rounded-md border border-teal/30 bg-teal/10 text-teal-dark text-sm px-4 py-3">
      {message}
    </div>
  );
}
