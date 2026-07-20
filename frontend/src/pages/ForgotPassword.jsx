import { useState } from "react";
import { Link } from "react-router-dom";
import { authApi } from "../api/auth";
import { ErrorBanner, SuccessBanner } from "../components/Feedback";

export default function ForgotPassword() {
  const [step, setStep] = useState("email");
  const [email, setEmail] = useState("");
  const [otp, setOtp] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(null);
  const [submitting, setSubmitting] = useState(false);

  async function handleSendOTP(e) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    try {
      await authApi.forgotPassword({ email });
      setSuccess("Mã OTP đã được gửi đến email của bạn.");
      setStep("otp");
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  }

  async function handleVerifyOTP(e) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    try {
      await authApi.verifyOTP({ email, otp });
      setSuccess("OTP hợp lệ. Vui lòng nhập mật khẩu mới.");
      setStep("reset");
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  }

  async function handleResetPassword(e) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    try {
      await authApi.resetPassword({ email, otp, new_password: newPassword });
      setSuccess("Mật khẩu đã được cập nhật thành công.");
      setStep("done");
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="mx-auto max-w-md px-4 py-16 sm:py-24">
      <h1 className="font-display font-bold text-2xl text-ink mb-1">Quên mật khẩu</h1>
      <p className="text-sm text-ink-soft mb-7">
        {step === "email" && "Nhập email để nhận mã OTP đổi mật khẩu."}
        {step === "otp" && "Nhập mã OTP bạn vừa nhận được."}
        {step === "reset" && "Tạo mật khẩu mới cho tài khoản của bạn."}
        {step === "done" && "Bạn có thể đăng nhập bằng mật khẩu mới."}
      </p>

      {error && <ErrorBanner message={error} />}
      {success && <SuccessBanner message={success} />}

      {step === "email" && (
        <form onSubmit={handleSendOTP} className="space-y-4">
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
          <button type="submit" disabled={submitting} className="w-full py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50">
            {submitting ? "Đang gửi..." : "Gửi mã OTP"}
          </button>
        </form>
      )}

      {step === "otp" && (
        <form onSubmit={handleVerifyOTP} className="space-y-4">
          <div>
            <label className="text-sm font-medium text-ink">Mã OTP</label>
            <input
              type="text"
              required
              value={otp}
              onChange={(e) => setOtp(e.target.value)}
              className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none tracking-[0.35em]"
            />
          </div>
          <button type="submit" disabled={submitting} className="w-full py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50">
            {submitting ? "Đang xác minh..." : "Xác minh OTP"}
          </button>
        </form>
      )}

      {step === "reset" && (
        <form onSubmit={handleResetPassword} className="space-y-4">
          <div>
            <label className="text-sm font-medium text-ink">Mật khẩu mới</label>
            <input
              type="password"
              required
              minLength={6}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
            />
          </div>
          <button type="submit" disabled={submitting} className="w-full py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50">
            {submitting ? "Đang cập nhật..." : "Đổi mật khẩu"}
          </button>
        </form>
      )}

      {step === "done" && (
        <div className="rounded-lg border border-line bg-paper p-4 text-sm text-ink-soft">
          Mật khẩu đã được cập nhật. Bạn có thể quay lại <Link to="/login" className="font-medium text-amber-dark hover:underline">đăng nhập</Link>.
        </div>
      )}

      <p className="text-sm text-ink-soft mt-6 text-center">
        Quay lại <Link to="/login" className="text-amber-dark font-medium hover:underline">đăng nhập</Link>
      </p>
    </div>
  );
}
