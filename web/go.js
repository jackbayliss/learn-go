// Go in the browser: golang.load fetches the compiler, golang.run compiles and
// runs code, and golang.format tidies it.
"use strict";
const golang = (() => {
  const SECONDS = 10, MOST = 200_000;
  const waiting = new Map();
  let compiler, loading, last = 0;

  function call(worker, message) {
    const id = ++last;
    return new Promise((resolve, reject) => {
      waiting.set(id, { resolve, reject });
      worker.postMessage({ ...message, id });
    });
  }

  function spawn(listen) {
    const worker = new Worker("worker.js");
    worker.onmessage = ({ data }) => {
      if (data.type !== "done") return listen(data);
      const { resolve, reject } = waiting.get(data.id);
      waiting.delete(data.id);
      if (data.failure) reject(new Error(data.failure));
      else resolve(data.result);
    };
    worker.onerror = () => {
      for (const { reject } of waiting.values()) reject(new Error("Go stopped unexpectedly. Reload the page to start it again."));
      waiting.clear();
    };
    return worker;
  }

  // load downloads the compiler. Calling it again joins the first download.
  function load(assets, progress) {
    if (progress) load.progress = progress;
    return (loading ??= (async () => {
      const needed = ["core", "compile", "link", "gofmt"], seen = {};
      const total = needed.reduce((sum, name) => sum + assets[name].bytes, 0);
      compiler = spawn((data) => {
        if (!needed.includes(data.name)) return;
        seen[data.name] = data.seen;
        load.progress?.(Object.values(seen).reduce((sum, bytes) => sum + bytes, 0) / total, total);
      });
      await call(compiler, { action: "setup", assets });
    })().catch((error) => { loading = undefined; throw error; }));
  }

  // run returns { error } when the code doesn't compile, or else its
  // { output, code }, with { stopped } saying why when it had to be stopped.
  // Helpers are more files to build along with the test.
  async function run(code, test, helpers = []) {
    const built = await call(compiler, { action: "build", code, test, helpers });
    if (built.error) return built;

    let output = "", stop;
    const stopped = new Promise((resolve) => { stop = resolve; });
    const worker = spawn(({ text }) => {
      output += text;
      if (output.length > MOST) stop("It printed too much, so it was stopped. Is there a loop that never ends?");
    });
    const timer = setTimeout(() => stop(`It was still running after ${SECONDS} seconds, so it was stopped. Is there a loop that never ends?`), SECONDS * 1000);

    try {
      const finished = call(worker, { action: "start", program: built.program, test: !!test });
      const result = await Promise.race([finished, stopped]);
      if (typeof result === "string") return { output: output.slice(0, 4000), code: 1, stopped: result };
      return { output, code: result.code };
    } finally {
      clearTimeout(timer);
      worker.terminate();
    }
  }

  return { load, run, format: (code) => call(compiler, { action: "format", code }) };
})();
