// Purpose: smoke test of web/js/tabs/maree.js without a browser (fake DOM + real server responses).
// Triggered by: user request to add atmospheric pressure to the tide tab.
// Usage: set TIDE_FIXTURES=<file.json> and run `go test -run TestDumpTideFixtures ./cmd/api`,
//        then `node .agent-scripts/smoke_maree.mjs <file.json>`.
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import { resolve } from 'node:path';

const fixtures = JSON.parse(readFileSync(process.argv[2], 'utf8'));
let scenario = null;

// ---- Faux DOM minimal ----
const defaults = {
  't1-kind': 'high', 't1-time': '06:30', 't1-h': '5.20',
  't2-kind': 'low', 't2-time': '12:45', 't2-h': '1.40',
  'q-mode': 'time', 'q-time': '09:00', 'q-height': '3.00', 'q-method': 'sine',
  'p-val': '1013', 'p-range': '1013',
};
const nodes = {};
function stub(id) {
  if (!nodes[id]) {
    nodes[id] = { id, value: defaults[id] ?? '', hidden: false, textContent: '', innerHTML: '', listeners: {},
      addEventListener(type, fn) { (this.listeners[type] ??= []).push(fn); } };
  }
  return nodes[id];
}
const container = {
  listeners: {},
  addEventListener(type, fn) { (this.listeners[type] ??= []).push(fn); },
  querySelector(sel) { return stub(sel.replace(/^#/, '')); },
  set innerHTML(v) { this._html = v; },
};
globalThis.fetch = async () => ({ ok: true, json: async () => fixtures[scenario] });

const mod = await import(pathToFileURL(resolve('web/js/tabs/maree.js')).href);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let failures = 0;
const check = (cond, msg) => { if (!cond) { failures++; console.error('FAIL:', msg); } };

function run(name, setup) {
  return (async () => {
    scenario = name;
    setup();
    for (const fn of container.listeners.input ?? []) fn({ target: stub('x') });
    await sleep(400);
    const lesson = stub('tide-lesson').innerHTML, chart = stub('tide-chart').innerHTML, res = stub('tide-result').innerHTML;
    for (const [label, html] of [['lesson', lesson], ['chart', chart], ['result', res]]) {
      check(html.length > 50, `${name}: ${label} vide`);
      check(!/undefined|NaN|\[object/.test(html), `${name}: ${label} contient undefined/NaN`);
    }
    console.log(`ok  ${name}: lesson=${lesson.length} chart=${chart.length} result=${res.length}`);
    return { lesson, chart, res, err: stub('tide-error').textContent };
  })();
}

mod.default.mount(container);
await sleep(400); // calcul initial (scénario null -> ignoré)

let r = await run('time_nopressure', () => { stub('q-mode').value = 'time'; stub('p-val').value = '1013'; });
check(!r.chart.includes('Annuaire (1013 hPa)'), 'sans pression : pas de courbe annuaire');
check(r.lesson.includes('Correction de pression atmosphérique'), 'étape pression présente');

r = await run('time_p1003', () => { stub('q-mode').value = 'time'; stub('p-val').value = '1003'; });
check(r.chart.includes('Annuaire (1013 hPa)') && r.chart.includes('correction +0,10 m'), 'courbe annuaire + note pression');
check(r.lesson.includes('+10 cm') && r.lesson.includes('Hauteur corrigée'), 'leçon : correction +10 cm et hauteur corrigée');
check(r.res.includes('(pression comprise)') && r.res.includes('Annuaire :'), 'résultat : mention pression');

r = await run('height_p1003', () => { stub('q-mode').value = 'height'; stub('p-val').value = '1003'; });
check(r.lesson.includes('ramène d\'abord la hauteur demandée'), 'leçon hauteur→heure : conversion annuaire');
check(r.res.includes('Hauteur annuaire équivalente'), 'résultat hauteur→heure : hauteur annuaire');

r = await run('height_p1030', () => { stub('q-mode').value = 'height'; stub('p-val').value = '1030'; });
check(r.lesson.includes('−17 cm'), 'leçon : correction −17 cm');

// Info pression instantanée
stub('p-val').value = '1003';
for (const fn of stub('p-val').listeners.input ?? []) fn();
check(stub('p-info').innerHTML.includes('+10 cm'), 'p-info : +10 cm');
check(stub('p-range').value === 1003 || stub('p-range').value === '1003', 'curseur synchronisé');

console.log(failures ? `${failures} échec(s)` : 'TOUS LES CONTRÔLES OK');
process.exit(failures ? 1 : 0);
