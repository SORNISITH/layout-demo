const base = document.currentScript.dataset.base, state = document.getElementById('state');
async function send(method, path, body) {
  const r = await fetch(base + path, { method, body });
  if (r.ok) return location.reload();
  state.textContent = (await r.json().catch(() => ({}))).error || 'That did not work.';
}
document.getElementById('open').onchange = event => { const [file] = event.target.files; if (file) send('POST', '/data/' + encodeURIComponent(file.name), file); };
document.getElementById('reset').onclick = () => { if (confirm('Delete all your files here and start again?')) send('POST', '/reset'); };
for (const b of document.querySelectorAll('[data-delete]')) b.onclick = () => { if (confirm('Delete ' + b.dataset.delete + '?')) send('DELETE', '/data/' + encodeURIComponent(b.dataset.delete)); };
