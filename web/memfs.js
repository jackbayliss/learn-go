// An in-memory filesystem with the part of Node's fs API that Go's js/wasm port calls.
(() => {
  const err = (code) => Object.assign(new Error(code), { code });
  const C = { O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };
  class MemFS {
    constructor(onWrite) {
      this.constants = C; this.files = new Map(); this.dirs = new Set(["/"]); this.fds = new Map(); this.next = 10; this.onWrite = onWrite;
    }
    norm(p) {
      const out = [];
      for (const part of p.split("/")) { if (part === "..") out.pop(); else if (part && part !== ".") out.push(part); }
      return "/" + out.join("/");
    }
    put(path, data) {
      path = this.norm(path);
      let dir = path;
      while ((dir = dir.slice(0, dir.lastIndexOf("/")) || "/") !== "/") this.dirs.add(dir);
      this.files.set(path, { data, size: data.length });
    }
    get(path) { const f = this.files.get(this.norm(path)); return f && f.data.subarray(0, f.size); }
    st(path) {
      const f = this.files.get(path), dir = this.dirs.has(path);
      if (!f && !dir) throw err("ENOENT");
      return { dev: 0, ino: 0, mode: dir ? 0o40755 : 0o100755, nlink: 1, uid: 0, gid: 0, rdev: 0, size: f ? f.size : 0, blksize: 4096, blocks: 0, atimeMs: 0, mtimeMs: 0, ctimeMs: 0, isDirectory: () => dir };
    }
    grow(f, size) {
      if (size > f.data.length) { const d = new Uint8Array(Math.max(size, f.data.length * 2, 4096)); d.set(f.data.subarray(0, f.size)); f.data = d; }
      if (size > f.size) f.size = size;
    }
    writeSync(fd, buf) { this.onWrite(fd, buf.slice()); return buf.length; }
  }
  const ops = {
    open(p, flags) {
      p = this.norm(p);
      if (this.dirs.has(p)) { const fd = this.next++; this.fds.set(fd, { path: p, pos: 0 }); return fd; }
      let f = this.files.get(p);
      if (f && flags & C.O_CREAT && flags & C.O_EXCL) throw err("EEXIST");
      if (!f) { if (!(flags & C.O_CREAT) || !this.dirs.has(p.slice(0, p.lastIndexOf("/")) || "/")) throw err("ENOENT"); f = { data: new Uint8Array(0), size: 0 }; this.files.set(p, f); }
      if (flags & C.O_TRUNC) { f.data = new Uint8Array(0); f.size = 0; }
      const fd = this.next++; this.fds.set(fd, { path: p, f, pos: 0, append: !!(flags & C.O_APPEND) }); return fd;
    },
    close(fd) { this.fds.delete(fd); },
    read(fd, buf, off, len, pos) {
      if (fd === 0) return 0;
      const h = this.fds.get(fd); if (!h?.f) throw err(h ? "EISDIR" : "EBADF");
      const at = pos ?? h.pos, n = Math.max(0, Math.min(len, h.f.size - at));
      buf.set(h.f.data.subarray(at, at + n), off); if (pos == null) h.pos += n; return n;
    },
    write(fd, buf, off, len, pos) {
      const part = buf.subarray(off, off + len);
      if (fd === 1 || fd === 2) { this.onWrite(fd, part.slice()); return len; }
      const h = this.fds.get(fd); if (!h?.f) throw err("EBADF");
      const at = h.append ? h.f.size : pos ?? h.pos; this.grow(h.f, at + len); h.f.data.set(part, at); if (pos == null) h.pos = at + len; return len;
    },
    fstat(fd) { const h = this.fds.get(fd); if (!h) return { ...this.st("/"), mode: 0o20666, isDirectory: () => false }; return this.files.get(h.path) === h.f ? this.st(h.path) : { ...this.st("/"), mode: 0o100755, size: h.f.size, isDirectory: () => false }; },
    stat(p) { return this.st(this.norm(p)); },
    lstat(p) { return this.st(this.norm(p)); },
    mkdir(p) { p = this.norm(p); if (this.dirs.has(p)) throw err("EEXIST"); this.dirs.add(p); },
    readdir(p) {
      p = this.norm(p); if (!this.dirs.has(p)) throw err("ENOENT");
      const pre = p === "/" ? "/" : p + "/", names = new Set();
      for (const k of [...this.files.keys(), ...this.dirs]) if (k !== "/" && k.startsWith(pre)) names.add(k.slice(pre.length).split("/")[0]);
      return [...names];
    },
    unlink(p) { if (!this.files.delete(this.norm(p))) throw err("ENOENT"); },
    rmdir(p) { if (!this.dirs.delete(this.norm(p))) throw err("ENOENT"); },
    rename(a, b) { a = this.norm(a); const f = this.files.get(a); if (!f) throw err("ENOENT"); this.files.delete(a); this.files.set(this.norm(b), f); },
    truncate(p, n) { const f = this.files.get(this.norm(p)); if (!f) throw err("ENOENT"); this.grow(f, n); f.size = n; },
    ftruncate(fd, n) { const h = this.fds.get(fd); this.grow(h.f, n); h.f.size = n; },
    chmod() {}, fchmod() {}, chown() {}, fchown() {}, lchown() {}, utimes() {}, fsync() {},
    readlink() { throw err("EINVAL"); }, link() { throw err("ENOSYS"); }, symlink() { throw err("ENOSYS"); },
  };
  for (const [name, fn] of Object.entries(ops)) {
    MemFS.prototype[name] = function (...args) {
      const cb = args.pop(); let out;
      try { out = fn.apply(this, args); } catch (e) { return cb(e); }
      cb(null, out);
    };
  }
  globalThis.MemFS = MemFS;
})();
