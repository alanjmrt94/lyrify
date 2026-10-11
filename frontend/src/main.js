(function () {
  const trackEl = document.getElementById("track");
  const lyricEl = document.getElementById("lyric");
  const prevBtn = document.getElementById("prev");
  const playBtn = document.getElementById("play");
  const nextBtn = document.getElementById("next");

  let waiting = "Esperando Spotify…";
  let labelPlay = "Reproducir";
  let labelPause = "Pausa";

  function applyUI(ui) {
    if (!ui) return;
    if (ui.waiting) waiting = ui.waiting;
    if (ui.lang) document.documentElement.lang = ui.lang;
    if (ui.prev) {
      prevBtn.title = ui.prev;
      prevBtn.setAttribute("aria-label", ui.prev);
    }
    if (ui.play) labelPlay = ui.play;
    if (ui.pause) labelPause = ui.pause;
    if (ui.next) {
      nextBtn.title = ui.next;
      nextBtn.setAttribute("aria-label", ui.next);
    }
    setPlayPauseIcon(document.body.classList.contains("playing"));
  }

  function setPlayPauseIcon(playing) {
    // Reproduciendo → mostrar pausa; pausado/parado → mostrar play.
    if (playing) {
      playBtn.textContent = "⏸";
      playBtn.title = labelPause;
      playBtn.setAttribute("aria-label", labelPause);
    } else {
      playBtn.textContent = "▶";
      playBtn.title = labelPlay;
      playBtn.setAttribute("aria-label", labelPlay);
    }
  }

  function applyFrame(frame) {
    if (!frame) return;
    // EventsOn a veces entrega (data) o (...args).
    if (Array.isArray(frame)) frame = frame[0];
    trackEl.textContent = frame.track || waiting;
    lyricEl.textContent = frame.lyric || "—";
    var playing = frame.playing === true;
    document.body.classList.toggle("paused", !playing);
    document.body.classList.toggle("playing", playing);
    setPlayPauseIcon(playing);
  }

  function appBindings() {
    return window.go && window.go.window && window.go.window.App
      ? window.go.window.App
      : null;
  }

  function call(fn) {
    if (typeof fn !== "function") return;
    Promise.resolve(fn()).catch(function (err) {
      console.warn("lyrify control", err);
    });
  }

  var controlsBound = false;

  function bindControls(app) {
    if (!app || controlsBound) return;
    controlsBound = true;
    prevBtn.addEventListener("click", function () {
      call(app.Previous);
    });
    playBtn.addEventListener("click", function () {
      call(app.PlayPause);
    });
    nextBtn.addEventListener("click", function () {
      call(app.Next);
    });
    document.addEventListener("keydown", function (ev) {
      if (ev.target && (ev.target.tagName === "INPUT" || ev.target.tagName === "TEXTAREA")) {
        return;
      }
      if (ev.code === "Space") {
        ev.preventDefault();
        call(app.PlayPause);
      } else if (ev.code === "ArrowRight") {
        call(app.Next);
      } else if (ev.code === "ArrowLeft") {
        call(app.Previous);
      }
    });
  }

  function boot() {
    const app = appBindings();
    const runtime = window.runtime;

    if (app && app.GetUI) {
      Promise.resolve(app.GetUI())
        .then(applyUI)
        .catch(function (err) {
          console.warn("GetUI", err);
        });
    }
    if (app && app.GetFrame) {
      Promise.resolve(app.GetFrame())
        .then(applyFrame)
        .catch(function (err) {
          console.warn("GetFrame", err);
        });
    }

    if (runtime && typeof runtime.EventsOn === "function") {
      runtime.EventsOn("ui", function (data) {
        applyUI(data);
      });
      runtime.EventsOn("frame", function (data) {
        applyFrame(data);
      });
    }

    bindControls(app);

    if (!app) {
      trackEl.textContent = waiting;
      // Reintentar bindings tras inyección tardía de Wails.
      var tries = 0;
      var timer = setInterval(function () {
        tries += 1;
        var late = appBindings();
        if (late) {
          clearInterval(timer);
          bootWithApp(late);
        } else if (tries > 40) {
          clearInterval(timer);
        }
      }, 50);
    }
  }

  function bootWithApp(app) {
    if (app.GetUI) {
      Promise.resolve(app.GetUI()).then(applyUI);
    }
    if (app.GetFrame) {
      Promise.resolve(app.GetFrame()).then(applyFrame);
    }
    bindControls(app);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
