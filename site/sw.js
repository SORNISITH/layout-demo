// Answers every request of the pages with the Go app, there is no server.
importScripts('files.js', 'wasm_exec.js');
const base = new URL(registration.scope).pathname.replace(/\/$/, ''), name = base + ' @VERSION@';
const own = ['sw.js', 'files.js', 'wasm_exec.js', 'app.bin', 'licenses.txt'].map(file => base + '/' + file).concat('/official.js');
const marked = /\/(start|layout-dev|studio|settings-dev)$/, mark = '<script src="/official.js" defer></script>';

// the layout editor opens the shop first, later the page you used last
const shopFirst = `<script>if (localStorage.nzLayoutSite !== '${base}') { localStorage.nzLayoutSite = '${base}'; localStorage.nzLayoutPage = '${base}/shop/popular'; }</script>`;

let app;
const start = () => app ??= (async () => {
  await saved.load();
  const go = new Go(), cached = await caches.match(base + '/app.bin', { cacheName: name }) ?? await fetch(base + '/app.bin');
  const code = new Response(cached.body.pipeThrough(new DecompressionStream('gzip')), { headers: { 'Content-Type': 'application/wasm' } });
  const { instance } = await WebAssembly.instantiateStreaming(code, go.importObject);
  return new Promise((ready, no) => {
    globalThis.page = { base, start: '@START@', ready };
    go.run(instance).then(() => { app = null; no(new Error('the app has stopped')); });
  });
})().catch(error => { app = null; throw error; });

async function answer(request) {
  try {
    const handle = await start(), url = new URL(request.url), body = new Uint8Array(await request.arrayBuffer());
    const [status, headers, out] = await new Promise(done => handle(request.method, url.pathname + url.search, request.headers.get('Content-Type') ?? '', body, (...all) => done(all)));
    await saved.save();
    const first = status === 200 && url.pathname === base + '/layout-dev' ? new TextDecoder().decode(out).replace('<script', () => shopFirst + '<script') : out;
    const page = status === 200 && marked.test(url.pathname) ? new Blob([first, mark]) : out;
    return new Response([204, 304].includes(status) ? null : page, { status, headers });
  } catch (error) {
    return Response.json({ error: 'The app in your browser has a problem: ' + error.message }, { status: 503 });
  }
}

addEventListener('install', event => { skipWaiting(); event.waitUntil(caches.open(name).then(cache => cache.add(new Request(base + '/app.bin', { cache: 'reload' })))); });
addEventListener('activate', event => event.waitUntil((async () => {
  for (const old of await caches.keys()) if (old.startsWith(base + ' ') && old !== name) await caches.delete(old);
  await clients.claim();
})()));
addEventListener('fetch', event => {
  const url = new URL(event.request.url);
  if (url.origin === location.origin && !own.includes(url.pathname)) event.respondWith(answer(event.request));
});
