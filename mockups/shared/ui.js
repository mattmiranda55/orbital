// Small formatting helpers shared by the mockup screens.

// A colour token from theme.css, for canvas and three.js code that can't use var().
export const cssVar = (name) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();

export const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);

const pad = (n) => String(n).padStart(2, "0");

// "T−09:31:12"; hours keep counting past a day ("T−52:11:09") so the clock keeps its shape,
// switching to days only from 100 h. After NET: "T+00:00:12".
export function countdown(net, nowMs = Date.now()) {
  let s = Math.round((new Date(net).getTime() - nowMs) / 1000);
  const sign = s >= 0 ? "T−" : "T+";
  s = Math.abs(s);
  const hrs = Math.floor(s / 3600);
  if (hrs >= 100) return `${sign}${Math.floor(hrs / 24)}d ${pad(hrs % 24)}h`;
  return `${sign}${pad(hrs)}:${pad(Math.floor((s % 3600) / 60))}:${pad(s % 60)}`;
}

// Fills every [data-net] element with the seven-segment clock markup theme.css expects.
export function tickClocks(root = document) {
  const run = () => root.querySelectorAll("[data-net]").forEach((el) => {
    const text = countdown(el.dataset.net);
    const digits = text.slice(2);
    el.setAttribute("aria-label", text);
    el.innerHTML = `<span class="pfx" aria-hidden="true">${text.slice(0, 2)}</span><span class="digits" aria-hidden="true" data-ghost="${digits.replace(/\d/g, "8")}">${digits}</span>`;
  });
  run();
  return setInterval(run, 1000);
}

export function timeAgo(iso) {
  const m = Math.round((Date.now() - new Date(iso).getTime()) / 60000);
  if (m < 60) return `${m} min ago`;
  const hrs = Math.round(m / 60);
  if (hrs < 24) return `${hrs} h ago`;
  return `${Math.round(hrs / 24)} d ago`;
}

// NET shown at the precision LL2 gives: minute -> time, day -> date only, month -> month only
export function netLabel(launch, tz) {
  const d = new Date(launch.net);
  const opts = { timeZone: tz };
  if (launch.net_precision === "Month") return d.toLocaleDateString("en-US", { ...opts, month: "long", year: "numeric" });
  if (launch.net_precision === "Day") return d.toLocaleDateString("en-US", { ...opts, weekday: "short", month: "short", day: "numeric" });
  return d.toLocaleString("en-US", { ...opts, weekday: "short", month: "short", day: "numeric", hour: "numeric", minute: "2-digit", timeZoneName: "short" });
}

export function dayGroup(iso) {
  const d = new Date(iso);
  const today = new Date();
  const diff = Math.round((new Date(d.toDateString()) - new Date(today.toDateString())) / 86400e3);
  if (diff === 0) return "Today";
  if (diff === 1) return "Tomorrow";
  return d.toLocaleDateString("en-US", { weekday: "long", month: "short", day: "numeric" });
}

// ISO 8601 duration ("-PT38M", "PT1M12S", "PT1H1M") -> signed seconds from T0
export function relSeconds(iso) {
  const m = iso.match(/^(-)?PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?$/);
  if (!m) return NaN;
  const [, neg, H = 0, M = 0, S = 0] = m;
  return (neg ? -1 : 1) * (+H * 3600 + +M * 60 + +S);
}

// -> "T−38:00" / "T+01:12" / "T+1:01:00"
export function relTime(iso) {
  const s = relSeconds(iso);
  if (Number.isNaN(s)) return iso;
  if (s === 0) return "T0";
  const a = Math.abs(s), H = Math.floor(a / 3600), M = Math.floor((a % 3600) / 60), S = a % 60;
  const body = H ? `${H}:${pad(M)}:${pad(S)}` : `${pad(M)}:${pad(S)}`;
  return `${s < 0 ? "T−" : "T+"}${body}`;
}

export function ordinal(n) {
  const s = ["th", "st", "nd", "rd"], v = n % 100;
  return n + (s[(v - 20) % 10] || s[v] || s[0]);
}

export const initials = (name) => name.split(/\s+/).map((w) => w[0]).join("").slice(0, 2).toUpperCase();
