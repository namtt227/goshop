import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { ErrorBanner } from "../components/Feedback";

export default function Register() {
  const { register } = useAuth();
  const navigate = useNavigate();

  const [form, setForm] = useState({ name: "", email: "", password: "", phone: "", address: "" });
  const [confirmPassword, setConfirmPassword] = useState("");
  const [error, setError] = useState(null);
  const [submitting, setSubmitting] = useState(false);

  function update(field) {
    return (e) => setForm((f) => ({ ...f, [field]: e.target.value }));
  }

  async function handleSubmit(e) {
    e.preventDefault();
    if (form.password !== confirmPassword) {
      setError("Mật khẩu xác nhận không khớp.");
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await register(form);
      navigate("/", { replace: true });
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="mx-auto max-w-sm px-4 py-16 sm:py-24">
      <h1 className="font-display font-bold text-2xl text-ink mb-1">Tạo tài khoản</h1>
      <p className="text-sm text-ink-soft mb-7">Chỉ mất một phút.</p>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="text-sm font-medium text-ink">Họ tên</label>
          <input
            type="text"
            required
            value={form.name}
            onChange={update("name")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Email</label>
          <input
            type="email"
            required
            value={form.email}
            onChange={update("email")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Mật khẩu</label>
          <input
            type="password"
            required
            minLength={6}
            value={form.password}
            onChange={update("password")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
          <p className="text-xs text-ink-soft mt-1">Tối thiểu 6 ký tự.</p>
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Xác nhận mật khẩu</label>
          <input
            type="password"
            required
            minLength={6}
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Số điện thoại (tuỳ chọn)</label>
          <input
            type="tel"
            value={form.phone}
            onChange={update("phone")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Địa chỉ (tuỳ chọn)</label>
          <input
            type="text"
            value={form.address}
            onChange={update("address")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>

        {error && <ErrorBanner message={error} />}

        <button
          type="submit"
          disabled={submitting}
          className="w-full py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50"
        >
          {submitting ? "Đang tạo tài khoản..." : "Đăng ký"}
        </button>
      </form>

      <p className="text-sm text-ink-soft mt-6 text-center">
        Đã có tài khoản?{" "}
        <Link to="/login" className="text-amber-dark font-medium hover:underline">
          Đăng nhập
        </Link>
      </p>
    </div>
  );
}
