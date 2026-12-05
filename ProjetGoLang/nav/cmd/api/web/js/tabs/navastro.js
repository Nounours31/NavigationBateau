// Réduction simultanée de cinq visées, calculées par l'API d'éphémérides.
import { getJSON, postJSON } from '../lib/api.js';
import { MapView } from '../lib/map.js';
import { dmToDeg, degToDm, fmtLat, fmtLon, normLon } from '../lib/geo.js';

const INITIAL_BODIES = ['soleil', 'lune', 'polaris', 'deneb', 'hamal'];
const COLORS = ['#dc2626', '#2563eb', '#16a34a', '#9333ea', '#ea580c'];
const SHARED_ROWS = new Set(['indexCorr', 'collimationCorr', 'extraCorr', 'dip']);
const FORMULA_MEMOS = {
  ha: 'Ha = Hs + index + collimation + divers − Dip',
  ho: 'Ho = Ha − R + SD signé selon le limbe + P',
  lha: 'Astres mobiles : GHA + longitude (Est +). Étoiles : GHA Aries + SHA + longitude.',
  parallax: 'P′ = 60·asin[sin(HP′/60) cos(h)], h ≈ Ha − R + SD signé',
  hc: 'φ = latitude, δ = déclinaison. sin(Hc) = sin(φ) sin(δ) + cos(φ) cos(δ) cos(LHA)',
  z: 'Z = 90° − Hc',
  zn: 'φ = latitude, δ = déclinaison. Azimut vrai depuis le Nord, sens horaire : atan2(−sin LHA, tan δ cos φ − sin φ cos LHA)',
};
const ROWS = [
  ['error', 'État du calcul'],
  ['hs', 'Hs · hauteur lue'],
  ['limb', 'Limbe'],
  ['indexCorr', 'Correction d’index'],
  ['collimationCorr', 'Collimation'],
  ['extraCorr', 'Correction diverse'],
  ['dip', 'Dépression (Dip)'],
  ['ha', 'Ha · hauteur apparente'],
  ['refraction', 'Réfraction (R)'],
  ['semiDiameter', 'Demi-diamètre (SD)'],
  ['hp', 'HP · parallaxe horizontale'],
  ['parallax', 'Parallaxe (P)'],
  ['ho', 'Ho · hauteur observée'],
  ['gha', 'GHA'],
  ['lha', 'LHA'],
  ['ghaAries', 'GHA Aries'],
  ['lhaAries', 'LHA Aries'],
  ['sha', 'SHA'],
  ['dec', 'Déclinaison (δ)'],
  ['sinDec', 'sin(δ)'],
  ['cosDec', 'cos(δ)'],
  ['cosLha', 'cos(LHA)'],
  ['hc', 'Hc · hauteur calculée'],
  ['sinHc', 'sin(Hc)'],
  ['z', 'Z · distance zénithale'],
  ['cosZ', 'cos(Z)'],
  ['zn', 'Zn · azimut vrai'],
  ['intercept', 'Intercept (Ho − Hc)'],
  ['interceptSense', 'Sens de l’intercept'],
];

const pad2 = (n) => String(n).padStart(2, '0');
const CLOCK_TIME_RE = /^(?:[01]\d|2[0-3]):[0-5]\d(?::[0-5]\d)?$/;
const isoUtc = (date, time) => {
  if (!date || !time || !CLOCK_TIME_RE.test(time)) return null;
  const value = Date.parse(`${date}T${time.length === 5 ? `${time}:00` : time}Z`);
  return Number.isNaN(value) ? null : new Date(value).toISOString();
};
const fmtAngle = (n) => Number.isFinite(n) ? `${n.toFixed(2)}°` : '—';
const fmtUtc = (value) => {
  const timestamp = Date.parse(value);
  return Number.isNaN(timestamp) ? '—' : `${new Date(timestamp).toISOString().replace('T', ' ').slice(0, 19)} UTC`;
};
const fmtMinutes = (n) => Number.isFinite(n) ? `${n.toFixed(2)}′` : '—';
const fmtNm = (n) => Number.isFinite(n) ? `${n.toFixed(2)} Mn` : '—';
export default {
  id: 'navastro',
  title: 'NavAstro',
  mount(container) { this._view = createNavAstroView(container); },
  onShow() { this._view?.onShow(); },
};

function createNavAstroView(container) {
  const columns = INITIAL_BODIES.map((id) => ({
    id, hs: '', limb: 'centre', result: null, error: '', seq: 0,
  }));
  let bodies = [];
  let map;
  let calculationTimer = 0;
  let lopMode = 'local';
  let starRequestSeq = 0;
  let lastStarQuery = null;

  container.innerHTML = `
    <div class="navastro-layout">
      <section class="card navastro-settings">
        <div>
          <h2>NavAstro · réduction de cinq visées</h2>
          <p class="subtitle">Choisissez jusqu’à cinq astres, saisissez les hauteurs au sextant et indiquez votre position sur la carte Navigation (clic sur la carte).</p>
        </div>
        <div class="navastro-controls">
          <div class="field"><label for="navastro-date">Date UTC</label><input id="navastro-date" type="date"></div>
          <div class="field"><label for="navastro-time">Heure UTC (24 h)</label><input id="navastro-time" type="text" placeholder="HH:MM:SS" maxlength="8" pattern="([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?"></div>
          <button type="button" class="btn secondary" id="navastro-now">Maintenant</button>
          <div class="field"><label for="navastro-ie">Erreur d’index (′)</label><input id="navastro-ie" type="number" step="any" value="0"></div>
          <div class="field"><label for="navastro-coll">Collimation (′)</label><input id="navastro-coll" type="number" step="any" value="0"></div>
          <div class="field"><label for="navastro-extra">Correction diverse (′)</label><input id="navastro-extra" type="number" step="any" value="0"></div>
          <div class="field"><label for="navastro-eye">Hauteur de l’œil (m)</label><input id="navastro-eye" type="number" min="0" max="100" step="any" value="2"></div>
          <div class="field"><label for="navastro-temp">Température (°C)</label><input id="navastro-temp" type="number" min="-50" max="60" step="any" value="10"></div>
          <div class="field"><label for="navastro-pressure">Pression (hPa)</label><input id="navastro-pressure" type="number" min="850" max="1100" step="any" value="1010"></div>
        </div>
        <div class="navastro-position">
          <div class="field"><label for="navastro-lat-d">Latitude estimée</label>
            <div class="dms"><input id="navastro-lat-d" type="number" min="0" max="90" step="1" placeholder="Deg" aria-label="Latitude degrés">
              <input id="navastro-lat-m" type="number" min="0" max="59.999" step="any" placeholder="Min" aria-label="Latitude minutes">
              <select id="navastro-lat-h" aria-label="Latitude hémisphère"><option>N</option><option>S</option></select></div>
          </div>
          <div class="field"><label for="navastro-lon-d">Longitude estimée</label>
            <div class="dms"><input id="navastro-lon-d" type="number" min="0" max="180" step="1" placeholder="Deg" aria-label="Longitude degrés">
              <input id="navastro-lon-m" type="number" min="0" max="59.999" step="any" placeholder="Min" aria-label="Longitude minutes">
              <select id="navastro-lon-h" aria-label="Longitude hémisphère"><option>E</option><option>W</option></select></div>
          </div>
          <button type="button" class="btn secondary" id="navastro-fit">Centrer sur la position</button>
          <span class="navastro-position-status" id="navastro-position-status">Cliquez sur la carte ou saisissez les coordonnées.</span>
        </div>
        <section class="navastro-stars" aria-labelledby="navastro-stars-title">
          <div class="navastro-stars-heading">
            <div>
              <h3 id="navastro-stars-title">Étoiles recommandées · HO 249</h3>
              <p class="note">Jusqu’à cinq étoiles, sélectionnées pour la répartition des azimuts, avec Hc entre 15° et 65° et Polaris exclue. Les Hc/Zn sont calculés aux crépuscules civils (centre du Soleil à −6°) ; l’UTC choisi sert à trouver les crépuscules les plus proches. Cela ne garantit ni un ciel assez sombre ni un éloignement suffisant du Soleil.</p>
            </div>
            <span class="navastro-stars-status" id="navastro-stars-status" role="status" aria-live="polite">En attente de la position et de l’UTC de référence.</span>
          </div>
          <div class="navastro-stars-list" id="navastro-stars-list">
            <p class="note">Renseignez une position estimée pour afficher les étoiles.</p>
          </div>
        </section>
        <div class="error" id="navastro-error" hidden></div>
      </section>

      <section class="card map-card navastro-map-card" aria-label="Position estimée sur la carte">
        <div class="map-wrap navastro-map-wrap">
          <canvas id="navastro-canvas" aria-label="Carte : cliquez pour choisir votre position estimée"></canvas>
          <div class="map-help">Clic : position estimée · Glisser : déplacer la carte · Molette : zoom</div>
          <div class="map-tools">
            <button type="button" id="navastro-zoom-in" title="Zoom +">+</button>
            <button type="button" id="navastro-zoom-out" title="Zoom −">−</button>
          </div>
          <fieldset class="navastro-lop-mode" aria-label="Mode de tracé des droites de hauteur">
            <label><input type="radio" name="navastro-lop-mode" value="local" checked> LOP locale (±120 Mn)</label>
            <label><input type="radio" name="navastro-lop-mode" value="circle"> Cercle complet</label>
            <small>Cercle centré sur le point géographique, rayon 90° − Ho.</small>
          </fieldset>
          <div class="map-status" id="navastro-map-status">Carte Navigation</div>
        </div>
      </section>
    </div>
    <section class="card navastro-table-card">
      <h3>Tableau des éphémérides et réductions</h3>
      <p class="note">Les calculs sont fournis par les éphémérides de l’application. Les champs non applicables à un astre (par exemple demi-diamètre des étoiles) restent vides.</p>
      <div class="navastro-table-scroll"><table class="navastro-table" id="navastro-table"></table></div>
    </section>`;

  const $ = (selector) => container.querySelector(selector);
  const dateEl = $('#navastro-date');
  const timeEl = $('#navastro-time');
  const positionStatus = $('#navastro-position-status');
  const errorEl = $('#navastro-error');
  const starsStatus = $('#navastro-stars-status');
  const starsList = $('#navastro-stars-list');
  const table = $('#navastro-table');
  const locationFields = {
    lat: { d: $('#navastro-lat-d'), m: $('#navastro-lat-m'), h: $('#navastro-lat-h') },
    lon: { d: $('#navastro-lon-d'), m: $('#navastro-lon-m'), h: $('#navastro-lon-h') },
  };

  function setNow() {
    const now = new Date();
    dateEl.value = `${now.getUTCFullYear()}-${pad2(now.getUTCMonth() + 1)}-${pad2(now.getUTCDate())}`;
    timeEl.value = `${pad2(now.getUTCHours())}:${pad2(now.getUTCMinutes())}:${pad2(now.getUTCSeconds())}`;
  }

  function readCoordinate(field) {
    const f = locationFields[field];
    if (f.d.value === '' && f.m.value === '') return null;
    const deg = dmToDeg(
      parseFloat(f.d.value),
      f.m.value === '' ? 0 : parseFloat(f.m.value),
      f.h.value === 'S' || f.h.value === 'W',
    );
    const max = field === 'lat' ? 90 : 180;
    return deg === null || Math.abs(deg) > max ? null : deg;
  }

  function readPosition() {
    const lat = readCoordinate('lat');
    const lon = readCoordinate('lon');
    const any = Object.values(locationFields).some((f) => f.d.value !== '' || f.m.value !== '');
    if (!any) return { position: null, error: '' };
    if (lat === null || lon === null) return { position: null, error: 'Coordonnées incomplètes ou hors limites.' };
    return { position: { lat, lon }, error: '' };
  }

  function writeCoordinate(field, value) {
    const f = locationFields[field];
    const { d, m, neg } = degToDm(value);
    f.d.value = d;
    f.m.value = m;
    f.h.value = field === 'lat' ? (neg ? 'S' : 'N') : (neg ? 'W' : 'E');
  }

  function updatePositionStatus() {
    const { position, error } = readPosition();
    errorEl.hidden = !error;
    errorEl.textContent = error;
    if (position) {
      positionStatus.textContent = `${fmtLat(position.lat)} · ${fmtLon(position.lon)}`;
      map?.requestDraw();
    } else if (!error) {
      positionStatus.textContent = 'Cliquez sur la carte ou saisissez les coordonnées.';
      map?.requestDraw();
    }
    return position;
  }

  function fitPosition() {
    const position = updatePositionStatus();
    if (!position || !map) return;
    map.fitBounds(position.lon - 3, position.lon + 3,
      Math.max(-84, position.lat - 3), Math.min(84, position.lat + 3));
  }

  function renderTable() {
    table.replaceChildren();
    const thead = document.createElement('thead');
    const headRow = document.createElement('tr');
    const legendHead = document.createElement('th');
    legendHead.textContent = 'Étoile / planète';
    headRow.appendChild(legendHead);

    columns.forEach((column, i) => {
      const th = document.createElement('th');
      const select = document.createElement('select');
      select.dataset.bodyColumn = String(i);
      select.setAttribute('aria-label', `Astre visé ${i + 1}`);
      for (const body of bodies) {
        const option = document.createElement('option');
        option.value = body.id;
        option.textContent = `${body.nom}${body.designation ? ` · ${body.designation}` : ''}`;
        option.selected = body.id === column.id;
        select.appendChild(option);
      }
      th.appendChild(select);
      const key = document.createElement('span');
      key.className = 'navastro-key';
      key.textContent = String(i + 1);
      key.style.backgroundColor = COLORS[i];
      th.appendChild(key);
      headRow.appendChild(th);
    });
    thead.appendChild(headRow);
    table.appendChild(thead);

    const tbody = document.createElement('tbody');
    for (const [key, label] of ROWS) {
      const row = document.createElement('tr');
      const th = document.createElement('th');
      th.scope = 'row';
      const labelEl = document.createElement('span');
      labelEl.textContent = label;
      th.appendChild(labelEl);
      if (FORMULA_MEMOS[key]) {
        const memo = document.createElement('small');
        memo.className = 'navastro-formula';
        memo.textContent = FORMULA_MEMOS[key];
        th.appendChild(memo);
      }
      row.appendChild(th);
      if (SHARED_ROWS.has(key)) {
        const td = document.createElement('td');
        td.colSpan = columns.length;
        td.dataset.sharedValue = key;
        td.textContent = '—';
        row.appendChild(td);
      } else {
        columns.forEach((column, i) => {
          const td = document.createElement('td');
          td.dataset.value = key;
          td.dataset.column = String(i);
          if (key === 'hs') {
            const input = document.createElement('input');
            input.type = 'number';
            input.min = '0';
            input.max = '90';
            input.step = 'any';
            input.placeholder = 'Saisir Hs (°)';
            input.value = column.hs;
            input.dataset.hsColumn = String(i);
            input.setAttribute('aria-label', `Hauteur Hs de la visée ${i + 1} en degrés`);
            td.appendChild(input);
          } else if (key === 'limb') {
            const select = document.createElement('select');
            select.dataset.limbColumn = String(i);
            select.setAttribute('aria-label', `Limbe visé ${i + 1}`);
            for (const [value, labelText] of [['centre', 'Centre'], ['inferieur', 'Inférieur'], ['superieur', 'Supérieur']]) {
              const option = document.createElement('option');
              option.value = value;
              option.textContent = labelText;
              option.selected = value === column.limb;
              select.appendChild(option);
            }
            td.appendChild(select);
          } else {
            td.textContent = '—';
          }
          row.appendChild(td);
        });
      }
      tbody.appendChild(row);
    }
    table.appendChild(tbody);
    updateAllCells();
  }

  function setCell(i, key, value) {
    const cell = table.querySelector(`[data-column="${i}"][data-value="${key}"]`);
    if (cell) cell.textContent = value;
  }

  function setSharedCell(key, value) {
    const cell = table.querySelector(`[data-shared-value="${key}"]`);
    if (cell) cell.textContent = value;
  }

  function updateAllCells() {
    columns.forEach((column, i) => {
      const result = column.result;
      const hsInput = table.querySelector(`[data-hs-column="${i}"]`);
      const limbSelect = table.querySelector(`[data-limb-column="${i}"]`);
      if (hsInput && hsInput.value !== column.hs) hsInput.value = column.hs;
      const body = bodies.find((item) => item.id === column.id);
      if (limbSelect) {
        limbSelect.disabled = body && body.type !== 'soleil' && body.type !== 'lune';
        limbSelect.title = limbSelect.disabled ? 'Limbe applicable uniquement au Soleil ou à la Lune.' : '';
      }
      setCell(i, 'error', column.error || (result ? 'OK' : '—'));
      if (!result) {
        for (const [key] of ROWS) if (!['error', 'hs', 'limb'].includes(key)) setCell(i, key, '—');
        return;
      }
      const sight = result.sight;
      const eph = result.eph;
      const pos = eph.position ?? sight?.position;
      const sin = (angle) => Math.sin(angle * Math.PI / 180);
      const cos = (angle) => Math.cos(angle * Math.PI / 180);
      const values = {
        indexCorr: sight ? fmtMinutes(sight.indexCorr) : '—',
        collimationCorr: sight ? fmtMinutes(sight.collimationCorr) : '—',
        extraCorr: sight ? fmtMinutes(sight.extraCorr) : '—',
        dip: sight ? fmtMinutes(sight.dip) : '—',
        ha: sight ? fmtAngle(sight.ha) : '—',
        refraction: sight ? fmtMinutes(sight.refraction) : '—',
        semiDiameter: eph.sd > 0 ? fmtMinutes(sight?.semiDiameter ?? eph.sd) : '—',
        parallax: eph.hp > 0 ? fmtMinutes(sight?.parallax ?? eph.hp) : '—',
        ho: sight ? fmtAngle(sight.ho) : '—',
        gha: fmtAngle(eph.gha),
        lha: pos ? fmtAngle(pos.lha) : '—',
        ghaAries: fmtAngle(eph.ghaAries),
        lhaAries: pos ? fmtAngle(pos.lhaAries) : '—',
        sha: fmtAngle(eph.sha),
        dec: fmtAngle(eph.dec),
        sinDec: Number.isFinite(eph.dec) ? sin(eph.dec).toFixed(6) : '—',
        cosDec: Number.isFinite(eph.dec) ? cos(eph.dec).toFixed(6) : '—',
        cosLha: pos ? cos(pos.lha).toFixed(6) : '—',
        d: fmtMinutes(eph.d),
        hp: eph.hp > 0 ? fmtMinutes(eph.hp) : '—',
        hc: pos ? fmtAngle(pos.hc) : '—',
        sinHc: pos ? sin(pos.hc).toFixed(6) : '—',
        z: pos ? fmtAngle(90 - pos.hc) : '—',
        cosZ: pos ? cos(90 - pos.hc).toFixed(6) : '—',
        zn: pos ? fmtAngle(pos.zn) : '—',
        intercept: sight?.intercept === undefined ? '—' : fmtNm(sight.intercept),
        interceptSense: sight?.interceptSense ?? '—',
      };
      for (const [key, value] of Object.entries(values)) setCell(i, key, value);
    });
    const sharedSight = columns.map((column) => column.result?.sight).find(Boolean);
    setSharedCell('indexCorr', sharedSight ? fmtMinutes(sharedSight.indexCorr) : '—');
    setSharedCell('collimationCorr', sharedSight ? fmtMinutes(sharedSight.collimationCorr) : '—');
    setSharedCell('extraCorr', sharedSight ? fmtMinutes(sharedSight.extraCorr) : '—');
    setSharedCell('dip', sharedSight ? fmtMinutes(sharedSight.dip) : '—');
  }

  function scheduleCalculations(delay = 250) {
    clearTimeout(calculationTimer);
    calculationTimer = setTimeout(calculateAll, delay);
  }

  async function calculateColumn(i, utc, position, globalError) {
    const column = columns[i];
    const seq = ++column.seq;
    column.error = globalError;
    if (!utc || globalError) {
      column.result = null;
      updateAllCells();
      return;
    }
    const req = { corps: column.id, utc };
    if (position) { req.lat = position.lat; req.lon = position.lon; }
    try {
      let result;
      if (column.hs !== '') {
        const hs = Number(column.hs);
        if (!Number.isFinite(hs) || hs < 0 || hs > 90) throw new Error('Hs doit être comprise entre 0° et 90°.');
        result = await postJSON('/api/astro/visee', {
          ...req,
          hs,
          indexError: readNumber($('#navastro-ie')),
          collimation: readNumber($('#navastro-coll')),
          extra: readNumber($('#navastro-extra')),
          eyeHeight: readNumber($('#navastro-eye')),
          temperature: readNumber($('#navastro-temp')),
          pressure: readNumber($('#navastro-pressure')),
          limb: column.limb,
        });
        if (seq !== column.seq) return;
        column.result = { eph: result.ephemeris, sight: result };
      } else {
        result = await postJSON('/api/astro/ephemerides', req);
        if (seq !== column.seq) return;
        column.result = { eph: result, sight: null };
      }
      column.error = '';
    } catch (error) {
      if (seq !== column.seq) return;
      column.result = null;
      column.error = error.message;
    }
    updateAllCells();
    map?.requestDraw();
  }

  function readNumber(input) {
    const value = Number(input.value);
    if (!Number.isFinite(value)) throw new Error(`Valeur invalide : ${input.getAttribute('aria-label') || input.id}`);
    return value;
  }

  function calculateAll() {
    const utc = isoUtc(dateEl.value, timeEl.value);
    const { position, error } = readPosition();
    errorEl.hidden = !error;
    errorEl.textContent = error;
    updatePositionStatus();
    calculateStarSuggestions(utc, position, error);
    if (!utc) {
      for (const column of columns) {
        column.seq++;
        column.result = null;
        column.error = 'Renseignez une date et une heure UTC valides.';
      }
      updateAllCells();
      return;
    }
    columns.forEach((_, i) => calculateColumn(i, utc, position, error));
  }

  function renderStarList(result) {
    starsList.replaceChildren();
    const table = document.createElement('table');
    table.className = 'navastro-stars-table';
    const head = table.createTHead().insertRow();
    for (const label of ['Moment', 'Heure UTC', 'Étoile', 'Hc approx.', 'Zn approx.']) {
      const th = document.createElement('th');
      th.scope = 'col';
      th.textContent = label;
      head.appendChild(th);
    }
    const body = table.createTBody();
    const groups = [
      {
        moment: 'Crépuscule civil · matin',
        utc: result.crepuscules.matin?.utc,
        etoiles: result.crepuscules.matin?.etoiles,
      },
      {
        moment: 'Crépuscule civil · soir',
        utc: result.crepuscules.soir?.utc,
        etoiles: result.crepuscules.soir?.etoiles,
      },
    ];
    for (const group of groups) {
      if (!group.utc) {
        const row = body.insertRow();
        row.insertCell().textContent = group.moment;
        row.insertCell().textContent = '—';
        const message = row.insertCell();
        message.colSpan = 3;
        message.textContent = group.etoiles === undefined
          ? 'Aucun passage à −6° détecté à cette position.'
          : 'Aucune étoile dans la plage Hc 15°–65°.';
        continue;
      }
      if (group.etoiles.length === 0) {
        const row = body.insertRow();
        row.insertCell().textContent = group.moment;
        row.insertCell().textContent = fmtUtc(group.utc);
        const message = row.insertCell();
        message.colSpan = 3;
        message.textContent = 'Aucune étoile dans la plage Hc 15°–65°.';
        continue;
      }
      for (const etoile of group.etoiles) {
        const row = body.insertRow();
        row.insertCell().textContent = group.moment;
        row.insertCell().textContent = fmtUtc(group.utc);
        const name = row.insertCell();
        name.textContent = `${etoile.corps.nom}${etoile.corps.designation ? ` · ${etoile.corps.designation}` : ''}`;
        row.insertCell().textContent = fmtAngle(etoile.hc);
        row.insertCell().textContent = fmtAngle(etoile.zn);
      }
    }
    starsList.appendChild(table);
  }

  async function calculateStarSuggestions(utc, position, positionError) {
    if (!utc || !position || positionError) {
      starRequestSeq++;
      lastStarQuery = null;
      starsList.replaceChildren();
      const message = document.createElement('p');
      message.className = 'note';
      message.textContent = !utc
        ? 'Renseignez une date et une heure UTC valides.'
        : positionError || 'Renseignez une position estimée pour afficher les étoiles.';
      starsList.appendChild(message);
      starsStatus.textContent = 'En attente de la position et de l’UTC de référence.';
      return;
    }

    const query = `${utc}|${position.lat}|${position.lon}`;
    if (query === lastStarQuery) return;
    lastStarQuery = query;
    const seq = ++starRequestSeq;
    starsStatus.textContent = 'Recherche des étoiles…';
    starsList.replaceChildren();

    try {
      const result = await postJSON('/api/astro/etoiles-ho249', {
        lat: position.lat,
        lon: position.lon,
        utc,
      });
      if (seq !== starRequestSeq) return;
      if (!result.crepuscules || !['matin', 'soir'].every((key) => (
        result.crepuscules[key] === null || (
          Array.isArray(result.crepuscules[key]?.etoiles) && result.crepuscules[key].etoiles.length <= 5
        )
      ))) {
        throw new Error('Réponse incomplète du service des crépuscules civils.');
      }
      renderStarList(result);
      const count = (event, period) => event ? `${event.etoiles.length} au ${period}` : `aucun crépuscule ${period}`;
      starsStatus.textContent = `${count(result.crepuscules.matin, 'matin')} · ${count(result.crepuscules.soir, 'soir')}`;
    } catch (error) {
      if (seq !== starRequestSeq) return;
      lastStarQuery = null;
      starsStatus.textContent = 'La recherche des étoiles a échoué.';
      const message = document.createElement('p');
      message.className = 'error';
      message.textContent = error.message;
      starsList.replaceChildren(message);
    }
  }

  function destination(lat, lon, bearing, angularDistance) {
    const rad = Math.PI / 180;
    const angular = angularDistance * rad;
    const theta = bearing * rad;
    const phi1 = lat * rad;
    const lambda1 = lon * rad;
    const phi2 = Math.asin(Math.sin(phi1) * Math.cos(angular)
      + Math.cos(phi1) * Math.sin(angular) * Math.cos(theta));
    const lambda2 = lambda1 + Math.atan2(
      Math.sin(theta) * Math.sin(angular) * Math.cos(phi1),
      Math.cos(angular) - Math.sin(phi1) * Math.sin(phi2),
    );
    return { lat: phi2 / rad, lon: normLon(lambda2 / rad) };
  }

  const nmToDegrees = (nm) => (nm / 3440.065) * (180 / Math.PI);

  function drawCircleOfEqualAltitude(ctx, view, offsets, eph, ho, color) {
    const zenithDistance = 90 - ho;
    if (!Number.isFinite(zenithDistance) || zenithDistance < 0 || zenithDistance > 180) return;

    const gpLat = eph.dec;
    const gpLon = normLon(-eph.gha);
    const points = [];
    let previousLon = gpLon;
    for (let bearing = 0; bearing < 360; bearing += 1) {
      const point = destination(gpLat, gpLon, bearing, zenithDistance);
      const lon = previousLon + normLon(point.lon - normLon(previousLon));
      points.push({ lat: point.lat, lon });
      previousLon = lon;
    }
    const first = points[0];
    const closingLon = previousLon + normLon(first.lon - normLon(previousLon));

    ctx.strokeStyle = color;
    ctx.lineWidth = 2;
    ctx.setLineDash([]);
    for (const offset of offsets) {
      ctx.beginPath();
      points.forEach((point, index) => {
        const [x, y] = view.project(point.lon + offset, point.lat);
        if (index === 0) ctx.moveTo(x, y);
        else ctx.lineTo(x, y);
      });
      const [x, y] = view.project(closingLon + offset, first.lat);
      ctx.lineTo(x, y);
      ctx.stroke();
    }
  }

  function drawAstro(ctx, view, offsets) {
    const { position } = readPosition();
    for (const [i, column] of columns.entries()) {
      const sight = column.result?.sight;
      if (!sight) continue;
      const eph = sight.ephemeris;
      if (lopMode === 'circle') {
        drawCircleOfEqualAltitude(ctx, view, offsets, eph, sight.ho, COLORS[i]);
        continue;
      }

      const p = eph.position ?? sight.position;
      if (!position || !p || sight.intercept === undefined) continue;
      const signedNm = sight.intercept;
      const intercept = destination(position.lat, position.lon, p.zn + (signedNm < 0 ? 180 : 0), nmToDegrees(Math.abs(signedNm)));
      const a = destination(intercept.lat, intercept.lon, p.zn + 90, nmToDegrees(120));
      const b = destination(intercept.lat, intercept.lon, p.zn - 90, nmToDegrees(120));
      ctx.strokeStyle = COLORS[i];
      ctx.fillStyle = COLORS[i];
      ctx.lineWidth = 2;
      for (const offset of offsets) {
        const [ax, ay] = view.project(a.lon + offset, a.lat);
        const [bx, by] = view.project(b.lon + offset, b.lat);
        ctx.beginPath();
        ctx.moveTo(ax, ay);
        ctx.lineTo(bx, by);
        ctx.stroke();
        const [ix, iy] = view.project(intercept.lon + offset, intercept.lat);
        ctx.beginPath();
        ctx.arc(ix, iy, 5, 0, Math.PI * 2);
        ctx.fill();
      }
    }
    if (!position) return;
    ctx.fillStyle = '#0a2540';
    ctx.strokeStyle = '#fff';
    ctx.lineWidth = 2;
    for (const offset of offsets) {
      const [x, y] = view.project(position.lon + offset, position.lat);
      ctx.beginPath();
      ctx.arc(x, y, 7, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    }
  }

  function setPositionFromMap(lon, lat) {
    writeCoordinate('lat', Math.max(-90, Math.min(90, lat)));
    writeCoordinate('lon', normLon(lon));
    updatePositionStatus();
    scheduleCalculations(0);
  }

  map = new MapView($('#navastro-canvas'), {
    land: [],
    onClick: (lon, lat) => setPositionFromMap(lon, lat),
    onMove: (lon, lat) => { $('#navastro-map-status').textContent = `${fmtLat(lat)} · ${fmtLon(normLon(lon))}`; },
  });
  map.addLayer(drawAstro);
  fetch('/data/land.json')
    .then((response) => {
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      return response.json();
    })
    .then((land) => { map.land = land; map.requestDraw(); })
    .catch((error) => console.warn('Fond de carte de NavAstro indisponible :', error));

  table.addEventListener('change', (event) => {
    const bodySelect = event.target.closest('[data-body-column]');
    if (bodySelect) {
      const i = Number(bodySelect.dataset.bodyColumn);
      columns[i].id = bodySelect.value;
      columns[i].result = null;
      const body = bodies.find((item) => item.id === bodySelect.value);
      if (!body || (body.type !== 'soleil' && body.type !== 'lune')) columns[i].limb = 'centre';
      else if (columns[i].limb === 'centre') columns[i].limb = 'inferieur';
      const limbSelect = table.querySelector(`[data-limb-column="${i}"]`);
      limbSelect.value = columns[i].limb;
      updateAllCells();
      scheduleCalculations(0);
      return;
    }
    const limbSelect = event.target.closest('[data-limb-column]');
    if (limbSelect) {
      columns[Number(limbSelect.dataset.limbColumn)].limb = limbSelect.value;
      scheduleCalculations(0);
    }
  });
  table.addEventListener('input', (event) => {
    const input = event.target.closest('[data-hs-column]');
    if (!input) return;
    columns[Number(input.dataset.hsColumn)].hs = input.value;
    scheduleCalculations();
  });

  for (const input of [dateEl, timeEl, $('#navastro-ie'), $('#navastro-coll'), $('#navastro-extra'),
    $('#navastro-eye'), $('#navastro-temp'), $('#navastro-pressure')]) {
    input.addEventListener('input', () => scheduleCalculations());
    input.addEventListener('change', () => scheduleCalculations(0));
  }
  for (const [field, controls] of Object.entries(locationFields)) {
    for (const control of Object.values(controls)) {
      control.addEventListener('input', () => {
        updatePositionStatus();
        scheduleCalculations();
      });
      control.addEventListener('change', () => {
        updatePositionStatus();
        scheduleCalculations(0);
      });
    }
  }
  $('#navastro-now').addEventListener('click', () => { setNow(); scheduleCalculations(0); });
  $('#navastro-fit').addEventListener('click', fitPosition);
  $('#navastro-zoom-in').addEventListener('click', () => map.zoomBy(1.6));
  $('#navastro-zoom-out').addEventListener('click', () => map.zoomBy(1 / 1.6));
  container.querySelectorAll('input[name="navastro-lop-mode"]').forEach((radio) => {
    radio.addEventListener('change', () => {
      if (!radio.checked) return;
      lopMode = radio.value;
      map.requestDraw();
    });
  });

  setNow();
  updatePositionStatus();
  getJSON('/api/astro/corps')
    .then((list) => {
      bodies = list;
      for (const column of columns) {
        if (!bodies.some((body) => body.id === column.id)) column.id = bodies[0]?.id ?? '';
      }
      renderTable();
      scheduleCalculations(0);
    })
    .catch((error) => {
      errorEl.hidden = false;
      errorEl.textContent = `Liste des astres indisponible : ${error.message}`;
    });

  return { onShow() { map.resize(); map.requestDraw(); } };
}
