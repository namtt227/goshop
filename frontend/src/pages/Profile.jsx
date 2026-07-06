import { useState } from "react";
import { useAuth } from "../context/AuthContext";
import { ErrorBanner } from "../components/Feedback";

export default function Profile() {
  const { user, updateProfile } = useAuth();
  const [form, setForm] = useState({
    name: user?.name || "",
    phone: user?.phone || "",
    address: user?.address || "",
  });
  const [error, setError] = useState(null);
  const [savedMsg, setSavedMsg] = useState("");
  const [saving, setSaving] = useState(false);

  function update(field) {
    return (e) => setForm((f) => ({ ...f, [field]: e.target.value }));
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setSavedMsg("");
    try {
      await updateProfile(form);
      setSavedMsg("Đã lưu thay đổi.");
    } catch (err) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="mx-auto max-w-sm px-4 py-16">
      <h1 className="font-display font-bold text-2xl text-ink mb-1">Tài khoản</h1>
      <p className="text-sm text-ink-soft mb-7">{user?.email}</p>

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="text-sm font-medium text-ink">Họ tên</label>
          <input
            type="text"
            value={form.name}
            onChange={update("name")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Số điện thoại</label>
          <input
            type="tel"
            value={form.phone}
            onChange={update("phone")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>
        <div>
          <label className="text-sm font-medium text-ink">Địa chỉ</label>
          <input
            type="text"
            value={form.address}
            onChange={update("address")}
            className="mt-1.5 w-full rounded-md border border-line px-3 py-2 text-sm focus:border-ink outline-none"
          />
        </div>

        {error && <ErrorBanner message={error} />}
        {savedMsg && <p className="text-sm text-teal-dark">{savedMsg}</p>}

        <button
          type="submit"
          disabled={saving}
          className="w-full py-2.5 rounded-full bg-ink text-paper font-medium hover:bg-ink-soft transition-colors disabled:opacity-50"
        >
          {saving ? "Đang lưu..." : "Lưu thay đổi"}
        </button>
      </form>
    </div>
  );
}
