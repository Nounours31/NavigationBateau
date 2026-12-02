// Purpose: drive the new "Astro" tab in headless Edge (Chrome DevTools Protocol), fill the inputs,
//          report console errors and save screenshots.
// Triggered by: user request to add an "Astro" tab (ephemerides panel + sextant sight panel).
// Usage: start the app (go run ./cmd/api in nav), then
//        node .agent-scripts/astro_ui_check.mjs   (APP_URL=http://127.0.0.1:8765 to use preview_server.mjs)
import { spawn } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';

const EDGE = 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe';
const PORT = 9333;
const APP = process.env.APP_URL ?? 'http://127.0.0.1:8988';
const URL_APP = `${APP}/#astro`;
const outDir = resolve('.agent-scripts/shots');
mkdirSync(outDir, { recursive: true });

const edge = spawn(EDGE, [
  '--headless=new', `--remote-debugging-port=${PORT}`, '--window-size=1500,1250', '--hide-scrollbars',
  `--user-data-dir=${resolve('.agent-scripts/edge_profile_astro')}`, '--no-first-run', URL_APP,
], { stdio: 'ignore' });

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function pageTarget() {
  for (let i = 0; i < 50; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${PORT}/json/list`)).json();
      const page = list.find((t) => t.type === 'page' && t.url.startsWith(APP));
      if (page) return page;
    } catch { /* Edge démarre */ }
    await sleep(200);
  }
  throw new Error('page introuvable');
}

const target = await pageTarget();
const ws = new WebSocket(target.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener('open', r));
let id = 0;
const pending = new Map();
const problems = [];
ws.addEventListener('message', (m) => {
  const msg = JSON.parse(m.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === 'Runtime.exceptionThrown') problems.push(`exception: ${msg.params.exceptionDetails.exception?.description ?? msg.params.exceptionDetails.text}`);
  if (msg.method === 'Runtime.consoleAPICalled' && ['error', 'warning'].includes(msg.params.type)) {
    problems.push(`console.${msg.params.type}: ${msg.params.args.map((a) => a.value ?? a.description).join(' ')}`);
  }
});
const send = (method, params = {}) => new Promise((resolveMsg) => {
  const myId = ++id;
  pending.set(myId, resolveMsg);
  ws.send(JSON.stringify({ id: myId, method, params }));
});
const evalJs = async (expression) => {
  const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
  if (r.result?.exceptionDetails) problems.push(`eval: ${r.result.exceptionDetails.exception?.description}`);
  return r.result?.result?.value;
};
const shot = async (name) => {
  const r = await send('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true });
  writeFileSync(resolve(outDir, name), Buffer.from(r.result.data, 'base64'));
  console.log('capture :', name);
};
// Saisie comme un utilisateur : valeur + évènements input/change.
const setVal = (sel, value) => evalJs(`(() => { const e = document.querySelector(${JSON.stringify(sel)});
  e.value = ${JSON.stringify(String(value))}; e.dispatchEvent(new Event('input', {bubbles:true})); e.dispatchEvent(new Event('change', {bubbles:true})); return e.value; })()`);
const click = (sel) => evalJs(`document.querySelector(${JSON.stringify(sel)}).click()`);
const text = (sel) => evalJs(`document.querySelector(${JSON.stringify(sel)})?.innerText ?? null`);

await send('Runtime.enable');
await send('Page.enable');
for (let i = 0; i < 50 && !(await evalJs(`!!document.querySelector('#astro-name') && document.querySelector('#astro-name').textContent !== '—'`)); i++) {
  await sleep(200);
}

console.log('onglets :', await evalJs(`[...document.querySelectorAll('.tab-btn')].map(b => b.textContent).join(' | ')`));
console.log('titre corps :', await text('#astro-name'));

// Instant de la capture de référence : Soleil le 02/12/2026 à 07:25:22 UTC, 0°30'S 5°01.2'E.
await setVal('#astro-date', '2026-12-02');
await setVal('#astro-time', '07:25:22');
await sleep(900);
console.log('position dans le panneau éphémérides :', await evalJs(`!!document.querySelector('#astro-eph-result')?.innerText.match(/LHA|Long/) `));
console.log('--- éphémérides Soleil ---\n' + await text('#astro-eph-result'));
await shot('astro_soleil.png');

// Panneau visée : heure + position estimée seules (LHA, Hc, Zn), puis hauteur lue.
await setVal('#astro-s-hd', '');
await setVal('#astro-s-hm', '');
await setVal('#astro-s-date', '2026-12-02');
await setVal('#astro-s-time', '07:25:22');
await setVal('.astro-pos [data-field="lat"] [data-k="d"]', 0);
await setVal('.astro-pos [data-field="lat"] [data-k="m"]', 30);
await setVal('.astro-pos [data-field="lat"] [data-k="h"]', 'S');
await setVal('.astro-pos [data-field="lon"] [data-k="d"]', 5);
await setVal('.astro-pos [data-field="lon"] [data-k="m"]', 1.2);
await sleep(1000);
console.log('--- position estimée seule ---\n' + await text('#astro-s-result'));
await shot('astro_position.png');
await setVal('#astro-s-hd', 26);
await setVal('#astro-s-hm', 30);
await setVal('#astro-s-ie', 1.5);
await setVal('#astro-s-eye', 2);
await sleep(1000);
console.log('--- visée ---\n' + await text('#astro-s-result'));
await shot('astro_visee.png');

// Sélecteur des 64 corps, puis une étoile.
await click('#astro-all');
await sleep(300);
console.log('boutons du sélecteur :', await evalJs(`document.querySelectorAll('.astro-pick').length`));
await shot('astro_picker.png');
await click('.astro-pick[data-body="arcturus"]');
await setVal('#astro-fmt', 'dm');
await sleep(1000);
console.log('--- Arcturus (° et minutes) ---\n' + await text('#astro-eph-result'));
console.log('limbe désactivé pour une étoile :', await evalJs(`document.querySelector('#astro-s-limb').disabled`));
await shot('astro_arcturus.png');

console.log(problems.length ? `PROBLÈMES :\n${problems.join('\n')}` : 'aucune erreur console');
ws.close();
edge.kill();
process.exit(problems.length ? 1 : 0);
