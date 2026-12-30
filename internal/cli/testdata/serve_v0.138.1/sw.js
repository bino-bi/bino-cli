// bino serve service worker. Generated at startup.
// Cache Storage is shared by every report on this origin, so the cache name
// carries this worker's scope, and only caches of the same scope are removed.
// The version covers the engine and bino's own web files, so either upgrade
// rolls the cache. encodeURIComponent leaves no ':' in the scope part.
const CACHE_PREFIX = 'bino-serve:' + encodeURIComponent(self.registration.scope) + ':';
const CACHE_NAME = CACHE_PREFIX + 'v0.50.2+7ed4b650fadf';
// Caches of the old scheme were named 'bino-serve-<engine>' and shared by
// all scopes. Removing them can make another report re-fetch its assets
// once, which is cheaper than keeping them on disk forever.
const LEGACY_PREFIX = 'bino-serve-';

const OFFLINE_HTML = '<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">' +
  '<meta name="viewport" content="width=device-width, initial-scale=1"><title>Offline</title>' +
  '<style>body{font-family:system-ui,sans-serif;display:flex;align-items:center;' +
  'justify-content:center;min-height:100vh;margin:0;color:#333}' +
  'main{text-align:center;padding:2rem}h1{font-size:1.5rem}</style></head>' +
  '<body><main><h1>You are offline</h1>' +
  '<p>This report needs a connection. Please reconnect and try again.</p></main></body></html>';

self.addEventListener('install', () => {
  self.skipWaiting();
});

self.addEventListener('activate', (event) => {
  event.waitUntil((async () => {
    const names = await caches.keys();
    const stale = names.filter((name) => name !== CACHE_NAME &&
      (name.startsWith(CACHE_PREFIX) || name.startsWith(LEGACY_PREFIX)));
    await Promise.all(stale.map((name) => caches.delete(name)));
    await self.clients.claim();
  })());
});

self.addEventListener('fetch', (event) => {
  const request = event.request;
  if (request.method !== 'GET') {
    return;
  }
  // Documents are credentialed and Cache-Control: no-store - never cache
  // them. Offline navigations get a friendly fallback page instead.
  if (request.mode === 'navigate') {
    event.respondWith(fetch(request).catch(() => new Response(OFFLINE_HTML, {
      status: 503,
      headers: { 'Content-Type': 'text/html; charset=utf-8' },
    })));
    return;
  }
  const scope = self.registration.scope;
  if (!request.url.startsWith(scope)) {
    return;
  }
  const path = request.url.slice(scope.length);
  // Report data is never cached: it would persist tenant data in durable
  // Cache Storage and grow without bound as content hashes change.
  if (path.startsWith('__bino/data/')) {
    return;
  }
  if (path.startsWith('cdn/') || path.startsWith('__bino/')) {
    event.respondWith((async () => {
      const cache = await caches.open(CACHE_NAME);
      const cached = await cache.match(request);
      if (cached) {
        return cached;
      }
      const response = await fetch(request);
      if (response.ok) {
        cache.put(request, response.clone());
      }
      return response;
    })());
  }
});
