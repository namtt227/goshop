import { useEffect, useRef, useState } from "react";
import { sendChatMessage } from "../api/chat";

const welcomeMessage = {
  role: "assistant",
  content: "Hi, I am GoShop Assistant. Ask me about products, cart, checkout, shipping, or returns.",
};

export default function ChatBot() {
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState("");
  const [messages, setMessages] = useState([welcomeMessage]);
  const [sending, setSending] = useState(false);
  const listRef = useRef(null);

  useEffect(() => {
    if (listRef.current) {
      listRef.current.scrollTop = listRef.current.scrollHeight;
    }
  }, [messages, open]);

  async function handleSubmit(event) {
    event.preventDefault();
    const trimmed = message.trim();
    if (!trimmed || sending) return;

    setMessage("");
    setSending(true);
    setMessages((current) => [...current, { role: "user", content: trimmed }]);

    try {
      const response = await sendChatMessage(trimmed);
      setMessages((current) => [
        ...current,
        {
          role: "assistant",
          content: response.reply,
        },
      ]);
    } catch (error) {
      setMessages((current) => [
        ...current,
        {
          role: "assistant",
          content: error?.message || "Sorry, I could not answer right now. Please try again.",
        },
      ]);
    } finally {
      setSending(false);
    }
  }

  return (
    <div className="fixed bottom-6 left-6 z-50 flex flex-col items-start gap-3">
      {open && (
        <section className="w-[calc(100vw-3rem)] max-w-sm overflow-hidden rounded-lg border border-line bg-paper shadow-2xl">
          <div className="flex items-center justify-between gap-3 border-b border-line bg-ink px-4 py-3 text-paper">
            <div>
              <h2 className="font-display text-sm font-bold">GoShop Assistant</h2>
            </div>
            <button
              type="button"
              onClick={() => setOpen(false)}
              className="inline-flex h-8 w-8 items-center justify-center rounded-full text-paper hover:bg-paper/10"
              aria-label="Close chat"
            >
              <CloseIcon />
            </button>
          </div>

          <div ref={listRef} className="max-h-80 space-y-3 overflow-y-auto px-4 py-4">
            {messages.map((item, index) => (
              <div
                key={`${item.role}-${index}`}
                className={`flex ${item.role === "user" ? "justify-end" : "justify-start"}`}
              >
                <div
                  className={`max-w-[82%] rounded-lg px-3 py-2 text-sm leading-relaxed ${
                    item.role === "user"
                      ? "bg-amber text-ink"
                      : "border border-line bg-white text-ink"
                  }`}
                >
                  <p>{item.content}</p>
                </div>
              </div>
            ))}
            {sending && (
              <div className="inline-flex rounded-lg border border-line bg-white px-3 py-2 text-sm text-ink-soft">
                Thinking...
              </div>
            )}
          </div>

          <form onSubmit={handleSubmit} className="flex gap-2 border-t border-line bg-paper-dim p-3">
            <input
              value={message}
              onChange={(event) => setMessage(event.target.value)}
              maxLength={1000}
              placeholder="Ask GoShop..."
              className="min-w-0 flex-1 rounded-md border border-line bg-paper px-3 py-2 text-sm text-ink placeholder:text-ink-soft focus:border-amber-dark"
            />
            <button
              type="submit"
              disabled={sending || !message.trim()}
              className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-ink text-paper transition-colors hover:bg-ink-soft disabled:cursor-not-allowed disabled:bg-ink-soft/50"
              aria-label="Send message"
            >
              <SendIcon />
            </button>
          </form>
        </section>
      )}

      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        className="inline-flex h-14 w-14 items-center justify-center rounded-full bg-teal text-paper shadow-lg transition-colors hover:bg-teal-dark"
        aria-label={open ? "Close chat" : "Open chat"}
      >
        <ChatIcon />
      </button>
    </div>
  );
}

function ChatIcon() {
  return (
    <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="M21 12a8 8 0 0 1-8 8H7l-4 2 1.4-4A8 8 0 1 1 21 12Z" />
      <path d="M8 11h8M8 15h5" />
    </svg>
  );
}

function CloseIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
      <path d="m6 6 12 12M18 6 6 18" />
    </svg>
  );
}

function SendIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
      <path d="m22 2-7 20-4-9-9-4Z" />
      <path d="M22 2 11 13" />
    </svg>
  );
}
