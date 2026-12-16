const assert = require("node:assert/strict");
const { once } = require("node:events");
const { readFileSync } = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const { Worker, isMainThread, parentPort } = require("node:worker_threads");

if (!isMainThread) {
  // Serve the worker's own assets from the build directory without a network.
  const build = path.resolve(__dirname, "../dist/frontend/web");
  globalThis.self = globalThis;
  globalThis.location = new URL("http://localhost:3611/web/worker.js");
  globalThis.importScripts = name => require(path.join(build, name));
  globalThis.fetch = name => new Response(readFileSync(path.join(build, name)), {
    headers: { "Content-Type": "application/wasm" },
  });
  globalThis.postMessage = data => parentPort.postMessage(data);
  globalThis.close = () => process.exit(self.failed ? 1 : 0);
  require(path.join(build, "worker.js"));
  parentPort.on("message", data => self.onmessage({ data }));
  return;
}

test("the built TUI starts, renders and exits without a server", { timeout: 10000 }, async t => {
  const worker = new Worker(__filename);
  t.after(() => worker.terminate());
  let output = "";
  let quit = false;
  worker.on("message", data => {
    if (data instanceof Uint8Array) output += Buffer.from(data).toString();
    if (!quit && output.includes("Check health")) {
      quit = true;
      worker.postMessage("\x03");
    }
  });
  const exit = once(worker, "exit");
  // A stale session in local storage must never skip the login menu.
  const preferences = JSON.stringify({ theme: "stelis", session: { username: "test", token: "stale" } });
  worker.postMessage({ cols: 80, rows: 24, preferences });
  assert.deepEqual(await exit, [0]);
  assert.match(output, /Welcome to Stelis/);
  assert.ok(quit);
});
