// Omnia Clinical Edge Service Worker (static shell only — never caches clinical API responses).
const CACHE_NAME = 'omnia-edge-static-v1';

self.addEventListener('install', (event) => {
    event.waitUntil(self.skipWaiting());
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((keys) =>
                Promise.all(keys.filter((k) => k !== CACHE_NAME).map((k) => caches.delete(k))),
            )
            .then(() => self.clients.claim()),
    );
});

self.addEventListener('fetch', (event) => {
    const req = event.request;
    if (req.method !== 'GET') return;
    const url = new URL(req.url);
    if (url.origin !== self.location.origin) return;

    // Cache-first only for immutable hashed build assets and brand images.
    const isStatic = url.pathname.startsWith('/build/assets/') || url.pathname.startsWith('/images/');
    if (!isStatic) return;

    event.respondWith(
        caches.open(CACHE_NAME).then(async (cache) => {
            const cached = await cache.match(req);
            if (cached) return cached;
            const fresh = await fetch(req);
            if (fresh && fresh.ok) {
                cache.put(req, fresh.clone());
            }
            return fresh;
        }),
    );
});
