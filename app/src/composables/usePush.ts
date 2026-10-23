import { ref } from "vue";
import { isPlatform } from "@ionic/vue";

// one subscription per device covers every launch and docking; shared so both header bells agree
export const pushEnabled = ref(false);

// iOS only exposes PushManager to a web app installed to the home screen
export function pushBlocker() {
  if (import.meta.env.DEV) return "Push needs the service worker: run `npm run build` and `npm run preview`.";
  if (isPlatform("ios") && !isPlatform("pwa")) return "Add Orbital to your Home Screen (Share, then Add to Home Screen), open it from there, then tap the bell.";
  if (!("PushManager" in window)) return "This browser doesn't support web push.";
  return "";
}

export async function refreshPushState() {
  if (pushBlocker()) return;
  const registration = await navigator.serviceWorker.ready;
  pushEnabled.value = Boolean(await registration.pushManager.getSubscription());
}

// VAPID keys travel base64url-encoded; PushManager wants the raw bytes
function keyBytes(base64url: string) {
  const base64 = (base64url + "=".repeat((4 - (base64url.length % 4)) % 4)).replace(/-/g, "+").replace(/_/g, "/");
  return Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
}

async function send(method: string, body: object) {
  const res = await fetch("/api/push/subscriptions", {
    method,
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new Error(`${method} /api/push/subscriptions failed: ${res.status}`);
}

// must run from a user tap: iOS only shows the permission prompt in response to one
export async function enablePush() {
  if ((await Notification.requestPermission()) !== "granted") return false;

  const { public_key } = await (await fetch("/api/push/key")).json();
  if (!public_key) throw new Error("The server has no VAPID_PUBLIC_KEY set");

  const registration = await navigator.serviceWorker.ready;
  const subscription = await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(public_key) });
  const encoding = PushManager.supportedContentEncodings.includes("aes128gcm") ? "aes128gcm" : "aesgcm";
  await send("POST", { ...subscription.toJSON(), content_encoding: encoding });

  pushEnabled.value = true;
  return true;
}

export async function disablePush() {
  const registration = await navigator.serviceWorker.ready;
  const subscription = await registration.pushManager.getSubscription();
  if (subscription) {
    await send("DELETE", { endpoint: subscription.endpoint });
    await subscription.unsubscribe();
  }
  pushEnabled.value = false;
}
