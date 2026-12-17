// 导出层：将整页按固定设计宽度渲染为 PNG 并下载。
// 以 EXPORT_WIDTH 作为导出版宽，避免导出宽度随浏览器窗口变化。

// syncCanvases 将源节点中的 canvas 像素复制为图片写入克隆节点。
// cloneNode 不会复制 canvas 位图，趋势图必须在此转换后才能被导出。
function syncCanvases(source, target, callback) {
  var originals = source.querySelectorAll("canvas");
  var clones = target.querySelectorAll("canvas");
  var count = Math.min(originals.length, clones.length);
  if (count === 0) {
    callback();
    return;
  }
  var pending = 0;
  for (var i = 0; i < count; i++) {
    var src = originals[i];
    var dst = clones[i];
    var img = document.createElement("img");
    img.style.display = "block";
    img.style.width = dst.clientWidth + "px";
    img.style.height = dst.clientHeight + "px";
    pending++;
    img.onload = function () {
      pending--;
      if (pending === 0) { callback(); }
    };
    img.onerror = img.onload;
    img.src = src.toDataURL("image/png");
    dst.parentNode.replaceChild(img, dst);
  }
}

// exportPng 复制整页到离屏容器，同步趋势图 canvas 后渲染为 PNG。
function exportPng(dateVal) {
  var app = document.querySelector(".app");
  if (!app || typeof html2canvas !== "function") { return; }
  var btn = document.getElementById("btn-export");
  if (btn) { btn.disabled = true; }

  var holder = document.createElement("div");
  holder.style.position = "fixed";
  holder.style.left = "-100000px";
  holder.style.top = "0";
  holder.style.width = EXPORT_WIDTH + "px";
  holder.style.background = EXPORT_BG;

  var clone = app.cloneNode(true);
  clone.style.width = EXPORT_WIDTH + "px";
  clone.style.maxWidth = "none";
  holder.appendChild(clone);
  document.body.appendChild(holder);

  syncCanvases(app, clone, function () {
    renderHolder(holder, btn, dateVal);
  });
}

// renderHolder 将离屏 holder 渲染为 PNG 并触发下载，结束后清理。
function renderHolder(holder, btn, dateVal) {
  html2canvas(holder, {
    backgroundColor: EXPORT_BG,
    scale: EXPORT_SCALE,
    width: EXPORT_WIDTH,
    windowWidth: EXPORT_WINDOW_WIDTH,
    useCORS: true
  }).then(function (canvas) {
    var a = document.createElement("a");
    a.download = "dashboard-" + dateVal + ".png";
    a.href = canvas.toDataURL("image/png");
    a.click();
  }).catch(function () {}).then(function () {
    if (holder.parentNode) { holder.parentNode.removeChild(holder); }
    if (btn) { btn.disabled = false; }
  });
}
