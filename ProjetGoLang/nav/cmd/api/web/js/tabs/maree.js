// =====================================================================
// Onglet Marée : à partir de deux marées consécutives (PM/BM), calcule
//   - la hauteur d'eau à une heure donnée, ou
//   - l'heure à laquelle une hauteur donnée est atteinte,
// avec résultat numérique et courbe (API Go /api/maree).
// =====================================================================
import { postJSON } from '../lib/api.js';

const COLORS = { sine: '#1d4ed8', dozen: '#64748b', point: '#ea580c', extreme: '#0a2540' };
const KIND_LABEL = { high: 'PM', low: 'BM' };
const CLOCK_TIME_RE = /^(?:[01]\d|2[0-3]):[0-5]\d$/;

const fmtH = (m) => `${m.toLocaleString('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} m`;
const dayTag = (offset) => (offset > 0 ? ` (+${offset} j)` : '');
const fmtDur = (min) => {
  const t = Math.round(min);
  return `${Math.floor(t / 60)} h ${String(t % 60).padStart(2, '0')} min`;
};

/** Durée en minutes (éventuellement fractionnaire) -> "1 h 02 min 30 s". */
function fmtDurS(min) {
  const s = Math.round(min * 60);
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  const mm = h ? String(m).padStart(2, '0') : String(m);
  return `${h ? `${h} h ` : ''}${mm} min${sec ? ` ${String(sec).padStart(2, '0')} s` : ''}`;
}

export default {
  id: 'maree',
  title: 'Marée',
  mount(container) { createTideView(container); },
};

function createTideView(container) {
  let result = null;
  let lastReq = null; // requête ayant produit `result`
  let error = '';
  let seq = 0;
  let timer = 0;

  container.innerHTML = `
    <div class="tide-layout">
      <div class="side">
        <div class="card">
          <h2>Calcul de marée</h2>
          <p class="subtitle">Renseignez deux marées consécutives, puis une heure ou une hauteur.</p>

          <h3>1re marée</h3>
          <div class="tide-row">
            <div class="field"><label for="t1-kind">Type</label>
              <select id="t1-kind"><option value="high">Pleine mer (PM)</option><option value="low">Basse mer (BM)</option></select></div>
            <div class="field"><label for="t1-time">Heure (24 h)</label><input type="text" id="t1-time" value="06:30" placeholder="HH:MM" maxlength="5" pattern="([01][0-9]|2[0-3]):[0-5][0-9]"></div>
            <div class="field"><label for="t1-h">Hauteur (m)</label><input type="number" id="t1-h" step="0.01" value="5.20"></div>
          </div>

          <h3 style="margin-top:0.9rem">Marée suivante</h3>
          <div class="tide-row">
            <div class="field"><label for="t2-kind">Type</label>
              <select id="t2-kind"><option value="high">Pleine mer (PM)</option><option value="low" selected>Basse mer (BM)</option></select></div>
            <div class="field"><label for="t2-time">Heure (24 h)</label><input type="text" id="t2-time" value="12:45" placeholder="HH:MM" maxlength="5" pattern="([01][0-9]|2[0-3]):[0-5][0-9]"></div>
            <div class="field"><label for="t2-h">Hauteur (m)</label><input type="number" id="t2-h" step="0.01" value="1.40"></div>
          </div>

          <h3 style="margin-top:0.9rem">Pression atmosphérique</h3>
          <div class="pressure-row">
            <div class="field"><label for="p-val">Pression (hPa)</label>
              <input type="number" id="p-val" step="1" min="850" max="1100" value="1013"></div>
            <div class="field"><label for="p-range">Curseur (950 – 1050)</label>
              <input type="range" id="p-range" min="950" max="1050" step="1" value="1013"></div>
            <button type="button" class="btn secondary" id="p-reset" title="Pression normale : aucune correction">1013</button>
          </div>
          <div class="pressure-info" id="p-info"></div>

          <h3 style="margin-top:0.9rem">Calcul</h3>
          <div class="field" style="margin-bottom:0.6rem">
            <label for="q-mode">Je saisis</label>
            <select id="q-mode">
              <option value="time">une heure → j'obtiens la hauteur</option>
              <option value="height">une hauteur → j'obtiens l'heure</option>
            </select>
          </div>
          <div class="tide-row two">
            <div class="field" id="q-time-field"><label for="q-time">Heure (24 h)</label><input type="text" id="q-time" value="09:00" placeholder="HH:MM" maxlength="5" pattern="([01][0-9]|2[0-3]):[0-5][0-9]"></div>
            <div class="field" id="q-height-field" hidden><label for="q-height">Hauteur (m)</label><input type="number" id="q-height" step="0.01" value="3.00"></div>
            <div class="field"><label for="q-method">Modèle de courbe</label>
              <select id="q-method">
                <option value="sine">Sinusoïdale</option>
                <option value="dozen">Règle des douzièmes</option>
              </select></div>
          </div>
          <div class="error" id="tide-error" hidden></div>
          <div id="tide-warn"></div>
        </div>
        <div id="tide-result"></div>
      </div>

      <div class="card">
        <h3>Courbe de marée</h3>
        <div class="chart-wrap" id="tide-chart"></div>
      </div>

      <aside class="card lesson" id="tide-lesson" aria-label="Détail de la règle des douzièmes"></aside>
    </div>`;

  const $ = (s) => container.querySelector(s);
  const el = {
    t1Kind: $('#t1-kind'), t1Time: $('#t1-time'), t1H: $('#t1-h'),
    t2Kind: $('#t2-kind'), t2Time: $('#t2-time'), t2H: $('#t2-h'),
    mode: $('#q-mode'), qTime: $('#q-time'), qHeight: $('#q-height'), method: $('#q-method'),
    timeField: $('#q-time-field'), heightField: $('#q-height-field'),
    error: $('#tide-error'), warn: $('#tide-warn'), result: $('#tide-result'), chart: $('#tide-chart'),
    lesson: $('#tide-lesson'),
    pVal: $('#p-val'), pRange: $('#p-range'), pReset: $('#p-reset'), pInfo: $('#p-info'),
  };

  // Pression : le nombre et le curseur restent synchronisés ; la formule affichée
  // (dh en cm ≈ 1013 − P) n'est qu'un retour immédiat, le calcul fait foi côté serveur.
  const sgn = (v, d = 2) => `${v < 0 ? '−' : '+'}${Math.abs(v).toLocaleString('fr-FR', { minimumFractionDigits: d, maximumFractionDigits: d })}`;
  function updatePressureInfo() {
    const p = parseFloat(el.pVal.value);
    if (Number.isNaN(p)) {
      el.pInfo.textContent = 'Pression non renseignée : aucune correction (1013 hPa).';
      return;
    }
    const cm = 1013 - p;
    const cmTxt = cm.toLocaleString('fr-FR', { maximumFractionDigits: 1 });
    el.pInfo.innerHTML = `Correction : Δh ≈ 1013 − ${p.toLocaleString('fr-FR', { maximumFractionDigits: 1 })} = <strong>${cm >= 0 ? '+' : ''}${cmTxt} cm</strong>`
      + ` (${sgn(cm / 100)} m)`;
  }
  el.pVal.addEventListener('input', () => {
    const p = parseFloat(el.pVal.value);
    if (!Number.isNaN(p)) el.pRange.value = Math.max(950, Math.min(1050, p));
    updatePressureInfo();
  });
  el.pRange.addEventListener('input', () => { el.pVal.value = el.pRange.value; updatePressureInfo(); });
  el.pReset.addEventListener('click', () => {
    el.pVal.value = el.pRange.value = 1013;
    updatePressureInfo();
    schedule();
  });
  updatePressureInfo();

  // Les deux marées sont de types opposés : on garde le combo "suivante" cohérent.
  el.t1Kind.addEventListener('change', () => { el.t2Kind.value = el.t1Kind.value === 'high' ? 'low' : 'high'; });
  el.t2Kind.addEventListener('change', () => { el.t1Kind.value = el.t2Kind.value === 'high' ? 'low' : 'high'; });

  el.mode.addEventListener('change', () => {
    const isTime = el.mode.value === 'time';
    el.timeField.hidden = !isTime;
    el.heightField.hidden = isTime;
  });

  // Changer de modèle de courbe ne demande pas de nouveau calcul serveur.
  el.method.addEventListener('change', () => { renderResult(); renderChart(); });

  container.addEventListener('input', schedule);
  container.addEventListener('change', (e) => { if (e.target !== el.method) schedule(); });

  function schedule() {
    clearTimeout(timer);
    timer = setTimeout(calculate, 250);
  }

  function buildRequest() {
    const mode = el.mode.value;
    const query = { mode };
    if (mode === 'time') query.time = el.qTime.value;
    else query.height = parseFloat(el.qHeight.value);
    const req = {
      first: { kind: el.t1Kind.value, time: el.t1Time.value, height: parseFloat(el.t1H.value) },
      second: { kind: el.t2Kind.value, time: el.t2Time.value, height: parseFloat(el.t2H.value) },
      query,
    };
    const pressure = parseFloat(el.pVal.value);
    if (!Number.isNaN(pressure)) req.pressure = pressure; // absent = 1013 hPa, sans correction
    return req;
  }

  function incomplete(req) {
    return !CLOCK_TIME_RE.test(req.first.time) || !CLOCK_TIME_RE.test(req.second.time)
      || (req.query.mode === 'time' && !CLOCK_TIME_RE.test(req.query.time))
      || Number.isNaN(req.first.height) || Number.isNaN(req.second.height)
      || (req.query.mode === 'time' ? !req.query.time : Number.isNaN(req.query.height));
  }

  async function calculate() {
    const req = buildRequest();
    const my = ++seq;
    if (incomplete(req)) {
      result = null; error = '';
      render();
      return;
    }
    try {
      const data = await postJSON('/api/maree', req);
      if (my !== seq) return;
      result = data; lastReq = req; error = '';
    } catch (e) {
      if (my !== seq) return;
      result = null; error = e.message;
    }
    render();
  }

  function render() {
    el.error.hidden = !error;
    el.error.textContent = error;
    el.warn.innerHTML = (result?.warnings ?? []).map((w) => `<div class="warn">${w}</div>`).join('');
    renderResult();
    renderChart();
    renderLesson();
  }

  // ---------------- Détail pédagogique : règle des douzièmes ----------------
  function renderLesson() {
    const principle = `
      <h2>Règle des douzièmes</h2>
      <p class="subtitle">Détail du calcul, pas à pas.</p>
      <div class="lesson-principle">
        <strong>Principe.</strong> Entre une pleine mer et une basse mer, l'eau ne monte pas (ou ne descend pas)
        à vitesse constante. On découpe l'intervalle en <strong>6 heures de marée</strong> égales, et le marnage
        en <strong>12 douzièmes</strong> répartis ainsi :
        <div class="twelfths-bar" aria-label="1, 2, 3, 3, 2, 1">
          <span style="flex:1">1</span><span style="flex:2">2</span><span style="flex:3">3</span>
          <span style="flex:3">3</span><span style="flex:2">2</span><span style="flex:1">1</span>
        </div>
        <small>1 + 2 + 3 + 3 + 2 + 1 = 12 douzièmes</small>
      </div>`;

    if (!result?.lesson) {
      el.lesson.innerHTML = `${principle}<p class="placeholder">Saisissez deux marées valides pour voir le détail du calcul.</p>`;
      return;
    }

    const L = result.lesson;
    const q = lastReq.query;
    const isTime = result.mode === 'time';
    const n = (v, d = 2) => v.toLocaleString('fr-FR', { minimumFractionDigits: d, maximumFractionDigits: d });
    const h3 = (v) => `${n(v, 3)} m`;
    const verb = L.sign > 0 ? '+' : '−';
    const dir = L.sign > 0 ? 'montante' : 'descendante';
    const [hA, hB] = L.sign > 0 ? [lastReq.second.height, lastReq.first.height] : [lastReq.first.height, lastReq.second.height];
    const cur = L.hours[L.currentHour - 1];
    const realHourVar = L.hourlyVariation * 60 / L.tideHourMin; // m par heure réelle

    const rows = L.hours.map((h) => `
      <tr class="${h.current ? 'current' : ''}">
        <td>${h.index}</td><td>${h.start} → ${h.end}</td>
        <td>${h.twelfths}</td><td>${h.cumul}</td><td>${n(h.heightEnd)} m</td>
      </tr>`).join('');

    // Comment le nombre de douzièmes est trouvé : dépend du sens du calcul.
    let howFound;
    if (isTime) {
      const done = L.hours.slice(0, L.fullHours).map((h) => h.twelfths);
      const doneTxt = done.length ? done.join(' + ') : '0';
      howFound = `
        <p>Heure demandée <strong>${q.time}</strong> : elle se situe <strong>${fmtDurS(L.elapsedMin)}</strong>
        après la ${KIND_LABEL[lastReq.first.kind]} de ${result.firstTime}.</p>
        <p class="formula">${n(L.elapsedMin, 1)} min ÷ ${n(L.tideHourMin, 2)} min = ${n(L.fullHours + L.partFraction, 3)} heures de marée</p>
        <ul>
          <li><strong>${L.fullHours}</strong> heure(s) de marée complète(s) → douzièmes : ${doneTxt} = <strong>${L.twelfthsBefore}</strong></li>
          <li>+ <strong>${n(L.partFraction, 3)}</strong> de la ${L.currentHour}<sup>e</sup> heure (qui vaut ${L.currentTwelfths} douzièmes)
            → ${n(L.partFraction, 3)} × ${L.currentTwelfths} = <strong>${n(L.twelfthsPartial, 3)}</strong></li>
        </ul>
        <p class="formula">${L.twelfthsBefore} + ${n(L.twelfthsPartial, 3)} = <strong>${n(L.twelfthsTotal, 3)} douzièmes</strong></p>`;
    } else {
      const hasCorr = Math.abs(L.correction) > 1e-9;
      const toAnnuaire = hasCorr
        ? `<p>L'annuaire est donné pour 1013 hPa : on ramène d'abord la hauteur demandée à celle de l'annuaire
           (voir « Correction de pression ») :</p>
           <p class="formula">${n(q.height)} − (${sgn(L.correction)}) = <strong>${n(L.height)} m</strong></p>`
        : '';
      howFound = `
        <p>Hauteur demandée <strong>${n(q.height)} m</strong>.</p>
        ${toAnnuaire}
        <p>La hauteur (annuaire) doit varier de
        |${n(L.height)} − ${n(lastReq.first.height)}| = <strong>${n(L.variation)} m</strong> depuis la ${KIND_LABEL[lastReq.first.kind]}.</p>
        <p class="formula">${n(L.variation, 3)} m ÷ ${n(L.twelfth, 3)} m = <strong>${n(L.twelfthsTotal, 3)} douzièmes</strong></p>
        <p>On cherche dans le tableau ci-dessus l'heure de marée qui contient ce nombre :</p>
        <ul>
          <li>cumul à la fin de l'heure ${L.currentHour - 1} : <strong>${L.twelfthsBefore}</strong> douzièmes</li>
          <li>cumul à la fin de l'heure ${L.currentHour} : <strong>${cur.cumul}</strong> douzièmes</li>
          <li>reste dans la ${L.currentHour}<sup>e</sup> heure : ${n(L.twelfthsTotal, 3)} − ${L.twelfthsBefore} = ${n(L.twelfthsPartial, 3)} douzièmes
            sur ${L.currentTwelfths} → fraction <strong>${n(L.partFraction, 3)}</strong></li>
        </ul>
        <p class="formula">(${L.fullHours} + ${n(L.partFraction, 3)}) × ${n(L.tideHourMin, 2)} min = <strong>${fmtDurS(L.elapsedMin)}</strong> après la ${KIND_LABEL[lastReq.first.kind]}</p>`;
    }

    const corrCm = L.correction * 100;
    const corrCmTxt = `${corrCm >= 0 ? '+' : '−'}${Math.abs(corrCm).toLocaleString('fr-FR', { maximumFractionDigits: 1 })} cm`;
    const pTxt = L.pressure.toLocaleString('fr-FR', { maximumFractionDigits: 1 });
    const hasCorr = Math.abs(L.correction) > 1e-9;

    const final = isTime
      ? `<div class="formula">Hauteur (annuaire) = ${n(lastReq.first.height)} ${verb} (${n(L.twelfthsTotal, 3)} × ${n(L.twelfth, 3)})
         = ${n(lastReq.first.height)} ${verb} ${n(L.variation, 3)} = <strong>${n(L.height)} m</strong></div>`
        + (hasCorr
          ? `<div class="formula" style="margin-top:0.4rem">Hauteur corrigée = ${n(L.height)} ${sgn(L.correction)} = <strong>${n(L.heightFinal)} m</strong></div>`
          : `<p class="note">Pression normale : aucune correction, la hauteur de l'annuaire est le résultat.</p>`)
      : `<div class="formula">Heure = ${result.firstTime} + ${fmtDurS(L.elapsedMin)} = <strong>${result.dozen.time}${dayTag(result.dozen.dayOffset)}</strong></div>`
        + (hasCorr ? `<p class="note">pour une hauteur d'eau de ${n(L.heightFinal)} m à ${pTxt} hPa
           (${n(L.height)} m à 1013 hPa).</p>` : '');

    const pressureStep = `
        <li>
          <h4>Correction de pression atmosphérique</h4>
          <p>Les hauteurs de l'annuaire sont données pour une pression de <strong>1013 hPa</strong>.
            La pression réelle décale le niveau de l'eau :</p>
          <p class="formula">Δh (cm) ≈ 1013 − P = 1013 − ${pTxt} = <strong>${corrCmTxt}</strong> = ${sgn(L.correction)} m</p>
          <p class="note">Basse pression : le niveau monte (≈ +1 cm par hPa en dessous de 1013). Haute pression : il baisse.</p>
          <p>${isTime
            ? (hasCorr ? 'La correction est <strong>ajoutée</strong> à la hauteur trouvée par la règle.' : 'Ici P = 1013 hPa : correction nulle.')
            : (hasCorr ? 'La hauteur demandée est <strong>retranchée</strong> de cette correction pour retrouver la hauteur de l\'annuaire (étape « Nombre de douzièmes »).' : 'Ici P = 1013 hPa : correction nulle.')}</p>
        </li>`;

    el.lesson.innerHTML = `
      ${principle}
      <ol class="steps">
        <li>
          <h4>Intervalle entre deux étales (I)</h4>
          <p class="formula">I = ${result.secondTime}${dayTag(result.secondDayOffset)} − ${result.firstTime} = <strong>${fmtDurS(L.intervalMin)}</strong> (${n(L.intervalMin, 0)} min)</p>
        </li>
        <li>
          <h4>Heure de marée</h4>
          <p class="formula">I ÷ 6 = ${n(L.intervalMin, 0)} min ÷ 6 = <strong>${fmtDurS(L.tideHourMin)}</strong></p>
        </li>
        <li>
          <h4>Marnage</h4>
          <p class="formula">${n(hA)} − ${n(hB)} = <strong>${n(L.range)} m</strong></p>
          <p class="note">Marée ${dir} : de ${n(lastReq.first.height)} m à ${n(lastReq.second.height)} m.</p>
        </li>
        <li>
          <h4>Un douzième</h4>
          <p class="formula">marnage ÷ 12 = ${n(L.range)} ÷ 12 = <strong>${h3(L.twelfth)}</strong></p>
        </li>
        <li>
          <h4>Nombre de douzièmes</h4>
          <table class="twelfths-table">
            <thead><tr><th>Heure de marée</th><th>De → à</th><th>Douz.</th><th>Cumul</th><th>Hauteur</th></tr></thead>
            <tbody>${rows}</tbody>
          </table>
          ${howFound}
        </li>
        <li>
          <h4>Variation horaire</h4>
          <p>Pendant la ${L.currentHour}<sup>e</sup> heure de marée, la hauteur varie de
            ${L.currentTwelfths} douzièmes :</p>
          <p class="formula">${L.currentTwelfths} × ${n(L.twelfth, 3)} = <strong>${h3(L.hourlyVariation)}</strong> par heure de marée</p>
          <p class="note">soit ${n(realHourVar, 3)} m par heure réelle (${n(L.hourlyVariation, 3)} × 60 ÷ ${n(L.tideHourMin, 1)}).</p>
          <p>Réciproquement, variation de hauteur ${isTime ? 'obtenue' : 'voulue'} depuis la ${KIND_LABEL[lastReq.first.kind]} :
            <strong>${h3(L.variation)}</strong>.</p>
        </li>
        ${pressureStep}
        <li>
          <h4>Résultat</h4>
          ${final}
        </li>
      </ol>`;
  }

  // ---------------- Résultat numérique ----------------
  const item = (label, value) => `<div class="res-item"><span>${label}</span><strong>${value}</strong></div>`;

  function renderResult() {
    if (!result) { el.result.innerHTML = ''; return; }
    const m = el.method.value;
    const other = m === 'sine' ? 'dozen' : 'sine';
    const names = { sine: 'sinusoïdale', dozen: 'douzièmes' };
    const r = result[m], o = result[other];

    const corr = result.correction;
    const hasCorr = Math.abs(corr) > 1e-9;
    let main;
    if (result.mode === 'time') {
      main = `
        <div class="big-result">
          <span>Hauteur d'eau à ${lastReq.query.time}${hasCorr ? ' (pression comprise)' : ''}</span>
          <strong>${fmtH(r.height)}</strong>
          <small>Modèle ${names[m]} · ${names[other]} : ${fmtH(o.height)}</small>
          ${hasCorr ? `<small class="corr-line">Annuaire : ${fmtH(r.height - corr)} ${sgn(corr)} m de correction de pression</small>` : ''}
        </div>`;
    } else {
      main = `
        <div class="big-result">
          <span>Heure à laquelle la hauteur atteint ${fmtH(r.height)}${hasCorr ? ' (pression comprise)' : ''}</span>
          <strong>${r.time}${dayTag(r.dayOffset)}</strong>
          <small>Modèle ${names[m]} · ${names[other]} : ${o.time}${dayTag(o.dayOffset)}</small>
          ${hasCorr ? `<small class="corr-line">Hauteur annuaire équivalente : ${fmtH(r.height - corr)} (${sgn(corr)} m de correction)</small>` : ''}
        </div>`;
    }

    const elapsed = item('Après la 1re marée', fmtDur(r.elapsed));

    el.result.innerHTML = `
      <div class="card">
        <h3>Résultat</h3>
        ${main}
        <div class="result-grid" style="margin-top:0.8rem">
          ${elapsed}
          ${item('Phase', result.rising ? 'Montante (flot)' : 'Descendante (jusant)')}
          ${item('Durée entre marées', fmtDur(result.durationMin))}
          ${item('Marnage', fmtH(result.range))}
          ${item('Mi-marée', `${fmtH(result.mean)}<br><small>à ${result.meanTime}</small>`)}
          ${item('Pression', `${result.pressure.toLocaleString('fr-FR', { maximumFractionDigits: 1 })} hPa<br><small>correction ${sgn(corr)} m</small>`)}
        </div>
      </div>`;
  }

  // ---------------- Graphique (SVG) ----------------
  function renderChart() {
    if (!result) {
      el.chart.innerHTML = '<p class="placeholder">Saisissez deux marées valides pour afficher la courbe.</p>';
      return;
    }
    const m = el.method.value;
    const other = m === 'sine' ? 'dozen' : 'sine';
    const W = 820, H = 440, L = 58, R = 24, T = 30, B = 52;
    const pw = W - L - R, ph = H - T - B;

    const curve = result.curve;
    const dur = result.durationMin;
    const first = curveFirst();
    const corr = result.correction;
    const hasCorr = Math.abs(corr) > 1e-9;
    // L'axe doit contenir la courbe corrigée ET la courbe de l'annuaire (sans correction).
    const hMin = Math.min(first.h1, first.h2, first.h1 - corr, first.h2 - corr);
    const hMax = Math.max(first.h1, first.h2, first.h1 - corr, first.h2 - corr);
    const pad = (hMax - hMin) * 0.18 || 0.5;
    const yMin = hMin - pad, yMax = hMax + pad;

    const X = (t) => L + (t / dur) * pw;
    const Y = (h) => T + (1 - (h - yMin) / (yMax - yMin)) * ph;

    // Graduations Y
    const yStep = niceStep((yMax - yMin) / 6);
    let grid = '';
    for (let v = Math.ceil(yMin / yStep) * yStep; v <= yMax + 1e-9; v += yStep) {
      grid += `<line class="grid" x1="${L}" x2="${W - R}" y1="${Y(v)}" y2="${Y(v)}"/>`
        + `<text class="tick" x="${L - 8}" y="${Y(v) + 4}" text-anchor="end">${v.toFixed(yStep < 1 ? 1 : 0)}</text>`;
    }
    // Graduations X : heures rondes
    const startMin = clockToMinutes(result.firstTime);
    const firstHour = Math.ceil(startMin / 60) * 60;
    for (let abs = firstHour; abs - startMin <= dur + 1e-9; abs += 60) {
      const x = X(abs - startMin);
      const hh = String(Math.floor(abs / 60) % 24).padStart(2, '0');
      grid += `<line class="grid" x1="${x}" x2="${x}" y1="${T}" y2="${T + ph}"/>`
        + `<text class="tick" x="${x}" y="${T + ph + 18}" text-anchor="middle">${hh}h</text>`;
    }

    const path = (key, shift = 0) => curve.map((p, i) => `${i ? 'L' : 'M'}${X(p.t).toFixed(1)},${Y(p[key] - shift).toFixed(1)}`).join('');
    const area = `${path(m)}L${X(dur)},${T + ph}L${X(0)},${T + ph}Z`;

    // Extrema
    const ext = (t, h, kind, time) => {
      const above = kind === 'high';
      return `<circle cx="${X(t)}" cy="${Y(h)}" r="5.5" fill="${COLORS.extreme}" stroke="#fff" stroke-width="2"/>`
        + `<text class="lbl" x="${X(t)}" y="${Y(h) + (above ? -12 : 20)}" text-anchor="${t === 0 ? 'start' : 'end'}">${KIND_LABEL[kind]} ${time} · ${fmtH(h)}</text>`;
    };
    const extremes = ext(0, first.h1, first.k1, result.firstTime)
      + ext(dur, first.h2, first.k2, result.secondTime + dayTag(result.secondDayOffset));

    // Point résultat + repères
    const r = result[m];
    const pt = { t: r.elapsed, h: r.height };
    const px = X(pt.t), py = Y(pt.h);
    const label = result.mode === 'time'
      ? `${lastReq.query.time} → ${fmtH(pt.h)}`
      : `${fmtH(pt.h)} → ${r.time}${dayTag(r.dayOffset)}`;
    const anchor = pt.t > dur * 0.6 ? 'end' : 'start';
    const lx = px + (anchor === 'end' ? -12 : 12);
    const marker = `
      <line class="guide" x1="${L}" x2="${px}" y1="${py}" y2="${py}"/>
      <line class="guide" x1="${px}" x2="${px}" y1="${py}" y2="${T + ph}"/>
      <circle cx="${px}" cy="${py}" r="7" fill="${COLORS.point}" stroke="#fff" stroke-width="2.5"/>
      <text class="lbl big" x="${lx}" y="${py - 12}" text-anchor="${anchor}" fill="${COLORS.point}">${label}</text>`;

    // Légende
    const names = { sine: 'Sinusoïdale', dozen: 'Douzièmes' };
    const legend = `
      <g transform="translate(${W - R - 205},${T + 6})">
        <rect x="-8" y="-6" width="212" height="${(hasCorr ? 66 : 46)}" rx="6" fill="rgba(255,255,255,0.9)" stroke="#e2e8f0"/>
        <line x1="0" x2="26" y1="8" y2="8" stroke="${COLORS[m]}" stroke-width="3"/>
        <text class="tick" x="34" y="12">${names[m]}${hasCorr ? ' (corrigée)' : ''}</text>
        <line x1="0" x2="26" y1="28" y2="28" stroke="${COLORS[other]}" stroke-width="2" stroke-dasharray="6 4"/>
        <text class="tick" x="34" y="32">${names[other]}</text>
        ${hasCorr ? `<line x1="0" x2="26" y1="48" y2="48" stroke="#94a3b8" stroke-width="2" stroke-dasharray="2 3"/>
        <text class="tick" x="34" y="52">Annuaire (1013 hPa)</text>` : ''}
      </g>`;
    const pressureNote = hasCorr
      ? `<text class="tick" x="${L + 8}" y="${T + 16}">P = ${result.pressure.toLocaleString('fr-FR', { maximumFractionDigits: 1 })} hPa · correction ${sgn(corr)} m</text>`
      : '';

    el.chart.innerHTML = `
      <svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Courbe de marée">
        <rect x="${L}" y="${T}" width="${pw}" height="${ph}" fill="#f8fbfd"/>
        ${grid}
        <path d="${area}" fill="${COLORS[m]}" opacity="0.10"/>
        ${hasCorr ? `<path d="${path(m, corr)}" fill="none" stroke="#94a3b8" stroke-width="2" stroke-dasharray="2 3"/>` : ''}
        <path d="${path(other)}" fill="none" stroke="${COLORS[other]}" stroke-width="2" stroke-dasharray="6 4"/>
        <path d="${path(m)}" fill="none" stroke="${COLORS[m]}" stroke-width="3.2" stroke-linejoin="round"/>
        <rect x="${L}" y="${T}" width="${pw}" height="${ph}" fill="none" stroke="#94a3b8"/>
        ${marker}
        ${extremes}
        ${legend}
        ${pressureNote}
        <text class="axis" x="${L + pw / 2}" y="${H - 8}" text-anchor="middle">Heure</text>
        <text class="axis" transform="translate(16 ${T + ph / 2}) rotate(-90)" text-anchor="middle">Hauteur d'eau (m)</text>
      </svg>`;
  }

  /** Hauteurs (corrigées de la pression) / types des 2 extrema de la requête ayant produit le résultat affiché. */
  function curveFirst() {
    return {
      h1: lastReq.first.height + result.correction, h2: lastReq.second.height + result.correction,
      k1: lastReq.first.kind, k2: lastReq.second.kind,
    };
  }

  // ---------------- Init ----------------
  calculate();
}

function clockToMinutes(hhmm) {
  const [h, m] = hhmm.split(':').map(Number);
  return h * 60 + m;
}

/** Pas "rond" (1, 2, 5 × 10^n) le plus proche par excès. */
function niceStep(raw) {
  const pow = 10 ** Math.floor(Math.log10(raw));
  const f = raw / pow;
  const nice = f <= 1 ? 1 : f <= 2 ? 2 : f <= 2.5 ? 2.5 : f <= 5 ? 5 : 10;
  return nice * pow;
}
