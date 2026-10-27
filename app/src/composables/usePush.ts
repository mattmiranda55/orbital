import { ref } from "vue";
import { isPlatform } from "@ionic/vue";
import { userTz } from "@/utils/format";

// one subscription per device; shared so the bell and the settings sheet agree
export const pushEnabled = ref(false);
// the server's copy for this device, shaped like its defaults; check preferencesLoaded before showing it
export const preferences = ref({
  reminder: 0,
  liftoff: true,
  result: true,
  schedule: true,
  docking: true,
  muted_providers: [0].slice(0, 0),
  quiet: { enabled: false, start: "22:00", end: "07:00" },
});
export const preferencesLoaded = ref(false);

// iOS only exposes PushManager to a web app installed to the home screen
export function pushBlocker() {
  if (import.meta.env.DEV) return "Push needs the service worker: run `npm run build` and `npm run preview`.";
  if (isPlatform("ios") && !isPlatform("pwa")) return "Add Orbital to your Home Screen (Share, then Add to Home Screen), open it from there, then tap the bell.";
  if (!("PushManager" in window)) return "This browser doesn't support web push.";
  return "";
}

async function currentSubscription() {
  const registration = await navigator.serviceWorker.ready;
  return registration.pushManager.getSubscription();
}

async function send(method: string, body: object) {
  const res = await fetch("/api/push/subscriptions", {
    method,
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`${method} /api/push/subscriptions failed: ${res.status}`);
  return res;
}

// re-registering is idempotent and hands back this device's preferences
async function register(subscription: PushSubscription) {
  const encoding = PushManager.supportedContentEncodings.includes("aes128gcm") ? "aes128gcm" : "aesgcm";
  const res = await send("POST", { ...subscription.toJSON(), content_encoding: encoding, timezone: userTz });
  preferences.value = (await res.json()).preferences;
  preferencesLoaded.value = true;
}

export async function refreshPushState() {
  if (pushBlocker()) return;
  const subscription = await currentSubscription();
  pushEnabled.value = Boolean(subscription);
  if (subscription) await register(subscription);
}

// VAPID keys travel base64url-encoded; PushManager wants the raw bytes
function keyBytes(base64url: string) {
  const base64 = (base64url + "=".repeat((4 - (base64url.length % 4)) % 4)).replace(/-/g, "+").replace(/_/g, "/");
  return Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
}

// must run from a user tap: iOS only shows the permission prompt in response to one
export async function enablePush() {
  if ((await Notification.requestPermission()) !== "granted") return false;

  const { public_key } = await (await fetch("/api/push/key")).json();
  if (!public_key) throw new Error("The server has no VAPID_PUBLIC_KEY set");

  const registration = await navigator.serviceWorker.ready;
  const subscription = await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(public_key) });
  await register(subscription);

  pushEnabled.value = true;
  return true;
}

export async function disablePush() {
  const subscription = await currentSubscription();
  if (subscription) {
    await send("DELETE", { endpoint: subscription.endpoint });
    await subscription.unsubscribe();
  }
  pushEnabled.value = false;
  preferencesLoaded.value = false;
}

export async function savePreferences() {
  const subscription = await currentSubscription();
  const res = await send("PATCH", { endpoint: subscription!.endpoint, timezone: userTz, preferences: preferences.value });
  preferences.value = (await res.json()).preferences;
}
