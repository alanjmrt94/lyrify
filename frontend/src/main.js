const trackEl = document.getElementById("track");
const lyricEl = document.getElementById("lyric");
const prevBtn = document.getElementById("prev");
const playBtn = document.getElementById("play");
const nextBtn = document.getElementById("next");

function applyFrame(frame) {
  if (!frame) return;
  trackEl.textContent = frame.track || "Esperando Spotify…";
  lyricEl.textContent = frame.lyric || "—";
  document.body.classList.toggle("paused", frame.playing === false);
}

async function boot() {
  // Bindings generados por Wails en runtime (window.go / window.runtime).
  const go = window.go?.window?.App;
  const runtime = window.runtime;

  if (go?.GetFrame) {
    try {
      applyFrame(await go.GetFrame());
    } catch (err) {
      console.warn("GetFrame", err);
    }
  }

  if (runtime?.EventsOn) {
    runtime.EventsOn("frame", applyFrame);
  }

  if (go) {
    prevBtn?.addEventListener("click", () => go.Previous?.());
    playBtn?.addEventListener("click", () => go.PlayPause?.());
    nextBtn?.addEventListener("click", () => go.Next?.());
  }
}

boot();
