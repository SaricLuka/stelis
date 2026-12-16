const container = document.querySelector("main");
const statusLabel = document.querySelector('[role="status"]');
const restart = document.querySelector("button");
const terminal = new Terminal({
  fontFamily: 'monospace',
  fontSize: 15,
  minimumContrastRatio: 4.5,
  allowProposedApi: true, // Required for xterm’s Unicode width provider.
  scrollback: 0,
  convertEol: true, // No PTY to convert line feeds into carriage returns.
  theme: { background: "#111015", foreground: "#faf6fa" },
});
const fit = new FitAddon.FitAddon();
terminal.loadAddon(fit);
terminal.loadAddon(new Unicode11Addon.Unicode11Addon());
terminal.unicode.activeVersion = "11";
terminal.open(container);

const storageKey = "stelis.preferences";
const observer = new ResizeObserver(() => fit.fit());
fit.fit();
observer.observe(container);
restart.onclick = () => location.reload();

const worker = new Worker("./worker.js");

function finish(message) {
  observer.disconnect();
  worker.terminate();
  terminal.dispose();
  statusLabel.textContent = message;
  statusLabel.classList.remove("live");
  restart.hidden = false;
}

worker.onerror = () => finish("Could not run Stelis");
worker.onmessage = ({ data }) => {
  if (data instanceof Uint8Array) {
    terminal.write(data);
  } else if (data.ready) {
    terminal.onData(text => worker.postMessage(text));
    terminal.onResize(size => worker.postMessage(size));
    // The window may have changed size while the WASM module was loading.
    worker.postMessage({ cols: terminal.cols, rows: terminal.rows });
    statusLabel.textContent = "Running in browser";
    statusLabel.classList.add("live");
    terminal.focus();
  } else if (data.preferences) {
    try {
      localStorage.setItem(storageKey, data.preferences);
    } catch {
      statusLabel.textContent = "Settings for this tab only";
    }
  } else if (data.done) {
    finish(data.failed ? "Could not run Stelis" : "Session ended");
  }
};

let preferences = "";
try {
  preferences = localStorage.getItem(storageKey) || "";
} catch {
  // Storage may be disabled in a private window.
}
worker.postMessage({ cols: terminal.cols, rows: terminal.rows, preferences });
