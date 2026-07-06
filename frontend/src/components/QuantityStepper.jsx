export default function QuantityStepper({ value, min = 1, max = 99, onChange, disabled }) {
  function dec() {
    if (value > min) onChange(value - 1);
  }
  function inc() {
    if (value < max) onChange(value + 1);
  }

  return (
    <div className="inline-flex items-center border border-line rounded-full overflow-hidden">
      <button
        type="button"
        onClick={dec}
        disabled={disabled || value <= min}
        className="h-8 w-8 flex items-center justify-center text-ink-soft hover:bg-paper-dim disabled:opacity-30 disabled:hover:bg-transparent"
        aria-label="Giảm số lượng"
      >
        −
      </button>
      <span className="w-8 text-center font-tag text-sm">{value}</span>
      <button
        type="button"
        onClick={inc}
        disabled={disabled || value >= max}
        className="h-8 w-8 flex items-center justify-center text-ink-soft hover:bg-paper-dim disabled:opacity-30 disabled:hover:bg-transparent"
        aria-label="Tăng số lượng"
      >
        +
      </button>
    </div>
  );
}
