// =====================================================================
// Onglet Navigation : saisie de points, calcul orthodromique + loxodromique
// (API Go /api/navigation -> navapi) et affichage sur une carte simplifiée.
// =====================================================================
import { postJSON } from '../lib/api.js';
import { MapView } from '../lib/map.js';
import {
  wrapDelta, normLon, dmToDeg, degToDm,
  fmtLat, fmtLon, fmtPos, fmtCap, fmtNm, fmtKm,
} from '../lib/geo.js';

const MAX_LAT = 89.5;     // doit rester cohérent avec cmd/api/navigation.go
const MAX_CLICK_LAT = 85; // limite de la carte Mercator

const EXAMPLES = {
  'Brest → New York': [[48.383, -4.495], [40.713, -74.006]],
  'Tokyo → San Francisco (antiméridien)': [[35.68, 139.69], [37.77, -122.42]],
  'Le Cap → Sydney': [[-33.92, 18.42], [-33.87, 151.21]],
  'Lorient → Fort-de-France → Colón': [[47.75, -3.37], [14.6, -61.07], [9.36, -79.9]],
};

const COLORS = { ortho: '#1d4ed8', loxo: '#ea580c', marker: '#0a2540' };

const letter = (i) => (i < 26 ? String.fromCharCode(65 + i) : String(i + 1));

export default {
  id: 'navigation',
  title: 'Navigation',

  mount(container) {
    this._view = createNavigationView(container);
  },
  onShow() { this._view?.onShow(); },
};

function createNavigationView(container) {
  // ---------------- État ----------------
  /** points saisis : { lat, lon } en degrés décimaux, ou { lat:null, lon:null } si incomplet */
  let points = [emptyPoint(), emptyPoint()];
  let result = null;      // dernière réponse de l'API (chemins "dépliés" en longitude)
  let error = '';
  let calcSeq = 0;
  let calcTimer = 0;
  let fitPending = false;
  const layers = { ortho: true, loxo: true, waypoints: true };

  // ---------------- DOM ----------------
  container.innerHTML = `
    <div class="nav-layout">
      <div class="side">
        <div class="card">
          <h2>Navigation</h2>
          <p class="subtitle">Saisissez des points (ou cliquez sur la carte) pour comparer route orthodromique et loxodromique.</p>
          <div class="field" style="margin-bottom:0.8rem">
            <label for="nav-examples">Exemples</label>
            <select id="nav-examples"><option value="">— choisir un exemple —</option></select>
          </div>
          <div id="nav-rows"></div>
          <div class="btn-row">
            <button class="btn secondary" id="nav-add" type="button">+ Point</button>
            <button class="btn secondary" id="nav-clear" type="button">Effacer</button>
            <button class="btn" id="nav-calc" type="button">Calculer</button>
          </div>
          <div class="layers">
            <label><input type="checkbox" data-layer="ortho" checked><span class="swatch ortho"></span> Orthodromie</label>
            <label><input type="checkbox" data-layer="loxo" checked><span class="swatch loxo"></span> Loxodromie</label>
            <label><input type="checkbox" data-layer="waypoints" checked> Points à 25/50/75 %</label>
          </div>
          <div class="error" id="nav-error" hidden></div>
        </div>
        <div id="nav-results"></div>
      </div>

      <div class="card map-card">
        <div class="map-wrap">
          <canvas id="nav-canvas"></canvas>
          <div class="map-help">Clic : ajouter un point · Glisser un point : le déplacer · Molette : zoom</div>
          <div class="map-tools">
            <button type="button" id="nav-zoom-in" title="Zoom +">+</button>
            <button type="button" id="nav-zoom-out" title="Zoom −">−</button>
            <button type="button" id="nav-fit" title="Cadrer la route">⌖</button>
          </div>
          <div class="map-status" id="nav-status">—</div>
        </div>
      </div>
    </div>`;

  const $ = (sel) => container.querySelector(sel);
  const rowsEl = $('#nav-rows');
  const errorEl = $('#nav-error');
  const resultsEl = $('#nav-results');
  const statusEl = $('#nav-status');

  const examplesEl = $('#nav-examples');
  for (const name of Object.keys(EXAMPLES)) {
    const o = document.createElement('option');
    o.value = name; o.textContent = name;
    examplesEl.appendChild(o);
  }

  // ---------------- Carte ----------------
  const map = new MapView($('#nav-canvas'), {
    land: [],
    hit: (sx, sy) => hitMarker(sx, sy),
    onDrag: (h, lon, lat) => {
      setPoint(h.i, lat, lon);
      scheduleCalc({ fit: false }, 60);
    },
    onDragEnd: () => scheduleCalc({ fit: false }, 0),
    onClick: (lon, lat) => addPointFromMap(lat, lon),
    onMove: (lon, lat) => { statusEl.textContent = `${fmtLat(lat)}   ${fmtLon(normLon(lon))}`; },
  });
  map.addLayer(drawRoute);

  fetch('/data/land.json')
    .then((r) => r.json())
    .then((land) => { map.land = land; map.requestDraw(); })
    .catch((e) => console.warn('fond de carte indisponible :', e));

  // ---------------- Saisie des points ----------------
  function emptyPoint() { return { lat: null, lon: null }; }
  const isValid = (p) => p.lat !== null && p.lon !== null;

  function rowHTML(i) {
    const dms = (field, pos, neg, hint) => `
      <div class="field">
        <label>${field === 'lat' ? 'Latitude' : 'Longitude'}</label>
        <div class="dms" data-field="${field}">
          <input type="number" data-k="d" min="0" max="${field === 'lat' ? 90 : 180}" step="1" placeholder="Deg" aria-label="${hint} degrés">
          <input type="number" data-k="m" min="0" max="59.999" step="any" placeholder="Min" aria-label="${hint} minutes">
          <select data-k="h" aria-label="${hint} hémisphère"><option value="${pos}">${pos}</option><option value="${neg}">${neg}</option></select>
        </div>
      </div>`;
    return `
      <div class="point-badge">${letter(i)}</div>
      ${dms('lat', 'N', 'S', 'Latitude')}
      ${dms('lon', 'E', 'W', 'Longitude')}
      <button class="point-del" type="button" title="Supprimer ce point" ${points.length <= 2 ? 'disabled' : ''}>×</button>`;
  }

  /** Reconstruit toutes les lignes depuis `points`. */
  function renderRows() {
    rowsEl.innerHTML = '';
    points.forEach((p, i) => {
      const row = document.createElement('div');
      row.className = 'point-row';
      row.innerHTML = rowHTML(i);
      rowsEl.appendChild(row);
      writeRow(i);
    });
  }

  /** Recopie points[i] dans les champs de la ligne i. */
  function writeRow(i) {
    const row = rowsEl.children[i];
    if (!row) return;
    const p = points[i];
    for (const field of ['lat', 'lon']) {
      const box = row.querySelector(`.dms[data-field="${field}"]`);
      const v = p[field];
      if (v === null) {
        box.querySelector('[data-k="d"]').value = '';
        box.querySelector('[data-k="m"]').value = '';
        continue;
      }
      const { d, m, neg } = degToDm(v);
      box.querySelector('[data-k="d"]').value = d;
      box.querySelector('[data-k="m"]').value = m;
      box.querySelector('[data-k="h"]').value = field === 'lat' ? (neg ? 'S' : 'N') : (neg ? 'W' : 'E');
    }
    row.classList.remove('invalid');
  }

  /** Lit les champs de la ligne i. Renvoie { lat, lon, touched }. */
  function readRow(i) {
    const row = rowsEl.children[i];
    const out = { touched: false };
    for (const field of ['lat', 'lon']) {
      const box = row.querySelector(`.dms[data-field="${field}"]`);
      const dEl = box.querySelector('[data-k="d"]');
      const mEl = box.querySelector('[data-k="m"]');
      if (dEl.value !== '' || mEl.value !== '') out.touched = true;
      const neg = box.querySelector('[data-k="h"]').value === (field === 'lat' ? 'S' : 'W');
      let v = dmToDeg(parseFloat(dEl.value), parseFloat(mEl.value), neg);
      const limit = field === 'lat' ? MAX_LAT : 180;
      if (v !== null && Math.abs(v) > limit) v = null;
      out[field] = v;
    }
    return out;
  }

  function setPoint(i, lat, lon) {
    points[i] = {
      lat: Math.max(-MAX_CLICK_LAT, Math.min(MAX_CLICK_LAT, lat)),
      lon: normLon(lon),
    };
    writeRow(i);
  }

  function addPointFromMap(lat, lon) {
    let i = points.findIndex((p) => !isValid(p));
    if (i === -1) {
      points.push(emptyPoint());
      i = points.length - 1;
      setPoint(i, lat, lon);
      renderRows();
    } else {
      setPoint(i, lat, lon);
    }
    scheduleCalc({ fit: false }, 0);
  }

  rowsEl.addEventListener('input', onRowEdit);
  rowsEl.addEventListener('change', onRowEdit);
  function onRowEdit(e) {
    const row = e.target.closest('.point-row');
    if (!row) return;
    const i = [...rowsEl.children].indexOf(row);
    const r = readRow(i);
    points[i] = { lat: r.lat, lon: r.lon };
    row.classList.toggle('invalid', r.touched && !isValid(points[i]));
    scheduleCalc({ fit: true }, 350);
  }

  rowsEl.addEventListener('click', (e) => {
    const del = e.target.closest('.point-del');
    if (!del || points.length <= 2) return;
    const row = del.closest('.point-row');
    points.splice([...rowsEl.children].indexOf(row), 1);
    renderRows();
    scheduleCalc({ fit: true }, 0);
  });

  $('#nav-add').addEventListener('click', () => {
    points.push(emptyPoint());
    renderRows();
    rowsEl.lastElementChild.querySelector('input').focus();
  });
  $('#nav-clear').addEventListener('click', () => {
    points = [emptyPoint(), emptyPoint()];
    result = null; error = '';
    examplesEl.value = '';
    renderRows(); renderResults(); renderError(); map.requestDraw();
  });
  $('#nav-calc').addEventListener('click', () => scheduleCalc({ fit: true }, 0));

  examplesEl.addEventListener('change', () => {
    const ex = EXAMPLES[examplesEl.value];
    if (!ex) return;
    points = ex.map(([lat, lon]) => ({ lat, lon }));
    renderRows();
    scheduleCalc({ fit: true }, 0);
  });

  container.querySelectorAll('[data-layer]').forEach((cb) => {
    cb.addEventListener('change', () => { layers[cb.dataset.layer] = cb.checked; map.requestDraw(); });
  });

  $('#nav-zoom-in').addEventListener('click', () => map.zoomBy(1.6));
  $('#nav-zoom-out').addEventListener('click', () => map.zoomBy(1 / 1.6));
  $('#nav-fit').addEventListener('click', fitToContent);

  // ---------------- Calcul (appel API Go) ----------------
  function scheduleCalc({ fit }, delay) {
    fitPending = fitPending || fit;
    clearTimeout(calcTimer);
    calcTimer = setTimeout(calculate, delay);
  }

  async function calculate() {
    const wantFit = fitPending;
    fitPending = false;

    const valid = points.filter(isValid);
    if (valid.length < 2 || valid.length !== points.length) {
      calcSeq++;
      result = null; error = '';
      renderError(); renderResults(); map.requestDraw();
      if (wantFit) fitToContent();
      return;
    }

    const seq = ++calcSeq;
    try {
      const data = await postJSON('/api/navigation', { points });
      if (seq !== calcSeq) return; // réponse périmée
      result = unwrapResult(data);
      error = '';
    } catch (e) {
      if (seq !== calcSeq) return;
      result = null;
      error = e.message;
    }
    renderError(); renderResults(); map.requestDraw();
    if (wantFit) fitToContent();
  }

  /** Points valides avec longitudes "dépliées" (continues d'un point au suivant). */
  function unwrappedPoints() {
    let prev = null;
    return points.map((p) => {
      if (!isValid(p)) return null;
      const lon = prev === null ? p.lon : prev + wrapDelta(p.lon - prev);
      prev = lon;
      return { lat: p.lat, lon };
    });
  }

  /** Rend continues les longitudes des tracés (évite le saut ±180° à l'antiméridien). */
  function unwrapResult(data) {
    const up = unwrappedPoints();
    const unwrap = (path, ref) => {
      let prev = ref;
      return path.map((p) => {
        const lon = prev + wrapDelta(p.lon - prev);
        prev = lon;
        return { lat: p.lat, lon };
      });
    };
    const legs = data.legs.map((leg, i) => {
      const ref = up[i].lon;
      return {
        ...leg,
        ortho: {
          ...leg.ortho,
          path: unwrap(leg.ortho.path, ref),
          waypoints: unwrap(leg.ortho.waypoints, ref),
        },
        loxo: { ...leg.loxo, path: unwrap(leg.loxo.path, ref) },
      };
    });
    return { ...data, legs };
  }

  // ---------------- Dessin sur la carte ----------------
  function drawRoute(ctx, view, offsets) {
    ctx.lineJoin = 'round';
    ctx.lineCap = 'round';

    const strokePath = (path, off) => {
      ctx.beginPath();
      path.forEach((p, k) => {
        const [x, y] = view.project(p.lon + off, p.lat);
        if (k === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
      });
      ctx.stroke();
    };

    for (const off of offsets) {
      if (result) {
        if (layers.loxo) {
          ctx.strokeStyle = COLORS.loxo; ctx.lineWidth = 2.2; ctx.setLineDash([7, 5]);
          result.legs.forEach((leg) => strokePath(leg.loxo.path, off));
        }
        if (layers.ortho) {
          ctx.strokeStyle = COLORS.ortho; ctx.lineWidth = 2.6; ctx.setLineDash([]);
          result.legs.forEach((leg) => strokePath(leg.ortho.path, off));
          if (layers.waypoints) {
            ctx.fillStyle = '#fff';
            result.legs.forEach((leg) => leg.ortho.waypoints.forEach((w) => {
              const [x, y] = view.project(w.lon + off, w.lat);
              ctx.beginPath(); ctx.arc(x, y, 3.5, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
            }));
          }
        }
      }
    }
    ctx.setLineDash([]);

    // marqueurs A, B, C…
    const up = unwrappedPoints();
    ctx.font = 'bold 11px system-ui, sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    for (const off of offsets) {
      up.forEach((p, i) => {
        if (!p) return;
        const [x, y] = view.project(p.lon + off, p.lat);
        ctx.beginPath(); ctx.arc(x, y, 10, 0, Math.PI * 2);
        ctx.fillStyle = COLORS.marker; ctx.fill();
        ctx.lineWidth = 2; ctx.strokeStyle = '#fff'; ctx.stroke();
        ctx.fillStyle = '#fff'; ctx.fillText(letter(i), x, y + 0.5);
      });
    }
  }

  function hitMarker(sx, sy) {
    const up = unwrappedPoints();
    const offsets = map.wrapOffsets();
    for (let i = up.length - 1; i >= 0; i--) {
      if (!up[i]) continue;
      for (const off of offsets) {
        const [x, y] = map.project(up[i].lon + off, up[i].lat);
        if (Math.hypot(x - sx, y - sy) <= 13) return { i };
      }
    }
    return null;
  }

  function fitToContent() {
    const lons = [], lats = [];
    if (result) {
      for (const leg of result.legs) {
        for (const p of [...leg.ortho.path, ...leg.loxo.path]) { lons.push(p.lon); lats.push(p.lat); }
      }
    } else {
      for (const p of unwrappedPoints()) if (p) { lons.push(p.lon); lats.push(p.lat); }
    }
    if (lons.length === 0) return;
    let [minLon, maxLon] = [Math.min(...lons), Math.max(...lons)];
    let [minLat, maxLat] = [Math.min(...lats), Math.max(...lats)];
    if (maxLon - minLon < 3) { const c = (minLon + maxLon) / 2; minLon = c - 1.5; maxLon = c + 1.5; }
    if (maxLat - minLat < 3) { const c = (minLat + maxLat) / 2; minLat = c - 1.5; maxLat = c + 1.5; }
    map.fitBounds(minLon, maxLon, minLat, maxLat);
  }

  // ---------------- Résultats ----------------
  function renderError() {
    errorEl.hidden = !error;
    errorEl.textContent = error;
  }

  const item = (label, value) => `<div class="res-item"><span>${label}</span><strong>${value}</strong></div>`;

  function renderResults() {
    if (!result) { resultsEl.innerHTML = ''; return; }

    const legs = result.legs.map((leg, i) => {
      const pct = leg.loxo.distanceNm > 0 ? (leg.gainNm / leg.loxo.distanceNm) * 100 : 0;
      return `
        <div class="leg-card">
          <h4>${letter(i)} → ${letter(i + 1)}</h4>
          <div class="leg-block ortho">
            <div class="tag">Orthodromie</div>
            <div class="result-grid">
              ${item('Distance', `${fmtNm(leg.ortho.distanceNm)}<br><small>${fmtKm(leg.ortho.distanceKm)}</small>`)}
              ${item('Route initiale', fmtCap(leg.ortho.initialCap))}
              ${item('Route finale', fmtCap(leg.ortho.finalCap))}
            </div>
          </div>
          <div class="leg-block loxo">
            <div class="tag">Loxodromie</div>
            <div class="result-grid">
              ${item('Distance', `${fmtNm(leg.loxo.distanceNm)}<br><small>${fmtKm(leg.loxo.distanceKm)}</small>`)}
              ${item('Route vraie (constante)', fmtCap(leg.loxo.cap))}
              ${item('Gain ortho.', `${fmtNm(leg.gainNm)}<br><small>${pct.toFixed(2)} %</small>`)}
            </div>
          </div>
          <div class="leg-note">Vertex du grand cercle : ${fmtPos(leg.ortho.vertex)}</div>
        </div>`;
    }).join('');

    const total = result.legs.length > 1 ? `
      <div class="leg-card total-card">
        <h4>Total (${result.legs.length} branches)</h4>
        <div class="result-grid">
          ${item('Orthodromie', fmtNm(result.total.orthoNm))}
          ${item('Loxodromie', fmtNm(result.total.loxoNm))}
          ${item('Gain', fmtNm(result.total.gainNm))}
        </div>
      </div>` : '';

    resultsEl.innerHTML = `<div class="card"><h3>Résultats</h3>${legs}${total}</div>`;
  }

  // ---------------- Init ----------------
  renderRows();
  renderResults();

  return {
    onShow() {
      map.resize();
      map.requestDraw();
    },
  };
}
