(function () {
  const trackEl = document.getElementById("track");
  const lyricEl = document.getElementById("lyric");
  const prevBtn = document.getElementById("prev");
  const playBtn = document.getElementById("play");
  const nextBtn = document.getElementById("next");
  const gearBtn = document.getElementById("settings-btn");
  const translateBtn = document.getElementById("translate-btn");
  const backdrop = document.getElementById("settings-backdrop");
  const lyricsLangEl = document.getElementById("set-lyrics-lang");
  const uiLangEl = document.getElementById("set-ui-lang");
  const offsetEl = document.getElementById("set-offset");
  const fontSizeEl = document.getElementById("set-font-size");
  const multilineEl = document.getElementById("set-multiline");
  const clickThroughEl = document.getElementById("set-click-through");
  const applyBtn = document.getElementById("settings-apply");
  const closeBtn = document.getElementById("settings-close");
  const launchOverlayBtn = document.getElementById("launch-overlay");
  const settingsTitle = document.getElementById("settings-title");
  const labelLyricsLang = document.getElementById("label-lyrics-lang");
  const labelUILang = document.getElementById("label-ui-lang");
  const labelOffset = document.getElementById("label-offset");
  const labelFontSize = document.getElementById("label-font-size");
  const labelMultiline = document.getElementById("label-multiline");

  let waiting = "Esperando Spotify…";
  let labelPlay = "Reproducir";
  let labelPause = "Pausa";
  let tipPlay = "Reproducir (F10 / Espacio)";
  let tipPause = "Pausar (F10 / Espacio)";
  let boundApp = null;
  var fitTimer = null;
  var lastFitW = 0;
  var lastFitH = 0;
  var lastFitKey = "";
  var multilineOn = false;
  var rawLyric = "—";
  var settingsDirty = false;
  var settingsClosingAfterSave = false;

  function applyFontSize(px) {
    var n = parseInt(px, 10);
    if (!n || n < 14) n = 14;
    if (n > 72) n = 72;
    document.documentElement.style.setProperty("--lyric-size", n + "px");
    if (fontSizeEl && String(fontSizeEl.value) !== String(n)) {
      fontSizeEl.value = String(n);
    }
    fitWindowSoon(true);
  }

  function previewFontSizeFromInput() {
    if (!fontSizeEl) return;
    settingsDirty = true;
    applyFontSize(fontSizeEl.value);
  }

  function setMultiline(on) {
    multilineOn = !!on;
    var appEl = document.getElementById("app");
    if (appEl) appEl.classList.toggle("multiline", multilineOn);
    if (multilineEl) multilineEl.checked = multilineOn;
    renderLyric();
  }

  function formatLyric(text) {
    var t = text == null ? "" : String(text);
    if (!multilineOn) {
      t = t.replace(/\s*\n\s*/g, " ").replace(/\s+/g, " ").trim();
    }
    return t || "—";
  }

  function renderLyric() {
    lyricEl.textContent = formatLyric(rawLyric);
  }

  var measureCanvas = null;

  // Ancho real del texto (no scrollWidth: el <p> estirado al 100% engaña).
  function measureTextPixels(el) {
    if (!el) return 0;
    var text = el.textContent || "";
    if (!text) return 0;
    var style = window.getComputedStyle(el);
    if (!measureCanvas) measureCanvas = document.createElement("canvas");
    var ctx = measureCanvas.getContext("2d");
    if (!ctx) return 0;
    ctx.font =
      (style.fontStyle || "normal") +
      " " +
      (style.fontWeight || "400") +
      " " +
      (style.fontSize || "16px") +
      " " +
      (style.fontFamily || "sans-serif");
    var w = ctx.measureText(text).width;
    var ls = style.letterSpacing;
    if (ls && ls !== "normal" && text.length > 1) {
      var n = parseFloat(ls);
      if (!isNaN(n)) {
        if (String(ls).indexOf("em") !== -1) {
          n *= parseFloat(style.fontSize) || 16;
        }
        w += n * (text.length - 1);
      }
    }
    return Math.ceil(w);
  }

  function measureControlsWidth(controlsEl) {
    if (!controlsEl) return 0;
    var btns = controlsEl.querySelectorAll("button");
    if (!btns.length) return 0;
    var gap = parseFloat(window.getComputedStyle(controlsEl).gap) || 10;
    var w = 0;
    for (var i = 0; i < btns.length; i++) {
      w += btns[i].offsetWidth || 40;
      if (i > 0) w += gap;
    }
    return Math.ceil(w);
  }

  // Tamaño intrínseco del contenido (ajustado al texto, no al viewport actual).
  function measureIntrinsic(appEl) {
    var cs = window.getComputedStyle(appEl);
    var padX =
      (parseFloat(cs.paddingLeft) || 0) + (parseFloat(cs.paddingRight) || 0);
    var padY =
      (parseFloat(cs.paddingTop) || 0) + (parseFloat(cs.paddingBottom) || 0);

    var brandEl = document.querySelector(".brand");
    var chromeEl = document.querySelector(".chrome");
    var controlsEl = document.querySelector(".controls");

    var contentW;
    if (multilineOn) {
      contentW = lastFitW > 280 ? lastFitW - padX : 520;
      // Alto: dejar que el lyric wrappee a ese ancho en un probe corto.
      var probe = document.createElement("div");
      probe.style.cssText =
        "position:absolute;left:-99999px;top:0;visibility:hidden;box-sizing:border-box;" +
        "width:" +
        contentW +
        "px;white-space:pre-wrap;overflow-wrap:anywhere;font:" +
        window.getComputedStyle(lyricEl).font;
      probe.textContent = lyricEl ? lyricEl.textContent : "";
      document.body.appendChild(probe);
      var lyricH = Math.ceil(probe.getBoundingClientRect().height || 0);
      document.body.removeChild(probe);
      var hMulti = padY + lyricH;
      if (chromeEl) hMulti += chromeEl.offsetHeight + 4;
      if (trackEl) {
        var tm = parseFloat(window.getComputedStyle(trackEl).marginBottom) || 0;
        hMulti += trackEl.offsetHeight + tm;
      }
      if (controlsEl) {
        var ctm = parseFloat(window.getComputedStyle(controlsEl).marginTop) || 0;
        hMulti += controlsEl.offsetHeight + ctm;
      }
      return { w: Math.ceil(contentW + padX), h: Math.ceil(hMulti) };
    }

    contentW = Math.max(
      measureTextPixels(lyricEl),
      measureTextPixels(trackEl),
      measureTextPixels(brandEl),
      measureControlsWidth(controlsEl),
      200
    );

    var h = padY;
    if (chromeEl) {
      var cm = parseFloat(window.getComputedStyle(chromeEl).marginBottom) || 0;
      h += chromeEl.offsetHeight + cm;
    }
    if (trackEl) {
      var tcs = window.getComputedStyle(trackEl);
      h +=
        trackEl.offsetHeight +
        (parseFloat(tcs.marginBottom) || 0) +
        (parseFloat(tcs.marginTop) || 0);
    }
    if (lyricEl) {
      var lcs = window.getComputedStyle(lyricEl);
      var lh = parseFloat(lcs.lineHeight);
      if (isNaN(lh)) lh = (parseFloat(lcs.fontSize) || 25) * 1.35;
      h += Math.ceil(lh);
    }
    if (controlsEl) {
      var ccs = window.getComputedStyle(controlsEl);
      h +=
        controlsEl.offsetHeight +
        (parseFloat(ccs.marginTop) || 0) +
        (parseFloat(ccs.marginBottom) || 0);
    }

    return { w: Math.ceil(contentW + padX), h: Math.ceil(h) };
  }

  function clampSize(w, h) {
    if (w < 240) w = 240;
    if (w > 1600) w = 1600;
    if (h < 100) h = 100;
    if (h > 720) h = 720;
    return { w: Math.round(w), h: Math.round(h) };
  }

  // Ajusta ancho+alto al contenido (línea única) o alto (multilínea).
  function fitWindow(force) {
    var appEl = document.getElementById("app");
    var rt = window.runtime;
    if (!appEl || !rt || typeof rt.WindowSetSize !== "function") return;

    var measured = measureIntrinsic(appEl);
    var clamped = clampSize(measured.w, measured.h);
    var needW = clamped.w;
    var needH = clamped.h;

    if (
      !force &&
      Math.abs(needH - lastFitH) < 2 &&
      Math.abs(needW - lastFitW) < 2
    ) {
      return;
    }

    var applySize = function (w, h) {
      var c = clampSize(w, h);
      lastFitW = c.w;
      lastFitH = c.h;
      rt.WindowSetSize(lastFitW, lastFitH);
    };

    if (multilineOn) {
      var finishMulti = function (curW) {
        var w = curW && curW >= 280 ? curW : lastFitW || 560;
        applySize(w, needH);
      };
      if (typeof rt.WindowGetSize === "function") {
        Promise.resolve(rt.WindowGetSize())
          .then(function (size) {
            var w = Array.isArray(size) ? size[0] : size && (size.w || size.width);
            finishMulti(w);
          })
          .catch(function () {
            finishMulti(560);
          });
        return;
      }
      finishMulti(560);
      return;
    }

    applySize(needW, needH);

    // Segunda pasada: crecer si falta letra; encoger si sobró hueco.
    requestAnimationFrame(function () {
      requestAnimationFrame(function () {
        var m2 = measureIntrinsic(appEl);
        var again = clampSize(m2.w, m2.h);
        if (Math.abs(again.w - lastFitW) > 2 || Math.abs(again.h - lastFitH) > 2) {
          applySize(again.w, again.h);
        }
      });
    });
  }

  function fitWindowSoon(force) {
    if (fitTimer) clearTimeout(fitTimer);
    fitTimer = setTimeout(function () {
      requestAnimationFrame(function () {
        fitWindow(!!force);
      });
    }, 50);
  }

  function setTranslateIcon(active) {
    translateBtn.classList.toggle("active", !!active);
    translateBtn.setAttribute("aria-pressed", active ? "true" : "false");
  }

  function applyUI(ui) {
    if (!ui) return;
    if (ui.waiting) waiting = ui.waiting;
    if (ui.lang) document.documentElement.lang = ui.lang;
    if (ui.tipPrev) {
      prevBtn.title = ui.tipPrev;
      prevBtn.setAttribute("aria-label", ui.prev || ui.tipPrev);
    } else if (ui.prev) {
      prevBtn.title = ui.prev;
      prevBtn.setAttribute("aria-label", ui.prev);
    }
    if (ui.play) labelPlay = ui.play;
    if (ui.pause) labelPause = ui.pause;
    if (ui.tipPlay) tipPlay = ui.tipPlay;
    if (ui.tipPause) tipPause = ui.tipPause;
    if (ui.tipNext) {
      nextBtn.title = ui.tipNext;
      nextBtn.setAttribute("aria-label", ui.next || ui.tipNext);
    } else if (ui.next) {
      nextBtn.title = ui.next;
      nextBtn.setAttribute("aria-label", ui.next);
    }
    if (ui.tipSettings || ui.settings) {
      var st = ui.tipSettings || ui.settings;
      gearBtn.title = st;
      gearBtn.setAttribute("aria-label", ui.settings || st);
      settingsTitle.textContent = ui.settings || st;
    }
    if (ui.tipTranslate) {
      translateBtn.title = ui.tipTranslate;
      translateBtn.setAttribute("aria-label", ui.translate || ui.tipTranslate);
    }
    if (ui.apply) applyBtn.textContent = ui.apply;
    if (ui.close) closeBtn.textContent = ui.close;
    if (ui.lyricsLang) labelLyricsLang.textContent = ui.lyricsLang;
    if (ui.uiLangLabel) labelUILang.textContent = ui.uiLangLabel;
    if (ui.uiLangAuto && uiLangEl) {
      var autoOpt = uiLangEl.querySelector('option[value="auto"]');
      if (autoOpt) autoOpt.textContent = ui.uiLangAuto;
    }
    if (ui.offset) labelOffset.textContent = ui.offset;
    if (ui.fontSize) labelFontSize.textContent = ui.fontSize;
    if (ui.multiline && labelMultiline) labelMultiline.textContent = ui.multiline;
    if (ui.launchOverlay) {
      launchOverlayBtn.textContent = ui.launchOverlay;
    }
    if (ui.tipOverlay) {
      launchOverlayBtn.title = ui.tipOverlay;
    }
    if (typeof ui.translateActive === "boolean") {
      setTranslateIcon(ui.translateActive);
    }
    setPlayPauseIcon(document.body.classList.contains("playing"));
  }

  function applySettingsForm(s) {
    if (!s) return;
    lyricsLangEl.value = s.lyricsLanguage || "original";
    uiLangEl.value = s.uiLanguage || "auto";
    offsetEl.value = String(s.lyricsOffsetMs ?? 350);
    if (s.fontSize) {
      fontSizeEl.value = String(s.fontSize);
      applyFontSize(s.fontSize);
    }
    if (typeof s.multiline === "boolean") {
      setMultiline(s.multiline);
    }
    if (clickThroughEl && typeof s.clickThrough === "boolean") {
      clickThroughEl.checked = s.clickThrough;
    }
    if (typeof s.translateActive === "boolean") {
      setTranslateIcon(s.translateActive);
    }
    fitWindowSoon(true);
  }

  function setPlayPauseIcon(playing) {
    if (playing) {
      playBtn.textContent = "⏸";
      playBtn.title = tipPause;
      playBtn.setAttribute("aria-label", labelPause);
    } else {
      playBtn.textContent = "▶";
      playBtn.title = tipPlay;
      playBtn.setAttribute("aria-label", labelPlay);
    }
  }

  function applyFrame(frame) {
    if (!frame) return;
    if (Array.isArray(frame)) frame = frame[0];
    trackEl.textContent = frame.track || waiting;
    rawLyric = frame.lyric || "—";
    renderLyric();
    var playing = frame.playing === true;
    document.body.classList.toggle("paused", !playing);
    document.body.classList.toggle("playing", playing);
    setPlayPauseIcon(playing);
    var key =
      (frame.track || "") +
      "\n" +
      (frame.lyric || "") +
      "\n" +
      (multilineOn ? "1" : "0");
    if (key !== lastFitKey) {
      lastFitKey = key;
      fitWindowSoon(true);
    }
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

  function openSettings() {
    settingsDirty = false;
    settingsClosingAfterSave = false;
    var app = boundApp || appBindings();
    if (!app || !app.GetSettings) {
      backdrop.hidden = false;
      return;
    }
    Promise.resolve(app.GetSettings())
      .then(function (s) {
        applySettingsForm(s);
        settingsDirty = false;
        backdrop.hidden = false;
      })
      .catch(function (err) {
        console.warn("GetSettings", err);
        backdrop.hidden = false;
      });
  }

  function closeSettings() {
    backdrop.hidden = true;
    // Si cerró sin guardar, revertir preview (p. ej. tamaño de letra en vivo).
    if (settingsClosingAfterSave || !settingsDirty) {
      settingsClosingAfterSave = false;
      settingsDirty = false;
      return;
    }
    settingsDirty = false;
    var app = boundApp || appBindings();
    if (app && app.GetSettings) {
      Promise.resolve(app.GetSettings())
        .then(applySettingsForm)
        .catch(function (err) {
          console.warn("GetSettings revert", err);
        });
    }
  }

  function applySettings() {
    var app = boundApp || appBindings();
    if (!app || !app.SaveSettings) {
      closeSettings();
      return;
    }
    var payload = {
      lyricsLanguage: lyricsLangEl.value,
      uiLanguage: uiLangEl.value,
      lyricsOffsetMs: parseInt(offsetEl.value, 10) || 0,
      fontSize: parseInt(fontSizeEl.value, 10) || 25,
      multiline: !!(multilineEl && multilineEl.checked),
      clickThrough: !!(clickThroughEl && clickThroughEl.checked),
    };
    applyFontSize(payload.fontSize);
    setMultiline(payload.multiline);
    Promise.resolve(app.SaveSettings(payload))
      .then(function () {
        settingsDirty = false;
        settingsClosingAfterSave = true;
        if (app.GetUI) {
          return Promise.resolve(app.GetUI()).then(applyUI);
        }
      })
      .then(closeSettings)
      .catch(function (err) {
        console.warn("SaveSettings", err);
      });
  }

  function toggleTranslate() {
    var app = boundApp || appBindings();
    if (!app || !app.ToggleTranslate) return;
    Promise.resolve(app.ToggleTranslate())
      .then(function (s) {
        applySettingsForm(s);
        if (app.GetUI) {
          return Promise.resolve(app.GetUI()).then(applyUI);
        }
      })
      .catch(function (err) {
        console.warn("ToggleTranslate", err);
      });
  }

  function launchOverlay() {
    var app = boundApp || appBindings();
    if (!app || !app.LaunchOverlay) return;
    Promise.resolve(app.LaunchOverlay()).catch(function (err) {
      console.warn("LaunchOverlay", err);
    });
  }

  var controlsBound = false;

  function bindControls(app) {
    if (!app || controlsBound) return;
    controlsBound = true;
    boundApp = app;
    prevBtn.addEventListener("click", function () {
      call(app.Previous);
    });
    playBtn.addEventListener("click", function () {
      call(app.PlayPause);
    });
    nextBtn.addEventListener("click", function () {
      call(app.Next);
    });
    gearBtn.addEventListener("click", function (ev) {
      ev.stopPropagation();
      openSettings();
    });
    translateBtn.addEventListener("click", function (ev) {
      ev.stopPropagation();
      toggleTranslate();
    });
    applyBtn.addEventListener("click", applySettings);
    closeBtn.addEventListener("click", closeSettings);
    launchOverlayBtn.addEventListener("click", launchOverlay);
    if (fontSizeEl) {
      fontSizeEl.addEventListener("input", previewFontSizeFromInput);
      fontSizeEl.addEventListener("change", previewFontSizeFromInput);
    }
    if (multilineEl) {
      multilineEl.addEventListener("change", function () {
        settingsDirty = true;
        setMultiline(multilineEl.checked);
        fitWindowSoon(true);
      });
    }
    backdrop.addEventListener("click", function (ev) {
      if (ev.target === backdrop) closeSettings();
    });
    document.addEventListener("keydown", function (ev) {
      if (!backdrop.hidden && ev.code === "Escape") {
        ev.preventDefault();
        closeSettings();
        return;
      }
      if (ev.target && (ev.target.tagName === "INPUT" || ev.target.tagName === "TEXTAREA" || ev.target.tagName === "SELECT")) {
        return;
      }
      if (!backdrop.hidden) return;
      if (ev.code === "Space" || ev.code === "F10") {
        ev.preventDefault();
        call(app.PlayPause);
      } else if (ev.code === "ArrowRight" || ev.code === "F11") {
        ev.preventDefault();
        call(app.Next);
      } else if (ev.code === "ArrowLeft" || ev.code === "F9") {
        ev.preventDefault();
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
    if (app && app.GetSettings) {
      Promise.resolve(app.GetSettings())
        .then(applySettingsForm)
        .catch(function (err) {
          console.warn("GetSettings", err);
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
      runtime.EventsOn("settings", function (data) {
        applySettingsForm(data);
      });
      runtime.EventsOn("frame", function (data) {
        applyFrame(data);
      });
      runtime.EventsOn("open-settings", function () {
        openSettings();
      });
    }

    bindControls(app);
    fitWindowSoon(true);
    if (document.fonts && document.fonts.ready) {
      document.fonts.ready.then(function () {
        fitWindowSoon(true);
      });
    }

    if (!app) {
      trackEl.textContent = waiting;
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
    if (app.GetSettings) {
      Promise.resolve(app.GetSettings()).then(applySettingsForm);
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
