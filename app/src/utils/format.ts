// for canvas and three.js code that can't use var()
export const cssVar = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();

export const userTz = Intl.DateTimeFormat().resolvedOptions().timeZone;

const pad = (n: number) => String(n).padStart(2, "0");

// hours keep counting past a day so the clock keeps its shape; days only from 100 h
export function countdown(net: string, nowMs: number) {
  let s = Math.round((new Date(net).getTime() - nowMs) / 1000);
  const sign = s >= 0 ? "T−" : "T+";
  s = Math.abs(s);
  const hrs = Math.floor(s / 3600);
  if (hrs >= 100) return `${sign}${Math.floor(hrs / 24)}d ${pad(hrs % 24)}h`;
  return `${sign}${pad(hrs)}:${pad(Math.floor((s % 3600) / 60))}:${pad(s % 60)}`;
}

// LL2 status abbrevs that mean the launch has a result
export const isFinished = (statusAbbrev: string) => ["Success", "Failure", "Partial Failure", "Payload Deployed"].includes(statusAbbrev);

export function timeAgo(iso: string) {
  const m = Math.round((Date.now() - new Date(iso).getTime()) / 60000);
  if (m < 60) return `${m} min ago`;
  const hrs = Math.round(m / 60);
  if (hrs < 24) return `${hrs} h ago`;
  return `${Math.round(hrs / 24)} d ago`;
}

// LL2 net_precision -> how much of the NET is worth showing; Quarter, Half, Year etc. fall to month
export function precisionLevel(precision: string) {
  if (["Second", "Minute", "Hour"].includes(precision)) return "time";
  if (["Day", "Week"].includes(precision) || /^(Morning|Afternoon)/.test(precision)) return "day";
  return "month";
}

export function netLabel(net: string, precision: string, tz: string) {
  const d = new Date(net);
  const opts = { timeZone: tz };
  const level = precisionLevel(precision);
  if (level === "month") return d.toLocaleDateString("en-US", { ...opts, month: "long", year: "numeric" });
  if (level === "day") return d.toLocaleDateString("en-US", { ...opts, weekday: "short", month: "short", day: "numeric" });
  return d.toLocaleString("en-US", { ...opts, weekday: "short", month: "short", day: "numeric", hour: "numeric", minute: "2-digit", timeZoneName: "short" });
}

export const clockTime = (iso: string) => new Date(iso).toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" });

export function dayGroup(iso: string) {
  const d = new Date(iso);
  const today = new Date();
  const diff = Math.round((new Date(d.toDateString()).getTime() - new Date(today.toDateString()).getTime()) / 86400e3);
  if (diff === 0) return "Today";
  if (diff === 1) return "Tomorrow";
  return d.toLocaleDateString("en-US", { weekday: "long", month: "short", day: "numeric" });
}

// ISO 8601 duration ("-PT38M", "PT1H1M", LL2's liftoff "P0D") -> signed seconds from T0
export function relSeconds(iso: string) {
  const m = iso.match(/^(-)?P(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?$/);
  if (!m) return NaN;
  const [, neg, D = 0, H = 0, M = 0, S = 0] = m;
  return (neg ? -1 : 1) * (+D * 86400 + +H * 3600 + +M * 60 + +S);
}

export function relTime(iso: string) {
  const s = relSeconds(iso);
  if (Number.isNaN(s)) return iso;
  if (s === 0) return "T0";
  const a = Math.abs(s), H = Math.floor(a / 3600), M = Math.floor((a % 3600) / 60), S = a % 60;
  const body = H ? `${H}:${pad(M)}:${pad(S)}` : `${pad(M)}:${pad(S)}`;
  return `${s < 0 ? "T−" : "T+"}${body}`;
}

export function ordinal(n: number) {
  const s = ["th", "st", "nd", "rd"], v = n % 100;
  return n + (s[(v - 20) % 10] || s[v] || s[0]);
}

// stable per-person tint for avatar stand-ins until astronaut photos are proxied
export const toneFor = (id: number) => `${4 + ((id * 37) % 30)}%`;

export const initials =(name: string) => name.split(/\s+/).map((w) => w[0]).join("").slice(0, 2).toUpperCase();

export const thousands = (n: number) => n.toLocaleString("en-US");
