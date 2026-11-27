// =====================================================================
// MapView : carte simplifiée (projection de Mercator) dessinée sur un <canvas>.
// Sans dépendance externe, fonctionne hors-ligne.
//
//  - fond : côtes simplifiées (data/land.json, Natural Earth 110m) + graticule
//  - zoom molette / boutons, déplacement par glisser
//  - la carte se répète en longitude (le monde "boucle")
//  - les onglets dessinent leurs propres couches via view.addLayer(fn)
//
// Coordonnées monde : x = longitude (radians), y = Mercator(lat) (radians).
// En Mercator, une loxodromie (cap constant) est une droite.
// =====================================================================
const DEG = Math.PI / 180;
const MAX_LAT = 85.05;
const MAX_Y = mercY(MAX_LAT);
const MIN_K = 60;      // pixels par radian
const MAX_K = 80000;

function mercY(latDeg) {
  const lat = Math.max(-MAX_LAT, Math.min(MAX_LAT, latDeg)) * DEG;
  return Math.log(Math.tan(Math.PI / 4 + lat / 2));
}
function mercLat(y) { return (2 * Math.atan(Math.exp(y)) - Math.PI / 2) / DEG; }

export class MapView {
  /**
   * @param {HTMLCanvasElement} canvas
   * @param {object} opts
   *   land    : tableau d'anneaux [[lon,lat],...]
   *   hit(sx, sy)            -> handle | null  (élément déplaçable sous le curseur)
   *   onDrag(handle, lon, lat)
   *   onDragEnd(handle)
   *   onClick(lon, lat)      lon dans [-180,180]
   *   onMove(lon, lat)       position du curseur (pour une barre de statut)
   */
  constructor(canvas, opts = {}) {
    this.canvas = canvas;
    this.ctx = canvas.getContext('2d');
    this.land = opts.land ?? [];
    this.opts = opts;
    this.layers = [];
    this.cx = 0;                 // centre (radians de longitude)
    this.cy = mercY(30);         // centre (Mercator)
    this.k = 140;                // pixels par radian
    this.w = 0; this.h = 0; this.dpr = 1;
    this._frame = 0;

    this._bindEvents();
    this._ro = new ResizeObserver(() => this.resize());
    this._ro.observe(canvas);
    this.resize();
  }

  // ---------- API publique ----------
  addLayer(fn) { this.layers.push(fn); }

  /** lon (degrés, éventuellement hors [-180,180]), lat (degrés) -> [px, py] */
  project(lonDeg, latDeg) {
    return [
      this.w / 2 + (lonDeg * DEG - this.cx) * this.k,
      this.h / 2 - (mercY(latDeg) - this.cy) * this.k,
    ];
  }

  /** [px, py] -> { lon, lat } (lon non normalisée) */
  unproject(px, py) {
    return {
      lon: (this.cx + (px - this.w / 2) / this.k) / DEG,
      lat: mercLat(this.cy - (py - this.h / 2) / this.k),
    };
  }

  /** Décalages de longitude (degrés) à dessiner pour couvrir la vue : [-360, 0, 360]... */
  wrapOffsets() {
    const left = this.unproject(0, 0).lon;
    const right = this.unproject(this.w, 0).lon;
    const first = Math.floor((left + 180) / 360);
    const last = Math.floor((right + 180) / 360);
    const out = [];
    for (let i = first - 1; i <= last + 1; i++) out.push(i * 360);
    // La géométrie "de base" est autour de 0 : les décalages sont donc des multiples de 360.
    return out.filter((o) => Math.abs(o) <= 360 * 3);
  }

  /** Cadre la vue sur une boîte (degrés ; lon non normalisée possible). */
  fitBounds(minLon, maxLon, minLat, maxLat, padding = 0.15) {
    const spanX = Math.max((maxLon - minLon) * DEG, 0.01);
    const y1 = mercY(minLat), y2 = mercY(maxLat);
    const spanY = Math.max(Math.abs(y2 - y1), 0.01);
    const kx = this.w / (spanX * (1 + 2 * padding));
    const ky = this.h / (spanY * (1 + 2 * padding));
    this.k = clamp(Math.min(kx, ky), MIN_K, MAX_K);
    this.cx = ((minLon + maxLon) / 2) * DEG;
    this.cy = (y1 + y2) / 2;
    this._clampView();
    this.requestDraw();
  }

  zoomBy(factor, px = this.w / 2, py = this.h / 2) {
    const before = this.unproject(px, py);
    this.k = clamp(this.k * factor, MIN_K, MAX_K);
    // garde le point sous le curseur fixe
    this.cx = before.lon * DEG - (px - this.w / 2) / this.k;
    this.cy = mercY(before.lat) + (py - this.h / 2) / this.k;
    this._clampView();
    this.requestDraw();
  }

  resize() {
    const rect = this.canvas.getBoundingClientRect();
    if (rect.width === 0 || rect.height === 0) return; // onglet masqué
    this.dpr = window.devicePixelRatio || 1;
    this.w = rect.width;
    this.h = rect.height;
    this.canvas.width = Math.round(rect.width * this.dpr);
    this.canvas.height = Math.round(rect.height * this.dpr);
    this.requestDraw();
  }

  requestDraw() {
    if (this._frame) return;
    this._frame = requestAnimationFrame(() => { this._frame = 0; this.draw(); });
  }

  destroy() { this._ro.disconnect(); }

  // ---------- Dessin ----------
  draw() {
    if (!this.w) return;
    const ctx = this.ctx;
    ctx.setTransform(this.dpr, 0, 0, this.dpr, 0, 0);
    ctx.fillStyle = '#e8f4fa';
    ctx.fillRect(0, 0, this.w, this.h);

    const offsets = this.wrapOffsets();
    this._drawLand(ctx, offsets);
    this._drawGraticule(ctx);
    for (const layer of this.layers) {
      ctx.save();
      layer(ctx, this, offsets);
      ctx.restore();
    }
  }

  _drawLand(ctx, offsets) {
    ctx.fillStyle = '#eee9d8';
    ctx.strokeStyle = '#b5ad92';
    ctx.lineWidth = 0.8;
    for (const off of offsets) {
      for (const ring of this.land) {
        ctx.beginPath();
        for (let i = 0; i < ring.length; i++) {
          const [px, py] = this.project(ring[i][0] + off, ring[i][1]);
          if (i === 0) ctx.moveTo(px, py); else ctx.lineTo(px, py);
        }
        ctx.closePath();
        ctx.fill();
        ctx.stroke();
      }
    }
  }

  _drawGraticule(ctx) {
    const tl = this.unproject(0, 0);
    const br = this.unproject(this.w, this.h);
    const steps = [1 / 60, 0.1, 0.25, 0.5, 1, 2, 5, 10, 15, 30, 45, 90];
    // un trait tous les ~70 px minimum
    const degPerPx = (br.lon - tl.lon) / this.w;
    const step = steps.find((s) => s / degPerPx >= 70) ?? 90;

    ctx.lineWidth = 1;
    ctx.strokeStyle = 'rgba(10,37,64,0.14)';
    ctx.fillStyle = 'rgba(10,37,64,0.65)';
    ctx.font = '11px system-ui, sans-serif';

    // méridiens
    ctx.textBaseline = 'top';
    ctx.textAlign = 'left';
    for (let lon = Math.floor(tl.lon / step) * step; lon <= br.lon; lon += step) {
      const [px] = this.project(lon, 0);
      ctx.beginPath(); ctx.moveTo(px, 0); ctx.lineTo(px, this.h); ctx.stroke();
      ctx.fillText(lonLabel(lon, step), px + 3, this.h - 16);
    }
    // parallèles
    const latMin = Math.max(-MAX_LAT, br.lat), latMax = Math.min(MAX_LAT, tl.lat);
    ctx.textBaseline = 'bottom';
    for (let lat = Math.floor(latMin / step) * step; lat <= latMax; lat += step) {
      const [, py] = this.project(0, lat);
      ctx.beginPath(); ctx.moveTo(0, py); ctx.lineTo(this.w, py); ctx.stroke();
      ctx.fillText(latLabel(lat, step), 4, py - 2);
    }
    // équateur
    const [, ey] = this.project(0, 0);
    ctx.strokeStyle = 'rgba(10,37,64,0.3)';
    ctx.beginPath(); ctx.moveTo(0, ey); ctx.lineTo(this.w, ey); ctx.stroke();
  }

  // ---------- Interaction ----------
  _bindEvents() {
    const c = this.canvas;
    let drag = null; // { type: 'pan'|'handle', ... }

    const pos = (e) => {
      const r = c.getBoundingClientRect();
      return [e.clientX - r.left, e.clientY - r.top];
    };

    c.addEventListener('pointerdown', (e) => {
      if (e.button !== 0) return;
      const [px, py] = pos(e);
      c.setPointerCapture(e.pointerId);
      const handle = this.opts.hit?.(px, py) ?? null;
      drag = handle
        ? { type: 'handle', handle, moved: false }
        : { type: 'pan', px, py, cx: this.cx, cy: this.cy, moved: false, startX: px, startY: py };
    });

    c.addEventListener('pointermove', (e) => {
      const [px, py] = pos(e);
      const ll = this.unproject(px, py);
      this.opts.onMove?.(ll.lon, ll.lat);

      if (!drag) {
        c.classList.toggle('on-handle', !!this.opts.hit?.(px, py));
        return;
      }
      if (drag.type === 'handle') {
        drag.moved = true;
        this.opts.onDrag?.(drag.handle, ll.lon, ll.lat);
      } else {
        if (Math.hypot(px - drag.startX, py - drag.startY) > 3) {
          drag.moved = true;
          c.classList.add('dragging');
        }
        this.cx = drag.cx - (px - drag.px) / this.k;
        this.cy = drag.cy + (py - drag.py) / this.k;
        this._clampView();
        this.requestDraw();
      }
    });

    const end = (e) => {
      if (!drag) return;
      const [px, py] = pos(e);
      c.classList.remove('dragging');
      if (drag.type === 'handle') {
        this.opts.onDragEnd?.(drag.handle);
      } else if (!drag.moved) {
        const ll = this.unproject(px, py);
        this.opts.onClick?.(ll.lon, ll.lat);
      }
      drag = null;
    };
    c.addEventListener('pointerup', end);
    c.addEventListener('pointercancel', () => { drag = null; c.classList.remove('dragging'); });

    c.addEventListener('wheel', (e) => {
      e.preventDefault();
      const [px, py] = pos(e);
      this.zoomBy(Math.exp(-e.deltaY * 0.0015), px, py);
    }, { passive: false });
  }

  _clampView() {
    this.cy = clamp(this.cy, -MAX_Y, MAX_Y);
  }
}

function clamp(v, lo, hi) { return Math.max(lo, Math.min(hi, v)); }

function lonLabel(lon, step) {
  let l = ((lon + 180) % 360 + 360) % 360 - 180;
  return `${fmtAngle(Math.abs(l), step)}${l < 0 ? 'W' : l > 0 ? 'E' : ''}`;
}
function latLabel(lat, step) {
  return `${fmtAngle(Math.abs(lat), step)}${lat < 0 ? 'S' : lat > 0 ? 'N' : ''}`;
}
function fmtAngle(deg, step) {
  if (step >= 1) return `${Math.round(deg)}°`;
  const d = Math.floor(deg + 1e-9);
  const m = (deg - d) * 60;
  return `${d}°${m.toFixed(step < 0.1 ? 1 : 0).padStart(2, '0')}'`;
}
