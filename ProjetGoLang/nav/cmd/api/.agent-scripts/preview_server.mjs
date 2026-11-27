// Purpose: serve cmd/api/web on a spare port for headless-browser checks, proxying /api/* to the running Go server.
// Triggered by: user request to add the 'NavPermis' tab (visual check of the Leaflet map).
// Usage: node .agent-scripts/preview_server.mjs [port] [apiTarget]   (defaults: 8765, http://127.0.0.1:8989)
import http from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize, resolve } from 'node:path';

const port = Number(process.argv[2] ?? 8765);
const api = new URL(process.argv[3] ?? 'http://127.0.0.1:8989');
const root = resolve('web');
const types = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.json': 'application/json', '.png': 'image/png' };

http.createServer(async (req, res) => {
  const url = new URL(req.url, 'http://x');
  if (url.pathname.startsWith('/api/')) {
    const chunks = [];
    for await (const c of req) chunks.push(c);
    const proxy = http.request({ host: api.hostname, port: api.port, path: req.url, method: req.method, headers: { 'content-type': req.headers['content-type'] ?? 'application/json' } }, (r) => {
      res.writeHead(r.statusCode, r.headers); r.pipe(res);
    });
    proxy.on('error', (e) => { res.writeHead(502); res.end(String(e)); });
    proxy.end(Buffer.concat(chunks));
    return;
  }
  const rel = normalize(url.pathname === '/' ? '/index.html' : url.pathname).replace(/^([/\\])+/, '');
  const file = join(root, rel);
  if (!file.startsWith(root)) { res.writeHead(403); res.end(); return; }
  try {
    const data = await readFile(file);
    res.writeHead(200, { 'content-type': types[extname(file)] ?? 'application/octet-stream', 'cache-control': 'no-cache' });
    res.end(data);
  } catch { res.writeHead(404); res.end('not found'); }
}).listen(port, '127.0.0.1', () => console.log(`preview on http://127.0.0.1:${port}`));
