import { client } from "./generated/client.gen";

// The SPA is served by `beaver-backlog serve`, or proxied by the Vite dev
// server, so API paths are same-origin.
client.setConfig({ baseUrl: "" });

export * from "./generated";

// Live updates arrive as "changed" pings over Server-Sent Events.
export function subscribe(onChange: () => void): () => void {
  const events = new EventSource("/api/events");
  events.addEventListener("changed", onChange);
  return () => events.close();
}
