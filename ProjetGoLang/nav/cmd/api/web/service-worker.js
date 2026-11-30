const COASTAL_MAP_CACHE = 'navpermis-coastal-map-v1';
const COASTAL_MAP_LAYER = 'GEOGRAPHICALGRIDSYSTEMS.COASTALMAPS';

self.addEventListener('install', (event) => {
  event.waitUntil(self.skipWaiting());
});

self.addEventListener('activate', (event) => {
  event.waitUntil((async () => {
    const cacheNames = await caches.keys();
    await Promise.all(cacheNames
      .filter((name) => name.startsWith('navpermis-coastal-map-') && name !== COASTAL_MAP_CACHE)
      .map((name) => caches.delete(name)));
    await self.clients.claim();
  })());
});

self.addEventListener('fetch', (event) => {
  const request = event.request;
  const url = new URL(request.url);
  if (request.method !== 'GET'
    || url.hostname !== 'data.geopf.fr'
    || url.pathname !== '/wmts'
    || url.searchParams.get('LAYER') !== COASTAL_MAP_LAYER) {
    return;
  }

  event.respondWith((async () => {
    let cache;
    try {
      cache = await caches.open(COASTAL_MAP_CACHE);
      const cached = await cache.match(request);
      if (cached) return cached;
    } catch (error) {
      console.warn('Lecture du cache des cartes impossible :', error);
      return fetch(request);
    }

    const response = await fetch(request);
    if (response.ok || response.type === 'opaque') {
      try {
        await cache.put(request, response.clone());
      } catch (error) {
        console.warn('Écriture du cache des cartes impossible :', error);
      }
    }
    return response;
  })());
});
