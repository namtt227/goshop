import client from "./client";

export function sendChatMessage(message) {
  return client.post("/chat", { message });
}
