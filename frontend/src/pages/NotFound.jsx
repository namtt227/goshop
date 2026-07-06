import { Link } from "react-router-dom";

export default function NotFound() {
  return (
    <div className="mx-auto max-w-lg px-4 py-32 text-center">
      <span className="price-tag price-tag--lg rotate-[-3deg] inline-flex">404</span>
      <h1 className="font-display font-bold text-2xl text-ink mt-6">
        Không tìm thấy trang
      </h1>
      <p className="text-ink-soft mt-2">Trang bạn tìm không tồn tại hoặc đã bị xoá.</p>
      <Link
        to="/"
        className="inline-flex mt-6 px-5 py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors"
      >
        Về trang chủ
      </Link>
    </div>
  );
}
