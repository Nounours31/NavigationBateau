// =====================================================================
// Onglet NavPermis : exercices de navigation du permis bateau sur la
// baie de La Trinité-sur-Mer.
//
//  - fonds : OpenStreetMap, bathymétrie SHOM (Litto3D, MNT côtier)
//  - couches : balisage SHOM / OpenSeaMap, toponymie marine, infos portuaires,
//    réglementation, graticule en degrés-minutes
//  - outil "route" : clic sur la carte -> routes vraies et distances (API Go /api/navigation)
//
// POUR AJOUTER UNE COUCHE : l'ajouter dans buildLayers().
// Une route peut être partagée dans l'URL : ?route=47.58,-3.03;47.55,-3.00#navpermis
// =====================================================================
import { postJSON } from '../lib/api.js';
import { loadLeaflet } from '../lib/leaflet.js';
import { normLon, fmtLat, fmtLon, fmtCap } from '../lib/geo.js';

const CENTER = [47.575, -3.02]; // baie de La Trinité-sur-Mer
const ZOOM = 13;
const BLANK = 'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7';
const letter = (i) => (i < 26 ? String.fromCharCode(65 + i) : String(i + 1));

export default {
  id: 'navpermis',
  title: 'NavPermis',
  async mount(container) {
    try {
      this._view = await createPermisView(container);
    } catch (e) {
      container.innerHTML = `<div class="card"><div class="error">${e.message}</div></div>`;
    }
  },
  onShow() { this._view?.onShow(); },
};

// ---------------------------------------------------------------------
// Couches
// ---------------------------------------------------------------------
function buildLayers(L) {
  const shom = (layer, opts = {}) => L.tileLayer(
    'https://services.data.shom.fr/INSPIRE/wmts?service=WMTS&version=1.0.0&request=GetTile'
    + `&layer=${layer}&style=normal&format=image/png&tilematrixset=3857&tilematrix={z}&tilerow={y}&tilecol={x}`,
    { maxNativeZoom: 17, maxZoom: 19, errorTileUrl: BLANK, attribution: '© <a href="https://data.shom.fr">SHOM</a>', ...opts },
  );
  const osm = () => L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxNativeZoom: 19, maxZoom: 19, errorTileUrl: BLANK,
    attribution: '© <a href="https://www.openstreetmap.org/copyright">contributeurs OpenStreetMap</a>',
  });

  const bases = {
    'OpenStreetMap': osm(),
    'Bathymétrie SHOM – Litto3D (sur OSM)': L.layerGroup([
      osm(),
      shom('LITTO3D_BZH_2018_2021_PYR_3857_WMTS', { zIndex: 5 }),
    ]),
    'Bathymétrie SHOM – MNT côtier Morbihan': L.layerGroup([
      osm(),
      shom('MNT_COTIER_MORBIHAN_TANDEM_20m_PBMA_3857_WMTS', { maxNativeZoom: 15, zIndex: 5 }),
    ]),
  };

  const overlays = {
    'Balisage SHOM': shom('BALISAGE_PYR_PNG_3857_WMTS', { zIndex: 10 }),
    'Balisage OpenSeaMap': L.tileLayer('https://tiles.openseamap.org/seamark/{z}/{x}/{y}.png', {
      maxNativeZoom: 18, maxZoom: 19, zIndex: 11, errorTileUrl: BLANK,
      attribution: '© <a href="https://www.openseamap.org">OpenSeaMap</a>',
    }),
    'Toponymie marine SHOM': shom('TOPONYMIE_PYR_PNG_3857_WMTS', { maxNativeZoom: 13, zIndex: 12 }),
    'Informations portuaires SHOM': shom('INFORMATIONS_PORTUAIRES_PYR_PNG_3857_WMTS', { zIndex: 13 }),
    'Réglementation navigation SHOM': shom('REGLEMENTATION_NAVIGATION_PYR_PNG_3857_WMTS', { zIndex: 14, opacity: 0.8 }),
  };

  // Couches actives au démarrage (noms des listes ci-dessus + graticule)
  const defaults = { base: 'OpenStreetMap', overlays: ['Balisage SHOM', 'Toponymie marine SHOM', GRATICULE_NAME] };
  return { bases, overlays, defaults };
}

const GRATICULE_NAME = 'Graticule (degrés-minutes)';
const STORE_KEY = 'navpermis.layers';

// ---------------------------------------------------------------------
// Graticule en degrés-minutes (canvas)
// ---------------------------------------------------------------------
function fmtGrat(deg, stepMin, isLat) {
  const hemi = isLat ? (deg < 0 ? 'S' : 'N') : (deg < 0 ? 'W' : 'E');
  const tenths = Math.round(Math.abs(deg) * 600) / 10; // minutes d'arc, au dixième
  const d = Math.floor(tenths / 60 + 1e-9);
  const m = tenths - d * 60;
  const mTxt = stepMin < 1 ? m.toFixed(1) : String(Math.round(m)).padStart(2, '0');
  return `${d}°${mTxt}'${hemi}`;
}

function createGraticuleClass(L) {
  return L.Layer.extend({
    onAdd(map) {
      this._map = map;
      this._canvas = L.DomUtil.create('canvas', 'permis-graticule leaflet-zoom-hide');
      map.getPane('overlayPane').appendChild(this._canvas);
      map.on('moveend zoomend resize viewreset', this._redraw, this);
      this._redraw();
    },
    onRemove(map) {
      map.off('moveend zoomend resize viewreset', this._redraw, this);
      L.DomUtil.remove(this._canvas);
    },
    _redraw() {
      const map = this._map;
      const size = map.getSize();
      const c = this._canvas;
      const dpr = window.devicePixelRatio || 1;
      c.width = size.x * dpr; c.height = size.y * dpr;
      c.style.width = `${size.x}px`; c.style.height = `${size.y}px`;
      L.DomUtil.setPosition(c, map.containerPointToLayerPoint([0, 0]));
      const ctx = c.getContext('2d');
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

      const b = map.getBounds();
      const ctr = map.getCenter();
      const p0 = map.latLngToContainerPoint(ctr);
      const pxPerDeg = map.latLngToContainerPoint([ctr.lat, ctr.lng + 1]).x - p0.x;
      const stepMin = [0.1, 0.2, 0.5, 1, 2, 5, 10, 30, 60, 120].find((m) => (m / 60) * pxPerDeg >= 90) ?? 120;
      const step = stepMin / 60;
      const sub = stepMin >= 1 ? step / 5 : null; // graduations intermédiaires

      ctx.font = '11px system-ui, sans-serif';
      ctx.lineWidth = 1;
      const halo = (txt, x, y) => {
        ctx.lineWidth = 3; ctx.strokeStyle = 'rgba(255,255,255,0.9)'; ctx.strokeText(txt, x, y);
        ctx.fillStyle = '#0a2540'; ctx.fillText(txt, x, y);
      };

      // Parallèles (latitudes)
      for (let lat = Math.floor(b.getSouth() / step) * step; lat <= b.getNorth(); lat += step) {
        const y = map.latLngToContainerPoint([lat, ctr.lng]).y;
        ctx.strokeStyle = 'rgba(10,37,64,0.35)'; ctx.lineWidth = 1;
        ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(size.x, y); ctx.stroke();
        ctx.textAlign = 'left'; ctx.textBaseline = 'bottom';
        halo(fmtGrat(lat, stepMin, true), 6, y - 2);
      }
      // Méridiens (longitudes)
      for (let lon = Math.floor(b.getWest() / step) * step; lon <= b.getEast(); lon += step) {
        const x = map.latLngToContainerPoint([ctr.lat, lon]).x;
        ctx.strokeStyle = 'rgba(10,37,64,0.35)'; ctx.lineWidth = 1;
        ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, size.y); ctx.stroke();
        ctx.textAlign = 'left'; ctx.textBaseline = 'top';
        halo(fmtGrat(lon, stepMin, false), x + 3, 4);
      }
      // Graduations de bordure (comme sur une carte marine)
      if (sub) {
        ctx.strokeStyle = '#0a2540'; ctx.lineWidth = 1;
        for (let lat = Math.floor(b.getSouth() / sub) * sub; lat <= b.getNorth(); lat += sub) {
          const y = map.latLngToContainerPoint([lat, ctr.lng]).y;
          ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(7, y); ctx.moveTo(size.x, y); ctx.lineTo(size.x - 7, y); ctx.stroke();
        }
        for (let lon = Math.floor(b.getWest() / sub) * sub; lon <= b.getEast(); lon += sub) {
          const x = map.latLngToContainerPoint([ctr.lat, lon]).x;
          ctx.beginPath(); ctx.moveTo(x, size.y); ctx.lineTo(x, size.y - 7); ctx.moveTo(x, 0); ctx.lineTo(x, 7); ctx.stroke();
        }
      }
    },
  });
}

// ---------------------------------------------------------------------
// Échelle en milles nautiques
// ---------------------------------------------------------------------
function createScaleClass(L) {
  return L.Control.extend({
    options: { position: 'bottomleft' },
    onAdd(map) {
      const div = L.DomUtil.create('div', 'permis-scale');
      this._bar = L.DomUtil.create('div', 'bar', div);
      this._label = L.DomUtil.create('span', '', div);
      map.on('move zoom resize', this._update, this);
      this._update();
      return div;
    },
    onRemove(map) { map.off('move zoom resize', this._update, this); },
    _update() {
      const map = this._map;
      const y = map.getSize().y / 2;
      const meters = map.containerPointToLatLng([10, y]).distanceTo(map.containerPointToLatLng([110, y])); // pour 100 px
      const nmPer100px = meters / 1852;
      let best = 0.005;
      for (const c of [0.005, 0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1, 2, 5, 10, 20, 50, 100]) {
        if ((c / nmPer100px) * 100 <= 150) best = c;
      }
      this._bar.style.width = `${(best / nmPer100px) * 100}px`;
      const m = Math.round(best * 1852);
      this._label.textContent = `${best.toLocaleString('fr-FR')} Mn (${m.toLocaleString('fr-FR')} m)`;
    },
  });
}

// ---------------------------------------------------------------------
// Vue
// ---------------------------------------------------------------------
async function createPermisView(container) {
  container.innerHTML = `
    <div class="permis-layout">
      <div class="side">
        <div class="card">
          <h2>NavPermis</h2>
          <p class="subtitle">Baie de La Trinité-sur-Mer · exercices de navigation du permis bateau.</p>

          <h3>Route</h3>
          <p class="note" style="margin-bottom:0.5rem">Cliquez sur la carte pour poser les points A, B, C… (déplaçables à la souris).</p>
          <div class="btn-row" style="margin-top:0">
            <button class="btn" id="pm-tool" type="button" aria-pressed="true">✏ Tracer : activé</button>
            <button class="btn secondary" id="pm-undo" type="button">Annuler le dernier</button>
            <button class="btn secondary" id="pm-clear" type="button">Effacer</button>
          </div>
          <div class="field" style="margin-top:0.7rem; max-width:180px">
            <label for="pm-speed">Vitesse (nœuds)</label>
            <input type="number" id="pm-speed" min="0.1" step="0.1" value="6">
          </div>
          <div class="error" id="pm-error" hidden></div>
        </div>

        <div id="pm-results"></div>

        <div class="card">
          <h3>Position du curseur</h3>
          <div class="cursor-pos" id="pm-cursor">—</div>
          <div class="btn-row"><button class="btn secondary" id="pm-recenter" type="button">Recentrer sur la baie</button></div>
        </div>

        <div class="card legal">
          <h3>Sources et avertissement</h3>
          <p>Cartes d'entraînement uniquement, <strong>à ne pas utiliser pour naviguer</strong>.</p>
          <p>Fonds : © contributeurs OpenStreetMap ; bathymétrie, balisage et toponymie : © SHOM (couches publiques) ;
            balisage : © OpenSeaMap. Les tuiles sont chargées depuis Internet.</p>
          <p>La carte marine officielle du SHOM (avec sondes) est sous licence payante : elle n'est pas incluse.</p>
        </div>
      </div>

      <div class="card map-card">
        <div class="permis-wrap">
          <div id="pm-map" class="permis-map"></div>
          <div class="map-status map-status-top" id="pm-status">—</div>
        </div>
      </div>
    </div>`;

  const L = await loadLeaflet();
  const $ = (s) => container.querySelector(s);
  const el = {
    tool: $('#pm-tool'), undo: $('#pm-undo'), clear: $('#pm-clear'), speed: $('#pm-speed'),
    error: $('#pm-error'), results: $('#pm-results'), cursor: $('#pm-cursor'), status: $('#pm-status'),
    recenter: $('#pm-recenter'),
  };

  // ---------------- Carte ----------------
  const map = L.map($('#pm-map'), { center: CENTER, zoom: ZOOM, maxZoom: 19, zoomControl: true, attributionControl: true });
  const { bases, overlays, defaults } = buildLayers(L);
  const Graticule = createGraticuleClass(L);
  const graticule = new Graticule();
  const allOverlays = { [GRATICULE_NAME]: graticule, ...overlays };

  // Choix des couches mémorisé d'une visite à l'autre ; ?base=0..2 force le fond (utile pour partager / tester).
  let saved = null;
  try { saved = JSON.parse(localStorage.getItem(STORE_KEY)); } catch { /* stockage indisponible */ }
  const baseNames = Object.keys(bases);
  const baseParam = new URLSearchParams(location.search).get('base');
  const baseName = (baseParam !== null && baseNames[Number(baseParam)])
    || (saved?.base in bases ? saved.base : defaults.base);
  const overlayNames = (Array.isArray(saved?.overlays) ? saved.overlays : defaults.overlays).filter((n) => n in allOverlays);
  bases[baseName].addTo(map);
  overlayNames.forEach((n) => allOverlays[n].addTo(map));

  const state = { base: baseName, overlays: new Set(overlayNames) };
  const persist = () => {
    try { localStorage.setItem(STORE_KEY, JSON.stringify({ base: state.base, overlays: [...state.overlays] })); } catch { /* ignoré */ }
  };
  map.on('baselayerchange', (e) => { state.base = e.name; persist(); });
  map.on('overlayadd', (e) => { state.overlays.add(e.name); persist(); });
  map.on('overlayremove', (e) => { state.overlays.delete(e.name); persist(); });

  L.control.layers(bases, allOverlays, { collapsed: false, position: 'topright' }).addTo(map);
  const NauticalScale = createScaleClass(L);
  new NauticalScale().addTo(map);

  map.on('mousemove', (e) => {
    const txt = `${fmtLat(e.latlng.lat)}   ${fmtLon(normLon(e.latlng.lng))}`;
    el.cursor.textContent = txt;
    el.status.textContent = txt;
  });

  // ---------------- Route ----------------
  let points = [];       // [{ lat, lon }]
  let markers = [];
  let tool = true;
  let result = null;
  let error = '';
  let calcSeq = 0;
  let calcTimer = 0;

  const line = L.polyline([], { color: '#c026d3', weight: 3, opacity: 0.9 }).addTo(map);

  function makeMarker(i) {
    const m = L.marker([points[i].lat, points[i].lon], {
      draggable: true,
      icon: L.divIcon({ className: 'permis-marker', html: `<span>${letter(i)}</span>`, iconSize: [26, 26], iconAnchor: [13, 13] }),
      keyboard: false,
    }).addTo(map);
    m.on('drag', () => {
      const ll = m.getLatLng();
      points[i] = { lat: ll.lat, lon: normLon(ll.lng) };
      line.setLatLngs(points.map((p) => [p.lat, p.lon]));
    });
    m.on('dragend', () => scheduleCalc(0));
    return m;
  }

  function rebuildMarkers() {
    markers.forEach((m) => m.remove());
    markers = points.map((_, i) => makeMarker(i));
    line.setLatLngs(points.map((p) => [p.lat, p.lon]));
  }

  map.on('click', (e) => {
    if (!tool) return;
    points.push({ lat: e.latlng.lat, lon: normLon(e.latlng.lng) });
    markers.push(makeMarker(points.length - 1));
    line.setLatLngs(points.map((p) => [p.lat, p.lon]));
    scheduleCalc(0);
  });

  el.tool.addEventListener('click', () => {
    tool = !tool;
    el.tool.textContent = tool ? '✏ Tracer : activé' : '✏ Tracer : désactivé';
    el.tool.setAttribute('aria-pressed', String(tool));
    el.tool.classList.toggle('secondary', !tool);
    map.getContainer().classList.toggle('drawing', tool);
  });
  map.getContainer().classList.add('drawing');

  el.undo.addEventListener('click', () => {
    if (!points.length) return;
    points.pop();
    rebuildMarkers();
    scheduleCalc(0);
  });
  el.clear.addEventListener('click', () => {
    points = [];
    rebuildMarkers();
    scheduleCalc(0);
  });
  el.recenter.addEventListener('click', () => map.setView(CENTER, ZOOM));
  el.speed.addEventListener('input', renderResults);

  function scheduleCalc(delay) {
    clearTimeout(calcTimer);
    calcTimer = setTimeout(calculate, delay);
  }

  async function calculate() {
    if (points.length < 2) {
      calcSeq++;
      result = null; error = '';
      renderError(); renderResults();
      return;
    }
    const seq = ++calcSeq;
    try {
      const data = await postJSON('/api/navigation', { points });
      if (seq !== calcSeq) return;
      result = data; error = '';
    } catch (e) {
      if (seq !== calcSeq) return;
      result = null; error = e.message;
    }
    renderError(); renderResults();
  }

  function renderError() {
    el.error.hidden = !error;
    el.error.textContent = error;
  }

  // ---------------- Résultats ----------------
  const nm2 = (v) => `${v.toLocaleString('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} Mn`;
  function fmtTime(hours) {
    if (!Number.isFinite(hours)) return '—';
    const total = Math.round(hours * 60);
    const h = Math.floor(total / 60), m = total % 60;
    return h ? `${h} h ${String(m).padStart(2, '0')} min` : `${m} min`;
  }

  function renderResults() {
    if (points.length === 0) { el.results.innerHTML = ''; return; }

    const pts = points.map((p, i) => `
      <tr><td><span class="pt-badge">${letter(i)}</span></td>
        <td>${fmtLat(p.lat)}</td><td>${fmtLon(p.lon)}</td></tr>`).join('');

    let legsHTML = '';
    if (result) {
      const v = parseFloat(el.speed.value);
      const rows = result.legs.map((leg, i) => {
        const cap = leg.loxo.cap;
        return `<tr>
          <td>${letter(i)} → ${letter(i + 1)}</td>
          <td><strong>${fmtCap(cap)}</strong><br><small>inverse ${fmtCap((cap + 180) % 360)}</small></td>
          <td><strong>${nm2(leg.loxo.distanceNm)}</strong></td>
          <td>${fmtTime(leg.loxo.distanceNm / v)}</td></tr>`;
      }).join('');
      const total = result.legs.length > 1 ? `
        <tr class="total"><td>Total</td><td></td><td><strong>${nm2(result.total.loxoNm)}</strong></td>
          <td>${fmtTime(result.total.loxoNm / v)}</td></tr>` : '';
      legsHTML = `
        <table class="permis-table">
          <thead><tr><th>Branche</th><th>Route vraie</th><th>Distance</th><th>Durée</th></tr></thead>
          <tbody>${rows}${total}</tbody>
        </table>
        <p class="note">Route vraie (Rv) et distance mesurées sur la route de cap constant (loxodromie), en milles nautiques ;
          durée à ${Number.isFinite(v) ? v : '—'} nœuds.</p>`;
    } else if (points.length === 1) {
      legsHTML = '<p class="note">Posez un deuxième point pour obtenir route et distance.</p>';
    }

    el.results.innerHTML = `
      <div class="card">
        <h3>Points et résultats</h3>
        <table class="permis-table">
          <thead><tr><th></th><th>Latitude</th><th>Longitude</th></tr></thead>
          <tbody>${pts}</tbody>
        </table>
        ${legsHTML}
      </div>`;
  }

  // ---------------- Route passée dans l'URL ----------------
  const param = new URLSearchParams(location.search).get('route');
  if (param) {
    points = param.split(';').map((s) => s.split(',').map(Number)).filter((a) => a.length === 2 && a.every(Number.isFinite))
      .map(([lat, lon]) => ({ lat, lon }));
    rebuildMarkers();
    renderResults();
    scheduleCalc(0);
  }

  return {
    onShow() {
      map.invalidateSize();
    },
  };
}
