"use strict";

// Only the local dashboard keeps the preview, media track and frame challenge.
// A ticket change discards them, including when a system picker returns late.
let preview = null, stream = null, responding = "", choices = [];

function stopMedia(notify = false) {
  const active = stream;
  stream = null;
  if (!active) return;
  for (const track of active.video.srcObject.getTracks()) track.stop();
  active.video.srcObject = null;
  if (notify) void api("stop_stream", { ticket: active.ticket }).catch(() => {});
}

function clearPreview() {
  preview = null;
  choices = [];
  if (!stream?.granted) stopMedia();
}

function reviewActive(ticket) {
  return ticket && ticket === dialogTicket && ticket === state.session?.ticket &&
    !state.session.mode && state.session.requested === "visual" && now() < state.session.expires;
}

function sourceName(w) {
  return w.id.startsWith("display:") ? t("displayNumber", w.app.split(" ").pop()) : esc(w.app);
}

function visualReview(s) {
  const deny = btn("decline", "decline", "", "outline");
  let body = requestCard(s);
  let actions = deny;
  if (phone) {
    body += '<p>' + t("desktopOnly") + '</p>';
  } else if (preview) {
    const canStream = preview.source !== "still";
    body += `<div class="preview-frame">
      <img alt="${t("reviewImage")}" src="data:image/jpeg;base64,${preview.image}">
      <button class="button small" data-action="retake">${icon("refresh",15)}${t("retake")}</button>
    </div>`;
    if (canStream) {
      body += `<div class="segments vision-toggle" role="group" aria-label="${t("imageAccess")}">
        <button data-action="freeze" aria-pressed="${!preview.live}">${t("singlePhoto")}</button>
        <button data-action="stream" aria-pressed="${preview.live}">${t("livePhoto")}</button>
      </div>`;
    }
    body += `<p class="visibility-warning">${icon(preview.live ? "eye" : "lock",16)}
      <span>${t(preview.live ? "liveWarning" : "stillWarning")}</span></p>`;
    actions += btn("share-image", preview.live ? "allowLive" : "shareImage", "check", preview.live ? "danger" : "dark");
  } else {
    body += `<p>${t("visualDesc")}</p>`;
    if (choices.length) {
      body += `<div class="source-list">${choices.map((w, i) =>
        `<button class="window-option" data-action="choose-source" data-index="${i}">
          ${icon(w.id.startsWith("display:") ? "desktop" : "photo", 20)}
          <span><strong>${sourceName(w)}</strong><small>${esc(w.title)}</small></span>${icon("right",16)}</button>`
      ).join("")}</div>`;
    }
    body += `<label class="image-input">${icon("photo",20)}<span>${t("pastePhoto")}</span>
      <input id="imageFile" type="file" accept="image/png,image/jpeg,image/webp"></label>`;
    if (state.platform === "macOS" || navigator.mediaDevices?.getDisplayMedia) {
      actions += btn("pick-screen", choices.length ? "refresh" : "chooseScreen", "desktop", "dark");
    }
  }
  modal("review", frame(t("imageAccess"), '<div class="vision">' + body + '</div>', actions));
}

function encodePixels(el) {
  const width = el.videoWidth || el.naturalWidth, height = el.videoHeight || el.naturalHeight;
  const scale = Math.min(1, 1920 / Math.max(width, height));
  if (!width || !height) throw { code: "capture_unavailable" };
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.floor(width * scale));
  canvas.height = Math.max(1, Math.floor(height * scale));
  const ctx = canvas.getContext("2d");
  ctx.fillStyle = "#fff";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  ctx.drawImage(el, 0, 0, canvas.width, canvas.height);
  const data = canvas.toDataURL("image/jpeg", .91).split(",")[1];
  if (!data || data.length > 4194304) throw { code: "capture_unavailable" };
  return data;
}

async function loadPicture(file) {
  const ticket = dialogTicket;
  if (!reviewActive(ticket) || phone) return;
  if (!file || !["image/jpeg","image/png","image/webp"].includes(file.type) || file.size > 20 * 1024 * 1024)
    throw { code: "capture_unavailable" };
  const el = new Image();
  el.src = URL.createObjectURL(file);
  try {
    await el.decode();
    if (!reviewActive(ticket)) return;
    clearPreview();
    preview = { image: encodePixels(el), source: "still", live: false };
    visualReview(state.session);
  } finally { URL.revokeObjectURL(el.src); }
}

async function pickScreen() {
  const ticket = dialogTicket;
  if (!reviewActive(ticket) || phone) return;
  if (state.platform === "macOS") {
    const result = await api("sources", { ticket });
    if (!reviewActive(ticket)) return;
    choices = result.windows;
    if (!choices.length) throw { code: "capture_unavailable" };
    visualReview(state.session);
    return;
  }
  let media;
  try {
    media = await navigator.mediaDevices.getDisplayMedia({ video: true, audio: false, selfBrowserSurface: "exclude", surfaceSwitching: "exclude" });
    if (!reviewActive(ticket)) return;
    const video = document.createElement("video");
    video.muted = true;
    video.playsInline = true;
    video.autoplay = true;
    video.srcObject = media;
    await video.play();
    if (!reviewActive(ticket)) return;
    const [track] = media.getVideoTracks();
    if (track.readyState !== "live" || track.muted) throw { code: "capture_unavailable" };
    preview = { image: encodePixels(video), source: "browser", live: false };
    stream = { ticket, video, track, granted: false };
    track.addEventListener("ended", () => {
      if (stream?.track !== track) return;
      stopMedia(true);
      if (reviewActive(ticket)) {
        preview = null;
        visualReview(state.session);
      }
    });
    visualReview(state.session);
  } catch (e) {
    if (e.name !== "NotAllowedError" && e.name !== "AbortError") throw { code: "capture_unavailable" };
  } finally {
    if (media && stream?.video.srcObject !== media) media.getTracks().forEach((track) => track.stop());
  }
}

async function chooseSource(index) {
  const ticket = dialogTicket, id = choices[index].id;
  const result = await api("preview", { ticket, window: id });
  if (!reviewActive(ticket)) return;
  preview = { source: "native", window: id, image: result.image, live: false };
  visualReview(state.session);
}

async function shareImage() {
  const ticket = dialogTicket;
  if (!reviewActive(ticket) || !preview || phone) return;
  const { live, image, source, window: id } = preview;
  if (live && source === "browser" && stream?.track.readyState !== "live") throw { code: "capture_unavailable" };
  await api("decide", { ticket, window: id, mode: "visual", source, live, image: live ? "" : image });
  if (stream && live) stream.granted = true;
  if (source === "browser" && live && !stream) await api("stop_stream", { ticket });
  dismiss(true);
  view = "home";
}

async function syncStream(s) {
  if (!stream) return;
  if (stream.ticket !== s?.ticket || now() >= s.expires || (s.mode && !stream.granted)) {
    stopMedia();
    return;
  }
  if (!stream.granted || !s.frame || responding) return;
  const current = stream;
  responding = s.frame;
  try {
    if (current.track.muted || current.track.readyState !== "live") throw { code: "capture_unavailable" };
    const image = encodePixels(current.video);
    await api("frame", { ticket: s.ticket, id: s.frame, image });
  } catch (e) {
    if (stream === current && e.code !== "expired") stopMedia(true);
  } finally { responding = ""; }
}

window.addEventListener("pagehide", () => stopMedia(true));
document.addEventListener("paste", (event) => {
  const file = event.clipboardData?.files[0];
  if (file && !phone && reviewActive(dialogTicket)) {
    event.preventDefault();
    void runAction(null, () => loadPicture(file));
  }
});
