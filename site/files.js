// The files of the Go app: in memory, and after every request in IndexedDB.
{
  const O = { O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };
  let files = new Map([['/', { dir: true, time: Date.now() }]]), changed = false, next = 10, line = '';
  const open = new Map(), decoder = new TextDecoder();
  const fail = code => { throw Object.assign(new Error(code), { code }); };
  const get = path => files.get(path) ?? fail('ENOENT');
  const file = fd => open.get(fd) ?? fail('EBADF');
  const parent = path => path.slice(0, path.lastIndexOf('/')) || '/';
  const inside = path => [...files.keys()].filter(p => p !== '/' && parent(p) === path);
  const put = (path, node) => { if (!get(parent(path)).dir) fail('ENOTDIR'); files.set(path, node); changed = true; return node; };
  const stat = node => ({ dev: 0, ino: 0, mode: node.dir ? 0o040755 : 0o100644, nlink: 1, uid: 0, gid: 0, rdev: 0, size: node.dir ? 0 : node.data.length, blksize: 4096, blocks: 0, atimeMs: node.time, mtimeMs: node.time, ctimeMs: node.time, isDirectory: () => !!node.dir });
  const resize = (node, size) => { const data = new Uint8Array(size); data.set(node.data.subarray(0, size)); node.data = data; node.time = Date.now(); changed = true; };
  const print = bytes => { line += decoder.decode(bytes); const end = line.lastIndexOf('\n'); if (end >= 0) { console.log(line.slice(0, end)); line = line.slice(end + 1); } return bytes.length; };
  const calls = {
    open(path, flags) {
      let node = files.get(path);
      if (node && flags & O.O_CREAT && flags & O.O_EXCL) fail('EEXIST');
      if (!node) node = flags & O.O_CREAT ? put(path, { data: new Uint8Array(0), time: Date.now() }) : fail('ENOENT');
      if (flags & O.O_TRUNC && !node.dir) resize(node, 0);
      open.set(++next, { node, at: 0, append: flags & O.O_APPEND });
      return next;
    },
    close(fd) { file(fd); open.delete(fd); },
    read(fd, to, offset, length, position) {
      const f = file(fd), at = position ?? f.at, part = f.node.data.subarray(at, at + length);
      to.set(part, offset);
      if (position === null) f.at += part.length;
      return part.length;
    },
    write(fd, from, offset, length, position) {
      const part = from.subarray(offset, offset + length);
      if (fd < 3) return print(part);
      const f = file(fd), at = f.append ? f.node.data.length : position ?? f.at;
      if (at + length > f.node.data.length) resize(f.node, at + length);
      f.node.data.set(part, at); f.node.time = Date.now(); changed = true;
      if (position === null) f.at = at + length;
      return length;
    },
    stat: path => stat(get(path)), lstat: path => stat(get(path)), fstat: fd => stat(file(fd).node),
    readdir: path => inside(path).map(p => p.slice(p.lastIndexOf('/') + 1)),
    mkdir(path) { if (files.has(path)) fail('EEXIST'); put(path, { dir: true, time: Date.now() }); },
    rename(from, to) { put(to, get(from)); files.delete(from); },
    unlink(path) { if (get(path).dir) fail('EISDIR'); files.delete(path); changed = true; },
    rmdir(path) { if (!get(path).dir) fail('ENOTDIR'); if (inside(path).length) fail('ENOTEMPTY'); files.delete(path); changed = true; },
    truncate: (path, size) => resize(get(path), size), ftruncate: (fd, size) => resize(file(fd).node, size),
    chmod: get, fchmod: file, chown: get, fchown: file, utimes: get, fsync() {},
  };
  globalThis.fs = { constants: O, writeSync: (_, bytes) => print(bytes) };
  for (const [name, call] of Object.entries(calls)) fs[name] = (...all) => {
    const done = all.pop();
    let result, error = null;
    try { result = call(...all); } catch (e) { error = e; }
    done(error, result);
  };

  // one database for each address, the two demos share the domain
  const store = (mode, act) => new Promise((ok, no) => {
    const request = indexedDB.open('files ' + registration.scope, 1);
    request.onupgradeneeded = () => request.result.createObjectStore('all');
    request.onerror = () => no(request.error);
    request.onsuccess = () => {
      const db = request.result, work = db.transaction('all', mode), answer = act(work.objectStore('all'));
      work.oncomplete = () => { db.close(); ok(answer.result); };
      work.onerror = work.onabort = () => { db.close(); no(work.error); };
    };
  });
  globalThis.saved = {
    async load() { files = await store('readonly', all => all.get('files')) ?? files; },
    async save() { if (!changed) return; changed = false; try { await store('readwrite', all => all.put(files, 'files')); } catch (error) { changed = true; throw error; } },
  };
}
