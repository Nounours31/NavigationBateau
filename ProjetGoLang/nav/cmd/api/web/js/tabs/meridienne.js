import { postJSON } from '../lib/api.js';
import { degToDm, dmToDeg, fmtLat, fmtLon } from '../lib/geo.js';

const PAD2 = (n) => String(n).padStart(2, '0');
const MINUS = '\u2212';
const CLOCK_TIME_RE = /^(?:[01]\d|2[0-3]):[0-5]\d(?::[0-5]\d)?$/;

export default {
  id: 'meridienne',
  title: 'Méridienne',
  mount(container) { this._view = createMeridienneView(container); },
  onShow() { this._view?.onShow(); },
  onHide() { this._view?.onHide(); },
};

function createMeridienneView(container) {
  let result = null;
  let error = '';
  let seq = 0;
  let timer = 0;
  let observedHsValue = '';
  let resizeObserver;

  container.innerHTML = `
    <div class="meridienne-layout">
      <section class="card meridienne-settings">
        <h2>Passage d'un astre au méridien</h2>
        <p class="subtitle">Estimez l'heure du passage au méridien et préparez vos observations.</p>

        <h3>Référence UTC et position estimée</h3>
        <div class="meridienne-grid">
          <div class="field"><label for="meridienne-body">Astre observé au méridien</label>
            <select id="meridienne-body"><option value="soleil">Soleil</option><option value="polaris">Étoile Polaire</option></select></div>
          <div class="field"><label for="meridienne-date">Date UTC</label><input id="meridienne-date" type="date"></div>
          <div class="field"><label for="meridienne-time">Heure du point estimé (UTC, 24 h)</label><input id="meridienne-time" type="text" placeholder="HH:MM:SS" maxlength="8" pattern="([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?"></div>
        </div>
        <div class="meridienne-grid meridienne-coordinates">
          <div class="field"><label>Latitude estimée</label>
            <div class="dms" data-coordinate="lat">
              <input data-part="degrees" type="number" min="0" max="90" step="1" placeholder="Deg" aria-label="Latitude degrés">
              <input data-part="minutes" type="number" min="0" max="59.999" step="any" placeholder="Min" aria-label="Latitude minutes">
              <select data-part="hemisphere" aria-label="Latitude hémisphère"><option>N</option><option>S</option></select>
            </div>
          </div>
          <div class="field"><label>Longitude estimée</label>
            <div class="dms" data-coordinate="lon">
              <input data-part="degrees" type="number" min="0" max="180" step="1" placeholder="Deg" aria-label="Longitude degrés">
              <input data-part="minutes" type="number" min="0" max="59.999" step="any" placeholder="Min" aria-label="Longitude minutes">
              <select data-part="hemisphere" aria-label="Longitude hémisphère"><option>E</option><option>W</option></select>
            </div>
          </div>
          <div class="field"><label for="meridienne-course">Cap vrai (°)</label><input id="meridienne-course" type="number" min="0" max="359.9" step="0.1" value="0"></div>
          <div class="field"><label for="meridienne-speed">Vitesse (nd)</label><input id="meridienne-speed" type="number" min="0" max="100" step="0.1" value="0"></div>
        </div>
        <h3>Sextant et conditions</h3>
        <div class="meridienne-grid">
          <div class="field"><label for="meridienne-eye">Hauteur de l'œil (m)</label><input id="meridienne-eye" type="number" min="0" max="100" step="any" value="2"></div>
          <div class="field"><label for="meridienne-limb">Limbe solaire</label>
            <select id="meridienne-limb"><option value="inferieur">Inférieur</option><option value="superieur">Supérieur</option><option value="centre">Centre</option></select></div>
          <div class="field"><label for="meridienne-index">Erreur d'index (′)</label><input id="meridienne-index" type="number" step="any" value="0"></div>
          <div class="field"><label for="meridienne-collimation">Collimation (′)</label><input id="meridienne-collimation" type="number" step="any" value="0"></div>
          <div class="field"><label for="meridienne-extra">Correction diverse (′)</label><input id="meridienne-extra" type="number" step="any" value="0"></div>
          <div class="field"><label for="meridienne-temperature">Température (°C)</label><input id="meridienne-temperature" type="number" min="-50" max="60" step="any" value="10"></div>
          <div class="field"><label for="meridienne-pressure">Pression (hPa)</label><input id="meridienne-pressure" type="number" min="850" max="1100" step="any" value="1010"></div>
          <div class="field"><label for="meridienne-precision">Précision de lecture (′)</label><input id="meridienne-precision" type="number" min="0.01" max="30" step="any" value="1"></div>
        </div>
        <div class="error" id="meridienne-error" hidden></div>
      </section>

      <section class="card meridienne-results">
        <div class="meridienne-summary" id="meridienne-summary">
          <h3>Résultat prévisionnel</h3>
          <p class="placeholder">Renseignez l'heure et la position estimée pour calculer le passage.</p>
        </div>
        <div class="meridienne-chart-wrap">
          <canvas id="meridienne-chart" aria-label="Trajectoire prévue de la hauteur du Soleil sur six heures"></canvas>
        </div>
        <div class="meridienne-legend">
          <span><i class="meridienne-swatch"></i> Hs prévue au sextant</span>
          <span><i class="meridienne-swatch uncertainty"></i> Incertitude de lecture ± précision saisie</span>
          <span><i class="meridienne-swatch observed"></i> Hs observée au passage</span>
        </div>
      </section>
    </div>
    <section class="card meridienne-passages">
      <h3>Passages à hauteurs égales</h3>
      <p class="subtitle">Saisissez les Hs réellement mesurées et leurs heures UTC. La moyenne des heures est calculée si les deux hauteurs sont compatibles à 0,1° près de la cible ; les longitudes obtenues sont ensuite moyennées.</p>
      <div class="meridienne-table-wrap">
        <table class="meridienne-table">
          <thead><tr><th>Hs cible</th><th>Passage avant (UTC)</th><th>Hs mesurée avant</th><th>Heure de saisie avant (UTC, 24 h)</th><th>Passage après (UTC)</th><th>Hs mesurée après</th><th>Heure de saisie après (UTC, 24 h)</th><th>Moyenne des saisies (UTC)</th><th>Longitude estimée</th></tr></thead>
          <tbody id="meridienne-passages"><tr><td colspan="9" class="note">Les passages seront calculés avec la courbe de l'astre.</td></tr></tbody>
        </table>
      </div>
      <div class="meridienne-longitude-summary" role="status" aria-live="polite">
        <strong>Longitude moyenne estimée</strong>
        <span id="meridienne-mean-longitude">Saisissez au moins deux paires de mesures valides.</span>
      </div>
    </section>`;

  const $ = (selector) => container.querySelector(selector);
  const chart = $('#meridienne-chart');
  const dateEl = $('#meridienne-date');
  const timeEl = $('#meridienne-time');
  const errorEl = $('#meridienne-error');
  const summaryEl = $('#meridienne-summary');
  const passagesEl = $('#meridienne-passages');
  const meanLongitudeEl = $('#meridienne-mean-longitude');
  const passageReadings = new Map();
  const coordinates = {};
  for (const field of ['lat', 'lon']) {
    const root = container.querySelector(`[data-coordinate="${field}"]`);
    coordinates[field] = {
      degrees: root.querySelector('[data-part="degrees"]'),
      minutes: root.querySelector('[data-part="minutes"]'),
      hemisphere: root.querySelector('[data-part="hemisphere"]'),
    };
  }

  function setNow() {
    const now = new Date();
    dateEl.value = `${now.getUTCFullYear()}-${PAD2(now.getUTCMonth() + 1)}-${PAD2(now.getUTCDate())}`;
    timeEl.value = `${PAD2(now.getUTCHours())}:${PAD2(now.getUTCMinutes())}:${PAD2(now.getUTCSeconds())}`;
  }

  function writeCoordinate(field, value) {
    const parts = coordinates[field];
    const { d, m, neg } = degToDm(value);
    parts.degrees.value = d;
    parts.minutes.value = m;
    parts.hemisphere.value = field === 'lat' ? (neg ? 'S' : 'N') : (neg ? 'W' : 'E');
  }

  function readCoordinate(field) {
    const parts = coordinates[field];
    if (parts.degrees.value === '' && parts.minutes.value === '') return null;
    const value = dmToDeg(
      parseFloat(parts.degrees.value),
      parts.minutes.value === '' ? 0 : parseFloat(parts.minutes.value),
      parts.hemisphere.value === 'S' || parts.hemisphere.value === 'W',
    );
    const limit = field === 'lat' ? 90 : 180;
    return value === null || Math.abs(value) > limit ? null : value;
  }

  function number(id) {
    const input = $(`#${id}`);
    if (input.value.trim() === '') {
      throw new Error(`Renseignez le champ « ${$(`label[for="${id}"]`).textContent} ».`);
    }
    const value = Number(input.value);
    if (!Number.isFinite(value)) throw new Error(`Valeur invalide : ${$(`label[for="${id}"]`).textContent}`);
    return value;
  }

  function buildRequest() {
    if (!dateEl.value || !timeEl.value) throw new Error('Renseignez la date et l’heure UTC de la position estimée.');
    if (!CLOCK_TIME_RE.test(timeEl.value)) throw new Error('Heure invalide : utilisez le format 24 h HH:MM ou HH:MM:SS.');
    const time = timeEl.value.length === 5 ? `${timeEl.value}:00` : timeEl.value;
    const parsed = Date.parse(`${dateEl.value}T${time}Z`);
    if (Number.isNaN(parsed)) throw new Error('Date ou heure UTC invalide.');
    const lat = readCoordinate('lat');
    const lon = readCoordinate('lon');
    if (lat === null || lon === null) throw new Error('Renseignez une latitude et une longitude valides.');
    const request = {
      body: $('#meridienne-body').value,
      utc: new Date(parsed).toISOString(),
      lat, lon,
      course: number('meridienne-course'),
      speed: number('meridienne-speed'),
      eyeHeight: number('meridienne-eye'),
      limb: $('#meridienne-limb').value,
      indexError: number('meridienne-index'),
      collimation: number('meridienne-collimation'),
      extra: number('meridienne-extra'),
      temperature: number('meridienne-temperature'),
      pressure: number('meridienne-pressure'),
      precision: number('meridienne-precision'),
    };
    const observedInput = $('#meridienne-hs-observed');
    const observed = observedInput ? observedInput.value : observedHsValue;
    observedHsValue = observed;
    if (observed.trim() !== '') {
      const observedValue = Number(observed);
      if (!Number.isFinite(observedValue)) throw new Error('Valeur invalide : Hs lue à la méridienne.');
      request.hsObserved = observedValue;
    }
    return request;
  }

  function schedule(delay = 350) {
    clearTimeout(timer);
    timer = setTimeout(calculate, delay);
  }

  async function calculate() {
    const currentSeq = ++seq;
    try {
      const request = buildRequest();
      const data = await postJSON('/api/astro/meridienne', request);
      if (currentSeq !== seq) return;
      result = data;
      error = '';
    } catch (e) {
      if (currentSeq !== seq) return;
      result = null;
      error = e.message;
    }
    render();
  }

  const fmtAngle = (deg) => `${deg.toLocaleString('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}°`;
  const fmtTime = (iso) => new Date(iso).toLocaleTimeString('fr-FR', { timeZone: 'UTC', hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false });
  const escapeHtml = (value) => String(value).replace(/[&<>"']/g, (char) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  })[char]);

  function getPassageReading(drop) {
    const key = drop.toFixed(2);
    if (!passageReadings.has(key)) {
      passageReadings.set(key, {
        beforeHs: '', beforeTime: '', afterHs: '', afterTime: '',
        longitudeFor: '', longitudeText: '', longitudeDegrees: null,
        longitudeStatus: 'idle', longitudeRequestId: 0,
      });
    }
    return passageReadings.get(key);
  }

  function resetPassageLongitude(reading, cell) {
    reading.longitudeRequestId += 1;
    reading.longitudeFor = '';
    reading.longitudeText = '';
    reading.longitudeDegrees = null;
    reading.longitudeStatus = 'idle';
    cell.textContent = '—';
    updateMeanLongitude();
  }

  function updateMeanLongitude() {
    const readings = Array.from(passagesEl.querySelectorAll('tr[data-drop]'))
      .map((row) => getPassageReading(Number(row.dataset.drop)));
    const pending = readings.filter((reading) => reading.longitudeStatus === 'pending').length;
    const errors = readings.filter((reading) => reading.longitudeStatus === 'error').length;
    const longitudes = readings
      .filter((reading) => reading.longitudeStatus === 'ready')
      .map((reading) => reading.longitudeDegrees);

    if (pending > 0) {
      meanLongitudeEl.textContent = `Calcul des longitudes en cours (${pending} restant${pending > 1 ? 's' : ''})…`;
      return;
    }
    if (longitudes.length < 2) {
      if (errors > 0) {
        meanLongitudeEl.textContent = `${errors} erreur${errors > 1 ? 's' : ''} ; au moins deux longitudes valides sont nécessaires.`;
      } else if (longitudes.length === 1) {
        meanLongitudeEl.textContent = 'Une seule longitude disponible ; il en faut au moins deux pour calculer la moyenne.';
      } else {
        meanLongitudeEl.textContent = 'Saisissez au moins deux paires de mesures valides.';
      }
      return;
    }

    const radians = longitudes.map((longitude) => longitude * Math.PI / 180);
    const x = radians.reduce((sum, angle) => sum + Math.cos(angle), 0);
    const y = radians.reduce((sum, angle) => sum + Math.sin(angle), 0);
    if (Math.hypot(x, y) <= longitudes.length * 1e-12) {
      meanLongitudeEl.textContent = 'Moyenne indéterminée : les longitudes sont opposées.';
      return;
    }
    const longitude = ((Math.atan2(y, x) * 180 / Math.PI + 540) % 360) - 180;
    const partial = errors > 0 ? ` ; ${errors} erreur${errors > 1 ? 's' : ''} ignorée${errors > 1 ? 's' : ''}` : '';
    meanLongitudeEl.textContent = `${fmtLon(longitude)} (moyenne de ${longitudes.length} passages${partial})`;
  }

  async function updatePassageLongitude(reading, meanUTC, cell) {
    const utc = meanUTC.toISOString();
    const cacheKey = `${result.body}:${utc}`;
    if (reading.longitudeFor === cacheKey) {
      cell.textContent = reading.longitudeText || 'Calcul…';
      updateMeanLongitude();
      return;
    }
    reading.longitudeFor = cacheKey;
    reading.longitudeText = 'Calcul…';
    reading.longitudeDegrees = null;
    reading.longitudeStatus = 'pending';
    const requestId = ++reading.longitudeRequestId;
    cell.textContent = reading.longitudeText;
    updateMeanLongitude();
    try {
      const ephemeris = await postJSON('/api/astro/ephemerides', { corps: result.body, utc });
      if (reading.longitudeRequestId !== requestId) return;
      const longitude = ((-ephemeris.gha + 540) % 360) - 180;
      reading.longitudeText = fmtLon(longitude);
      reading.longitudeDegrees = longitude;
      reading.longitudeStatus = 'ready';
    } catch (requestError) {
      if (reading.longitudeRequestId !== requestId) return;
      reading.longitudeText = `Erreur : ${requestError.message}`;
      reading.longitudeStatus = 'error';
    }
    cell.textContent = reading.longitudeText;
    updateMeanLongitude();
  }

  function renderPassages() {
    passagesEl.innerHTML = result.passages.length
      ? result.passages.map((passage) => {
        const key = passage.dropDegrees.toFixed(2);
        const reading = getPassageReading(passage.dropDegrees);
        return `<tr data-drop="${key}">
          <td>${fmtAngle(passage.targetHs)}</td>
          <td>${fmtTime(passage.beforeUtc)}</td>
          <td><input type="number" step="any" aria-label="Hs mesurée avant pour ${fmtAngle(passage.targetHs)}" data-reading="beforeHs" value="${escapeHtml(reading.beforeHs)}"></td>
          <td><input type="text" placeholder="HH:MM:SS" maxlength="8" pattern="([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?" aria-label="Heure UTC 24 h avant pour ${fmtAngle(passage.targetHs)}" data-reading="beforeTime" value="${escapeHtml(reading.beforeTime)}"></td>
          <td>${fmtTime(passage.afterUtc)}</td>
          <td><input type="number" step="any" aria-label="Hs mesurée après pour ${fmtAngle(passage.targetHs)}" data-reading="afterHs" value="${escapeHtml(reading.afterHs)}"></td>
          <td><input type="text" placeholder="HH:MM:SS" maxlength="8" pattern="([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?" aria-label="Heure UTC 24 h après pour ${fmtAngle(passage.targetHs)}" data-reading="afterTime" value="${escapeHtml(reading.afterTime)}"></td>
          <td data-mean class="meridienne-mean">Saisir HS et Heure</td>
          <td data-longitude class="meridienne-longitude">—</td>
        </tr>`;
      }).join('')
      : '<tr><td colspan="9" class="note">Aucun passage à hauteur égale exploitable dans la fenêtre affichée.</td></tr>';
    for (const row of passagesEl.querySelectorAll('tr[data-drop]')) updatePassageMean(row);
    updateMeanLongitude();
  }

  function updatePassageMean(row) {
    const key = row.dataset.drop;
    const reading = getPassageReading(Number(key));
    const output = row.querySelector('[data-mean]');
    const longitudeCell = row.querySelector('[data-longitude]');
    const beforeHs = Number(reading.beforeHs);
    const afterHs = Number(reading.afterHs);
    if (!reading.beforeHs.trim() || !reading.afterHs.trim() || !Number.isFinite(beforeHs) || !Number.isFinite(afterHs)) {
      output.textContent = 'Saisir HS et Heure';
      resetPassageLongitude(reading, longitudeCell);
      return;
    }
    if (Math.abs(beforeHs - afterHs) > 0.100000001) {
      output.textContent = 'Hs incompatibles (> 0,1°)';
      resetPassageLongitude(reading, longitudeCell);
      return;
    }
    if (!reading.beforeTime || !reading.afterTime) {
      output.textContent = 'Saisir HS et Heure';
      resetPassageLongitude(reading, longitudeCell);
      return;
    }
    const transit = Date.parse(result.transitUtc);
    const date = result.transitUtc.slice(0, 10);
    const toUtcMillis = (time, side) => {
      const normalized = time.length === 5 ? `${time}:00` : time;
      if (!CLOCK_TIME_RE.test(time)) return null;
      let value = Date.parse(`${date}T${normalized}Z`);
      if (!Number.isFinite(value)) return null;
      if (side === 'before') {
        while (value >= transit) value -= 86400000;
      } else {
        while (value <= transit) value += 86400000;
      }
      return value;
    };
    const before = toUtcMillis(reading.beforeTime, 'before');
    const after = toUtcMillis(reading.afterTime, 'after');
    if (before === null || after === null) {
      output.textContent = 'Heure invalide';
      resetPassageLongitude(reading, longitudeCell);
      return;
    }
    const meanUTC = new Date((before + after) / 2);
    output.textContent = fmtTime(meanUTC.toISOString());
    updatePassageLongitude(reading, meanUTC, longitudeCell);
  }

  function render() {
    errorEl.hidden = !error;
    errorEl.textContent = error;
    if (!result) {
      const observedInput = observedHsValue === '' ? '' : `<div class="meridienne-observed-field"><label for="meridienne-hs-observed">Hs lue à la méridienne (°)</label><input id="meridienne-hs-observed" type="number" min="0" max="90" step="any" placeholder="Optionnel" value="${escapeHtml(observedHsValue)}"></div>`;
      summaryEl.innerHTML = `<h3>Résultat prévisionnel</h3><p class="placeholder">${error ? 'Corrigez les données pour afficher le calcul.' : 'Renseignez l’heure et la position estimée pour calculer le passage.'}</p>${observedInput}`;
      passagesEl.innerHTML = '<tr><td colspan="9" class="note">Les passages seront calculés avec la courbe de l’astre.</td></tr>';
      meanLongitudeEl.textContent = 'Calculez les passages et saisissez au moins deux paires de mesures valides.';
      drawChart();
      return;
    }
    const bodyName = result.body === 'polaris' ? 'de l’étoile Polaire' : 'du Soleil';
    chart.setAttribute('aria-label', `Trajectoire prévue de ${result.body === 'polaris' ? 'l’étoile Polaire' : 'Soleil'} sur ${result.windowMinutes / 60} heures`);
    summaryEl.innerHTML = `
      <h3>Passage prévisionnel ${bodyName}</h3>
      <div class="meridienne-result-grid">
        <div><span>Hauteur calculée Hc</span><strong>${fmtAngle(result.hc)}</strong></div>
        <div class="meridienne-observed-field"><span>Hauteur sextant prévue Hs</span><strong>${result.hs === undefined ? '—' : fmtAngle(result.hs)}</strong>
          <label for="meridienne-hs-observed">Hs lue à la méridienne (°)</label>
          <input id="meridienne-hs-observed" type="number" min="0" max="90" step="any" placeholder="Optionnel" value="${escapeHtml(observedHsValue)}"></div>
        <div><span>Déclinaison</span><strong>${fmtAngle(result.dec)}</strong></div>
        <div><span>Position prévue au transit</span><strong>${fmtLat(result.lat)}<br>${fmtLon(result.lon)}</strong></div>
      </div>
      ${result.hsObserved === undefined ? '' : `<p class="meridienne-observed-note">Hs lue : <strong>${fmtAngle(result.hsObserved)}</strong>${result.observedHo === undefined ? '' : ` · Ho corrigée : <strong>${fmtAngle(result.observedHo)}</strong>`}${result.observedLat === undefined ? '<br>Latitude indéterminable avec cette observation.' : `<br>Nouvelle latitude vraie estimée : <strong>${fmtLat(result.observedLat)}</strong>`}<br><small>La latitude est déduite en supposant la visée exactement au passage au méridien.</small></p>`}`;
    renderPassages();
    drawChart();
  }

  function drawChart() {
    const rect = chart.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    const dpr = window.devicePixelRatio || 1;
    chart.width = Math.round(rect.width * dpr);
    chart.height = Math.round(rect.height * dpr);
    const ctx = chart.getContext('2d');
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, rect.width, rect.height);
    ctx.fillStyle = '#fff';
    ctx.fillRect(0, 0, rect.width, rect.height);
    if (!result?.samples?.length) return;

    const valid = result.samples.filter((sample) => Number.isFinite(sample.hs));
    if (valid.length < 2) return;
    const observed = result.hsObserved;
    const minHs = Math.min(...valid.map((sample) => sample.hs), ...(observed === undefined ? [] : [observed]));
    const maxHs = Math.max(...valid.map((sample) => sample.hs), ...(observed === undefined ? [] : [observed]));
    const span = Math.max(maxHs - minHs, 1);
    const yMin = Math.max(0, Math.floor((minHs - span * 0.12) * 2) / 2);
    const yMax = Math.min(90, Math.ceil((maxHs + span * 0.12) * 2) / 2);
    const left = 58, right = 18, top = 24, bottom = 76;
    const plotWidth = rect.width - left - right;
    const plotHeight = rect.height - top - bottom;
    const windowMinutes = result.windowMinutes || 180;
    const x = (minute) => left + ((minute + windowMinutes) / (windowMinutes * 2)) * plotWidth;
    const y = (height) => top + ((yMax - height) / (yMax - yMin)) * plotHeight;

    ctx.font = '11px system-ui, sans-serif';
    ctx.textAlign = 'right';
    ctx.textBaseline = 'middle';
    const yStep = (yMax - yMin) > 10 ? 2 : 1;
    for (let height = Math.ceil(yMin / yStep) * yStep; height <= yMax; height += yStep) {
      const py = y(height);
      ctx.strokeStyle = '#e2e8f0';
      ctx.lineWidth = 1;
      ctx.beginPath(); ctx.moveTo(left, py); ctx.lineTo(rect.width - right, py); ctx.stroke();
      ctx.fillStyle = '#64748b';
      ctx.fillText(`${height}°`, left - 8, py);
    }
    const tickStep = windowMinutes / 6;
    for (let minute = -windowMinutes; minute <= windowMinutes; minute += tickStep) {
      const px = x(minute);
      ctx.strokeStyle = minute === 0 ? '#64748b' : '#eef2f7';
      ctx.setLineDash(minute === 0 ? [4, 4] : []);
      ctx.beginPath(); ctx.moveTo(px, top); ctx.lineTo(px, rect.height - bottom); ctx.stroke();
      ctx.setLineDash([]);
      ctx.fillStyle = '#64748b';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'top';
      if (minute === 0) {
        ctx.fillText('Méridienne', px, rect.height - bottom + 8);
        ctx.font = '600 16px system-ui, sans-serif';
        ctx.fillStyle = '#0a2540';
        ctx.fillText(`${fmtTime(result.transitUtc)} UTC`, px, rect.height - bottom + 24);
        ctx.font = '11px system-ui, sans-serif';
        ctx.fillStyle = '#64748b';
      } else {
        ctx.fillText(`${minute > 0 ? '+' : MINUS}${Math.abs(minute)} min`, px, rect.height - bottom + 8);
      }
    }

    const precision = Number($('#meridienne-precision').value) / 60;
    ctx.beginPath();
    valid.forEach((sample, index) => {
      const py = y(Math.min(yMax, sample.hs + precision));
      if (index === 0) ctx.moveTo(x(sample.minutesFromTransit), py);
      else ctx.lineTo(x(sample.minutesFromTransit), py);
    });
    for (let i = valid.length - 1; i >= 0; i--) {
      const sample = valid[i];
      ctx.lineTo(x(sample.minutesFromTransit), y(Math.max(yMin, sample.hs - precision)));
    }
    ctx.closePath();
    ctx.fillStyle = 'rgba(29, 78, 216, 0.12)';
    ctx.fill();

    for (const passage of result.passages) {
      const py = y(passage.targetHs);
      ctx.strokeStyle = 'rgba(234, 88, 12, 0.35)';
      ctx.setLineDash([3, 4]);
      ctx.beginPath(); ctx.moveTo(left, py); ctx.lineTo(rect.width - right, py); ctx.stroke();
      ctx.setLineDash([]);
      const targetLabel = `${passage.targetHs.toLocaleString('fr-FR', { maximumFractionDigits: 1 })}°`;
      ctx.font = '10px system-ui, sans-serif';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'bottom';
      ctx.fillStyle = '#ea580c';
      ctx.fillText(targetLabel, left + 5, py - 2);
      for (const time of [passage.beforeUtc, passage.afterUtc]) {
        const minute = (Date.parse(time) - Date.parse(result.transitUtc)) / 60000;
        ctx.fillStyle = '#ea580c';
        ctx.beginPath(); ctx.arc(x(minute), py, 3, 0, Math.PI * 2); ctx.fill();
      }
    }

    ctx.beginPath();
    valid.forEach((sample, index) => {
      if (index === 0) ctx.moveTo(x(sample.minutesFromTransit), y(sample.hs));
      else ctx.lineTo(x(sample.minutesFromTransit), y(sample.hs));
    });
    ctx.strokeStyle = '#1d4ed8';
    ctx.lineWidth = 2.2;
    ctx.stroke();

    if (result.hs !== undefined) {
      const transitY = y(result.hs);
      ctx.fillStyle = '#1d4ed8';
      ctx.beginPath(); ctx.arc(x(0), transitY, 5, 0, Math.PI * 2); ctx.fill();
      ctx.font = '10px system-ui, sans-serif';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'bottom';
      ctx.fillText(fmtAngle(result.hs), x(0) + 8, transitY - 5);
    }
    if (observed !== undefined) {
      ctx.fillStyle = '#dc2626';
      ctx.beginPath();
      ctx.moveTo(x(0), y(observed) - 6);
      ctx.lineTo(x(0) + 6, y(observed));
      ctx.lineTo(x(0), y(observed) + 6);
      ctx.lineTo(x(0) - 6, y(observed));
      ctx.closePath();
      ctx.fill();
    }

    ctx.fillStyle = '#0a2540';
    ctx.font = '600 11px system-ui, sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'bottom';
    ctx.fillText('Heure par rapport au transit solaire', left + plotWidth / 2, rect.height - 2);
    ctx.save();
    ctx.translate(14, top + plotHeight / 2);
    ctx.rotate(-Math.PI / 2);
    ctx.fillText('Hauteur sextant Hs', 0, 0);
    ctx.restore();
  }

  passagesEl.addEventListener('input', (event) => {
    const input = event.target.closest('input[data-reading]');
    const row = input?.closest('tr[data-drop]');
    if (!input || !row) return;
    const reading = getPassageReading(Number(row.dataset.drop));
    reading[input.dataset.reading] = input.value;
    updatePassageMean(row);
  });
  const bodySelect = $('#meridienne-body');
  const limbSelect = $('#meridienne-limb');
  function updateLimbControl() {
    const polaris = bodySelect.value === 'polaris';
    limbSelect.disabled = polaris;
    if (polaris) limbSelect.value = 'centre';
  }
  bodySelect.addEventListener('change', () => {
    updateLimbControl();
    observedHsValue = '';
    const observedInput = $('#meridienne-hs-observed');
    if (observedInput) observedInput.value = '';
  });
  updateLimbControl();
  for (const input of container.querySelectorAll('.meridienne-settings input, .meridienne-settings select')) {
    input.addEventListener('input', () => schedule());
    input.addEventListener('change', () => schedule(0));
  }
  container.addEventListener('input', (event) => {
    if (event.target.id !== 'meridienne-hs-observed') return;
    observedHsValue = event.target.value;
    schedule();
  });
  setNow();
  writeCoordinate('lat', 48);
  writeCoordinate('lon', -4);
  resizeObserver = new ResizeObserver(drawChart);
  resizeObserver.observe(chart);
  schedule(0);

  return {
    onShow() { drawChart(); },
    onHide() { clearTimeout(timer); },
  };
}
