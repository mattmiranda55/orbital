/// <reference lib="webworker" />
import { clientsClaim } from 'workbox-core';
import { ExpirationPlugin } from 'workbox-expiration';
import { cleanupOutdatedCaches, createHandlerBoundToURL, precacheAndRoute } from 'workbox-precaching';
import { NavigationRoute, registerRoute } from 'workbox-routing';
import { CacheFirst, NetworkFirst } from 'workbox-strategies';

declare let self: ServiceWorkerGlobalScope;

precacheAndRoute(self.__WB_MANIFEST);
cleanupOutdatedCaches();
self.skipWaiting();
clientsClaim();

// every in-app URL is the same SPA shell
registerRoute(new NavigationRoute(createHandlerBoundToURL('index.html'), { denylist: [/^\/api\//] }));

// signed thumbnail URLs and the station model never change content, so cache first; registered before the /api rule
registerRoute(
  ({ url }) => url.pathname.startsWith('/api/thumb') || url.pathname.startsWith('/models/'),
  new CacheFirst({ cacheName: 'media', plugins: [new ExpirationPlugin({ maxEntries: 400, maxAgeSeconds: 60 * 86400 })] }),
);

// fresh data when the tailnet is up, the last good copy when it isn't
registerRoute(({ url }) => url.pathname.startsWith('/api/'), new NetworkFirst({ cacheName: 'api', networkTimeoutSeconds: 4 }));

// iOS revokes a subscription whose pushes don't show a notification, so every push shows one; the tag replaces the launch's older one
self.addEventListener('push', (event) => {
  const { title, body, url, tag } = event.data!.json();
  event.waitUntil(self.registration.showNotification(title, { body, tag, icon: '/pwa-192x192.png', data: { url } }));
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const url = event.notification.data.url;
  event.waitUntil((async () => {
    const [open] = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    if (!open) {
      await self.clients.openWindow(url);
      return;
    }
    await open.focus();
    await open.navigate(url);
  })());
});
