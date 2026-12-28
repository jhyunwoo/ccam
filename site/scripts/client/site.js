// The only JavaScript on ccam.dev. Pages work without it; with it they get the
// copy buttons, the theme toggle, the language banner, search and the motion layer.
(() => {
  const d = document;
  const store = {
    get: (k) => { try { return localStorage.getItem(k); } catch { return null; } },
    set: (k, v) => { try { localStorage.setItem(k, v); } catch {} },
  };
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const IO = window.IntersectionObserver;

  const mac = /Mac|iPhone|iPad/.test(navigator.platform);

  // The status element tells screen readers what the button's new text shows.
  const said = d.querySelector("[data-copy-status]");
  let latest; // the button that the status speaks for
  for (const b of d.querySelectorAll("[data-copy]")) {
    if (!navigator.clipboard) continue;
    b.hidden = false;
    const label = b.firstChild, rest = label.data, done = b.querySelector(".done");
    // An install button fills like a gauge when its command is copied; when that is over the clay slides out with its words.
    const show = (text, copied) => {
      const was = label.data, full = b.classList.contains("copied"), from = b.offsetWidth;
      const end = () => {
        label.data = text;
        b.classList.toggle("copied", copied);
        b.getAnimations({ subtree: true }).forEach((a) => a instanceof CSSTransition || a.cancel());
      };
      end();
      if (!done || still || !(copied || full)) return;
      const to = b.offsetWidth;
      // The last frame stays until end(), so nothing flashes back in between.
      const timing = copied ? { duration: 520, easing: "cubic-bezier(0.16, 1, 0.3, 1)", fill: "forwards" } : { duration: 440, easing: "cubic-bezier(0.6, 0, 0.2, 1)", fill: "forwards" };
      b.classList.add("copied");
      if (copied) label.data = was; // until the gauge covers it
      b.animate({ width: [`${from}px`, `${to}px`] }, timing);
      if (copied) done.querySelector("path").animate({ strokeDashoffset: [1, 0] }, { duration: 320, delay: 180, fill: "backwards", easing: "ease-out" });
      // The clip reaches past the start, so the gauge's end is a round cap all the way.
      done.animate(copied ? { clipPath: ["inset(0 100% 0 -100% round 99px)", "inset(0 0 0 -100% round 99px)"] } : { transform: ["translateX(0)", "translateX(100%)"] }, timing).onfinish = end;
    };
    let timer;
    b.addEventListener("click", async () => {
      const code = b.parentElement.querySelector("code");
      let text = b.dataset.copied, stay = 1600, copied = true;
      try {
        await navigator.clipboard.writeText(code.textContent.trim());
      } catch { // not allowed: select the command, so one shortcut copies it
        getSelection().selectAllChildren(code);
        text = b.dataset.manual.replace("{keys}", mac ? "⌘C" : "Ctrl+C");
        stay = 6000;
        copied = false;
      }
      show(text, copied);
      said.textContent = text;
      latest = b;
      clearTimeout(timer);
      timer = setTimeout(() => { show(rest, false); if (latest === b) said.textContent = ""; }, stay);
    });
  }

  // Install boxes: Windows visitors start on their own command, and the two boxes agree.
  const systems = [...d.querySelectorAll("[data-install] input")];
  const choose = (os) => systems.forEach((i) => (i.checked = i.value === os));
  if (/^Win/.test(navigator.platform)) choose("windows");
  for (const i of systems) i.addEventListener("change", () => choose(i.value));

  const toggle = d.querySelector("[data-theme-toggle]");
  if (toggle) {
    toggle.hidden = false;
    toggle.addEventListener("click", () => {
      const root = d.documentElement;
      const dark = root.dataset.theme ? root.dataset.theme === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
      root.dataset.theme = dark ? "light" : "dark";
      store.set("ccam-theme", root.dataset.theme);
    });
  }

  const banner = d.getElementById("lang-banner");
  if (banner && !store.get("ccam-lang-dismissed")) {
    const current = d.documentElement.lang.toLowerCase();
    const links = [...d.querySelectorAll("#lang-list a[data-same]")];
    const pick = (navigator.languages || [])
      .map((lang) => lang.toLowerCase())
      .map((lang) => links.find((a) => a.hreflang.toLowerCase() === lang) ||
        links.find((a) => a.hreflang.toLowerCase().split("-")[0] === lang.split("-")[0]))
      .find(Boolean);
    if (pick && pick.hreflang.toLowerCase() !== current) {
      banner.querySelector("[data-banner-text]").textContent = pick.dataset.suggest;
      const a = banner.querySelector("[data-banner-link]");
      a.href = pick.getAttribute("href");
      a.lang = pick.lang;
      a.textContent = pick.dataset.open;
      banner.querySelector("[data-banner-dismiss]").textContent = pick.dataset.dismiss;
      banner.lang = pick.lang;
      banner.dir = pick.dataset.dir; // an English suggestion on an Arabic page reads left to right
      banner.hidden = false;
      banner.querySelector("[data-banner-dismiss]").addEventListener("click", () => {
        banner.hidden = true;
        store.set("ccam-lang-dismissed", "1");
      });
    }
  }

  // Header popovers: one open at a time, closed by Escape or a click elsewhere.
  const pops = [...d.querySelectorAll("details.picker, details.menu")];
  for (const p of pops) p.addEventListener("toggle", () => p.open && pops.forEach((o) => o !== p && (o.open = false)));
  d.addEventListener("click", (e) => pops.forEach((p) => p.open && !p.contains(e.target) && (p.open = false)));
  d.addEventListener("keydown", (e) => {
    if (e.key !== "Escape") return;
    for (const p of [...pops, ...d.querySelectorAll(".sidebar details, .toc-inline")]) {
      if (p.open) { p.open = false; p.querySelector("summary").focus(); }
    }
  });
  for (const a of d.querySelectorAll(".toc-inline a, .sidebar a")) a.addEventListener("click", () => (a.closest("details").open = false));

  // Search: Ctrl K, ⌘K or / opens the dialog; the locale's index loads on first
  // use. Every word must appear in a section's page title, heading or text.
  const dialog = d.querySelector("dialog.search");
  const opener = d.querySelector("[data-search-open]");
  if (dialog && opener && dialog.showModal && window.fetch) {
    opener.hidden = false;
    if (mac) opener.querySelector("[data-search-key]").textContent = "⌘K";
    const input = dialog.querySelector("input");
    const list = dialog.querySelector("[role=listbox]");
    const status = dialog.querySelector("[role=status]");
    const browse = dialog.querySelector("[data-search-browse]");
    const norm = (s) => s.normalize("NFKC").toLowerCase();
    let entries, loading, failed = false, hits = [], active = -1;
    const load = () => (loading ??= fetch(dialog.dataset.searchIndex)
      .then((r) => (r.ok ? r.json() : Promise.reject(r)))
      .then(({ pages }) => {
        entries = pages.flatMap((p, order) => p.sections.map((s) => ({
          url: p.url + (s.id ? `#${s.id}` : ""), page: p.title, group: p.group, heading: s.heading, text: s.text, order,
          t: norm(p.title), h: norm(s.heading), x: norm(s.text),
        })));
        failed = false;
        run();
      })
      .catch(() => { // offline: say so, and try again on the next letter or open
        loading = undefined;
        failed = true;
        run();
      }));

    const score = (e, terms) => {
      let s = 0;
      for (const t of terms) {
        const h = e.h.includes(t), title = e.t.includes(t), x = e.x.includes(t);
        if (!h && !title && !x) return 0;
        // A page title counts fully for the page's opening section only, so one page does not fill the list.
        s += (h ? 10 : 0) + (title ? (e.heading ? 2 : 10) : 0) + (x ? 1 : 0);
      }
      return s;
    };
    // Text with each search word in <mark>; lowercasing can change a string's
    // length in a few scripts, and then the text is shown plain.
    const marked = (el, str, terms) => {
      const low = str.toLowerCase();
      const on = new Array(str.length).fill(false);
      if (low.length === str.length) for (const t of terms) for (let i = low.indexOf(t); i >= 0; i = low.indexOf(t, i + 1)) on.fill(true, i, i + t.length);
      for (let i = 0; i < str.length;) {
        let j = i;
        while (j < str.length && on[j] === on[i]) j++;
        const part = str.slice(i, j);
        el.append(on[i] ? Object.assign(d.createElement("mark"), { textContent: part }) : part);
        i = j;
      }
      return el;
    };
    const span = (cls, text = "") => Object.assign(d.createElement("span"), { className: cls, textContent: text });
    const snippet = (e, terms) => {
      const at = e.x.length === e.text.length ? Math.min(...terms.map((t) => e.x.indexOf(t)).filter((i) => i >= 0)) : 0;
      // Start a little before the first match, at a word break when one is near (CJK and Thai have none).
      let start = Number.isFinite(at) && at > 50 ? at - 40 : 0;
      const space = e.text.lastIndexOf(" ", start);
      if (start && space > start - 20) start = space + 1;
      return (start ? "…" : "") + e.text.slice(start, start + 160);
    };
    const select = (i) => {
      active = i;
      [...list.children].forEach((li, k) => li.setAttribute("aria-selected", String(k === i)));
      if (i >= 0) {
        input.setAttribute("aria-activedescendant", list.children[i].id);
        list.children[i].scrollIntoView({ block: "nearest" });
      } else input.removeAttribute("aria-activedescendant");
    };
    const run = () => {
      const terms = norm(input.value).split(/\s+/).filter(Boolean);
      hits = [];
      if (entries && terms.length) {
        const perPage = new Map();
        const ranked = entries.map((e) => [score(e, terms), e]).filter(([s]) => s > 0).sort((a, b) => b[0] - a[0] || a[1].order - b[1].order);
        for (const [, e] of ranked) {
          const n = perPage.get(e.page) ?? 0;
          if (n >= 3) continue;
          perPage.set(e.page, n + 1);
          hits.push(e);
          if (hits.length === 12) break;
        }
      }
      list.replaceChildren(...hits.map((e, i) => {
        const li = Object.assign(d.createElement("li"), { id: `search-hit-${i}` });
        li.setAttribute("role", "option");
        li.append(
          span("hit-path", e.heading ? `${e.group} › ${e.page}` : e.group),
          marked(span("hit-title"), e.heading || e.page, terms),
        );
        if (e.text) li.append(marked(span("hit-text"), snippet(e, terms), terms));
        li.addEventListener("click", () => go(e));
        return li;
      }));
      input.setAttribute("aria-expanded", String(hits.length > 0));
      select(hits.length ? 0 : -1);
      const none = terms.length > 0 && !hits.length;
      status.textContent = none ? status.dataset[entries ? "empty" : failed ? "failed" : "loading"] : "";
      browse.hidden = !none || (!entries && !failed);
    };
    const go = (e) => {
      dialog.close();
      location.href = e.url;
    };
    const open = () => {
      if (dialog.open) return;
      dialog.showModal();
      input.select();
      load();
    };

    opener.addEventListener("click", open);
    opener.addEventListener("pointerenter", load, { once: true });
    dialog.querySelector("[data-search-close]").addEventListener("click", () => dialog.close());
    dialog.addEventListener("click", (e) => e.target === dialog && dialog.close()); // the backdrop
    input.addEventListener("input", () => { load(); run(); });
    input.addEventListener("keydown", (e) => {
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        if (hits.length) select((active + (e.key === "ArrowDown" ? 1 : hits.length - 1)) % hits.length);
      } else if (e.key === "Enter" && hits[active]) {
        e.preventDefault();
        go(hits[active]);
      } else if (e.key === "Escape") {
        e.preventDefault(); // a search field would only clear its text
        dialog.close();
      }
    });
    d.addEventListener("keydown", (e) => {
      const typing = e.target.closest?.("input, textarea, select, [contenteditable]");
      if ((e.key === "k" && (e.metaKey || e.ctrlKey)) || (e.key === "/" && !typing)) {
        e.preventDefault();
        open();
      }
    });
  }

  // The field behind the first screen: gauges like the three of the mark, work on
  // the start side, personal on the end side. They begin together in the middle,
  // part to both sides of the text, and fill and reset like usage windows, each side
  // on its own clock. They come to rest within five seconds (WCAG 2.2.2); a moving
  // pointer sets them going again and fills gauges on its own side only.
  const VERTEX = `#version 300 es
    in vec2 corner; in vec4 gauge; in vec2 look;
    uniform vec2 size; uniform float time, thick, flip; uniform vec4 pointer; uniform vec3 work, personal;
    out vec2 at; flat out float width, fill, shade; flat out vec3 color;
    void main() {
      float side = sign(gauge.x), out_ = abs(gauge.x);
      vec2 p = vec2(out_, gauge.y);
      // Lines of equal phase bend slowly, so a reset passes as a wave and not as a straight edge.
      float bend = .22 * sin(p.y * .009 + side * 1.7 + time * .13) + .16 * sin(p.x * .008 - p.y * .006 - time * .1 * side);
      float phase = side < 0. ? time * .105 - p.x * .0021 - p.y * .0011 + bend + .3 : time * .08 - p.x * .0017 + p.y * .0016 - bend + .75;
      phase = fract(phase + look.y * .1);
      fill = smoothstep(0., .86, phase) * (1. - smoothstep(.93, 1., phase));
      float near = (side < 0. ? pointer.z : pointer.w) * (1. - smoothstep(50., 240., distance(gauge.xy, pointer.xy)));
      fill = max(fill, near);
      float open = smoothstep(0., 1., (time - look.y * .3) / 1.9);
      open = 1. - pow(1. - open, 3.);
      shade = mix(.15, look.x, smoothstep(.8, 1., open)) * smoothstep(0., .3, time); // faint while it crosses the text
      width = gauge.z;
      color = side < 0. ? work : personal;
      at = (corner * (vec2(width, thick) + 2.)) - 1.;
      vec2 px = vec2(size.x * .5 + side * mix(out_ * .16, out_, open) - (side < 0. ? width : 0.), gauge.y - thick * .5) + at;
      if (flip < 0.) px.x = size.x - px.x;
      gl_Position = vec4(px / size * vec2(2, -2) + vec2(-1, 1), 0, 1);
    }`;
  const FRAGMENT = `#version 300 es
    precision highp float;
    in vec2 at; flat in float width, fill, shade; flat in vec3 color;
    uniform float thick, sharp;
    out vec4 pixel;
    float bar(float w) {
      float r = thick * .5;
      return clamp(.5 - (length(vec2(at.x - clamp(at.x, r, max(r, w - r)), at.y - r)) - r) * sharp, 0., 1.);
    }
    void main() {
      float a = shade * max(bar(width) * .1, bar(thick + (width - thick) * fill) * mix(.12, .9, fill * fill));
      pixel = vec4(color, 1) * a;
    }`;
  const drawField = (canvas) => {
    const gl = canvas.getContext("webgl2", { antialias: false, powerPreference: "low-power" });
    if (!gl) return;
    const hero = canvas.parentElement;
    const program = gl.createProgram();
    for (const [type, source] of [[gl.VERTEX_SHADER, VERTEX], [gl.FRAGMENT_SHADER, FRAGMENT]]) {
      const shader = gl.createShader(type);
      gl.shaderSource(shader, source);
      gl.compileShader(shader);
      gl.attachShader(program, shader);
    }
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return;
    gl.useProgram(program);
    const u = (name) => gl.getUniformLocation(program, name);
    const uTime = u("time"), uPointer = u("pointer");
    const attribute = (name, count, stride, offset, each) => {
      const i = gl.getAttribLocation(program, name);
      gl.enableVertexAttribArray(i);
      gl.vertexAttribPointer(i, count, gl.FLOAT, false, stride, offset);
      gl.vertexAttribDivisor(i, each);
    };
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]), gl.STATIC_DRAW);
    attribute("corner", 2, 0, 0, 0);
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    attribute("gauge", 4, 24, 0, 1);
    attribute("look", 2, 24, 16, 1);

    // The stronger of two gauges that overlap, not their sum: gathered in the middle they stay faint.
    gl.enable(gl.BLEND);
    gl.blendEquation(gl.MAX);

    const flip = d.documentElement.dir === "rtl" ? -1 : 1;
    let count = 0, time = still ? 14 : 0, last = 0, frame = 0;
    let awake = 4.7, pace = 1, seen = false; // seconds of motion left, and how fast it goes
    const pointer = { x: 0, y: 0, side: 0, start: 0, end: 0 }; // the side it is on, and how lit each side is
    const draw = () => {
      gl.uniform1f(uTime, time);
      gl.uniform4f(uPointer, pointer.x, pointer.y, pointer.start, pointer.end);
      gl.drawArraysInstanced(gl.TRIANGLE_STRIP, 0, 4, count);
    };
    const paint = () => {
      const style = getComputedStyle(canvas);
      for (const name of ["work", "personal"]) {
        const hex = parseInt(style.getPropertyValue(`--${name}`).trim().slice(1), 16);
        gl.uniform3f(u(name), (hex >> 16) / 255, ((hex >> 8) & 255) / 255, (hex & 255) / 255);
      }
      draw();
    };
    // Gauges stand in rows from the middle outwards; those near the text fade, and none touches it.
    const layout = () => {
      const box = canvas.getBoundingClientRect();
      const scale = Math.min(devicePixelRatio || 1, 2);
      canvas.width = Math.round(box.width * scale);
      canvas.height = Math.round(box.height * scale);
      gl.viewport(0, 0, canvas.width, canvas.height);
      const middle = box.width / 2;
      const small = box.width < 640;
      const thick = small ? 4 : 5, pitch = small ? 11 : 15, gap = small ? 12 : 22;
      const reach = Math.min(170, (box.width - 160) * 0.13);
      const head = d.querySelector(".site-header"); // it stands on the field's first rows, also when the page is scrolled
      const texts = [...head.querySelectorAll(".brand, .site-nav, .actions"), ...hero.querySelectorAll(`h1 .w, .lede, ${small ? ".os" : ".os label"}, .cmd, .then .pill`)].flatMap((el) => {
        const range = d.createRange();
        range.selectNodeContents(el);
        const moving = el.closest(".focus-in"); // still on its way up: measure where it will stand
        const dy = head.contains(el) ? head.getBoundingClientRect().top : box.top + (moving ? new DOMMatrix(getComputedStyle(moving).transform).m42 : 0);
        return [...(el.matches(".lede") ? range.getClientRects() : el.getClientRects())].map((r) => {
          const x = [r.left, r.right].map((v) => (v - box.left - middle) * flip).sort((a, b) => a - b);
          return { l: x[0], r: x[1], t: r.top - dy, b: r.bottom - dy };
        });
      });
      let seed = 7;
      const random = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
      const data = [];
      for (let y = pitch * 0.8; y < box.height; y += pitch) {
        for (const side of [-1, 1]) {
          let x = pitch * (1 + random() * 1.7);
          while (x < middle) {
            const width = pitch * [1, 1.4, 1.9, 2.9][Math.floor(random() * 4)], chance = random();
            const l = side < 0 ? -x - width : x;
            const room = Math.min(...texts.map((r) => Math.hypot(Math.max(r.l - l - width, l - r.r, 0), Math.max(r.t - y, y - r.b, 0))));
            const clear = Math.min(1, Math.max(0, (room - gap) / reach)) * (small ? 0.7 : 1);
            if (clear > 0) data.push(side * x, y, width, 0, clear, chance);
            x += width + pitch * 0.75;
          }
        }
      }
      count = data.length / 6;
      gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(data), gl.STATIC_DRAW);
      gl.uniform2f(u("size"), box.width, box.height);
      gl.uniform1f(u("thick"), thick);
      gl.uniform1f(u("sharp"), scale);
      gl.uniform1f(u("flip"), flip);
      paint();
    };
    new ResizeObserver(layout).observe(hero);
    d.fonts.ready.then(layout); // the lines are as wide as their font
    new MutationObserver(paint).observe(d.documentElement, { attributeFilter: ["data-theme"] });
    matchMedia("(prefers-color-scheme: dark)").addEventListener("change", paint);
    if (still) {
      canvas.animate({ opacity: [0, 1] }, 200).finished.then(() => (canvas.dataset.field = "still"));
      return;
    }

    const step = (now) => {
      const since = Math.max(0, now - last) / 1000;
      const dt = since > 1 ? 0.016 : since; // a tab that slept goes on where it was
      last = now;
      awake = Math.max(0, awake - dt);
      const left = Math.min(1, awake / 1.6);
      pace = Math.min(pace + dt * 2, left * left * (3 - 2 * left)); // it slows down over the last 1.6 s
      time += dt * pace;
      const ease = Math.min(1, dt * 5);
      pointer.start += ((pointer.side < 0) - pointer.start) * ease;
      pointer.end += ((pointer.side > 0) - pointer.end) * ease;
      draw();
      const lit = Math.abs((pointer.side < 0) - pointer.start) + Math.abs((pointer.side > 0) - pointer.end);
      frame = awake || lit > 0.01 ? requestAnimationFrame(step) : 0;
      if (!frame) canvas.dataset.field = "resting";
    };
    const go = () => {
      if (frame || !seen) return;
      canvas.dataset.field = "moving";
      last = performance.now();
      frame = requestAnimationFrame(step);
    };
    new IO(([e]) => {
      seen = e.isIntersecting;
      if (seen) return awake && go();
      cancelAnimationFrame(frame);
      frame = 0;
      pointer.side = pointer.start = pointer.end = 0;
      draw();
      canvas.dataset.field = "resting";
    }).observe(hero);
    hero.addEventListener("pointermove", (e) => {
      const box = canvas.getBoundingClientRect();
      pointer.x = (e.clientX - box.left - box.width / 2) * flip;
      pointer.y = e.clientY - box.top;
      pointer.side = Math.sign(pointer.x);
      awake = Math.max(awake, 2.4);
      go();
    }, { passive: true });
    hero.addEventListener("pointerleave", () => { pointer.side = 0; go(); });
  };

  const field = IO && d.querySelector("[data-field]");
  if (field && still) drawField(field); // the still picture comes with the page, not at an idle moment

  // Everything below waits for an idle moment so it never lengthens the first task.
  const idle = window.requestIdleCallback || ((fn) => setTimeout(fn, 200));
  idle(() => {
    // On this page: mark the section being read.
    const tocLinks = [...d.querySelectorAll(".toc a")];
    const heads = [...new Set(tocLinks.map((a) => decodeURIComponent(a.hash.slice(1))))].map((id) => d.getElementById(id)).filter(Boolean);
    if (heads.length) {
      let current, queued = false;
      const mark = () => {
        queued = false;
        const line = innerHeight * 0.3;
        const head = heads.filter((h) => h.getBoundingClientRect().top < line).pop();
        if (head === current) return;
        current = head;
        for (const a of tocLinks) a.removeAttribute("aria-current");
        if (head) for (const a of tocLinks) if (a.hash === `#${head.id}`) a.setAttribute("aria-current", "location");
      };
      addEventListener("scroll", () => { if (!queued) { queued = true; requestAnimationFrame(mark); } }, { passive: true });
      mark();
    }

    if (field && !still) drawField(field);

    if (still) return;

    // The demo's bars fill once, as their rows come into view; the numbers beside them never change.
    const bars = d.querySelector("[data-bars]");
    if (bars && IO) {
      new IO(([e], io) => {
        if (!e.isIntersecting) return;
        io.disconnect();
        for (const f of bars.querySelectorAll(".fill")) {
          f.animate([{ transform: "scaleX(0)" }, { transform: "none" }], { duration: 1100, delay: 200, fill: "backwards", easing: "cubic-bezier(0.16, 1, 0.3, 1)" });
        }
      }).observe(bars);
    }
  });
})();
