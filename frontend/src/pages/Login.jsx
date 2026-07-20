import { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { ErrorBanner } from "../components/Feedback";

export default function Login() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const from = location.state?.from?.pathname || "/";

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState(null);
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(e) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await login(email, password);
      navigate(from, { replace: true });
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="mx-auto max-w-sm px-4 py-16 sm:py-24">
      <h1 className="font-display font-bold text-2xl text-ink mb-1">Đăng nhập</h1>
      <p className="text-sm text-ink-soft mb-7">Chào mừng quay lại GoShop.</p>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="text-sm font-medium text-ink">Email</label>
          <input
            type="email"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Mật khẩu</label>
          <input
            type="password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>

        {error && <ErrorBanner message={error} />}

        <button
          type="submit"
          disabled={submitting}
          className="w-full py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50"
        >
          {submitting ? "Đang đăng nhập..." : "Đăng nhập"}
        </button>
      </form>

      <p className="text-sm text-ink-soft mt-6 text-center">
        <Link to="/forgot-password" className="text-amber-dark font-medium hover:underline">
          Quên mật khẩu?
        </Link>
      </p>

      <p className="text-sm text-ink-soft mt-3 text-center">
        Chưa có tài khoản?{" "}
        <Link to="/register" className="text-amber-dark font-medium hover:underline">
          Đăng ký
        </Link>
      </p>
    </div>
  );
}
