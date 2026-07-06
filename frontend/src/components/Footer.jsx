export default function Footer() {
  return (
    <footer className="border-t border-line mt-24">
      <div className="mx-auto max-w-6xl px-4 sm:px-6 py-10 flex flex-col sm:flex-row items-center justify-between gap-3">
        <span className="font-display font-bold text-ink">
          Go<span className="text-amber-dark">Shop</span>
        </span>
        <p className="text-sm text-ink-soft">
          © {new Date().getFullYear()} GoShop. Developed by Neitman
        </p>
      </div>
    </footer>
  );
}
