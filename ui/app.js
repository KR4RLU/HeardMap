"use strict";
const token = new URLSearchParams(location.search).get("t") || "";
const $ = (id) => document.getElementById(id);
// QRZ.com knows the station's own call, not portable forms: W1AW/9WI → W1AW, W6/UT5UF → UT5UF, DL1ABC/P → DL1ABC.
const homeCall = (call) => call.split("/").reduce((a, b) => (b.length > a.length ? b : a), "");
const api = (p, body) => fetch("/api/" + p, { method: body ? "POST" : "GET", headers: { "X-Token": token }, body: body && JSON.stringify(body) })
  .then((r) => { if (!r.ok) throw new Error(r.status); return r.json(); });
const store = { get: (k, d) => localStorage.getItem("heardmap." + k) ?? d, set: (k, v) => localStorage.setItem("heardmap." + k, v) };
const NS = "http://www.w3.org/2000/svg";
const el = (tag, attrs = {}, kids = []) => { const e = document.createElementNS(NS, tag); for (const k in attrs) e.setAttribute(k, attrs[k]); e.append(...kids); return e; };

const BAND_COLOURS = { "2200m": "#8d6e63", "630m": "#a1887f", "160m": "#e57373", "80m": "#ff8a65", "60m": "#ffb74d", "40m": "#ffd54f", "30m": "#dce775",
  "20m": "#81c784", "17m": "#4db6ac", "15m": "#4fc3f7", "12m": "#7986cb", "10m": "#ba68c8", "6m": "#f06292", "4m": "#f48fb1", "2m": "#eeeeee", "70cm": "#b0bec5" };
const bandColour = (b) => BAND_COLOURS[b] || "#cfd8dc";
const BAND_ORDER = Object.keys(BAND_COLOURS);
const WHEN = [["1h", "Last hour"], ["today", "Today"], ["24h", "24 h"], ["7d", "7 days"], ["all", "All"]];

let all = [], info = {}, sel = "", sortKey = store.get("sort", "last"), sortDir = +store.get("dir", -1);
const filt = { when: new URLSearchParams(location.search).get("when") || store.get("when", "today"), bands: new Set(), modes: new Set(), q: "" };

// ---------------------------------------------------------------- map
const W = 360, H = 180;
const px = (lon) => lon + 180, py = (lat) => 90 - lat;
let view = { x: 0, y: 0, w: W, h: H };
const svg = $("map");
const gLand = el("g"), gGrid = el("g"), gPath = el("g"), gDots = el("g"), gHome = el("g");
svg.append(el("rect", { x: -720, y: -360, width: 1800, height: 900, fill: "var(--sea)" }), gGrid, gLand, gPath, gDots, gHome);

// The view always has the same shape as the map's box, so a point on screen
// and a point on the map stay locked together while zooming.
const MINW = 6;
const aspectNow = () => { const r = svg.getBoundingClientRect(); return r.width / Math.max(1, r.height); };
// widest view: the whole world across, or top to bottom, whichever is wider
const maxW = () => Math.min(W * 1.6, Math.max(W, H * aspectNow()));
function setView() {
  const aspect = aspectNow();
  let { x, y, w } = view;
  w = Math.min(Math.max(w, MINW), maxW());
  const h = w / aspect;
  x = Math.min(Math.max(x, -w * 0.3), W - w * 0.7);
  // keep most of the map on screen, with some slack so zooming never has to jump
  y = Math.min(Math.max(y, Math.min(0, H - h) - h * 0.25), Math.max(0, H - h) + h * 0.25);
  view = { x, y, w, h };
  svg.setAttribute("viewBox", `${x} ${y} ${w} ${h}`);
  const s = w / 360;
  gDots.querySelectorAll("circle").forEach((c) => c.setAttribute("r", (c.dataset.sel ? 5 : 2.6) * s * 1.2));
  gHome.querySelectorAll("path").forEach((p) => p.setAttribute("stroke-width", 0.8 * s));
  gLand.setAttribute("stroke-width", 0.4 * s); gGrid.setAttribute("stroke-width", 0.25 * s); gPath.setAttribute("stroke-width", 1.2 * s);
}

function drawGrid() {
  for (let lon = -160; lon < 180; lon += 20) gGrid.append(el("line", { x1: px(lon), y1: 0, x2: px(lon), y2: H, stroke: "#1a242d" }));
  for (let lat = -80; lat < 90; lat += 10) gGrid.append(el("line", { x1: 0, y1: py(lat), x2: W, y2: py(lat), stroke: "#1a242d" }));
}

async function drawLand() {
  const world = await fetch("world.json").then((r) => r.json());
  for (const c of world) {
    const d = c.r.map((ring) => "M" + ring.map(([lon, lat]) => `${px(lon).toFixed(1)},${py(lat).toFixed(1)}`).join("L") + "Z").join("");
    gLand.append(el("path", { d, fill: "var(--land)", stroke: "var(--coast)" }, [el("title", {}, [c.n])]));
  }
}

function drawHome() {
  gHome.replaceChildren();
  if (!info.home) return;
  const x = px(info.homeLon), y = py(info.homeLat), s = 3;
  gHome.append(el("path", { d: `M${x - s},${y}L${x + s},${y}M${x},${y - s}L${x},${y + s}`, stroke: "var(--home)" }, [el("title", {}, ["You: " + info.home])]));
}

// great circle from home to a station, as points on the flat map
function greatCircle(lat1, lon1, lat2, lon2) {
  const r = Math.PI / 180, [p1, l1, p2, l2] = [lat1 * r, lon1 * r, lat2 * r, lon2 * r];
  const d = 2 * Math.asin(Math.sqrt(Math.sin((p2 - p1) / 2) ** 2 + Math.cos(p1) * Math.cos(p2) * Math.sin((l2 - l1) / 2) ** 2));
  if (d === 0) return [];
  const pts = [];
  for (let i = 0; i <= 64; i++) {
    const f = i / 64, A = Math.sin((1 - f) * d) / Math.sin(d), B = Math.sin(f * d) / Math.sin(d);
    const x = A * Math.cos(p1) * Math.cos(l1) + B * Math.cos(p2) * Math.cos(l2);
    const y = A * Math.cos(p1) * Math.sin(l1) + B * Math.cos(p2) * Math.sin(l2);
    const z = A * Math.sin(p1) + B * Math.sin(p2);
    pts.push([Math.atan2(z, Math.hypot(x, y)) / r, Math.atan2(y, x) / r]);
  }
  return pts;
}

function drawPath(s) {
  gPath.replaceChildren();
  if (!s || !s.hasLoc || !info.home) return;
  let d = "", prev = null;
  for (const [lat, lon] of greatCircle(info.homeLat, info.homeLon, s.lat, s.lon)) {
    d += (prev === null || Math.abs(lon - prev) > 180 ? "M" : "L") + px(lon).toFixed(2) + "," + py(lat).toFixed(2);
    prev = lon;
  }
  gPath.append(el("path", { d, fill: "none", stroke: "var(--home)", "stroke-dasharray": "2 1", opacity: 0.8 }));
}

// ---------------------------------------------------------------- filtering
function since() {
  const now = Date.now();
  switch (filt.when) {
    case "1h": return now - 3600e3;
    case "today": { const d = new Date(); d.setHours(0, 0, 0, 0); return d.getTime(); }
    case "24h": return now - 86400e3;
    case "7d": return now - 7 * 86400e3;
  }
  return 0;
}

function visible() {
  const t0 = since(), q = filt.q.trim().toUpperCase();
  const newSince = filt.when === "all" ? new Date().setHours(0, 0, 0, 0) : t0;
  const out = [];
  for (const s of all) {
    let last = 0;
    const bands = new Set(), modes = new Set();
    for (const [k, v] of Object.entries(s.seen)) {
      const [b, m] = k.split(" ");
      const at = Date.parse(v);
      if (at < t0 || (filt.bands.size && !filt.bands.has(b)) || (filt.modes.size && !filt.modes.has(m))) continue;
      if (b) bands.add(b);
      modes.add(m); last = Math.max(last, at);
    }
    if (!last) continue;
    if (q && !(s.call.includes(q) || (s.country || "").toUpperCase().includes(q) || (s.grid || "").startsWith(q))) continue;
    const first = Date.parse(s.first);
    out.push({ ...s, vBands: [...bands].sort((a, b) => BAND_ORDER.indexOf(a) - BAND_ORDER.indexOf(b)), vModes: [...modes], vLast: last,
      isNew: first >= newSince });
  }
  return out;
}

// ---------------------------------------------------------------- drawing
let miles = store.get("units", "km") === "mi";
// a flag emoji from an ISO 3166 code: two "regional indicator" letters
const flag = (cc) => cc && /^[A-Z]{2}$/.test(cc) ? String.fromCodePoint(...[...cc].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65)) : "";
const fmtKm = (km) => km ? Math.round(miles ? km / 1.609344 : km).toLocaleString() + (miles ? " mi" : " km") : "";
function fmtWhen(ms) {
  const d = new Date(ms), today = new Date().setHours(0, 0, 0, 0);
  const t = d.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
  return ms >= today ? t : d.toLocaleDateString([], { month: "short", day: "numeric" }) + " " + t;
}

const COLS = [["call", "Call"], ["country", "Country"], ["grid", "Grid"], ["km", "Distance", true], ["bearing", "Brg", true], ["bands", "Bands"], ["bestSnr", "SNR", true], ["last", "Heard"]];

function sortVal(s, k) {
  switch (k) {
    case "last": return s.vLast;
    case "bands": return s.vBands.join(" ");
    case "km": case "bearing": return s.hasLoc ? s[k] : -1;
  }
  return s[k] ?? "";
}

function draw() {
  const v = visible();
  v.sort((a, b) => { const x = sortVal(a, sortKey), y = sortVal(b, sortKey); return (x < y ? -1 : x > y ? 1 : 0) * sortDir || (a.call < b.call ? -1 : 1); });
  // stats
  $("nSt").textContent = v.length;
  $("nCo").textContent = new Set(v.filter((s) => s.country).map((s) => s.country)).size;
  $("nGr").textContent = new Set(v.filter((s) => s.grid).map((s) => s.grid.slice(0, 4))).size;
  $("nNew").textContent = v.filter((s) => s.isNew).length;
  const far = v.reduce((m, s) => (s.km > (m?.km || 0) ? s : m), null);
  $("far").textContent = far ? `${far.call} ${fmtKm(far.km)}` : "–";
  // dots, furthest drawn first so near ones sit on top
  const s = view.w / 360;
  gDots.replaceChildren(...v.filter((x) => x.hasLoc).sort((a, b) => b.km - a.km).map((x) => {
    const c = el("circle", { cx: px(x.lon), cy: py(x.lat), r: 2.6 * s * 1.2, fill: bandColour(x.vBands[x.vBands.length - 1]), stroke: x.call === sel ? "#fff" : "#000", "stroke-width": 0.3 * s });
    if (x.call === sel) c.dataset.sel = 1;
    c.onmousemove = (e) => tip(e, x); c.onmouseleave = () => ($("tip").style.display = "none");
    c.onclick = () => select(x.call, true);
    return c;
  }));
  const selected = v.find((x) => x.call === sel);
  if (selected?.hasLoc) gDots.append(gDots.querySelector("[data-sel]"));
  drawPath(selected);
  // table
  $("head").replaceChildren(...COLS.map(([k, label, num]) => {
    const th = document.createElement("th");
    th.textContent = label + (k === sortKey ? (sortDir > 0 ? " ▲" : " ▼") : "");
    if (num) th.className = "num";
    th.onclick = () => { sortDir = k === sortKey ? -sortDir : (k === "call" || k === "country" || k === "grid" ? 1 : -1); sortKey = k; store.set("sort", k); store.set("dir", sortDir); draw(); };
    return th;
  }));
  const rows = v.slice(0, 2000).map((x) => {
    const tr = document.createElement("tr");
    if (x.call === sel) tr.className = "sel";
    tr.dataset.call = x.call;
    const td = (t, cls) => { const e = document.createElement("td"); e.textContent = t; if (cls) e.className = cls; return e; };
    const call = td("", "call");
    const a = Object.assign(document.createElement("a"), { href: "https://www.qrz.com/db/" + encodeURIComponent(homeCall(x.call)), target: "_blank", rel: "noopener", textContent: x.call, title: "Look up on QRZ.com" });
    // In HeardMap's own window a link would replace the map, so ask HeardMap to open QRZ in the user's browser.
    a.onclick = (e) => { e.preventDefault(); api("open", { call: homeCall(x.call) }).then((r) => { if (!r.ok) throw 0; }).catch(() => window.open(a.href, "_blank", "noopener")); };
    call.append(a);
    if (x.isNew) call.append(Object.assign(document.createElement("span"), { className: "new", textContent: "NEW" }));
    const bands = td("");
    for (const b of x.vBands) bands.append(Object.assign(document.createElement("span"), { textContent: b + " ", style: `color:${bandColour(b)}` }));
    const country = td("");
    if (x.cc) country.append(Object.assign(document.createElement("span"), { className: "flag", textContent: flag(x.cc), title: x.country }));
    country.append(x.country || "");
    tr.append(call, country, td(x.grid || ""), td(fmtKm(x.km), "num"), td(x.hasLoc && info.home ? Math.round(x.bearing) + "°" : "", "num"), bands,
      td((x.bestSnr > 0 ? "+" : "") + x.bestSnr, "num"), td(fmtWhen(x.vLast)));
    tr.onclick = (e) => { if (e.target.tagName !== "A") select(x.call, false); };
    return tr;
  });
  $("rows").replaceChildren(...rows);
  const empty = $("empty");
  empty.hidden = v.length > 0;
  empty.textContent = all.length ? "No stations match these filters." : (info.found?.length ? "WSJT-X hasn't decoded anything yet." : `No WSJT-X logs found in ${info.dir || "the usual folder"}. Start WSJT-X and let it decode for a while.`);
}

function tip(e, s) {
  const t = $("tip"), r = svg.parentElement.getBoundingClientRect();
  t.innerHTML = "";
  t.append(Object.assign(document.createElement("b"), { textContent: s.call }), ` ${s.grid}  ${s.country || ""}`, document.createElement("br"),
    `${fmtKm(s.km)} · ${s.vBands.join(" ")} · ${s.vModes.join(" ")} · best ${s.bestSnr} dB`, document.createElement("br"), `heard ${fmtWhen(s.vLast)}`);
  t.style.display = "block";
  t.style.left = Math.min(e.clientX - r.left + 12, r.width - t.offsetWidth - 8) + "px";
  t.style.top = (e.clientY - r.top + 12) + "px";
}

function select(call, fromMap) {
  sel = sel === call && !fromMap ? "" : call;
  draw();
  if (!fromMap || !sel) return;
  const tr = document.querySelector(`tr[data-call="${CSS.escape(sel)}"]`);
  if (!tr) return;
  tr.scrollIntoView({ block: "center", behavior: "smooth" });
  tr.classList.remove("flash"); void tr.offsetWidth; tr.classList.add("flash");
}

function chips(id, items, set, colour) {
  $(id).replaceChildren(...items.map((b) => {
    const c = document.createElement("button");
    c.className = "chip" + (set.has(b) ? " on" : "");
    if (colour) c.append(Object.assign(document.createElement("i"), { style: `background:${colour(b)}` }));
    c.append(b);
    c.onclick = () => { set.has(b) ? set.delete(b) : set.add(b); chips(id, items, set, colour); draw(); };
    return c;
  }));
}

let filterKey = "";
function drawFilters() {
  $("when").replaceChildren(...WHEN.map(([k, label]) => {
    const c = Object.assign(document.createElement("button"), { className: "chip" + (filt.when === k ? " on" : ""), textContent: label });
    c.onclick = () => { filt.when = k; store.set("when", k); drawFilters(); draw(); };
    return c;
  }));
  const bands = new Set(), modes = new Set();
  for (const s of all) { (s.bands || []).forEach((b) => bands.add(b)); (s.modes || []).forEach((m) => modes.add(m)); }
  const key = filt.when + [...bands].sort() + [...modes].sort();
  if (key === filterKey) return; // unchanged: keep the buttons, so a click isn't lost mid-refresh
  filterKey = key;
  chips("bands", [...bands].sort((a, b) => BAND_ORDER.indexOf(a) - BAND_ORDER.indexOf(b)), filt.bands, bandColour);
  chips("modes", [...modes].sort(), filt.modes);
}

// ---------------------------------------------------------------- pan and zoom
// map point under a screen point
function mapPoint(clientX, clientY) {
  const r = svg.getBoundingClientRect();
  return [view.x + (clientX - r.left) / r.width * view.w, view.y + (clientY - r.top) / r.height * view.h];
}
// zoom by f, keeping map point (cx, cy) where it is on screen
function zoom(f, cx = view.x + view.w / 2, cy = view.y + view.h / 2) {
  const w = Math.min(maxW(), Math.max(MINW, view.w * f)), k = w / view.w;
  view = { x: cx - (cx - view.x) * k, y: cy - (cy - view.y) * k, w };
  setView();
}
svg.addEventListener("wheel", (e) => {
  e.preventDefault();
  const r = svg.getBoundingClientRect(), unit = e.deltaMode === 1 ? 16 : 1;
  if (e.ctrlKey || e.deltaMode === 1 && !e.deltaX) {
    // trackpad pinch (or a mouse wheel): zoom smoothly around the pointer
    const [cx, cy] = mapPoint(e.clientX, e.clientY);
    zoom(Math.exp(e.deltaY * unit * (e.ctrlKey ? 0.01 : 0.002)), cx, cy);
  } else {
    // two-finger scroll: move the map
    view.x += e.deltaX * unit / r.width * view.w;
    view.y += e.deltaY * unit / r.height * view.h;
    setView();
  }
}, { passive: false });
// Drag to move. The map only takes over the pointer once it has moved a few
// pixels, so a plain click still reaches the dot under it.
let drag = null, dragged = false;
svg.addEventListener("pointerdown", (e) => { drag = { x: e.clientX, y: e.clientY, v: { ...view }, id: e.pointerId }; dragged = false; });
svg.addEventListener("pointermove", (e) => {
  if (!drag) return;
  if (!dragged) {
    if (Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 4) return;
    dragged = true;
    svg.setPointerCapture(drag.id);
    svg.style.cursor = "grabbing";
  }
  const r = svg.getBoundingClientRect();
  view.x = drag.v.x - (e.clientX - drag.x) / r.width * view.w; view.y = drag.v.y - (e.clientY - drag.y) / r.height * view.h;
  setView();
});
const endDrag = () => { drag = null; svg.style.cursor = ""; };
svg.addEventListener("pointerup", endDrag);
svg.addEventListener("pointercancel", endDrag);
// a click that ended a drag is not a click on a dot
svg.addEventListener("click", (e) => { if (dragged) { e.stopPropagation(); dragged = false; } }, true);
$("zin").onclick = () => zoom(1 / 1.5); $("zout").onclick = () => zoom(1.5); $("zhome").onclick = () => { view = { x: 0, y: 0, w: W }; setView(); view.x = (W - view.w) / 2; view.y = (H - view.h) / 2; setView(); };
addEventListener("resize", setView);

// ---------------------------------------------------------------- start
async function refresh() {
  try {
    all = await api("stations");
    $("src").textContent = `Reading ${info.found?.join(", ") || "nothing yet"} in ${info.dir} · updated ${new Date().toLocaleTimeString([], { hour: "numeric", minute: "2-digit", second: "2-digit" })}`;
    drawFilters(); draw();
  } catch { $("src").textContent = "HeardMap has stopped. Close this window and open it again."; }
}

async function init() {
  drawGrid(); setView();
  const saved = store.get("home", "");
  info = await api("info", saved ? { home: saved } : undefined);
  $("home").value = info.home || "";
  $("home").placeholder = "e.g. FN31";
  $("home").onchange = async () => { info = await api("info", { home: $("home").value }); store.set("home", info.home); $("home").value = info.home; drawHome(); refresh(); };
  $("ver").textContent = "HeardMap " + info.version;
  $("aboutVer").textContent = info.version;
  $("aboutLicense").textContent = info.license || "";
  $("aboutBtn").onclick = () => $("about").showModal();
  $("aboutClose").onclick = () => $("about").close();
  $("q").oninput = () => { filt.q = $("q").value; draw(); };
  const units = () => { $("units").textContent = miles ? "Miles" : "km"; $("units").title = "Show distances in " + (miles ? "km" : "miles"); };
  units();
  $("units").onclick = () => { miles = !miles; store.set("units", miles ? "mi" : "km"); units(); draw(); };
  await drawLand(); drawHome(); $("zhome").onclick();
  await refresh();
  setInterval(refresh, 5000);
}
init();
