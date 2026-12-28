"use strict";

const root = document.querySelector("#app");
const sheet = document.querySelector("#sheet");
const message = document.querySelector("#message");
const phone = location.pathname === "/phone";
const storage = () => phone ? localStorage : sessionStorage;
const sessionKey = phone ? "rienda-phone-v1" : "rienda-owner-v1";
const paths = {
  examples: "M5 4h14a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-8l-6 4v-4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Zm2 5h10M7 13h6",
  photo: "M4 5h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2Zm-2 11 5-5 5 5 4-4 6 6M16 9h.01",
  home: "M3 10 12 3l9 7v9a2 2 0 0 1-2 2h-4v-7H9v7H5a2 2 0 0 1-2-2Z",
  agents:
    "M10 6V4a2 2 0 0 1 4 0v2M5 7h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2Zm4 5v3m6-3v3M1 12v3m22-3v3",
  network:
    "M4 7a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm16 8a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM5 23a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM7 5.5l10 5M8 18.5l9-5M4 7v10",
  activity: "M2 12h5l3-9 4 18 3-9h5",
  settings:
    "M4 7h3m4 0h9M4 17h9m4 0h3M7 7a2 2 0 1 0 4 0 2 2 0 0 0-4 0Zm6 10a2 2 0 1 0 4 0 2 2 0 0 0-4 0Z",
  help:
    "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM9.1 9a3 3 0 1 1 4.7 2.48c-1.42.91-1.8 1.18-1.8 2.52m0 3h.01",
  desktop: "M4 4h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Zm8 14v3m-4 0h8",
  phone: "M8 2h8a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2Zm3 17h2",
  lock:
    "M7 10V7a5 5 0 0 1 10 0v3M6 10h12a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2Zm6 4v3",
  eye: "M2 12s4-7 10-7 10 7 10 7-4 7-10 7-10-7-10-7Zm13 0a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z",
  time: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM12 6v6l4 2",
  arrow: "M4 12h16m-7-7 7 7-7 7",
  right: "m9 6 6 6-6 6",
  plus: "M5 12h14M12 5v14",
  x: "M5 5l14 14m0-14L5 19",
  play: "M7 5q0-2 2-1l11 7q1.5 1 0 2L9 20q-2 1-2-1Z",
  pause: "M7 5v14m10-14v14",
  stop: "M6 5h12a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1Z",
  check: "m4 12 5 5L20 6",
  copy:
    "M8 10a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H10a2 2 0 0 1-2-2ZM15 5V4a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h1",
  trash: "M3 6h18M9 6V3h6v3m-10 0 1 14h12l1-14m-9 4v6m4-6v6",
  exit: "M10 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h5m5-4 5-5-5-5m-6 5h11",
  refresh: "M20 5v5h-5M4 19v-5h5m-5 0a8 8 0 0 0 14 3M20 10a8 8 0 0 0-14-3",
  shield: "M12 2c-2 2-5 3-9 4 0 9 2 13 9 16 7-3 9-7 9-16-4-1-7-2-9-4Zm-4 10 3 3 5-6",
  cursor: "M4 3l16 8-7 2-3 7Zm10 11 6 6",
  bulb: "M9 18h6M10 22h4M8 15a7 7 0 1 1 8 0l-1 3H9Z",
  wifi: "M2 8a16 16 0 0 1 20 0M5 12a11 11 0 0 1 14 0M8 16a6.3 6.3 0 0 1 8 0m-4 4h.01",
  bell: "M6 9a6 6 0 0 1 12 0c0 3 .3 5 2 7H4c1.7-2 2-4 2-7Zm4 10a2 2 0 0 0 4 0",
};
const icon = (id, size = 18) =>
  `<svg class="icon i-${id}" viewBox="0 0 24 24" width="${size}" height="${size}" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${
    paths[id]
  }"/></svg>`;
const esc = (value) =>
  String(value ?? "").replace(
    /[&<>"']/g,
    (ch) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[ch]),
  );
const attr = esc;
const brand =
  `<div class="brand"><img src="/icon.svg" width="35" height="35" alt=""><span>Rienda</span></div>`;
const cord =
  `<div class="art" aria-hidden="true"><div class="drawing"><img src="/cord.webp" width="1010" height="832" alt=""></div></div>`;
let state, ownerKey = "", view = "home", lang = 0, lastMark = "", dialogKind = "";
let lastRequest = "",
  dialogTicket = "",
  selected = "",
  selectedMode = "",
  offered = [],
  setup,
  invitation,
  confirmation;
let offset = 0, refreshID = 0, running = false, responseTimer, countdownTimer, ended = false, lost = false;
let prevFocus = null, pending = null, keyboard = false;
// WebKit draws the focus ring on scripted focus, even for people using a mouse.
const focusOn = (el) => el?.focus({ preventScroll: true, focusVisible: keyboard });
const focusAction = (action) => {
  if (action) focusOn(root.querySelector('[data-action="' + CSS.escape(action) + '"]'));
};
const now = () => Date.now() + offset;
const systemLanguage = () => navigator.language.toLowerCase().startsWith("es") ? 0 : 1;
lang = systemLanguage();
const text = (key, ...values) =>
  (words[key]?.[lang] || key).replace(/\{(\d+)\}/g, (_, i) => String(values[i] ?? ""));
const t = (...args) => esc(text(...args));
const clocks = ["es-ES", "en-US"].map((locale) =>
  new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit" })
);
const time = (date) => clocks[lang].format(date);
const pref = () => state.preferences;
const btn = (action, label, art = "", style = "plain", extra = "") =>
  `<button type="button" class="button ${style}" data-action="${action}" ${extra}>${
    art ? icon(art, 16) : ""
  }${t(label)}</button>`;
const iconBtn = (action, label, art) =>
  `<button type="button" class="icon-button" aria-label="${t(label)}" title="${
    t(label)
  }" data-action="${action}">${icon(art)}</button>`;
const field = (label, body) => `<label class="field"><span>${t(label)}</span>${body}</label>`;
// The simulation must never look like a real agent sharing a real window.
const liveLabel = (s) => s.mode === "visual" ? "imageAccess" : s.practice ? "practiceLabel" : s.pad ? "closeTest" : "active";
const phoneDuration = () => state.phoneExpires ? t("allowedUntil", time(state.phoneExpires)) : t("untilUnpaired");
const taskText = (s) => s.practice ? t(s.requested === "read" ? "practiceRead" : "practiceTask") : esc(s.task);
const status = (label, cls = "") => `<span class="badge ${cls}"><i></i>${t(label)}</span>`;
const row = (art, label, note, action, cls = "") =>
  `<div class="row ${cls}"><div class="row-label"><span class="row-symbol">${
    icon(art, 20)
  }</span><div><strong class="row-title">${label}</strong>${
    note ? `<p>${note}</p>` : ""
  }</div></div><div class="row-control">${action}</div></div>`;
const group = (name, body) =>
  `<section class="section"><h2 class="section-title">${
    t(name)
  }</h2><div class="group">${body}</div></section>`;
const frame = (heading, body, actions = "", close = true) =>
  `<div class="sheet-inner"><div class="sheet-title"><h2 id="modal-title">${heading}</h2>${
    close ? iconBtn("close", "close", "x") : ""
  }</div>${body}<div class="dialog-error" role="alert"></div>${
    actions ? `<div class="sheet-actions">${actions}</div>` : ""
  }</div>`;
const clipLine = (value, name) =>
  `<div class="clip"><code>${esc(value)}</code>${iconBtn("copy-" + name, "copy", "copy")}</div>`;

function shell() {
  const p = pref(), s = state.session;
  if (phone) {
    const idle = state.locked
      ? ["locked", "lockTitle", "lockText"]
      : state.paused
      ? ["paused", "pauseTitle", "pauseText"]
      : ["linked", "waitingPhone", "waitPhoneDesc"];
    return `<main class="companion"><header>${brand}<span>${icon("desktop", 16)}${
      esc(p.device)
    }</span></header>
      ${
      s
        ? sessionHero(s) + recent(s)
        : `<section class="phone-home">${cord}${
          status(idle[0], state.paused ? "muted" : "")
        }
       <h1>${t(idle[1])}</h1><p>${t(idle[2], p.device)}</p></section>`
    }
    </main>`;
  }
  const tabs = ["home", "examples", "agents", "network", "activity", "settings"];
  const count = state.agents.length;
  const nav = tabs.map((id) =>
    `<button type="button" data-action="nav-${id}" ${view === id ? 'aria-current="page"' : ""}>
      ${icon(id, 19)}<span>${t(id)}</span>${id === "agents" && count ? `<small>${count}</small>` : ""}${
      id === "home" && s ? '<b class="ping"></b>' : ""
    }</button>`
  ).join("");
  const profile = `<div class="profile"><div class="device-icon">${
    icon("desktop", 18)
  }</div><div><strong>${esc(p.device)}</strong><small>${esc(state.platform)}</small></div></div>`;
  const banner = s && view !== "home"
    ? `<div class="banner">${icon(!s.mode ? "bell" : "shield", 18)}<strong>${
      t(!s.mode ? "pending" : liveLabel(s))
    }${s.practice && s.mode ? "" : " · " + esc(s.agent)}</strong>${
      s.mode ? btn("stop", "stop", "stop", "danger small") : btn("review", "review", "", "dark small")
    }</div>`
    : "";
  return `<div class="layout">
    <aside>${brand}<nav aria-label="${t("menu")}">${nav}</nav>
     <div class="side-bottom"><button class="nav-help" data-action="help">${icon("help", 18)}${
    t("help")
  }</button>${profile}</div>
    </aside>
    <main class="main"><div class="content">
     <header class="topbar"><h1>${t(view)}</h1><div class="tools">${
    state.remote ? `<span class="network-info">${icon("wifi", 15)}${t("privateNet")}</span>` : ""
  }
      ${iconBtn("help", "help", "help")}${
    btn("pause", state.paused ? "resume" : "pause", state.paused ? "play" : "pause", "outline small")
  }</div></header>
     ${banner}${({ home, examples, agents, network, activity, settings })[view]()}
    </div></main>
   </div>`;
}

function home() {
  if (state.session) return sessionHero(state.session) + (state.session.mode ? recent(state.session) : permissions());
  const linked = state.agents.length > 0, paused = state.paused;
  const title = paused ? "pauseTitle" : linked ? "readyTitle" : "idleTitle";
  const subtitle = paused ? "pauseText" : linked ? "readyIntro" : "idleIntro";
  const actions = paused ? btn("pause", "resume", "play", "dark") : btn(
    linked ? "nav-examples" : "add",
    linked ? "examples" : "introPair",
    linked ? "examples" : "plus",
    "dark",
  ) + btn("practice", "practice", "play", "quiet");
  return `<section class="hero ${paused ? "muted-art" : ""}"><div class="hero-content">${
    status(paused ? "paused" : "closed", paused ? "muted" : "")
  }
    <h2>${t(title)}</h2><p>${t(subtitle)}</p>
    <div class="hero-actions">${actions}</div></div>${cord}</section>${permissions()}`;
}

const eventIcons = {
  screenshot: "photo",
  images_enabled: "photo",
  read: "eye",
  press: "cursor",
  fill: "cursor",
  granted: "check",
  stopped: "stop",
  requested: "bell",
  agent_added: "agents",
  denied: "x",
  unanswered: "time",
  paused: "pause",
  locked: "lock",
  phone_paired: "phone",
};
function eventRow(e, details) {
  const app = e.app === "Rienda practice" ? text("closeTest") : e.app;
  return row(
    eventIcons[e.kind] || "activity",
    esc(eventNames[e.kind]?.[lang] || e.kind),
    details ? esc([e.agent, app].filter(Boolean).join(" · ")) : "",
    `<time>${time(e.at)}</time>`,
  );
}
function recent(s) {
  if (!s.mode) return "";
  const rows = (s.recent || []).map((e) => eventRow(e, false)).join("");
  const duration = s.untilStopped ? t("noTimeout") : t("ends", time(s.expires));
  return `<p class="footnote">${icon("time", 15)}<span>${duration}</span></p>${
    group("recent", rows)
  }`;
}
function sessionHero(s) {
  const task = taskText(s);
  const title = !s.mode
    ? esc(s.practice ? text("practiceLabel") : s.agent)
    : s.mode === "visual"
    ? t(s.still ? "singlePhoto" : "livePhoto")
    : s.pad
    ? t(s.pad.on ? "lightOn" : "lightOff")
    : esc(s.app);
  const practiceNote = !phone && s.pad?.text
    ? `<br><strong>${t("practiceNote")}</strong> · <bdi>${esc(shortNote(s.pad.text))}</bdi>`
    : "";
  const note = !s.mode
    ? task
    : s.practice
    ? t(s.mode === "read" ? "practiceOnly" : "practiceDone")
    : `<strong>${esc(s.agent)}</strong> · ${t(s.mode)}<br>${task}${practiceNote}${s.capture ? "<br>" + t("shotCount", s.shots) : ""}`;
  const actions = !s.mode
    ? btn("review", "review", "eye", "dark") + btn("decline", "decline", "", "outline")
    : btn("stop", s.practice ? "endPractice" : "stop", "stop", "danger") +
      (s.practice && s.mode === "control" ? btn("try", "switchLight", "bulb", "quiet") : "");
  const art = s.mode === "visual" ? `<div class="viewfinder">${icon("photo",58)}<b>${s.shots}</b></div>` : s.pad ? `<div class="lamp ${s.pad.on ? "lit" : ""}">${icon("bulb", 57)}</div>` : cord;
  return `<section class="hero session"><div class="hero-content">${
    status(!s.mode ? "pending" : liveLabel(s), !s.mode ? "waiting" : "live")
  }
    <h2${
    phone ? ' role="heading" aria-level="1"' : ""
  }>${title}</h2><p>${note}</p><div class="hero-actions">${actions}</div></div>${art}
    <span class="timer" title="${t(s.untilStopped ? "untilStopped" : "remaining")}">${
    icon("time", 14)
  }<span data-countdown></span></span></section>`;
}

function shortNote(value) {
  const chars = Array.from(value);
  return chars.length <= 60 ? value : chars.slice(0, 60).join("") + "…";
}

function permissions() {
  const p = pref();
  const minutes = `<div class="segments" role="group" aria-label="${t("limit")}">${
    [2, 5, 10, 15].map((n) =>
      `<button type="button" data-action="limit-${n}" aria-pressed="${
        !p.untilStopped && p.minutes === n
      }">${n} min</button>`
    ).join("")
  }<button type="button" class="unlimited" data-action="limit-open" aria-pressed="${!!p.untilStopped}"
    aria-label="${t("untilStopped")}" title="${t("untilStopped")}">∞</button></div>`;
  const read = `<button type="button" data-action="toggleRead" aria-label="${
    t("readOnly")
  }" class="switch" role="switch" aria-checked="${p.readOnly}"><i></i></button>`;
  const mobile = `<button type="button" data-action="nav-network" class="navigate">${
    state.paired ? t("linked") : t("configure")
  }${icon("right", 15)}</button>`;
  return group(
    "protections",
    row("time", t("limit"), p.untilStopped ? t("openLimit", p.minutes) : t("limitNote"), minutes, "duration") +
      row("eye", t("readOnly"), t("readNote"), read) +
      row(
        "phone",
        t("phone"),
        state.paired ? phoneDuration() : t("phoneHint"),
        mobile,
      ),
  );
}

const recipes = [
  ["plus", "taskTitle", "taskPrompt", "control"],
  ["cursor", "draftTitle", "draftPrompt", "control"],
  ["bulb", "lightTitle", "lightPrompt", "control"],
  ["activity", "sumTitle", "sumPrompt", "read"],
  ["desktop", "guideTitle", "guidePrompt", "read"],
  ["photo", "compareTitle", "comparePrompt", "visual"],
];
function examples() {
  const links = recipes.map(([art, title, prompt, mode], index) =>
    `<article class="recipe"><div class="recipe-art">${icon(art,20)}</div>
       <div><h2>${t(title)}</h2><p>${t(prompt)}</p><small>${t(mode)}</small></div>
       ${iconBtn("recipe-" + index, "copyPrompt", "copy")}</article>`
  ).join("");
  return `<div class="page-description"><p>${t("ideasIntro")}</p></div>
    <div class="recipes">${links}</div>
    <p class="footnote">${icon("shield",15)}<span>${t("promptEnd")}</span></p>`;
}

function agents() {
  const list = state.agents;
  const agentRows = list.map((a) =>
    row(
      "agents",
      esc(a.name),
      t(a.remote ? "privateNet" : "localOnly") + " · " + t(a.seen ? "seen" : "notSeen"),
      btn("revoke", "revoke", "", "outline small", `data-id="${attr(a.id)}"`),
    )
  ).join("");
  return `<div class="page-description"><p>${t("agentsIntro")}</p>${
    list.length ? btn("add", "add", "plus", "dark") : ""
  }</div>` +
    (list.length
      ? `<div class="group">${agentRows}</div>`
      : empty("agents", "noAgentsTitle", "noAgents", btn("add", "introPair", "plus", "dark"))) +
    group(
      "address",
      row("desktop", t("thisDevice"), esc(state.mcp), iconBtn("copy-url", "copyUrl", "copy")) +
        (state.remote
          ? row(
            "network",
            t("privateNet"),
            esc(state.remote + "/mcp"),
            iconBtn("copy-remote", "copyUrl", "copy"),
          )
          : ""),
    );
}
function empty(art, title, body, action = "") {
  return `<section class="empty"><span class="empty-icon">${icon(art, 30)}</span><h2>${
    t(title)
  }</h2><p>${t(body)}</p>${action}</section>`;
}
function network() {
  const isOn = !!state.remote;
  const action = isOn
    ? btn("disconnect", "remoteOn", "", "outline")
    : btn("enable", "remoteOff", "network", "dark");
  const connected = state.paired;
  const details = !isOn
    ? t("noNetwork")
    : connected
    ? phoneDuration()
    : t("pairOptions");
  const qr = connected
    ? btn("unpair", "unpair", "", "outline small")
    : btn("invite", "link", "phone", "dark small", !isOn ? "disabled" : "");
  return `<section class="hero remote"><div class="hero-content">${
    status(isOn ? "privateNet" : "localOnly", isOn ? "" : "muted")
  }
    <h2>${t("remoteTitle")}</h2><p>${
    t("remoteIntro")
  }</p><div class="hero-actions">${action}</div></div>${cord}</section>
  ${
    group(
      "privateNet",
      row("phone", t("remoteMobile"), details, qr, "wrap") +
        (isOn
          ? row(
            "network",
            t("remoteAgent"),
            esc(state.remote + "/mcp"),
            iconBtn("copy-remote", "copyUrl", "copy"),
          )
          : ""),
    )
  }
   <p class="footnote">${icon("lock", 15)}<span>${t(isOn ? "remoteKey" : "remoteHelp")}</span></p>`;
}
function activity() {
  const events = state.events || [];
  return `<div class="page-description"><p>${t("logDesc")}</p>${
    events.length ? btn("clear", "clear", "trash", "outline small") : ""
  }</div>` +
    (!events.length
      ? empty(
        "activity",
        "empty",
        "emptySub",
        state.paused ? "" : btn("practice", "practiceFull", "play", "outline"),
      )
      : `<div class="group logs">${events.map((e) => eventRow(e, true)).join("")}</div>`);
}
function settings() {
  const p = pref();
  const swatches = `<div class="swatches" role="group" aria-label="${t("theme")}">${
    ["light", "dark", "auto"].map((id) =>
      `<button type="button" aria-pressed="${
        p.theme === id
      }" data-action="theme-${id}"><span class="swatch ${id}"><i></i><b></b><em></em></span>${
        t(id)
      }</button>`
    ).join("")
  }</div>`;
  const langs = `<select id="language" aria-label="${t("language")}">${
    [["auto", t("auto")], ["en", "English"], ["es", "Español"]].map(([id, l]) =>
      `<option value="${id}" ${p.language === id ? "selected" : ""}>${l}</option>`
    ).join("")
  }</select>`;
  return `${swatches}
  <div class="group">${row("settings", t("language"), "", langs)}
  ${row("desktop", t("deviceName"), esc(p.device), btn("rename", "edit", "", "outline small"))}
  ${
    state.platform === "macOS"
      ? row(
        "shield",
        t("accessibility"),
        t("axDesc"),
        btn("permission", "grantMac", "", "outline small"),
        "wrap",
      )
      : ""
  }</div>
  ${
    group(
      "device",
      row("exit", t("quit"), t("quitDesc"), btn("quit", "quit", "", "outline small alert"), "wrap"),
    )
  }
  <div class="version">Rienda ${esc(state.version)} · ${esc(state.platform)} · MIT</div>`;
}
function modal(kind, html, focusSelector) {
  const opening = !sheet.open;
  if (opening) prevFocus = document.activeElement;
  dialogKind = kind;
  // Opened while empty, or the browser would focus a button and draw its ring first.
  if (opening) sheet.showModal();
  sheet.innerHTML = html;
  sheet.scrollTop = 0;
  const target = focusSelector && sheet.querySelector(focusSelector);
  if (target) target.focus();
  else focusOn(sheet.querySelector(".sheet-title button, .sheet-actions button"));
  updateTimers();
}
function dismiss(force = false) {
  if (!force && setup && !setup.copied && dialogKind === "connection") {
    modal(
      "checkKey",
      frame(
        t("closeLink"),
        `<p>${t("confirmClose")}</p>`,
        btn("back-key", "back", "", "outline") + btn("leave-key", "close", "", "danger"),
        false,
      ),
    );
    return;
  }
  if (!force && dialogKind === "checkKey") {
    showConnection();
    return;
  }
  if (dialogKind === "pair" && invitation) void api("cancel_invite").catch(() => {});
  invitation = null;
  setup = null;
  confirmation = null;
  clearPreview();
  dialogTicket = "";
  dialogKind = "";
  offered = [];
  selected = "";
  selectedMode = "";
  sheet.close();
  sheet.replaceChildren();
  if (prevFocus?.isConnected) focusOn(prevFocus);
  else focusAction(prevFocus?.dataset?.action);
  prevFocus = null;
}
function confirmAction(title, note, cta, run) {
  confirmation = run;
  modal(
    "confirm",
    frame(
      title,
      `<p>${note}</p>`,
      btn("close", "cancel", "", "outline") + btn("confirm", cta, "", "danger"),
    ),
  );
}
function showHelp() {
  const steps = [["helpOne", "helpOneBody"], ["helpTwo", "helpTwoBody"], ["helpThree", "helpThreeBody"]];
  modal(
    "help",
    frame(
      t("help"),
      `<p>${t("helpLong")}</p><ol class="steps">${
        steps.map(([title, desc]) => `<li><strong>${t(title)}</strong><p>${t(desc)}</p></li>`).join("")
      }</ol>`,
      btn("close", "close", "", "outline") +
        (!state.paused && !state.session ? btn("practice", "practiceFull", "play", "dark") : ""),
    ),
  );
}
function agentSuggestion(client) {
  if (client === "other") return "";
  let name = client, suffix = 2;
  const exists = (v) => state.agents.some((a) => a.name.toLowerCase() === v.toLowerCase());
  while (exists(name)) name = client + " " + suffix++;
  return name;
}
const clients = ["T3 Code", "Codex", "Claude Code", "other"];
function showAdd() {
  if (state.session?.capture === "screen") return toast(text("stopBeforeSecrets"), true);
  const clientSelect = `<select id="client">${
    clients.map((v) => `<option value="${attr(v)}">${v === "other" ? t("other") : esc(v)}</option>`)
      .join("")
  }</select>`;
  const addresses = state.remote
    ? field(
      "address",
      `<select id="target"><option value="local">${t("thisDevice")}</option><option value="remote">${
        t("networkAccess")
      }</option></select>`,
    )
    : "";
  const form = `<form id="newAgent"><p>${t("createDesc")}</p>${field("client", clientSelect)}
  ${
    field(
      "name",
      `<input maxlength="36" id="agentName" value="${
        attr(agentSuggestion("T3 Code"))
      }" autocomplete="off" placeholder="${t("agentPlace")}" required>`,
    )
  }
  ${addresses}</form>`;
  modal(
    "add",
    frame(
      t("introPair"),
      form,
      btn("close", "cancel", "", "outline") +
        `<button class="button dark" type="submit" form="newAgent">${t("newKey")}${
          icon("arrow", 16)
        }</button>`,
    ),
    "#agentName",
  );
  sheet.querySelector("#agentName").select();
}
function showConnection() {
  const c = setup.client;
  const specialized = c === "Codex" || c === "Claude Code";
  const mode = c === "T3 Code" ? "t3" : c === "Codex" ? "codex" : c === "Claude Code" ? "claude" : "mcp";
  let config = setup.url;
  if (c === "Codex") {
    config = `[mcp_servers.rienda]\nurl = "${setup.url}"\nbearer_token_env_var = "RIENDA_TOKEN"`;
  }
  if (c === "Claude Code") {
    config = JSON.stringify(
      {
        mcpServers: {
          rienda: {
            type: "http",
            url: setup.url,
            headers: { Authorization: "Bearer $" + "{RIENDA_TOKEN}" },
          },
        },
      },
      null,
      2,
    );
  }
  setup.config = config;
  const actions = btn("finish", "done", "check", "dark");
  modal(
    "connection",
    frame(
      t("newKeyTitle", c === "other" ? text("client") : c),
      `<ol class="steps setup"><li><p>${t(mode + "First")}</p>${clipLine(config, "config")}</li>
   <li><p>${t(mode + "Second")}</p>${
        btn("copy-key", specialized ? "copyKey" : "copyHeader", "copy", "outline")
      }</li></ol>
   <div class="notice">${icon("lock", 17)}<p>${
        t("secretHint")
      }</p></div><div class="connect-status" id="connectState"></div>`,
      actions,
    ),
  );
  refreshConnection();
}
function refreshConnection() {
  if (!setup || dialogKind !== "connection") return;
  const seen = !!state.agents.find((agent) => agent.id === setup.id)?.seen;
  const node = document.getElementById("connectState");
  if (node.dataset.connected === String(seen)) return;
  node.dataset.connected = String(seen);
  node.innerHTML = seen ? status("connected") : status("waitAgent", "muted");
}
function choosePairDuration() {
  modal("duration", frame(
    t("pairing"),
    `<p>${t("pairPrivacy")}</p>
      <label class="image-choice"><input type="checkbox" id="untilUnpaired">
      <span><strong>${t("untilUnpaired")}</strong><small>${t("openPair")}</small></span></label>`,
    btn("close", "cancel", "", "outline") + btn("create-invite", "createQR", "phone", "dark"),
  ));
}
function showInvite() {
  modal(
    "pair",
    frame(
      t("pairing"),
      `<p>${t("pairIntro")}</p>${
        invitation.qr
          ? `<img class="qr" src="${attr(invitation.qr)}" width="260" height="260" alt="QR">`
          : ""
      }
   <div class="notice">${icon("shield", 17)}<p>${t(invitation.untilUnpaired ? "openPair" : "pairPrivacy")}</p></div>`,
      btn("copy-link", "copy", "copy", "outline") + btn("close", "close", "", "dark"),
    ),
  );
}
function selectControls() {
  const s = state.session;
  const options = offered.map((w, i) => {
    const demo = w.id === "rienda:practice";
    return `<button type="button" class="window-option" role="radio" aria-checked="${
      selected === w.id
    }" data-action="pick" data-index="${i}">
    ${icon(demo ? "bulb" : "desktop", 19)}<span><strong>${
      demo ? t("closeTest") : esc(w.app)
    }</strong><small>${demo ? t("practiceSafe") : esc(w.title)}</small></span><i>${
      selected === w.id ? icon("check", 13) : ""
    }</i>
   </button>`;
  }).join("");
  const control = s.requested === "control" && !pref().readOnly;
  const modes = control
    ? `<div class="segments permission-modes" role="group" aria-label="${t("accessLabel")}">
    ${
      ["read", "control"].map((id) =>
        `<button type="button" data-action="mode-${id}" aria-pressed="${id === selectedMode}">${
          t(id)
        }</button>`
      ).join("")
    }</div>`
    : `<strong>${t("read")}</strong>`;
  return `<div class="option-title"><h3>${t("pick")}</h3>${iconBtn("reload", "refresh", "refresh")}</div>
   ${offered.length === 1 && !selected ? `<p class="hint">${t("noWindows")}</p>` : ""}
   <div class="window-list" role="radiogroup" aria-label="${t("pick")}">${options}</div>
   <div class="mode-detail">${modes}<p>${
    t(selectedMode === "control" ? "controlDesc" : "readDesc")
  }</p></div>`;
}
function requestCard(s) {
  const duration = pref().untilStopped && s.requested !== "visual"
    ? t("untilStopped")
    : `${pref().minutes} min`;
  return `<div class="request"><div class="request-by"><div class="small-icon">${
    icon("agents", 20)
  }</div><div>
   <strong>${s.practice ? t("practiceLabel") : esc(s.agent)}</strong><small>${
    t(s.requested)
  } · ${duration}</small></div>
   <time data-countdown></time></div><p>${taskText(s)}</p></div>`;
}
// Stays open until dismissed, so nobody misses that an agent was left waiting.
function showMissed(s) {
  clearPreview();
  modal(
    "missed",
    frame(t("missed"), requestCard(s) + `<p>${t("missedBody")}</p>`, btn("close", "close", "", "dark")),
  );
}
function showReview(restart = true, problem = "") {
  const s = state.session;
  if (!s || s.mode) return;
  if (restart) {
    selected = "";
    offered = [];
    dialogTicket = s.ticket;
    selectedMode = pref().readOnly ? "read" : s.requested;
  }
  if (s.requested === "visual") return visualReview(s);
  let content = requestCard(s);
  if (s.practice) content += `<p class="notice">${icon("shield")}${t("practiceSafe")}</p>`;
  else if (problem) {
    content += `<div class="notice error">${icon("help", 18)}<p>${esc(errorText(problem))}</p></div>`;
    if (problem === "permission" && !phone) content += btn("permission", "grantMac", "", "outline");
  } else if (offered.length) content += selectControls();
  else content += `<p>${t(s.requested === "control" ? "controlDesc" : "readDesc")}</p>`;
  if (!s.practice && !offered.length) {
    content += `<div class="practice-option">${
      btn("practice-window", "practiceTarget", "bulb", "outline small")
    }</div>`;
  }
  if (s.wantsImages) {
    const canShare = !phone && selected && (selected === "rienda:practice" || state.platform !== "Linux");
    content += canShare
      ? `<label class="image-choice"><input type="checkbox" id="allowImages"><span><strong>${t("windowImages")}</strong><small>${t("pixelsNotice")}</small></span></label>`
      : `<p class="hint">${t(!selected && !phone ? "asksImages" : "imagesSeparate")}</p>`;
  }
  const approval = s.practice
    ? btn("allow-practice", "allowDemo", "check", "dark")
    : offered.length
    ? btn("allow", "allow", "check", "dark", selected ? "" : "disabled")
    : btn("reload", problem ? "refresh" : "choose", problem ? "refresh" : "desktop", "dark");
  modal("review", frame(t("pending"), content, btn("decline", "decline", "", "outline") + approval));
}
function errorText(code) {
  return code === "permission" ? text("permission") : (errors[code] || errors.failed)[lang];
}
function toast(value, error = false) {
  clearTimeout(responseTimer);
  if (sheet.open) {
    const node = sheet.querySelector(".dialog-error");
    node.textContent = value;
    node.classList.toggle("success", !error);
    responseTimer = setTimeout(() => {
      node.textContent = "";
      node.classList.remove("success");
    }, 2500);
    return;
  }
  message.textContent = value;
  message.classList.toggle("error", error);
  message.classList.add("shown");
  responseTimer = setTimeout(() => message.classList.remove("shown"), 3000);
}
function report(err) {
  if (err.code === "unauthorized") {
    unauthorized();
    return;
  }
  const body = errorText(err.code);
  if (sheet.open) {
    clearTimeout(responseTimer);
    const node = sheet.querySelector(".dialog-error");
    if (node) {
      node.classList.remove("success");
      node.textContent = body;
    }
  } else toast(body, true);
}
function clearAuth() {
  ended = true;
  clearTimeout(countdownTimer);
  clearTimeout(responseTimer);
  message.classList.remove("shown");
  stopMedia();
  // Another tab may already have paired this phone again.
  try {
    if (storage().getItem(sessionKey) === ownerKey) storage().removeItem(sessionKey);
  } catch {}
  ownerKey = "";
}
function unauthorized() {
  clearAuth();
  dismiss(true);
  root.innerHTML = `<main class="unavailable">${brand}<h1>${t("reconnect")}</h1><p>${
    t(phone ? "phoneAgain" : "openAgain")
  }</p></main>`;
}
async function api(action, data = {}, key = ownerKey) {
  const response = await fetch("/api/" + action, {
    method: "POST",
    headers: { "Content-Type": "application/json", "Authorization": "Bearer " + key },
    body: JSON.stringify(data),
    redirect: "error",
    cache: "no-store",
  });
  if (!response.ok) {
    const payload = await response.json().catch(() => ({}));
    throw Object.assign(new Error("request rejected"), { code: payload.error || "failed" });
  }
  return response.json();
}
function updateTimers() {
  clearTimeout(countdownTimer);
  const s = state?.session;
  if (!s || ended || document.hidden) return;
  const timers = document.querySelectorAll("[data-countdown]");
  if (!timers.length) return;
  let value = text("noLimit");
  if (!s.untilStopped) {
    const ms = Math.max(0, Math.min(s.expires, s.idle || Infinity) - now());
    const seconds = Math.ceil(ms / 1000);
    value = String(Math.floor(seconds / 60)).padStart(2, "0") + ":" + String(seconds % 60).padStart(2, "0");
    // Wake at the next visible second instead of ticking when no countdown is shown.
    if (ms > 0) countdownTimer = setTimeout(updateTimers, ms % 1000 || 1000);
  }
  for (const el of timers) if (el.textContent !== value) el.textContent = value;
}
function render(force = false) {
  const p = pref();
  lang = p.language === "auto" ? systemLanguage() : p.language === "es" ? 0 : 1;
  const s = state.session;
  void syncStream(s);
  // Frame requests and countdowns refresh separately. Other views only show a session banner.
  const mark = JSON.stringify({
    ...state,
    view, lang, now: undefined,
    session: s && (view === "home" || phone
      ? { ...s, frame: undefined, idle: undefined, title: undefined }
      : [s.ticket, s.mode, s.agent, liveLabel(s)]),
    events: view === "activity" ? state.events : undefined,
    agents: view === "agents" ? state.agents.map((a) => ({ ...a, seen: !!a.seen })) : state.agents?.length,
  });
  if (force || lastMark !== mark) {
    document.documentElement.lang = lang ? "en" : "es";
    document.documentElement.dataset.theme = p.theme;
    document.title = !s
      ? "Rienda"
      : s.practice
      ? text("practiceLabel")
      : text(s.mode ? liveLabel(s) : "pending") + " · Rienda";
    const focused = root.contains(document.activeElement)
      ? document.activeElement?.dataset?.action
      : null;
    const scrollTop = root.querySelector(".main")?.scrollTop;
    lastMark = mark;
    root.innerHTML = shell();
    focusAction(focused);
    if (scrollTop) root.querySelector(".main").scrollTop = scrollTop;
  }
  // Whatever is still pending once its time is up went unanswered. Report it even if another dialog hid it.
  if (s && !s.mode) pending = s;
  else if (s || (pending && state.now < pending.expires)) pending = null;
  if (!s && pending && !pending.practice && (!sheet.open || dialogKind === "review")) {
    showMissed(pending);
    pending = null;
  } else if (dialogKind === "review" && (!s || s.mode || s.ticket !== dialogTicket)) {
    dismiss(true);
    if (!s) toast(text("requestGone"));
  }
  if (dialogKind === "pair" && (state.paired || state.locked || !state.remote || now() >= invitation.expires)) {
    dismiss(true);
  }
  if ((!sheet.open || dialogKind === "missed") && s && !s.mode && lastRequest !== s.ticket) {
    lastRequest = s.ticket;
    showReview();
  }
  refreshConnection();
  updateTimers();
}

async function refresh(force = false) {
  if (ended || !ownerKey) return;
  const id = ++refreshID;
  try {
    const fresh = await api("status");
    if (id !== refreshID || ended) return;
    state = fresh;
    offset = state.now - Date.now();
    if (lost) {
      lost = false;
      message.classList.remove("shown");
    }
    render(force);
  } catch (e) {
    if (id !== refreshID || ended) return;
    if (e.code === "unauthorized") {
      unauthorized();
      return;
    }
    stopMedia(true);
    if (preview) dismiss(true);
    if (!lost) {
      lost = true;
      clearTimeout(responseTimer);
      message.textContent = text("disconnected");
      message.className = "error shown";
    }
  }
}
async function updatePrefs(patch, approved = false) {
  const next = { ...pref(), ...patch };
  if (
    !approved && state.session &&
    ((next.readOnly && (state.session.mode || state.session.requested) === "control") ||
      next.minutes < pref().minutes || (state.session.untilStopped && !next.untilStopped) ||
      (!state.session.mode && (next.minutes !== pref().minutes || next.untilStopped !== pref().untilStopped)))
  ) {
    confirmAction(t("protections"), t("changeStops"), "ok", () => updatePrefs(patch, true));
    return;
  }
  await api("preferences", { preferences: next });
}
async function clipboard(value) {
  try {
    await navigator.clipboard.writeText(value);
    toast(text("copied"));
    return true;
  } catch {
    const field = document.createElement("textarea");
    field.className = "copy-fallback";
    field.value = value;
    field.readOnly = true;
    const parent = sheet.open ? sheet.querySelector(".sheet-inner") : root;
    parent.append(field);
    field.select();
    try {
      if (document.execCommand("copy")) {
        field.remove();
        toast(text("copied"));
        return true;
      }
    } catch {}
    field.classList.add("show");
    field.focus();
    field.select();
    field.addEventListener("blur", () => field.remove(), { once: true });
    toast(text("manualCopy"));
    return true;
  }
}
async function loadWindows() {
  const ticket = dialogTicket;
  try {
    const result = await api("windows", { ticket });
    if (!ticket || dialogTicket !== ticket || state.session?.ticket !== ticket) return;
    offered = result.windows;
    selected = "";
    showReview(false);
  } catch (e) {
    if (e.code === "unauthorized") throw e;
    if (ticket && dialogTicket === ticket) {
      offered = [];
      selected = "";
      showReview(false, e.code || "failed");
    }
  }
}
async function approve(practice) {
  const ticket = dialogTicket;
  if (!ticket || state.session?.ticket !== ticket) return;
  if (practice) {
    const { windows } = await api("windows", { ticket });
    if (windows.length !== 1 || windows[0].id !== "rienda:practice" || ticket !== dialogTicket) return;
    selected = windows[0].id;
  }
  await api("decide", { ticket, window: selected, mode: selectedMode, screenshots: !!sheet.querySelector("#allowImages")?.checked });
  dismiss(true);
  view = "home";
  if (practice) await api("try");
}
function navigate(id) {
  view = id;
  render(true);
  document.querySelector(".main")?.scrollTo(0, 0);
}
async function act(button) {
  const action = button.dataset.action;
  if (action.startsWith("recipe-")) {
    const [, title, key] = recipes[Number(action.slice(7))];
    if (title) await clipboard(text(key) + " " + text("promptEnd"));
    return;
  }
  if (action.startsWith("nav-")) {
    navigate(action.slice(4));
    return;
  }
  if (action === "limit-open") {
    if (pref().untilStopped) return;
    return confirmAction(t("untilStopped"), t("openConfirm", pref().minutes), t("useOpen"),
      () => updatePrefs({ untilStopped: true }, true));
  }
  if (action.startsWith("limit-")) return updatePrefs({ minutes: Number(action.slice(6)), untilStopped: false });
  if (action.startsWith("theme-")) return updatePrefs({ theme: action.slice(6) });
  if (action.startsWith("mode-")) {
    // Keep the separate image opt-in in place only for this window and request.
    selectedMode = action.slice(5);
    for (const option of sheet.querySelectorAll(".permission-modes button")) {
      option.setAttribute("aria-pressed", String(option === button));
    }
    sheet.querySelector(".mode-detail p").textContent = text(selectedMode === "control" ? "controlDesc" : "readDesc");
    focusOn(button);
    return;
  }
  switch (action) {
    case "close":
    case "finish":
      dismiss();
      break;
    case "back-key":
      showConnection();
      break;
    case "leave-key":
      dismiss(true);
      break;
    case "help":
      showHelp();
      break;
    case "practice":
      dismiss(true);
      view = "home";
      await api("practice");
      break;
    case "pause":
      if (!state.paused && state.session) {
        confirmAction(
          t("pauseConfirm"),
          t("changeStops"),
          "pauseConfirm",
          () => api("pause", { enabled: true }),
        );
      } else await api("pause", { enabled: !state.paused });
      break;
    case "stop":
      await api("stop");
      dismiss(true);
      toast(text("stopped"));
      break;
    case "try":
      await api("try");
      break;
    case "add":
      showAdd();
      break;
    case "revoke": {
      const a = state.agents.find((v) => v.id === button.dataset.id);
      if (a) {
        confirmAction(
          t("revokeTitle", a.name),
          t("revokeText"),
          "revoke",
          () => api("revoke", { id: a.id }),
        );
      }
      break;
    }
    case "confirm": {
      const proceed = confirmation;
      if (proceed) {
        await proceed();
        dismiss(true);
      }
      break;
    }
    case "rename": {
      const body = `<form id="rename">${
        field(
          "deviceName",
          `<input id="newName" maxlength="48" autocomplete="off" value="${
            attr(pref().device)
          }" required>`,
        )
      }</form>`;
      modal(
        "name",
        frame(
          t("edit"),
          body,
          btn("close", "cancel", "", "outline") +
            `<button class="button dark" type="submit" form="rename">${t("save")}</button>`,
        ),
        "#newName",
      );
      break;
    }
    case "toggleRead":
      await updatePrefs({ readOnly: !pref().readOnly });
      break;
    case "quit":
      confirmAction(t("quit"), t("quitDesc"), "quit", async () => {
        try {
          await api("quit");
        } catch (e) {
          if (e.code) throw e;
        }
        clearAuth();
        root.innerHTML = `<main class="unavailable">${brand}<h1>${t("ended")}</h1><p>${
          t("endedHint")
        }</p></main>`;
      });
      break;
    case "permission":
      await api("permission");
      break;
    case "pick-screen":
      return pickScreen();
    case "choose-source":
      return chooseSource(+button.dataset.index);
    case "retake":
      clearPreview();
      return showReview(false);
    case "freeze":
    case "stream":
      preview.live = action === "stream";
      showReview(false);
      focusOn(sheet.querySelector('[data-action="' + action + '"]'));
      return;
    case "share-image":
      return shareImage();
    case "review":
      showReview();
      break;
    case "practice-window":
      offered = [{ id: "rienda:practice" }];
      selected = offered[0].id;
      showReview(false);
      break;
    case "reload":
      await loadWindows();
      break;
    case "pick": {
      if (offered[+button.dataset.index].id === selected) return;
      const old = sheet.querySelector(".window-list").scrollTop;
      selected = offered[+button.dataset.index].id;
      showReview(false);
      sheet.querySelector(".window-list").scrollTop = old;
      focusOn(sheet.querySelector('[aria-checked="true"]'));
      break;
    }
    case "allow":
      await approve(false);
      break;
    case "allow-practice":
      await approve(true);
      break;
    case "decline":
      await api("decide", { ticket: dialogTicket || state.session.ticket, mode: "deny" });
      dismiss(true);
      break;
    case "enable":
      await api("network", { enabled: true });
      break;
    case "disconnect":
      confirmAction(
        t("remoteOn"),
        t("remoteConfirm"),
        "remoteOn",
        () => api("network", { enabled: false }),
      );
      break;
    case "invite":
      if (state.session?.capture === "screen") return toast(text("stopBeforeSecrets"), true);
      return choosePairDuration();
    case "create-invite": {
      if (state.session?.capture === "screen") return toast(text("stopBeforeSecrets"), true);
      const untilUnpaired = sheet.querySelector("#untilUnpaired").checked;
      invitation = { ...await api("invite", { untilUnpaired }), untilUnpaired, expires: now() + 120000 };
      showInvite();
      break;
    }
    case "unpair":
      confirmAction(t("unpair"), t("unpairConfirm"), "unpair", () => api("unpair"));
      break;
    case "clear":
      confirmAction(t("clear"), t("logDesc"), "clear", () => api("clear"));
      break;
    case "copy-link":
      await clipboard(invitation.link);
      break;
    case "copy-key": {
      const conn = setup;
      const prefix = ["Codex", "Claude Code"].includes(conn.client) ? "" : "Bearer ";
      conn.copied = await clipboard(prefix + conn.token);
      break;
    }
    case "copy-config":
      await clipboard(setup.config);
      break;
    case "copy-url":
      await clipboard(state.mcp);
      break;
    case "copy-remote":
      await clipboard(state.remote + "/mcp");
      break;
  }
}

async function submit(form) {
  if (form.id === "newAgent") {
    const client = form.querySelector("#client").value;
    const name = form.querySelector("#agentName").value.trim();
    const remote = form.querySelector("#target")?.value === "remote";
    if (remote && !state.remote) throw new Error();
    const result = await api("add", { name, remote });
    setup = { ...result, client, url: remote ? state.remote + "/mcp" : state.mcp, copied: false };
    showConnection();
  } else if (form.id === "rename") {
    await updatePrefs({ device: form.querySelector("#newName").value.trim() });
    dismiss(true);
  }
}

async function runAction(button, work) {
  // Never hold the stop control behind a slow device or network check.
  if (running && button?.dataset.action !== "stop") return;
  running = true;
  const slow = setTimeout(() => {
    if (button?.isConnected) {
      button.setAttribute("aria-busy", "true");
      button.disabled = true;
    }
  }, 250);
  try {
    sheet.querySelector(".dialog-error")?.replaceChildren();
    await work();
  } catch (e) {
    report(e);
  } finally {
    clearTimeout(slow);
    if (button?.isConnected && button.hasAttribute("aria-busy")) {
      button.removeAttribute("aria-busy");
      button.disabled = false;
    }
    running = false;
    await refresh();
  }
}

document.addEventListener("click", (event) => {
  const button = event.target.closest("button[data-action]");
  if (button && !button.disabled) void runAction(button, () => act(button));
});
document.addEventListener("submit", (event) => {
  event.preventDefault();
  void runAction(event.submitter, () => submit(event.target));
});
document.addEventListener("change", (event) => {
  const el = event.target;
  if (el.id === "imageFile" && el.files.length) void runAction(null, () => loadPicture(el.files[0]));
  if (el.id === "language") void runAction(null, () => updatePrefs({ language: el.value }));
  if (el.id === "client") {
    const name = document.querySelector("#agentName");
    if (clients.some((client) => agentSuggestion(client) === name.value)) {
      name.value = agentSuggestion(el.value);
    }
  }
});
document.addEventListener("pointerdown", () => keyboard = false, true);
document.addEventListener("keydown", () => keyboard = true, true);
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !sheet.open && state?.session?.mode) {
    event.preventDefault();
    void runAction(null, () => api("stop"));
  }
  if (["ArrowDown", "ArrowUp"].includes(event.key) && event.target.matches(".window-option")) {
    event.preventDefault();
    const next = event.key === "ArrowDown"
      ? event.target.nextElementSibling
      : event.target.previousElementSibling;
    next?.click();
  }
});
sheet.addEventListener("cancel", (e) => {
  e.preventDefault();
  if (!running) dismiss();
});
document.addEventListener("visibilitychange", () => {
  if (!document.hidden && !running) void refresh();
});
async function start() {
  const boot = location.hash.match(/^#(open|pair)\/([A-Za-z0-9_-]+)$/);
  history.replaceState(null, "", location.pathname);
  try {
    if (boot && (boot[1] === "pair") === phone) {
      const { token } = await api("bootstrap", {}, boot[2]);
      ownerKey = token;
      try {
        storage().setItem(sessionKey, ownerKey);
      } catch {}
    } else ownerKey = storage().getItem(sessionKey) || "";
  } catch {
    unauthorized();
    return;
  }
  if (!ownerKey) {
    unauthorized();
    return;
  }
  await refresh(true);
  async function poll() {
    if (ended) return;
    if (!running) await refresh();
    setTimeout(poll, stream?.granted ? 350 : document.hidden ? 3000 : 1100);
  }
  setTimeout(poll, 1100);
}
void start();
