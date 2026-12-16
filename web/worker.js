importScripts("./wasm_exec.js");

// Go takes over onmessage once the terminal is ready.
self.onmessage = async ({ data }) => {
  self.initial = data;
  const go = new Go();
  go.env.STELIS_WEB_API_URL = self.location.origin;
  go.exit = code => { if (code !== 0) self.failed = true; };
  try {
    const response = await fetch("./stelis.wasm");
    if (!response.ok) throw new Error("Cannot load Stelis WebAssembly");
    const { instance } = await WebAssembly.instantiateStreaming(response, go.importObject);
    await go.run(instance);
  } catch (error) {
    console.error(error);
    self.failed = true;
  }
  self.postMessage({ done: true, failed: self.failed });
  self.close();
};
