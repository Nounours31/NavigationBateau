// Chargement paresseux de Leaflet (embarqué dans web/vendor/leaflet, aucun CDN).
// Leaflet n'est chargé que si un onglet en a besoin.
let pending = null;

export function loadLeaflet() {
  if (window.L) return Promise.resolve(window.L);
  pending ??= new Promise((resolve, reject) => {
    const css = document.createElement('link');
    css.rel = 'stylesheet';
    css.href = '/vendor/leaflet/leaflet.css';
    document.head.appendChild(css);

    const script = document.createElement('script');
    script.src = '/vendor/leaflet/leaflet.js';
    script.onload = () => resolve(window.L);
    script.onerror = () => { pending = null; reject(new Error('Leaflet introuvable (/vendor/leaflet/leaflet.js)')); };
    document.head.appendChild(script);
  });
  return pending;
}
