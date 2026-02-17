export function getInitDataRaw() {
  const tg = window.Telegram?.WebApp;
  const raw = tg?.initData || "";

  if (raw) return raw;

  const params = new URLSearchParams(window.location.search);
  return params.get("initData") || "";
}

export async function fetchJson(url, options = {}) {
  const res = await fetch(url, {
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...(options.headers || {}),
    },
    ...options,
  });

  if (!res.ok) {
    const txt = await res.text().catch(() => "");
    throw new Error(txt || `${res.status} ${res.statusText}`);
  }

  return res.json();
}

export async function authByInitData() {
  const raw = getInitDataRaw();
  if (!raw) throw new Error("нет initData из Telegram");
  return fetchJson(`/api/auth?initData=${encodeURIComponent(raw)}`);
}

export async function getStudent(tgId) {
  return fetchJson(`/api/students/${tgId}`);
}
