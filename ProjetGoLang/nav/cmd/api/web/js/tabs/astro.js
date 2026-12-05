// =====================================================================
// Onglet Astro : éphémérides des 64 corps de la navigation astronomique
// (Soleil, Lune, 4 planètes, Polaris, 57 étoiles) et réduction d'une visée
// au sextant. Aucun calcul ici : tout vient de l'API Go
//   GET  /api/astro/corps        -> navapi (liste des corps)
//   POST /api/astro/ephemerides  -> navapi/sfa/api/ephemerides.go
//   POST /api/astro/visee        -> navapi/sfa/api/astro.go
// =====================================================================
import { getJSON, postJSON } from '../lib/api.js';
import { dmToDeg, degToDm } from '../lib/geo.js';

const QUICK_IDS = ['soleil', 'lune', 'polaris', 'venus'];
const STORAGE_KEY = 'navcalc.astro.v1';
const MINUS = '\u2212';
const LIMB_LABEL = { inferieur: 'inférieur', superieur: 'supérieur', centre: 'centre' };
const CLOCK_TIME_RE = /^(?:[01]\d|2[0-3]):[0-5]\d(?::[0-5]\d)?$/;

export default {
  id: 'astro',
  title: 'Astro',
  mount(container) { this._view = createAstroView(container); },
  onShow() { this._view?.onShow(); },
  onHide() { this._view?.onHide(); },
};

// ---------------------------------------------------------------------
// Formatage
// ---------------------------------------------------------------------
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => (
  { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

/** Degrés décimaux -> { d, m } avec minutes arrondies à `decimals` décimales. */
function splitDm(deg, decimals) {
  const abs = Math.abs(deg);
  let d = Math.floor(abs);
  let m = Number(((abs - d) * 60).toFixed(decimals));
  if (m >= 60) { d += 1; m = 0; }
  return { d, m };
}

/** Angle non signé : "294.01°" (décimal) ou "294°00.6′" (degrés + minutes). */
function fmtAngle(deg, mode, pad = 3) {
  if (!Number.isFinite(deg)) return '—';
  if (mode === 'dm') {
    const { d, m } = splitDm(deg, 1);
    return `${String(d).padStart(pad, '0')}°${m.toFixed(1).padStart(4, '0')}′`;
  }
  return `${Math.abs(deg).toFixed(2).padStart(pad + 3, '0')}°`;
}

/** Déclinaison : "S 21.97°" ou "S 21°58.2′". */
function fmtDec(deg, mode) {
  if (!Number.isFinite(deg)) return '—';
  const hemi = deg < 0 ? 'S' : 'N';
  if (mode === 'dm') {
    const { d, m } = splitDm(deg, 1);
    return `${hemi} ${d}°${m.toFixed(1).padStart(4, '0')}′`;
  }
  return `${hemi} ${Math.abs(deg).toFixed(2)}°`;
}

const fmtSigned = (v, digits = 1) => `${v < 0 ? MINUS : '+'}${Math.abs(v).toFixed(digits)}′`;
const fmtArcmin = (v, digits = 1) => `${v.toFixed(digits)}′`;

function fmtEqT(sec) {
  const s = Math.round(Math.abs(sec));
  return `${sec < 0 ? MINUS : '+'}${Math.floor(s / 60)}m${String(s % 60).padStart(2, '0')}s`;
}

const pad2 = (n) => String(n).padStart(2, '0');

/** Date -> { date: 'AAAA-MM-JJ', time: 'HH:MM:SS' } en UTC. */
function utcParts(date) {
  return {
    date: `${date.getUTCFullYear()}-${pad2(date.getUTCMonth() + 1)}-${pad2(date.getUTCDate())}`,
    time: `${pad2(date.getUTCHours())}:${pad2(date.getUTCMinutes())}:${pad2(date.getUTCSeconds())}`,
  };
}

/** Champs date + heure (UTC) -> millisecondes depuis l'époque, ou null si incomplet. */
function readUtcMs(dateEl, timeEl) {
  if (!dateEl.value || !timeEl.value) return null;
  if (!CLOCK_TIME_RE.test(timeEl.value)) return null;
  const time = timeEl.value.length === 5 ? `${timeEl.value}:00` : timeEl.value;
  const ms = Date.parse(`${dateEl.value}T${time}Z`);
  return Number.isNaN(ms) ? null : ms;
}

const isoUtc = (ms) => new Date(ms).toISOString();

function loadState() {
  try { return JSON.parse(localStorage.getItem(STORAGE_KEY)) ?? {}; } catch { return {}; }
}
function saveState(state) {
  try { localStorage.setItem(STORAGE_KEY, JSON.stringify(state)); } catch { /* stockage indisponible */ }
}

// ---------------------------------------------------------------------
// Vue
// ---------------------------------------------------------------------
function createAstroView(container) {
  const saved = loadState();
  const state = {
    corpsId: saved.corpsId ?? 'soleil',
    fmt: saved.fmt === 'dm' ? 'dm' : 'dec',
    lat: Number.isFinite(saved.lat) ? saved.lat : null,
    lon: Number.isFinite(saved.lon) ? saved.lon : null,
    sight: saved.sight ?? {},
  };
  let bodies = [];          // liste des 64 corps (API)
  let ephResult = null;
  let sightResult = null;   // réduction de la visée (/api/astro/visee)
  let sightEph = null;      // éphéméride à l'heure de la visée, avec LHA/Hc/Zn si position estimée
  let ephSeq = 0;
  let sightSeq = 0;
  let ephTimer = 0;
  let sightTimer = 0;
  let liveTimer = 0;

  container.innerHTML = `
    <div class="astro-layout">
      <section class="card astro-card" aria-label="Éphémérides">
        <div class="astro-chips" id="astro-chips" role="tablist" aria-label="Corps célestes"></div>
        <div class="astro-picker" id="astro-picker" hidden>
          <input type="search" id="astro-filter" placeholder="Filtrer : nom, constellation, numéro…" aria-label="Filtrer les corps">
          <div id="astro-picker-list" class="astro-picker-list"></div>
        </div>

        <div class="astro-head">
          <h2 id="astro-name">—</h2>
          <span class="astro-worked" id="astro-worked">—</span>
        </div>

        <div class="astro-controls">
          <div class="field"><label for="astro-date">Date (UTC)</label><input type="date" id="astro-date"></div>
          <div class="field"><label for="astro-time">Heure (UTC, 24 h)</label><input type="text" id="astro-time" placeholder="HH:MM:SS" maxlength="8" pattern="([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?"></div>
          <div class="field astro-now">
            <button type="button" class="btn secondary" id="astro-now">Maintenant</button>
            <label class="astro-check"><input type="checkbox" id="astro-live"> Temps réel</label>
          </div>
          <div class="field"><label for="astro-fmt">Angles</label>
            <select id="astro-fmt"><option value="dec">Degrés décimaux</option><option value="dm">Degrés et minutes</option></select></div>
        </div>

        <div class="error" id="astro-eph-error" hidden></div>
        <div id="astro-eph-result" aria-live="polite"></div>
        <p class="note astro-foot">Positions apparentes géocentriques. Précision : Soleil, Lune et étoiles de l'ordre de la seconde d'arc ;
          Vénus et Mars environ 1′, Jupiter et Saturne environ 2′ (éléments képlériens).</p>
      </section>

      <section class="card astro-card" aria-label="Données de la visée">
        <h2>Visée au sextant</h2>
        <p class="subtitle">Données à saisir au moment de la visée. Corps visé : <strong id="astro-s-body">—</strong>.</p>

        <h3>Heure de la visée</h3>
        <div class="astro-grid">
          <div class="field"><label for="astro-s-date">Date (UTC)</label><input type="date" id="astro-s-date"></div>
          <div class="field"><label for="astro-s-time">Heure lue au chrono (24 h)</label><input type="text" id="astro-s-time" placeholder="HH:MM:SS" maxlength="8" pattern="([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?"></div>
          <div class="field"><label for="astro-s-chrono">Erreur du chrono (s)</label>
            <input type="number" id="astro-s-chrono" step="any" value="0" title="Positive si le chrono avance sur l'UTC"></div>
        </div>
        <div class="btn-row astro-time-actions">
          <button type="button" class="btn secondary" id="astro-s-now">Maintenant</button>
          <button type="button" class="btn secondary" id="astro-s-copy">Heure du panneau éphémérides</button>
          <span class="note" id="astro-s-utc"></span>
        </div>

        <h3>Position estimée</h3>
        <div class="astro-pos">
          <div class="field"><label>Latitude</label>
            <div class="dms" data-field="lat">
              <input type="number" data-k="d" min="0" max="90" step="1" placeholder="Deg" aria-label="Latitude degrés">
              <input type="number" data-k="m" min="0" max="59.999" step="any" placeholder="Min" aria-label="Latitude minutes">
              <select data-k="h" aria-label="Latitude hémisphère"><option value="N">N</option><option value="S">S</option></select>
            </div></div>
          <div class="field"><label>Longitude</label>
            <div class="dms" data-field="lon">
              <input type="number" data-k="d" min="0" max="180" step="1" placeholder="Deg" aria-label="Longitude degrés">
              <input type="number" data-k="m" min="0" max="59.999" step="any" placeholder="Min" aria-label="Longitude minutes">
              <select data-k="h" aria-label="Longitude hémisphère"><option value="E">E</option><option value="W">W</option></select>
            </div></div>
        </div>

        <h3>Hauteur lue</h3>
        <div class="astro-grid">
          <div class="field"><label for="astro-s-hd">Hs : degrés</label><input type="number" id="astro-s-hd" min="0" max="90" step="1" placeholder="Deg"></div>
          <div class="field"><label for="astro-s-hm">Hs : minutes</label><input type="number" id="astro-s-hm" min="0" max="59.99" step="any" placeholder="Min"></div>
          <div class="field"><label for="astro-s-limb">Limbe (Soleil, Lune)</label>
            <select id="astro-s-limb"><option value="inferieur">Inférieur</option><option value="superieur">Supérieur</option><option value="centre">Centre</option></select></div>
        </div>

        <h3>Corrections de l'instrument</h3>
        <div class="astro-grid">
          <div class="field"><label for="astro-s-ie">Erreur d'index (′)</label>
            <input type="number" id="astro-s-ie" step="any" value="0" title="Positive (sur l'arc) si le sextant lit trop fort"></div>
          <div class="field"><label for="astro-s-coll">Collimation (′)</label>
            <input type="number" id="astro-s-coll" step="any" value="0" title="Positive si elle fait lire trop fort"></div>
          <div class="field"><label for="astro-s-extra">Correction diverse (′)</label>
            <input type="number" id="astro-s-extra" step="any" value="0" title="Ajoutée telle quelle à la hauteur"></div>
        </div>
        <p class="note">Erreurs positives : l'instrument lit trop fort, la correction est soustraite.</p>

        <h3>Observateur et atmosphère</h3>
        <div class="astro-grid">
          <div class="field"><label for="astro-s-eye">Hauteur de l'œil (m)</label><input type="number" id="astro-s-eye" min="0" max="100" step="any" value="2"></div>
          <div class="field"><label for="astro-s-temp">Température (°C)</label><input type="number" id="astro-s-temp" step="any" value="10"></div>
          <div class="field"><label for="astro-s-pres">Pression (hPa)</label><input type="number" id="astro-s-pres" min="850" max="1100" step="any" value="1010"></div>
        </div>
        <label class="astro-check astro-std"><input type="checkbox" id="astro-s-std" checked> Réfraction standard (10 °C, 1010 hPa)</label>

        <div class="error" id="astro-s-error" hidden></div>
        <div id="astro-s-result" aria-live="polite"></div>
      </section>
    </div>`;

  const $ = (sel) => container.querySelector(sel);
  const el = {
    chips: $('#astro-chips'), picker: $('#astro-picker'), filter: $('#astro-filter'), pickerList: $('#astro-picker-list'),
    name: $('#astro-name'), worked: $('#astro-worked'),
    date: $('#astro-date'), time: $('#astro-time'), now: $('#astro-now'), live: $('#astro-live'), fmt: $('#astro-fmt'),
    ephError: $('#astro-eph-error'), ephResult: $('#astro-eph-result'),
    sBody: $('#astro-s-body'), sDate: $('#astro-s-date'), sTime: $('#astro-s-time'), sChrono: $('#astro-s-chrono'),
    sNow: $('#astro-s-now'), sCopy: $('#astro-s-copy'), sUtc: $('#astro-s-utc'),
    sHd: $('#astro-s-hd'), sHm: $('#astro-s-hm'), sLimb: $('#astro-s-limb'),
    sIe: $('#astro-s-ie'), sColl: $('#astro-s-coll'), sExtra: $('#astro-s-extra'),
    sEye: $('#astro-s-eye'), sTemp: $('#astro-s-temp'), sPres: $('#astro-s-pres'), sStd: $('#astro-s-std'),
    sError: $('#astro-s-error'), sResult: $('#astro-s-result'),
  };

  // ---------------- Corps célestes ----------------
  const bodyById = (id) => bodies.find((b) => b.id === id);
  const bodyLabel = (b) => (b.numero ? `${b.numero} · ${b.nom}` : b.nom);

  function renderChips() {
    const ids = [...QUICK_IDS];
    if (!ids.includes(state.corpsId)) ids.push(state.corpsId);
    el.chips.innerHTML = ids.map((id) => {
      const b = bodyById(id);
      return `<button type="button" class="astro-chip" role="tab" data-body="${esc(id)}" aria-selected="${id === state.corpsId}">${esc(b?.nom ?? id)}</button>`;
    }).join('')
      + `<button type="button" class="astro-chip astro-chip-all" id="astro-all" aria-expanded="${!el.picker.hidden}">Tous (${bodies.length || 64}) ${el.picker.hidden ? '›' : '‹'}</button>`;
  }

  function renderPicker() {
    const q = el.filter.value.trim().toLowerCase();
    const match = (b) => !q || [b.nom, b.designation ?? '', b.id, String(b.numero ?? '')].some((s) => s.toLowerCase().includes(q));
    const section = (title, list) => (list.length
      ? `<h4>${esc(title)}</h4><div class="astro-picker-grid">${list.map((b) => `
          <button type="button" class="astro-pick${b.id === state.corpsId ? ' active' : ''}" data-body="${esc(b.id)}">
            <span class="astro-pick-name">${esc(bodyLabel(b))}</span>
            <small>${esc(b.designation ?? '')}${b.magnitude !== undefined && b.type === 'etoile' ? ` · mag ${b.magnitude.toFixed(2)}` : ''}</small>
          </button>`).join('')}</div>`
      : '');
    const filtered = bodies.filter(match);
    const html = section('Soleil, Lune et planètes', filtered.filter((b) => b.type !== 'etoile'))
      + section('Étoile polaire', filtered.filter((b) => b.type === 'etoile' && !b.numero))
      + section('Étoiles de l\'Almanach nautique', filtered.filter((b) => b.type === 'etoile' && b.numero));
    el.pickerList.innerHTML = html || '<p class="note">Aucun corps ne correspond.</p>';
  }

  function selectBody(id) {
    state.corpsId = id;
    saveState(state);
    renderChips();
    renderPicker();
    updateBodyNames();
    updateLimbState();
    calcEphemeris();
    calcSightSoon();
  }

  function updateBodyNames() {
    const b = bodyById(state.corpsId);
    el.name.textContent = b ? `${b.nom}${b.designation ? ` · ${b.designation}` : ''}` : state.corpsId;
    el.sBody.textContent = b?.nom ?? state.corpsId;
  }

  /** Le limbe n'a de sens que pour le Soleil et la Lune. */
  function updateLimbState() {
    const b = bodyById(state.corpsId);
    const relevant = !b || b.type === 'soleil' || b.type === 'lune';
    el.sLimb.disabled = !relevant;
    el.sLimb.title = relevant ? '' : 'Les étoiles et les planètes se visent au centre';
  }

  el.chips.addEventListener('click', (e) => {
    const btn = e.target.closest('button');
    if (!btn) return;
    if (btn.id === 'astro-all') {
      el.picker.hidden = !el.picker.hidden;
      renderChips();
      if (!el.picker.hidden) { renderPicker(); el.filter.focus(); }
      return;
    }
    if (btn.dataset.body) selectBody(btn.dataset.body);
  });
  el.pickerList.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-body]');
    if (!btn) return;
    el.picker.hidden = true;
    selectBody(btn.dataset.body);
  });
  el.filter.addEventListener('input', renderPicker);

  // ---------------- Position estimée ----------------
  function fieldEls(field) {
    const root = container.querySelector(`.astro-pos .dms[data-field="${field}"]`);
    return { d: root.querySelector('[data-k="d"]'), m: root.querySelector('[data-k="m"]'), h: root.querySelector('[data-k="h"]') };
  }

  function writeCoordinate(field, deg) {
    const f = fieldEls(field);
    if (deg === null) { f.d.value = ''; f.m.value = ''; return; }
    const { d, m, neg } = degToDm(deg);
    f.d.value = d;
    f.m.value = m;
    f.h.value = field === 'lat' ? (neg ? 'S' : 'N') : (neg ? 'W' : 'E');
  }

  /** Lit un champ DMS : degrés décimaux, null si vide ou invalide. */
  function readCoordinate(field) {
    const f = fieldEls(field);
    if (f.d.value === '') return null;
    const max = field === 'lat' ? 90 : 180;
    const deg = dmToDeg(parseFloat(f.d.value), f.m.value === '' ? 0 : parseFloat(f.m.value), f.h.value === 'S' || f.h.value === 'W');
    return deg === null || Math.abs(deg) > max ? null : deg;
  }

  function readPosition() {
    const lat = readCoordinate('lat');
    const lon = readCoordinate('lon');
    return lat === null || lon === null ? null : { lat, lon };
  }

  container.querySelector('.astro-pos').addEventListener('input', () => {
    state.lat = readCoordinate('lat');
    state.lon = readCoordinate('lon');
    saveState(state);
    calcSightSoon();
  });

  // ---------------- Panneau 1 : éphémérides ----------------
  function setNow() {
    const p = utcParts(new Date());
    el.date.value = p.date;
    el.time.value = p.time;
  }

  function calcEphemerisSoon() {
    clearTimeout(ephTimer);
    ephTimer = setTimeout(calcEphemeris, 200);
  }

  async function calcEphemeris() {
    clearTimeout(ephTimer);
    const ms = readUtcMs(el.date, el.time);
    if (ms === null) { showEphError('Renseignez la date et l\'heure UTC.'); return; }
    const my = ++ephSeq;
    try {
      const data = await postJSON('/api/astro/ephemerides', { corps: state.corpsId, utc: isoUtc(ms) });
      if (my !== ephSeq) return;
      ephResult = data;
      showEphError('');
    } catch (e) {
      if (my !== ephSeq) return;
      ephResult = null;
      showEphError(e.message);
    }
    renderEphemeris();
  }

  function showEphError(msg) {
    el.ephError.hidden = !msg;
    el.ephError.textContent = msg;
  }

  const tableRow = (l1, v1, l2, v2) => `<span class="lbl">${l1}</span><span class="val">${v1}</span><span class="lbl">${l2}</span><span class="val">${v2}</span>`;

  function renderEphemeris() {
    const r = ephResult;
    if (!r) { el.ephResult.innerHTML = ''; el.worked.textContent = '—'; return; }
    const f = state.fmt;
    const t = r.utc.slice(11, 19);
    el.worked.textContent = `calculé pour ${t} UTC`;
    const isStar = r.corps.type === 'etoile';

    el.ephResult.innerHTML = `
      <div class="astro-table">
        <div class="astro-cols"><span>HOUR ANGLE</span><span>DEC</span></div>
        ${tableRow('GHA', fmtAngle(r.gha, f), 'Dec', fmtDec(r.dec, f))}
        ${tableRow('SHA', fmtAngle(r.sha, f), 'd', isStar ? '—' : fmtSigned(r.d))}
        ${tableRow('GHA Aries', fmtAngle(r.ghaAries, f), 'SD', r.sd > 0 ? fmtArcmin(r.sd) : '—')}
        ${tableRow(r.eqt !== undefined ? 'EqT' : '', r.eqt !== undefined ? fmtEqT(r.eqt) : '', 'HP', r.hp > 0 ? fmtArcmin(r.hp) : '—')}
      </div>
      <p class="note">ΔT <strong>${r.deltaT.toFixed(1)} s</strong> · ascension droite ${fmtAngle(r.ra, f)}${r.distance
        ? ` · distance ${r.corps.type === 'lune' ? `${Math.round(r.distance).toLocaleString('fr-FR')} km` : `${r.distance.toFixed(4)} UA`}` : ''}</p>`;
  }

  el.now.addEventListener('click', () => { setNow(); calcEphemeris(); });
  el.date.addEventListener('change', calcEphemeris);
  el.time.addEventListener('input', calcEphemerisSoon);
  el.time.addEventListener('change', calcEphemeris);
  el.fmt.addEventListener('change', () => {
    state.fmt = el.fmt.value === 'dm' ? 'dm' : 'dec';
    saveState(state);
    renderEphemeris();
    renderSight();
  });

  function startLive() {
    stopLive();
    liveTimer = setInterval(() => { setNow(); calcEphemeris(); }, 1000);
  }
  function stopLive() { clearInterval(liveTimer); liveTimer = 0; }
  el.live.addEventListener('change', () => {
    if (el.live.checked) { setNow(); calcEphemeris(); startLive(); } else stopLive();
  });

  // ---------------- Panneau 2 : visée ----------------
  const SIGHT_FIELDS = {
    sHd: 'hd', sHm: 'hm', sLimb: 'limb', sIe: 'ie', sColl: 'coll', sExtra: 'extra',
    sEye: 'eye', sTemp: 'temp', sPres: 'pres', sChrono: 'chrono',
  };

  function restoreSight() {
    for (const [key, name] of Object.entries(SIGHT_FIELDS)) {
      if (state.sight[name] !== undefined) el[key].value = state.sight[name];
    }
    el.sStd.checked = state.sight.std !== false;
    applyStd();
  }

  function persistSight() {
    for (const [key, name] of Object.entries(SIGHT_FIELDS)) state.sight[name] = el[key].value;
    state.sight.std = el.sStd.checked;
    saveState(state);
  }

  function applyStd() {
    if (el.sStd.checked) { el.sTemp.value = 10; el.sPres.value = 1010; }
    el.sTemp.disabled = el.sPres.disabled = el.sStd.checked;
  }

  function sightUtcMs() {
    const ms = readUtcMs(el.sDate, el.sTime);
    if (ms === null) return null;
    const err = parseFloat(el.sChrono.value);
    return ms - (Number.isFinite(err) ? err : 0) * 1000;
  }

  function updateSightUtc() {
    const ms = sightUtcMs();
    el.sUtc.textContent = ms === null ? '' : `UTC corrigée : ${utcParts(new Date(ms)).time}`;
  }

  function calcSightSoon() {
    updateSightUtc();
    clearTimeout(sightTimer);
    sightTimer = setTimeout(calcSight, 300);
  }

  async function calcSight() {
    clearTimeout(sightTimer);
    const ms = sightUtcMs();
    const hd = parseFloat(el.sHd.value);
    const hm = el.sHm.value === '' ? 0 : parseFloat(el.sHm.value);
    const pos = readPosition();
    if (ms === null || (!Number.isFinite(hd) && !pos)) {
      sightResult = null;
      sightEph = null;
      showSightError('');
      renderSight();
      return;
    }

    // Sans hauteur lue : seulement LHA, Hc et Zn à la position estimée.
    if (!Number.isFinite(hd)) {
      const my = ++sightSeq;
      try {
        const data = await postJSON('/api/astro/ephemerides', { corps: state.corpsId, utc: isoUtc(ms), lat: pos.lat, lon: pos.lon });
        if (my !== sightSeq) return;
        sightResult = null;
        sightEph = data;
        showSightError('');
      } catch (e) {
        if (my !== sightSeq) return;
        sightResult = null;
        sightEph = null;
        showSightError(e.message);
      }
      renderSight();
      return;
    }

    const num = (input) => { const v = parseFloat(input.value); return Number.isFinite(v) ? v : 0; };
    const req = {
      corps: state.corpsId,
      utc: isoUtc(ms),
      hs: hd + (Number.isFinite(hm) ? hm : 0) / 60,
      indexError: num(el.sIe),
      collimation: num(el.sColl),
      extra: num(el.sExtra),
      eyeHeight: num(el.sEye),
      temperature: el.sStd.checked ? 10 : num(el.sTemp),
      pressure: el.sStd.checked ? 1010 : num(el.sPres),
      limb: el.sLimb.disabled ? 'centre' : el.sLimb.value,
    };
    if (pos) { req.lat = pos.lat; req.lon = pos.lon; }
    const my = ++sightSeq;
    try {
      const data = await postJSON('/api/astro/visee', req);
      if (my !== sightSeq) return;
      sightResult = data;
      sightEph = data.ephemeris;
      showSightError('');
    } catch (e) {
      if (my !== sightSeq) return;
      sightResult = null;
      sightEph = null;
      showSightError(e.message);
    }
    renderSight();
  }

  function showSightError(msg) {
    el.sError.hidden = !msg;
    el.sError.textContent = msg;
  }

  /** Angle horaire local, Hc et Zn à la position estimée, à l'heure de la visée. */
  function renderPositionBlock(e) {
    const f = state.fmt;
    const p = e.position;
    const lonLabel = p.lon < 0 ? `${MINUS} Long W` : '+ Long E';
    return `
      <h3>À la position estimée <small class="astro-utc">${e.utc.slice(11, 19)} UTC</small></h3>
      <div class="astro-big">
        <div><span>Azimut vrai Zn</span><strong>${fmtAngle(p.zn, f)}</strong></div>
        <div><span>Hauteur estimée Hc</span><strong>${p.hc < 0 ? MINUS : ''}${fmtAngle(Math.abs(p.hc), f, 2)}</strong>
          ${p.hc < 0 ? '<small>sous l\'horizon</small>' : ''}</div>
      </div>
      <div class="astro-table">
        <div class="astro-cols"><span>HOUR ANGLE</span><span>ARIES</span></div>
        ${tableRow('GHA', fmtAngle(e.gha, f), 'GHA Aries', fmtAngle(e.ghaAries, f))}
        ${tableRow(lonLabel, fmtAngle(Math.abs(p.lon), f), 'LHA Aries', fmtAngle(p.lhaAries, f))}
        ${tableRow('= LHA', fmtAngle(p.lha, f), '', '')}
      </div>`;
  }

  function renderSight() {
    const r = sightResult;
    const position = sightEph?.position ? renderPositionBlock(sightEph) : '';
    if (!r) {
      el.sResult.innerHTML = position
        + (el.sError.hidden ? '<p class="astro-hint">Saisissez la hauteur lue au sextant pour obtenir la hauteur observée Ho'
          + (position ? ' et l\'intercept.' : ', et une position estimée pour LHA, Hc, Zn et l\'intercept.') + '</p>' : '');
      return;
    }
    const f = state.fmt;
    const step = (label, value, strong = false) => `<tr${strong ? ' class="total"' : ''}><td>${label}</td><td>${value}</td></tr>`;
    const hasLimbCorr = r.semiDiameter !== 0;
    const intercept = r.intercept !== undefined
      ? `<div><span>Intercept a</span><strong>${Math.abs(r.intercept).toFixed(1)} Mn</strong><small>${r.interceptSense === 'vers' ? 'vers le corps' : 'contre le corps'}</small></div>`
      : '';
    el.sResult.innerHTML = `
      ${position}
      <h3>Hauteur observée</h3>
      <div class="astro-big astro-big-sight">
        <div><span>Hauteur observée Ho</span><strong>${fmtAngle(r.ho, f, 2)}</strong></div>
        ${intercept}
      </div>
      ${r.warnings?.length ? `<div class="warn">${r.warnings.map(esc).join('<br>')}</div>` : ''}
      <table class="permis-table astro-steps">
        <thead><tr><th>Étape</th><th>Valeur</th></tr></thead>
        <tbody>
          ${step('Hs : hauteur lue', fmtAngle(r.hs, 'dm', 2))}
          ${step('Index', fmtSigned(r.indexCorr, 2))}
          ${step('Collimation', fmtSigned(r.collimationCorr, 2))}
          ${r.extraCorr !== 0 ? step('Correction diverse', fmtSigned(r.extraCorr, 2)) : ''}
          ${step('Dépression de l\'horizon', fmtSigned(-r.dip, 2))}
          ${step('Ha : hauteur apparente', fmtAngle(r.ha, 'dm', 2), true)}
          ${step(`Réfraction (${r.temperature.toFixed(0)} °C, ${r.pressure.toFixed(0)} hPa)`, fmtSigned(-r.refraction, 2))}
          ${hasLimbCorr ? step(`Demi-diamètre (limbe ${LIMB_LABEL[r.limb] ?? r.limb})`, fmtSigned(r.semiDiameter, 2)) : ''}
          ${step('Parallaxe en hauteur', fmtSigned(r.parallax, 2))}
          ${step('Ho : hauteur observée', fmtAngle(r.ho, 'dm', 2), true)}
          ${r.withPosition ? step('Hc : hauteur estimée', fmtAngle(r.position.hc, 'dm', 2)) : ''}
        </tbody>
      </table>
      ${r.withPosition ? '' : '<p class="astro-hint">Ajoutez une position estimée pour obtenir LHA, Hc, Zn et l\'intercept.</p>'}`;
  }

  el.sStd.addEventListener('change', () => { applyStd(); persistSight(); calcSightSoon(); });
  el.sNow.addEventListener('click', () => {
    const p = utcParts(new Date());
    el.sDate.value = p.date;
    el.sTime.value = p.time;
    el.sChrono.value = 0;
    persistSight();
    calcSightSoon();
  });
  el.sCopy.addEventListener('click', () => {
    el.sDate.value = el.date.value;
    el.sTime.value = el.time.value.length === 5 ? `${el.time.value}:00` : el.time.value;
    calcSightSoon();
  });
  for (const input of [el.sDate, el.sTime, el.sHd, el.sHm, el.sLimb, el.sIe, el.sColl, el.sExtra, el.sEye, el.sTemp, el.sPres, el.sChrono]) {
    input.addEventListener('input', () => { persistSight(); calcSightSoon(); });
    input.addEventListener('change', () => { persistSight(); calcSightSoon(); });
  }

  // ---------------- Initialisation ----------------
  setNow();
  el.sDate.value = el.date.value;
  el.sTime.value = el.time.value;
  el.fmt.value = state.fmt;
  writeCoordinate('lat', state.lat);
  writeCoordinate('lon', state.lon);
  restoreSight();
  updateLimbState();
  updateSightUtc();
  renderChips();
  renderSight();

  getJSON('/api/astro/corps')
    .then((list) => {
      bodies = list;
      if (!bodyById(state.corpsId)) state.corpsId = 'soleil';
      renderChips();
      renderPicker();
      updateBodyNames();
      updateLimbState();
      calcEphemeris();
      calcSightSoon();
    })
    .catch((e) => showEphError(`Liste des corps indisponible : ${e.message}`));

  return {
    onShow() { if (el.live.checked) startLive(); },
    onHide() { stopLive(); },
  };
}
