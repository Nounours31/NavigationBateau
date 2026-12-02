// =====================================================================
// Onglet NavPermis : exercices de navigation du permis bateau sur la
// baie de La Trinité-sur-Mer.
//
//  - fonds : carte littorale SHOM/IGN, OpenStreetMap, bathymétrie SHOM
//  - couches : balisage SHOM / OpenSeaMap, toponymie marine, infos portuaires,
//    réglementation, graticule en degrés-minutes
//  - route : caps corrigés du vent, de la déclinaison et de la déviation
//  - cap compas : calcul du cap et de la durée avec vent et courant
//  - point : intersection de trois relèvements compas vers des amers connus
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
const RAD = Math.PI / 180;
const EARTH_RADIUS_NM = 3440.065;
const FIX_COLORS = ['#e11d48', '#0284c7', '#16a34a'];
const DEFAULT_SETTINGS = {
  declination: 0,
  deviation: 0,
  bearingDeclination: 0,
  bearingDeviation: 0,
  windDrift: 0,
  windDirection: 0,
  currentDirection: 0,
  currentIntensity: 0,
};

function normalizeBearing(degrees) {
  return ((degrees % 360) + 360) % 360;
}

function correctedHeadings(route, settings) {
  const windAngle = (settings.windDirection - route) * RAD;
  const crosswindSide = Math.sin(windAngle);
  const windCorrection = Math.abs(crosswindSide) < 1e-8
    ? 0
    : Math.sign(crosswindSide) * settings.windDrift;
  const trueHeading = normalizeBearing(route + windCorrection);
  const magneticHeading = normalizeBearing(trueHeading - settings.declination);
  return {
    windCorrection,
    trueHeading,
    magneticHeading,
    compassHeading: normalizeBearing(magneticHeading - settings.deviation),
  };
}

function fixByBearings(observations, settings) {
  const lat0 = observations.reduce((sum, item) => sum + item.lat, 0) / observations.length;
  const lonOrigin = observations[0].lon;
  const referenceLon = lonOrigin + observations.reduce((sum, item) => sum + signedAngle(item.lon - lonOrigin), 0) / observations.length;
  const cosLat = Math.cos(lat0 * RAD);
  const lines = observations.map((item) => {
    const x = EARTH_RADIUS_NM * cosLat * signedAngle(item.lon - referenceLon) * RAD;
    const y = EARTH_RADIUS_NM * (item.lat - lat0) * RAD;
    const trueBearing = normalizeBearing(
      item.bearing + settings.bearingDeclination + settings.bearingDeviation,
    );
    const towardVessel = (trueBearing + 180) * RAD;
    return { x, y, dx: Math.sin(towardVessel), dy: Math.cos(towardVessel) };
  });
  const intersections = [];

  for (let i = 0; i < lines.length; i++) {
    for (let j = i + 1; j < lines.length; j++) {
      const a = lines[i];
      const b = lines[j];
      const determinant = a.dx * b.dy - a.dy * b.dx;
      if (Math.abs(determinant) < Math.sin(RAD)) continue;

      const diffX = b.x - a.x;
      const diffY = b.y - a.y;
      const distanceA = (diffX * b.dy - diffY * b.dx) / determinant;
      const distanceB = (diffX * a.dy - diffY * a.dx) / determinant;
      if (distanceA < -0.05 || distanceB < -0.05) {
        return { error: 'Les relèvements ne convergent pas devant les amers. Vérifiez leurs positions et leurs valeurs.' };
      }
      intersections.push({
        x: a.x + distanceA * a.dx,
        y: a.y + distanceA * a.dy,
      });
    }
  }

  const expectedIntersections = observations.length === 2 ? 1 : 3;
  if (intersections.length !== expectedIntersections) {
    return { error: 'Les relèvements ne délimitent pas une zone d’incertitude fermée. Choisissez des amers mieux répartis.' };
  }
  const x = intersections.reduce((sum, point) => sum + point.x, 0) / intersections.length;
  const y = intersections.reduce((sum, point) => sum + point.y, 0) / intersections.length;
  const lat = lat0 + y / EARTH_RADIUS_NM / RAD;
  const lon = referenceLon + x / (EARTH_RADIUS_NM * cosLat) / RAD;
  const intersectionPoints = intersections.map((point) => ({
    lat: lat0 + point.y / EARTH_RADIUS_NM / RAD,
    lon: normalizeLongitude(referenceLon + point.x / (EARTH_RADIUS_NM * cosLat) / RAD),
  }));
  if (!Number.isFinite(lat) || !Number.isFinite(lon) || Math.abs(lat) > 90
    || intersectionPoints.some((point) => !Number.isFinite(point.lat) || Math.abs(point.lat) > 90 || !Number.isFinite(point.lon))) {
    return { error: 'Le point calculé est invalide.' };
  }
  return {
    point: { lat, lon: normalizeLongitude(lon) },
    intersections: intersectionPoints,
  };
}

function signedAngle(degrees) {
  return ((degrees + 180) % 360 + 360) % 360 - 180;
}

function normalizeLongitude(degrees) {
  return signedAngle(degrees);
}

function destination(point, bearing, distanceNm) {
  const angularDistance = distanceNm / EARTH_RADIUS_NM;
  const startLat = point.lat * RAD;
  const startLon = point.lon * RAD;
  const direction = bearing * RAD;
  const lat = Math.asin(
    Math.sin(startLat) * Math.cos(angularDistance)
    + Math.cos(startLat) * Math.sin(angularDistance) * Math.cos(direction),
  );
  const lon = startLon + Math.atan2(
    Math.sin(direction) * Math.sin(angularDistance) * Math.cos(startLat),
    Math.cos(angularDistance) - Math.sin(startLat) * Math.sin(lat),
  );
  return { lat: lat / RAD, lon: normalizeLongitude(lon / RAD) };
}

function distanceNm(a, b) {
  const lat1 = a.lat * RAD;
  const lat2 = b.lat * RAD;
  const dLat = (b.lat - a.lat) * RAD;
  const dLon = signedAngle(b.lon - a.lon) * RAD;
  const hav = Math.sin(dLat / 2) ** 2
    + Math.cos(lat1) * Math.cos(lat2) * Math.sin(dLon / 2) ** 2;
  return 2 * EARTH_RADIUS_NM * Math.asin(Math.sqrt(Math.min(1, hav)));
}

function initialBearing(a, b) {
  const lat1 = a.lat * RAD;
  const lat2 = b.lat * RAD;
  const deltaLon = signedAngle(b.lon - a.lon) * RAD;
  return normalizeBearing(Math.atan2(
    Math.sin(deltaLon) * Math.cos(lat2),
    Math.cos(lat1) * Math.sin(lat2) - Math.sin(lat1) * Math.cos(lat2) * Math.cos(deltaLon),
  ) / RAD);
}

function calculateCourse(departure, arrival, surfaceSpeed, settings) {
  const distance = distanceNm(departure, arrival);
  if (distance < 0.001) return { error: 'Le départ et l’arrivée doivent être différents.' };

  const routeFond = initialBearing(departure, arrival);
  const routeRadians = routeFond * RAD;
  const currentRadians = settings.currentDirection * RAD;
  const currentAlong = settings.currentIntensity * Math.cos(currentRadians - routeRadians);
  const currentCross = settings.currentIntensity * Math.sin(currentRadians - routeRadians);
  if (Math.abs(currentCross) > surfaceSpeed + 1e-9) {
    return { error: 'Le courant de travers est trop fort pour être compensé à cette vitesse surface.' };
  }

  const waterAlong = Math.sqrt(Math.max(0, surfaceSpeed ** 2 - currentCross ** 2));
  const speedOverGround = waterAlong + currentAlong;
  if (speedOverGround <= 1e-9) {
    return { error: 'Le courant empêche la progression vers le point d’arrivée.' };
  }

  const waterCross = -currentCross;
  const surfaceEast = waterAlong * Math.sin(routeRadians) + waterCross * Math.cos(routeRadians);
  const surfaceNorth = waterAlong * Math.cos(routeRadians) - waterCross * Math.sin(routeRadians);
  const routeSurface = normalizeBearing(Math.atan2(surfaceEast, surfaceNorth) / RAD);
  const groundEast = surfaceEast + settings.currentIntensity * Math.sin(currentRadians);
  const groundNorth = surfaceNorth + settings.currentIntensity * Math.cos(currentRadians);
  const cog = normalizeBearing(Math.atan2(groundEast, groundNorth) / RAD);
  const headings = correctedHeadings(routeSurface, settings);

  return {
    routeFond,
    routeSurface,
    windCorrection: headings.windCorrection,
    trueHeading: headings.trueHeading,
    magneticHeading: headings.magneticHeading,
    compassHeading: headings.compassHeading,
    cog,
    distance,
    surfaceSpeed,
    speedOverGround: Math.hypot(groundEast, groundNorth),
    durationHours: distance / speedOverGround,
    surfaceEast,
    surfaceNorth,
    groundEast,
    groundNorth,
  };
}

function pointFromVector(origin, east, north) {
  const distance = Math.hypot(east, north);
  if (distance < 1e-9) return { ...origin };
  return destination(origin, normalizeBearing(Math.atan2(east, north) / RAD), distance);
}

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
  const coastalMap = () => L.tileLayer(
    'https://data.geopf.fr/wmts?SERVICE=WMTS&VERSION=1.0.0&REQUEST=GetTile'
    + '&LAYER=GEOGRAPHICALGRIDSYSTEMS.COASTALMAPS&STYLE=normal&FORMAT=image/png'
    + '&TILEMATRIXSET=PM_6_16&TILEMATRIX={z}&TILEROW={y}&TILECOL={x}',
    {
      minZoom: 6, maxNativeZoom: 16, maxZoom: 19, errorTileUrl: BLANK,
      attribution: '© <a href="https://www.shom.fr">SHOM</a>, <a href="https://cartes.gouv.fr/">IGN</a>',
    },
  );

  const bases = {
    'OpenStreetMap': osm(),
    'Carte littorale SHOM / IGN': coastalMap(),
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
  const defaults = { base: 'Carte littorale SHOM / IGN', overlays: ['Balisage SHOM', 'Toponymie marine SHOM', GRATICULE_NAME] };
  return { bases, overlays, defaults };
}

const GRATICULE_NAME = 'Graticule (degrés-minutes)';
const STORE_KEY = 'navpermis.layers';
const SETTINGS_KEY = 'navpermis.settings';
const FIX_KEY = 'navpermis.fix';
const COURSE_KEY = 'navpermis.course';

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
        <details class="card permis-panel" open>
          <summary>NavPermis — Route</summary>
          <p class="subtitle">Baie de La Trinité-sur-Mer · exercices de navigation du permis bateau.</p>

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
        </details>

        <details class="card permis-panel">
          <summary>Calcul du cap compas et du temps de route</summary>
          <p class="note">Saisissez les coordonnées ou choisissez les points sur la carte. La vitesse indiquée est la vitesse surface ; le calcul tient compte du courant et de la dérive au vent.</p>
          <div class="permis-course-point">
            <strong>Départ</strong>
            <div class="permis-fix-coordinates">
              <label for="pm-course-start-lat">Latitude
                <input id="pm-course-start-lat" type="number" min="-90" max="90" step="any" placeholder="ex. 47.575">
              </label>
              <label for="pm-course-start-lon">Longitude
                <input id="pm-course-start-lon" type="number" min="-180" max="180" step="any" placeholder="ex. -3.020">
              </label>
            </div>
            <button class="btn secondary pm-pick-course-point" type="button" data-point="departure">Choisir le départ sur la carte</button>
          </div>
          <div class="permis-course-point">
            <strong>Arrivée</strong>
            <div class="permis-fix-coordinates">
              <label for="pm-course-end-lat">Latitude
                <input id="pm-course-end-lat" type="number" min="-90" max="90" step="any" placeholder="ex. 47.590">
              </label>
              <label for="pm-course-end-lon">Longitude
                <input id="pm-course-end-lon" type="number" min="-180" max="180" step="any" placeholder="ex. -2.980">
              </label>
            </div>
            <button class="btn secondary pm-pick-course-point" type="button" data-point="arrival">Choisir l’arrivée sur la carte</button>
          </div>
          <div class="field permis-course-speed">
            <label for="pm-course-speed">Vitesse surface (nœuds)</label>
            <input id="pm-course-speed" type="number" min="0.1" max="100" step="0.1" value="6">
          </div>
          <div class="btn-row permis-course-actions">
            <button class="btn secondary" id="pm-course-clear" type="button">Effacer</button>
          </div>
          <div class="error" id="pm-course-error" hidden></div>
          <div id="pm-course-results" aria-live="polite">
            <p class="note">Renseignez le départ et l’arrivée pour calculer le cap et la durée estimée.</p>
          </div>
        </details>

        <div id="pm-results"></div>

        <details class="card permis-panel">
          <summary>Position du curseur</summary>
          <div class="cursor-pos" id="pm-cursor">—</div>
          <div class="btn-row"><button class="btn secondary" id="pm-recenter" type="button">Recentrer sur la baie</button></div>
        </details>

        <details class="card permis-panel">
          <summary>Point par deux ou trois relèvements</summary>
          <p class="note">Saisissez les coordonnées d’un amer ou choisissez-le sur la carte, puis entrez son relèvement compas (0° Nord, sens horaire). Les traits suivent les relèvements observés ; le triangle ombré matérialise leur zone d’incertitude.</p>
          <div id="pm-fix-observations"></div>
          <div class="btn-row">
            <button class="btn secondary" id="pm-fix-clear" type="button">Effacer</button>
          </div>
          <div class="error" id="pm-fix-error" hidden></div>
          <div class="cursor-pos" id="pm-fix-result" aria-live="polite">La position est estimée dès que deux relèvements sont saisis.</div>
        </details>
      </div>

      <div class="card map-card">
        <div class="permis-wrap">
          <div id="pm-map" class="permis-map"></div>
          <div class="map-status map-status-top" id="pm-status">—</div>
        </div>
      </div>

      <aside class="permis-settings-column">
        <section class="card permis-settings">
          <h3>Réglages de navigation</h3>
          <p class="note">Est positif, Ouest négatif. Les valeurs sont conservées dans ce navigateur.</p>
          <strong class="permis-settings-heading">Compas de route</strong>
          <div class="permis-settings-grid">
            <label for="pm-declination">Déclinaison (°)
              <input id="pm-declination" type="number" min="-180" max="180" step="0.1" value="0">
            </label>
            <label for="pm-deviation">Déviation (°)
              <input id="pm-deviation" type="number" min="-180" max="180" step="0.1" value="0">
            </label>
          </div>
          <strong class="permis-settings-heading">Compas de relèvement</strong>
          <div class="permis-settings-grid">
            <label for="pm-bearing-declination">Déclinaison (°)
              <input id="pm-bearing-declination" type="number" min="-180" max="180" step="0.1" value="0">
            </label>
            <label for="pm-bearing-deviation">Déviation (°)
              <input id="pm-bearing-deviation" type="number" min="-180" max="180" step="0.1" value="0">
            </label>
          </div>
          <strong class="permis-settings-heading">Vent</strong>
          <div class="permis-settings-grid">
            <label for="pm-wind-drift">Dérive due au vent (°)
              <input id="pm-wind-drift" type="number" min="0" max="45" step="0.1" value="0">
            </label>
            <label for="pm-wind-direction">Direction vraie du vent (°)
              <input id="pm-wind-direction" type="number" min="0" max="360" step="1" value="0">
            </label>
          </div>
          <p class="note">Direction du vent : d’où il vient (0° Nord, sens horaire). Le côté de la correction est calculé par rapport à la route.</p>
          <strong class="permis-settings-heading">Courant</strong>
          <div class="permis-settings-grid">
            <label for="pm-current-direction">Direction vraie (°)
              <input id="pm-current-direction" type="number" min="0" max="360" step="1" value="0">
            </label>
            <label for="pm-current-intensity">Intensité (nœuds)
              <input id="pm-current-intensity" type="number" min="0" max="20" step="0.1" value="0">
            </label>
          </div>
          <p class="note">La direction du courant indique vers où il porte. Ces valeurs sont utilisées dans le calcul du cap compas.</p>
          <div class="error" id="pm-settings-error" hidden></div>
        </section>
      </aside>
    </div>`;

  const L = await loadLeaflet();
  const $ = (s) => container.querySelector(s);
  const el = {
    tool: $('#pm-tool'), undo: $('#pm-undo'), clear: $('#pm-clear'), speed: $('#pm-speed'),
    error: $('#pm-error'), results: $('#pm-results'), cursor: $('#pm-cursor'), status: $('#pm-status'),
    recenter: $('#pm-recenter'), declination: $('#pm-declination'), deviation: $('#pm-deviation'),
    bearingDeclination: $('#pm-bearing-declination'), bearingDeviation: $('#pm-bearing-deviation'),
    windDrift: $('#pm-wind-drift'), windDirection: $('#pm-wind-direction'),
    currentDirection: $('#pm-current-direction'), currentIntensity: $('#pm-current-intensity'),
    settingsError: $('#pm-settings-error'), fixObservations: $('#pm-fix-observations'),
    fixError: $('#pm-fix-error'), fixResult: $('#pm-fix-result'),
    courseStartLat: $('#pm-course-start-lat'), courseStartLon: $('#pm-course-start-lon'),
    courseEndLat: $('#pm-course-end-lat'), courseEndLon: $('#pm-course-end-lon'),
    courseSpeed: $('#pm-course-speed'), courseError: $('#pm-course-error'),
    courseResults: $('#pm-course-results'), courseClear: $('#pm-course-clear'),
    fixClear: $('#pm-fix-clear'),
  };

  let settings = { ...DEFAULT_SETTINGS };
  try {
    const savedSettings = JSON.parse(localStorage.getItem(SETTINGS_KEY));
    const limits = {
      declination: [-180, 180],
      deviation: [-180, 180],
      bearingDeclination: [-180, 180],
      bearingDeviation: [-180, 180],
      windDrift: [0, 45],
      windDirection: [0, 360],
      currentDirection: [0, 360],
      currentIntensity: [0, 20],
    };
    const migratedSettings = {
      ...savedSettings,
      bearingDeclination: savedSettings?.bearingDeclination ?? savedSettings?.declination,
      bearingDeviation: savedSettings?.bearingDeviation ?? savedSettings?.deviation,
    };
    for (const key of Object.keys(settings)) {
      const value = migratedSettings[key];
      const [min, max] = limits[key];
      if (Number.isFinite(value) && value >= min && value <= max) settings[key] = value;
    }
  } catch { /* stockage indisponible ou données invalides */ }
  el.declination.value = settings.declination;
  el.deviation.value = settings.deviation;
  el.bearingDeclination.value = settings.bearingDeclination;
  el.bearingDeviation.value = settings.bearingDeviation;
  el.windDrift.value = settings.windDrift;
  el.windDirection.value = settings.windDirection;
  el.currentDirection.value = settings.currentDirection;
  el.currentIntensity.value = settings.currentIntensity;

  let savedCourse = {};
  try {
    savedCourse = JSON.parse(localStorage.getItem(COURSE_KEY)) || {};
  } catch { /* stockage indisponible ou données invalides */ }
  const courseInputs = {
    departure: { lat: el.courseStartLat, lon: el.courseStartLon },
    arrival: { lat: el.courseEndLat, lon: el.courseEndLon },
  };
  for (const [name, inputs] of Object.entries(courseInputs)) {
    const saved = savedCourse[name];
    if (Number.isFinite(saved?.lat) && saved.lat >= -90 && saved.lat <= 90) inputs.lat.value = saved.lat;
    if (Number.isFinite(saved?.lon) && saved.lon >= -180 && saved.lon <= 180) inputs.lon.value = saved.lon;
  }
  if (Number.isFinite(savedCourse.speed) && savedCourse.speed >= 0.1 && savedCourse.speed <= 100) {
    el.courseSpeed.value = savedCourse.speed;
  }

  let savedFixes = [];
  try {
    const stored = JSON.parse(localStorage.getItem(FIX_KEY));
    if (Array.isArray(stored)) savedFixes = stored.slice(0, 3);
  } catch { /* stockage indisponible ou données invalides */ }
  el.fixObservations.innerHTML = Array.from({ length: 3 }, (_, i) => `
    <div class="permis-fix-row">
      <strong>Amer ${i + 1}</strong>
      <div class="permis-fix-coordinates">
        <label for="pm-fix-lat-${i}">Latitude
          <input id="pm-fix-lat-${i}" type="number" min="-90" max="90" step="any" placeholder="ex. 47.575">
        </label>
        <label for="pm-fix-lon-${i}">Longitude
          <input id="pm-fix-lon-${i}" type="number" min="-180" max="180" step="any" placeholder="ex. -3.020">
        </label>
      </div>
      <div class="permis-fix-bearing">
        <label for="pm-fix-bearing-${i}">Relèvement compas (°)
          <input id="pm-fix-bearing-${i}" type="number" min="0" max="360" step="0.1" placeholder="0–360">
        </label>
        <button class="btn secondary pm-pick-landmark" type="button" data-index="${i}">Choisir sur la carte</button>
      </div>
    </div>`).join('');
  const fixInputs = Array.from({ length: 3 }, (_, i) => ({
    lat: $(`#pm-fix-lat-${i}`), lon: $(`#pm-fix-lon-${i}`), bearing: $(`#pm-fix-bearing-${i}`),
  }));
  fixInputs.forEach((inputs, i) => {
    const saved = savedFixes[i];
    if (Number.isFinite(saved?.lat)) inputs.lat.value = saved.lat;
    if (Number.isFinite(saved?.lon)) inputs.lon.value = saved.lon;
    if (Number.isFinite(saved?.bearing)) inputs.bearing.value = saved.bearing;
  });
  const pickButtons = [...container.querySelectorAll('.pm-pick-landmark')];
  const coursePickButtons = [...container.querySelectorAll('.pm-pick-course-point')];

  // ---------------- Carte ----------------
  const map = L.map($('#pm-map'), { center: CENTER, zoom: ZOOM, maxZoom: 19, zoomControl: true, attributionControl: true });
  const fixLayer = L.layerGroup().addTo(map);
  const courseLayer = L.layerGroup().addTo(map);
  const { bases, overlays, defaults } = buildLayers(L);
  const Graticule = createGraticuleClass(L);
  const graticule = new Graticule();
  const allOverlays = { [GRATICULE_NAME]: graticule, ...overlays };

  // Choix des couches mémorisé d'une visite à l'autre ; ?base=0..3 force le fond (utile pour partager / tester).
  let saved = null;
  try { saved = JSON.parse(localStorage.getItem(STORE_KEY)); } catch { /* stockage indisponible */ }
  const baseNames = Object.keys(bases);
  const baseParam = new URLSearchParams(location.search).get('base');
  const savedBase = saved?.version !== 2 && saved?.base === 'OpenStreetMap' ? defaults.base : saved?.base;
  const baseName = (baseParam !== null && baseNames[Number(baseParam)])
    || (savedBase in bases ? savedBase : defaults.base);
  const overlayNames = (Array.isArray(saved?.overlays) ? saved.overlays : defaults.overlays).filter((n) => n in allOverlays);
  bases[baseName].addTo(map);
  overlayNames.forEach((n) => allOverlays[n].addTo(map));

  const state = { base: baseName, overlays: new Set(overlayNames) };
  const persist = () => {
    try { localStorage.setItem(STORE_KEY, JSON.stringify({ version: 2, base: state.base, overlays: [...state.overlays] })); } catch { /* ignoré */ }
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
  let selectingFixIndex = null;
  let selectingCoursePoint = null;
  let settingsValid = true;
  let result = null;
  let error = '';
  let calcSeq = 0;
  let calcTimer = 0;

  const line = L.polyline([], { color: '#c026d3', weight: 3, opacity: 0.9 }).addTo(map);

  function settingsFromInputs() {
    const values = {
      declination: el.declination.valueAsNumber,
      deviation: el.deviation.valueAsNumber,
      bearingDeclination: el.bearingDeclination.valueAsNumber,
      bearingDeviation: el.bearingDeviation.valueAsNumber,
      windDrift: el.windDrift.valueAsNumber,
      windDirection: el.windDirection.valueAsNumber,
      currentDirection: el.currentDirection.valueAsNumber,
      currentIntensity: el.currentIntensity.valueAsNumber,
    };
    const limits = {
      declination: [-180, 180],
      deviation: [-180, 180],
      bearingDeclination: [-180, 180],
      bearingDeviation: [-180, 180],
      windDrift: [0, 45],
      windDirection: [0, 360],
      currentDirection: [0, 360],
      currentIntensity: [0, 20],
    };
    const labels = {
      declination: 'La déclinaison du compas de route',
      deviation: 'La déviation du compas de route',
      bearingDeclination: 'La déclinaison du compas de relèvement',
      bearingDeviation: 'La déviation du compas de relèvement',
      windDrift: 'La dérive due au vent',
      windDirection: 'La direction du vent',
      currentDirection: 'La direction du courant',
      currentIntensity: 'L’intensité du courant',
    };
    for (const [key, value] of Object.entries(values)) {
      const [min, max] = limits[key];
      if (!Number.isFinite(value) || value < min || value > max) {
        const unit = key === 'currentIntensity' ? ' nœuds' : '°';
        return { error: `${labels[key]} doit être comprise entre ${min} et ${max}${unit}.` };
      }
    }
    return { settings: values };
  }

  function persistSettings() {
    try {
      localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings));
    } catch (storageError) {
      console.warn('Impossible d’enregistrer les réglages de navigation :', storageError);
    }
  }

  function persistFixInputs() {
    const values = fixInputs.map((inputs) => ({
      lat: inputs.lat.value === '' ? null : inputs.lat.valueAsNumber,
      lon: inputs.lon.value === '' ? null : inputs.lon.valueAsNumber,
      bearing: inputs.bearing.value === '' ? null : inputs.bearing.valueAsNumber,
    }));
    try {
      localStorage.setItem(FIX_KEY, JSON.stringify(values));
    } catch (storageError) {
      console.warn('Impossible d’enregistrer les relèvements :', storageError);
    }
  }

  function persistCourseInputs() {
    const saved = {
      departure: {
        lat: courseInputs.departure.lat.value === '' ? null : courseInputs.departure.lat.valueAsNumber,
        lon: courseInputs.departure.lon.value === '' ? null : courseInputs.departure.lon.valueAsNumber,
      },
      arrival: {
        lat: courseInputs.arrival.lat.value === '' ? null : courseInputs.arrival.lat.valueAsNumber,
        lon: courseInputs.arrival.lon.value === '' ? null : courseInputs.arrival.lon.valueAsNumber,
      },
      speed: el.courseSpeed.value === '' ? null : el.courseSpeed.valueAsNumber,
    };
    try {
      localStorage.setItem(COURSE_KEY, JSON.stringify(saved));
    } catch (storageError) {
      console.warn('Impossible d’enregistrer le trajet du calcul de cap :', storageError);
    }
  }

  function updateBearingFix() {
    fixLayer.clearLayers();
    const observations = [];
    fixInputs.forEach((inputs, index) => {
      const lat = inputs.lat.valueAsNumber;
      const lon = inputs.lon.valueAsNumber;
      const bearing = inputs.bearing.valueAsNumber;
      const hasPosition = Number.isFinite(lat) && lat >= -90 && lat <= 90
        && Number.isFinite(lon) && lon >= -180 && lon <= 180;
      if (hasPosition) {
        L.marker([lat, lon], {
          icon: L.divIcon({
            className: 'permis-fix-landmark',
            html: `<span>${index + 1}</span>`,
            iconSize: [26, 26],
            iconAnchor: [13, 13],
          }),
          keyboard: false,
        }).addTo(fixLayer);
      }
      if (hasPosition && Number.isFinite(bearing) && bearing >= 0 && bearing <= 360) {
        observations.push({ lat, lon, bearing: normalizeBearing(bearing), index });
      }
    });

    if (!settingsValid) {
      el.fixError.hidden = true;
      el.fixResult.textContent = 'Corrigez les réglages de navigation pour calculer le point.';
      return;
    }

    let fix = null;
    if (observations.length >= 2) {
      fix = fixByBearings(observations, settings);
      if (fix.error) {
        el.fixError.hidden = false;
        el.fixError.textContent = fix.error;
        el.fixResult.textContent = 'Position non calculée.';
        fix = null;
      } else {
        el.fixError.hidden = true;
      }
    } else {
      el.fixError.hidden = true;
      el.fixResult.textContent = `${observations.length}/2 relèvements compas complets.`;
    }

    if (fix && observations.length === 3) {
      L.polygon(fix.intersections.map((point) => [point.lat, point.lon]), {
        color: '#d97706',
        weight: 2,
        dashArray: '5 4',
        fillColor: '#fbbf24',
        fillOpacity: 0.25,
      }).addTo(fixLayer);
    }

    observations.forEach((observation) => {
      const trueBearing = normalizeBearing(
        observation.bearing + settings.bearingDeclination + settings.bearingDeviation,
      );
      const rayLength = fix
        ? Math.max(2, ...fix.intersections.map((point) => distanceNm(observation, point) + 1))
        : 15;
      const endpoint = destination(observation, trueBearing + 180, rayLength);
      L.polyline([[observation.lat, observation.lon], [endpoint.lat, endpoint.lon]], {
        color: FIX_COLORS[observation.index],
        weight: 2.5,
        opacity: 0.9,
      }).addTo(fixLayer);
      L.tooltip({
        permanent: true,
        direction: 'center',
        className: 'permis-bearing-label',
        interactive: false,
      })
        .setLatLng([(observation.lat + endpoint.lat) / 2, (observation.lon + endpoint.lon) / 2])
        .setContent(`[Zv: ${fmtCap(trueBearing)} - Zc:${fmtCap(observation.bearing)}]`)
        .addTo(fixLayer);
    });

    if (fix) {
      L.marker([fix.point.lat, fix.point.lon], {
        icon: L.divIcon({
          className: 'permis-fix-position',
          html: '<span>P</span>',
          iconSize: [30, 30],
          iconAnchor: [15, 15],
        }),
        keyboard: false,
      }).addTo(fixLayer);
      const method = observations.length === 2
        ? 'Position estimée à l’intersection des 2 relèvements'
        : 'Point estimé au centre du triangle d’incertitude';
      el.fixResult.textContent = `${method} : ${fmtLat(fix.point.lat)}  ${fmtLon(fix.point.lon)}`;
    }
  }

  function updateCourseSolver() {
    courseLayer.clearLayers();
    const positions = Object.fromEntries(Object.entries(courseInputs).map(([name, inputs]) => [name, {
      lat: inputs.lat.valueAsNumber,
      lon: inputs.lon.valueAsNumber,
      hasInput: inputs.lat.value !== '' || inputs.lon.value !== '',
    }]));
    const hasAnyPosition = Object.values(positions).some((point) => point.hasInput);
    el.courseError.hidden = true;
    if (!hasAnyPosition) {
      el.courseResults.innerHTML = '<p class="note">Renseignez le départ et l’arrivée pour calculer le cap et la durée estimée.</p>';
      return;
    }

    const fail = (message) => {
      el.courseError.hidden = false;
      el.courseError.textContent = message;
      el.courseResults.innerHTML = '';
    };
    for (const [name, point] of Object.entries(positions)) {
      const label = name === 'departure' ? 'départ' : 'arrivée';
      if (!point.hasInput) return fail(`Renseignez les coordonnées du point de ${label}.`);
      if (!Number.isFinite(point.lat) || point.lat < -90 || point.lat > 90
        || !Number.isFinite(point.lon) || point.lon < -180 || point.lon > 180) {
        return fail(`Les coordonnées du point de ${label} sont invalides.`);
      }
    }
    const surfaceSpeed = el.courseSpeed.valueAsNumber;
    if (!Number.isFinite(surfaceSpeed) || surfaceSpeed < 0.1 || surfaceSpeed > 100) {
      return fail('La vitesse surface doit être comprise entre 0,1 et 100 nœuds.');
    }
    if (!settingsValid) return fail('Corrigez les réglages de navigation avant de calculer le cap.');

    const course = calculateCourse(positions.departure, positions.arrival, surfaceSpeed, settings);
    if (course.error) return fail(course.error);

    const duration = course.durationHours;
    const currentEast = settings.currentIntensity * Math.sin(settings.currentDirection * RAD);
    const currentNorth = settings.currentIntensity * Math.cos(settings.currentDirection * RAD);
    const waterPoint = pointFromVector(
      positions.departure,
      course.surfaceEast,
      course.surfaceNorth,
    );
    const groundVectorPoint = pointFromVector(
      positions.departure,
      course.groundEast,
      course.groundNorth,
    );
    L.polyline(
      [[positions.departure.lat, positions.departure.lon], [positions.arrival.lat, positions.arrival.lon]],
      { color: '#0284c7', weight: 2, opacity: 0.45, dashArray: '6 5', interactive: false },
    ).addTo(courseLayer);
    L.polyline(
      [[positions.departure.lat, positions.departure.lon], [waterPoint.lat, waterPoint.lon]],
      { color: '#f59e0b', weight: 3, dashArray: '7 5', interactive: false },
    ).addTo(courseLayer);
    L.polyline(
      [[positions.departure.lat, positions.departure.lon], [groundVectorPoint.lat, groundVectorPoint.lon]],
      { color: '#0284c7', weight: 3, interactive: false },
    ).addTo(courseLayer);
    if (settings.currentIntensity > 0) {
      L.polyline(
        [[waterPoint.lat, waterPoint.lon], [groundVectorPoint.lat, groundVectorPoint.lon]],
        { color: '#16a34a', weight: 3, interactive: false },
      ).addTo(courseLayer);
      L.marker([waterPoint.lat, waterPoint.lon], {
        title: 'Extrémité du vecteur route surface (1 h)',
        icon: L.divIcon({ className: 'permis-course-vector-point', html: '<span>S</span>', iconSize: [24, 24], iconAnchor: [12, 12] }),
        interactive: false,
        keyboard: false,
      }).addTo(courseLayer);
      const currentMidpoint = pointFromVector(
        positions.departure,
        course.surfaceEast + currentEast / 2,
        course.surfaceNorth + currentNorth / 2,
      );
      L.marker([currentMidpoint.lat, currentMidpoint.lon], {
        title: 'Vecteur courant (1 h)',
        icon: L.divIcon({
          className: 'permis-current-arrow',
          html: `<span style="transform:rotate(${settings.currentDirection}deg)">↑</span>`,
          iconSize: [26, 26],
          iconAnchor: [13, 13],
        }),
        interactive: false,
        keyboard: false,
      }).addTo(courseLayer);
    }
    L.marker([groundVectorPoint.lat, groundVectorPoint.lon], {
      title: 'Vecteur fond au bout d’une heure',
      icon: L.divIcon({ className: 'permis-course-ground-point', html: '<span>1h</span>', iconSize: [32, 24], iconAnchor: [16, 12] }),
      interactive: false,
      keyboard: false,
    }).addTo(courseLayer);
    L.marker([positions.departure.lat, positions.departure.lon], {
      title: 'Départ',
      icon: L.divIcon({ className: 'permis-course-marker', html: '<span>D</span>', iconSize: [28, 28], iconAnchor: [14, 14] }),
      interactive: false,
      keyboard: false,
    }).addTo(courseLayer);
    L.marker([positions.arrival.lat, positions.arrival.lon], {
      title: 'Arrivée',
      icon: L.divIcon({ className: 'permis-course-marker permis-course-arrival', html: '<span>A</span>', iconSize: [28, 28], iconAnchor: [14, 14] }),
      interactive: false,
      keyboard: false,
    }).addTo(courseLayer);

    const windSign = course.windCorrection > 0 ? '+' : '';
    el.courseResults.innerHTML = `
      <p class="permis-course-primary">Cap compas à barrer : <strong>Cc ${fmtCap(course.compassHeading)}</strong></p>
      <table class="permis-table">
        <tbody>
          <tr><th>Route fond Rf</th><td>${fmtCap(course.routeFond)} · ${nm2(course.distance)}</td></tr>
          <tr><th>Route surface</th><td>${fmtCap(course.routeSurface)}</td></tr>
          <tr><th>Vent</th><td>${settings.windDrift.toFixed(1)}° de dérive · correction ${windSign}${course.windCorrection.toFixed(1)}°</td></tr>
          <tr><th>Caps</th><td>Cv ${fmtCap(course.trueHeading)} · Cm ${fmtCap(course.magneticHeading)} · Cc ${fmtCap(course.compassHeading)}</td></tr>
          <tr><th>Courant</th><td>${fmtCap(settings.currentDirection)} vers · ${settings.currentIntensity.toFixed(1)} nœud</td></tr>
          <tr><th>Déplacements en 1 h</th><td>Surface ${nm2(course.surfaceSpeed)} · Courant ${nm2(settings.currentIntensity)} · Fond ${nm2(course.speedOverGround)}</td></tr>
          <tr><th>COG / vitesse fond</th><td>${fmtCap(course.cog)} · ${course.speedOverGround.toFixed(2)} nœuds</td></tr>
          <tr><th>Durée estimée</th><td>${fmtTime(duration)}</td></tr>
        </tbody>
      </table>
      <div class="permis-vector-legend">
        <span><i class="permis-legend-ground-route"></i>Rf vers l’arrivée</span>
        <span><i class="permis-legend-surface"></i>Route surface (1 h)</span>
        <span><i class="permis-legend-current"></i>Courant (1 h)</span>
        <span><i class="permis-legend-ground"></i>Fond (1 h)</span>
      </div>
      <p class="note">Les vecteurs sur la carte représentent les déplacements au bout d’une heure, indépendamment de la durée totale. La ligne pointillée relie le départ à l’arrivée. Le cap Cv inclut la correction de dérive due au vent ; Cc inclut déclinaison et déviation.</p>`;
  }

  function onSettingsInput() {
    const parsed = settingsFromInputs();
    settingsValid = !parsed.error;
    el.settingsError.hidden = settingsValid;
    el.settingsError.textContent = parsed.error || '';
    if (settingsValid) {
      settings = parsed.settings;
      persistSettings();
    }
    renderResults();
    updateBearingFix();
    updateCourseSolver();
  }

  [
    el.declination, el.deviation, el.bearingDeclination, el.bearingDeviation,
    el.windDrift, el.windDirection, el.currentDirection, el.currentIntensity,
  ]
    .forEach((input) => input.addEventListener('input', onSettingsInput));
  fixInputs.forEach((inputs) => {
    Object.values(inputs).forEach((input) => input.addEventListener('input', () => {
      persistFixInputs();
      updateBearingFix();
    }));
  });
  pickButtons.forEach((button) => button.addEventListener('click', () => {
    selectingCoursePoint = null;
    map.getContainer().classList.remove('selecting-route-point');
    selectingFixIndex = Number(button.dataset.index);
    el.fixError.hidden = true;
    el.fixResult.textContent = `Cliquez sur la carte pour placer l’amer ${selectingFixIndex + 1}.`;
    map.getContainer().classList.add('selecting-fix');
  }));
  coursePickButtons.forEach((button) => button.addEventListener('click', () => {
    selectingFixIndex = null;
    map.getContainer().classList.remove('selecting-fix');
    selectingCoursePoint = button.dataset.point;
    map.getContainer().classList.add('selecting-route-point');
    el.courseError.hidden = true;
    el.courseResults.innerHTML = `<p class="note">Cliquez sur la carte pour placer le point de ${selectingCoursePoint === 'departure' ? 'départ' : 'arrivée'}.</p>`;
  }));
  el.courseClear.addEventListener('click', () => {
    selectingCoursePoint = null;
    map.getContainer().classList.remove('selecting-route-point');
    Object.values(courseInputs).forEach((inputs) => {
      inputs.lat.value = '';
      inputs.lon.value = '';
    });
    persistCourseInputs();
    updateCourseSolver();
  });
  el.fixClear.addEventListener('click', () => {
    selectingFixIndex = null;
    map.getContainer().classList.remove('selecting-fix');
    fixInputs.forEach((inputs) => Object.values(inputs).forEach((input) => { input.value = ''; }));
    persistFixInputs();
    updateBearingFix();
  });
  updateBearingFix();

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
    if (selectingFixIndex !== null) {
      const inputs = fixInputs[selectingFixIndex];
      inputs.lat.value = e.latlng.lat.toFixed(5);
      inputs.lon.value = normLon(e.latlng.lng).toFixed(5);
      selectingFixIndex = null;
      map.getContainer().classList.remove('selecting-fix');
      persistFixInputs();
      updateBearingFix();
      return;
    }
    if (selectingCoursePoint !== null) {
      const inputs = courseInputs[selectingCoursePoint];
      inputs.lat.value = e.latlng.lat.toFixed(5);
      inputs.lon.value = normLon(e.latlng.lng).toFixed(5);
      selectingCoursePoint = null;
      map.getContainer().classList.remove('selecting-route-point');
      persistCourseInputs();
      updateCourseSolver();
      return;
    }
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
  [...Object.values(courseInputs).flatMap((inputs) => Object.values(inputs)), el.courseSpeed]
    .forEach((input) => input.addEventListener('input', () => {
      persistCourseInputs();
      updateCourseSolver();
    }));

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
    const resultsOpen = el.results.querySelector('.permis-results')?.open ?? true;
    if (points.length === 0) { el.results.innerHTML = ''; return; }

    const pts = points.map((p, i) => `
      <tr><td><span class="pt-badge">${letter(i)}</span></td>
        <td>${fmtLat(p.lat)}</td><td>${fmtLon(p.lon)}</td></tr>`).join('');

    let legsHTML = '';
    if (result) {
      if (!settingsValid) {
        legsHTML = '<p class="note">Corrigez les réglages de navigation pour actualiser les caps.</p>';
      } else {
        const v = parseFloat(el.speed.value);
        const rows = result.legs.map((leg, i) => {
          const headings = correctedHeadings(leg.loxo.cap, settings);
          const windSign = headings.windCorrection > 0 ? '+' : '';
          return `<tr>
            <td>${letter(i)} → ${letter(i + 1)}</td>
            <td><strong>Rf ${fmtCap(leg.loxo.cap)}</strong><br>
              <small>Cv ${fmtCap(headings.trueHeading)} (vent ${windSign}${headings.windCorrection.toFixed(1)}°)<br>
              Cm ${fmtCap(headings.magneticHeading)}<br>Cc ${fmtCap(headings.compassHeading)}</small></td>
            <td><strong>${nm2(leg.loxo.distanceNm)}</strong></td>
            <td>${fmtTime(leg.loxo.distanceNm / v)}</td></tr>`;
        }).join('');
        const total = result.legs.length > 1 ? `
          <tr class="total"><td>Total</td><td></td><td><strong>${nm2(result.total.loxoNm)}</strong></td>
            <td>${fmtTime(result.total.loxoNm / v)}</td></tr>` : '';
        legsHTML = `
          <table class="permis-table">
            <thead><tr><th>Branche</th><th>Caps</th><th>Distance</th><th>Durée</th></tr></thead>
            <tbody>${rows}${total}</tbody>
          </table>
          <p class="note">Rf : route sur le fond ; Cv : cap vrai corrigé du vent ; Cm = Cv − déclinaison ; Cc = Cm − déviation.
            Distance sur la loxodromie ; durée estimée à ${Number.isFinite(v) ? v : '—'} nœuds.</p>`;
      }
    } else if (points.length === 1) {
      legsHTML = '<p class="note">Posez un deuxième point pour obtenir route et distance.</p>';
    }

    el.results.innerHTML = `
      <details class="card permis-panel permis-results"${resultsOpen ? ' open' : ''}>
        <summary>Points et résultats</summary>
        <table class="permis-table">
          <thead><tr><th></th><th>Latitude</th><th>Longitude</th></tr></thead>
          <tbody>${pts}</tbody>
        </table>
        ${legsHTML}
      </details>`;
  }

  updateCourseSolver();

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
