// Runs Go in the background. One long-lived worker holds the compiler, and
// each program gets a worker of its own that the page can stop at any time.
"use strict";
importScripts("memfs.js");

let output = (text) => {};
const decoder = new TextDecoder();
const disk = new MemFS((fd, bytes) => output(decoder.decode(bytes, { stream: true })));
globalThis.fs = disk;
globalThis.process = { pid: 1, ppid: 1, getuid: () => 0, getgid: () => 0, geteuid: () => 0, getegid: () => 0, getgroups: () => [], umask: () => 0, cwd: () => "/", chdir() {} };
globalThis.path = { resolve: (...parts) => disk.norm(parts.join("/")) };
importScripts("wasm_exec.js");

const encoder = new TextEncoder();
const write = (path, text) => disk.put(path, encoder.encode(text));
write("/tmp/.keep", "");

async function exec(module, args) {
  const go = new Go();
  let code = 0;
  go.argv = args;
  go.env = { HOME: "/", TMPDIR: "/tmp", PWD: "/" };
  go.exit = (status) => { code = status; };
  const done = go.run(await WebAssembly.instantiate(module, go.importObject)).then(() => code);

  // A browser gives Go no signal that every goroutine is stuck, so look for a
  // program that hasn't finished and isn't waiting for a timer.
  let stuck;
  const deadlock = new Promise((resolve) => {
    stuck = setInterval(() => {
      if (!go.exited && go._scheduledTimeouts.size === 0) {
        output("fatal error: all goroutines are asleep - deadlock!\n");
        resolve(2);
      }
    }, 250);
  });

  return Promise.race([done, deadlock]).finally(() => clearInterval(stuck));
}

/* The compiler */

let assets;
const modules = {};
const libraries = new Map();

async function download(name) {
  const { file, bytes } = assets[name];
  const url = new URL(file, location.href).href;
  let cache;
  try { cache = await caches.open("learn-go"); } catch {}
  let response = await cache?.match(url);
  if (!response) {
    response = await fetch(url);
    if (!response.ok) throw new Error(`${file} could not be downloaded (${response.status})`);
    let seen = 0;
    const counted = response.body.pipeThrough(new TransformStream({
      transform(chunk, controller) { seen += chunk.length; postMessage({ type: "progress", name, seen, bytes }); controller.enqueue(chunk); },
    }));
    const raw = await new Response(counted).arrayBuffer();
    try {
      for (const old of (await cache?.keys()) ?? []) if (old.url.includes(`/assets/${name}.`)) await cache.delete(old);
      await cache?.put(url, new Response(raw));
    } catch {}
    response = new Response(raw);
  }
  return new Uint8Array(await new Response(response.body.pipeThrough(new DecompressionStream("gzip"))).arrayBuffer());
}

async function unpack(name) {
  const data = await download(name);
  const size = new DataView(data.buffer).getUint32(0, true);
  let at = 4 + size;
  for (const entry of JSON.parse(new TextDecoder().decode(data.subarray(4, at)))) {
    disk.put(`/pkg/${entry.name}.a`, data.subarray(at, (at += entry.size)));
    libraries.set(entry.name, `/pkg/${entry.name}.a`);
  }
}

async function setup(message) {
  assets = message.assets;
  await Promise.all([
    unpack("core"),
    ...["compile", "link", "gofmt"].map(async (name) => { modules[name] = await WebAssembly.compile(await download(name)); }),
  ]);
}

// The packs that load only when some code needs them.
const packs = {};
const imports = (code) => [...code.matchAll(/^\s*(?:import\s+)?(?:[\w.]+\s+)?"([\w./]+)"\s*(?:\/\/.*)?$/gm)].map((match) => match[1]);

async function tool(name, args) {
  let text = "";
  output = (part) => { text += part; };
  const code = await exec(modules[name], [name, ...args]);
  return { code, text: text.replaceAll("/work/", "") };
}

async function compile(name, files) {
  const result = await tool("compile", ["-o", `/out/${name}.a`, "-p", name, "-complete", "-lang=go1.27", "-dwarf=false", "-importcfg", "/out/imports", "-pack", ...files]);
  return result.code === 0 ? null : result.text;
}

// build returns { program } or { error }, for a program with a main function
// or, when test is given, for an exercise and its tests.
async function build({ code, test, helpers = [] }) {
  const known = [code, test ?? "", ...helpers].flatMap(imports);
  if (known.some((name) => !libraries.has(name))) await (packs.extra ??= unpack("extra"));
  if (known.some((name) => name.startsWith("go.laravel.com/") && !libraries.has(name))) await (packs.framework ??= unpack("framework"));

  const config = [...libraries].map(([name, file]) => `packagefile ${name}=${file}`);
  write("/out/imports", [...config, "packagefile exercise=/out/exercise.a", "packagefile main=/out/main.a"].join("\n"));
  write("/work/main.go", code);

  if (test) {
    write("/work/exercise.go", code);
    write("/work/exercise_test.go", test);
    const files = ["/work/exercise.go", "/work/exercise_test.go", ...helpers.map((helper, i) => `/work/helper${i}_test.go`)];
    helpers.forEach((helper, i) => write(files[i + 2], helper));
    const error = await compile("exercise", files);
    if (error) return { error };
    const names = [...test.matchAll(/^func (Test\w+)\(/gm)].map((match) => match[1]);
    write("/work/main.go", `package main
import ("testing"; exercise "exercise")
func main() { testing.Main(func(_, _ string) (bool, error) { return true, nil }, []testing.InternalTest{${names.map((name) => `{"${name}", exercise.${name}}`)}}, nil, nil) }`);
  }

  const error = await compile("main", ["/work/main.go"]);
  if (error) return { error };
  const linked = await tool("link", ["-o", "/out/program.wasm", "-importcfg", "/out/imports", "-s", "-w", "-buildmode=exe", "/out/main.a"]);
  return linked.code === 0 ? { program: disk.get("/out/program.wasm").slice() } : { error: linked.text };
}

async function format({ code }) {
  write("/work/format.go", code);
  const result = await tool("gofmt", ["/work/format.go"]);
  return result.code === 0 ? { code: result.text } : { error: result.text };
}

async function start({ program, test }) {
  output = (text) => postMessage({ type: "output", text });
  return { code: await exec(await WebAssembly.compile(program), test ? ["test", "-test.v"] : ["program"]) };
}

const actions = { setup, build, format, start };
let queue = Promise.resolve();
onmessage = ({ data }) => {
  queue = queue.then(async () => {
    try { postMessage({ type: "done", id: data.id, result: await actions[data.action](data) }); }
    catch (error) { postMessage({ type: "done", id: data.id, failure: String(error?.message ?? error) }); }
  });
};
