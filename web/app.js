const statusEl = document.getElementById('status');
const listEl = document.getElementById('list');
const previewTitle = document.getElementById('previewTitle');
const previewMeta = document.getElementById('previewMeta');
const previewBody = document.getElementById('previewBody');
const previewImg = document.getElementById('previewImg');
const animateBtn = document.getElementById('animateBtn');
const copyBtn = document.getElementById('copyBtn');
const saveBtn = document.getElementById('saveBtn');
const saveImgBtn = document.getElementById('saveImgBtn');
const saveRawBtn = document.getElementById('saveRawBtn');
const pickFiles = document.getElementById('pickFiles');
const pickFolder = document.getElementById('pickFolder');
const fileInput = document.getElementById('fileInput');
const folderInput = document.getElementById('folderInput');
const dropZone = document.getElementById('dropZone');

const defaultLogo = `     ____________________________________________________________________

                       __________________
      - - -  -- - -   /_    /____ /  . \\_\\ -  ---  - -    -  - --  -
     -  ---  - -   - /   __/     /   __/__\\_____________  
         ___________/\\____/_____/___/     /     \\___  _/\\
                    \\/    \\     \\  /   --/ /  / //   /\\\\ \\____________
                     \\_____\\_____\\/\\____/_/__/_//___/  \\\\/
                                  \\/    \\ \\  \\ \\\\   \\  /  -  -  ---- -  -
         -  -- --- - -   -- -   -- \\_____\\_\\__\\_\\\\sen\\/ -  - ---- - - --

     ____________________________________________________________________
                    -   z  i  p    c  o  m  m  e  n  t   -`;

let lastFiles = [];
let results = [];
let previewImgURL = null;
let previewImgBlob = null;
let previewImgExt = 'webp';
let showingAnimated = false;
let selected = -1;
let spinTimer = null;
let spinText = '';
const spinFrames = ['|', '/', '-', '\\'];

function startSpinner(text) {
  spinText = text;
  let frame = 0;
  statusEl.textContent = `${spinFrames[0]} ${spinText}`;
  if (spinTimer) clearInterval(spinTimer);
  spinTimer = setInterval(() => {
    frame = (frame + 1) % spinFrames.length;
    statusEl.textContent = `${spinFrames[frame]} ${spinText}`;
  }, 100);
}

function updateSpinner(text) {
  spinText = text;
}

function stopSpinner(finalText) {
  if (spinTimer) {
    clearInterval(spinTimer);
    spinTimer = null;
  }
  statusEl.textContent = finalText;
}

// Load and start the Go WebAssembly module.
const go = new Go();
WebAssembly.instantiateStreaming(fetch('zipcmt.wasm'), go.importObject)
  .then((res) => {
    go.run(res.instance);
    statusEl.textContent = 'Ready';
    pickFiles.disabled = false;
    pickFolder.disabled = false;
    if (results.length === 0) clearPreview();
  })
  .catch((err) => {
    statusEl.textContent = 'WASM load failed: ' + err.message;
  });

// Return the set of enabled archive extensions from the format checkboxes.
function allowedExts() {
  const exts = new Set();
  document.querySelectorAll('.fmt:checked').forEach((cb) => {
    if (cb.value === 'lha') {
      exts.add('.lha');
      exts.add('.lzh');
    } else if (cb.value === 'arc') {
      exts.add('.arc');
      exts.add('.pak');
    } else {
      exts.add('.' + cb.value);
    }
  });
  return exts;
}

function fileExt(name) {
  const i = name.lastIndexOf('.');
  return i >= 0 ? name.slice(i).toLowerCase() : '';
}

// Hash trimmed comment text for client-side deduplication.
async function sha256(text) {
  const buf = new TextEncoder().encode(text.trim());
  const hash = await crypto.subtle.digest('SHA-256', buf);
  return Array.from(new Uint8Array(hash))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

// Scan selected or dropped files through WASM and populate the sidebar.
async function scanFiles(files) {
  lastFiles = Array.from(files);
  const exts = allowedExts();
  const showDupes = document.getElementById('optDupes').checked;
  const seen = new Set();
  const t0 = performance.now();

  results = [];
  selected = -1;
  let scanned = 0;
  let dupesHidden = 0;
  const total = lastFiles.length;
  startSpinner(`Scanning 0 / ${total.toLocaleString()} files...`);
  await new Promise((r) => setTimeout(r, 0));

  let checked = 0;
  for (const file of files) {
    checked++;
    const path = file.webkitRelativePath || file.name;
    const ext = fileExt(path);
    if (!exts.has(ext)) {
      if (checked % 100 === 0) {
        updateSpinner(
          `Scanning ${checked.toLocaleString()} / ${total.toLocaleString()} (${results.length} found)...`
        );
        await new Promise((r) => setTimeout(r, 0));
      }
      continue;
    }

    scanned++;
    if (scanned % 10 === 0) {
      updateSpinner(
        `Scanned ${scanned.toLocaleString()} archives (${results.length} found)...`
      );
      await new Promise((r) => setTimeout(r, 0));
    }

    const bytes = new Uint8Array(await file.arrayBuffer());
    const res = window.zipcmtReadAll(path, bytes, false);
    if (res.error || !res.comments || res.comments.length === 0) continue;

    const count = res.comments.length;
    for (let idx = 0; idx < count; idx++) {
      const comment = res.comments[idx];
      if (!comment) continue;
      if (!showDupes) {
        const h = await sha256(comment);
        if (seen.has(h)) {
          dupesHidden++;
          continue;
        }
        seen.add(h);
      }
      results.push({
        path,
        displayPath: count > 1 ? `${path} (${idx + 1}/${count})` : path,
        bannerIndex: idx,
        bannerCount: count,
        ext: ext.slice(1).toUpperCase(),
        size: file.size,
        cmtBytes: new TextEncoder().encode(comment).length,
        lines: comment.split(/\r?\n/).length,
        lastModified: file.lastModified,
        file,
        comment,
      });
    }
  }

  const ms = Math.round(performance.now() - t0);
  const label = showDupes ? 'comments' : 'unique comments';
  const hiddenNote =
    dupesHidden > 0
      ? `, ${dupesHidden.toLocaleString()} duplicate${dupesHidden === 1 ? '' : 's'} hidden`
      : '';
  stopSpinner(
    `Scanned ${scanned.toLocaleString()} archives, found ${results.length.toLocaleString()} ${label}${hiddenNote} (${ms.toLocaleString()} ms)`
  );
  renderList();
  if (results.length > 0) selectItem(0);
  else clearPreview();
}

function renderList() {
  listEl.innerHTML = '';
  if (results.length === 0) {
    listEl.innerHTML = '<div class="empty">No comments found.</div>';
    return;
  }
  results.forEach((item, idx) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'item' + (idx === selected ? ' active' : '');
    const badge = String(Math.min(item.lines, 99)).padStart(2, '0');
    btn.innerHTML = `<span class="item-name"></span><span class="badge">${badge}</span>`;
    btn.querySelector('.item-name').textContent = item.displayPath || item.path;
    btn.addEventListener('click', () => selectItem(idx));
    listEl.appendChild(btn);
  });
}

function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  const units = ['KB', 'MB', 'GB'];
  let n = bytes / 1024;
  let i = 0;
  while (n >= 1024 && i < units.length - 1) {
    n /= 1024;
    i++;
  }
  return `${n.toFixed(1)} ${units[i]}`;
}

// Hard-wrap plain text lines at 80 columns for DOS auto-wrap art.
function wrap80Text(text) {
  return text
    .split('\n')
    .map((line) => {
      if (line.length <= 80) return line;
      const out = [];
      for (let i = 0; i < line.length; i += 80) out.push(line.slice(i, i + 80));
      return out.join('\n');
    })
    .join('\n');
}

function renderPreview(comment, isAmiga = false) {
  const wrap = document.getElementById('optWrap').checked;
  if (!comment.includes('\x1b[') && !comment.includes('\x9b')) {
    previewBody.textContent = wrap ? wrap80Text(comment) : comment;
  } else {
    previewBody.innerHTML = ansiToHTML(comment, isAmiga);
  }
}

// Render the selected archive's metadata and comment in the preview pane.
function selectItem(idx) {
  if (idx < 0 || idx >= results.length) return;
  selected = idx;
  const item = results[idx];
  previewTitle.textContent = item.displayPath || item.path;

  const cmtBytes = item.cmtBytes;
  const lines = item.lines;
  const mod = item.lastModified ? new Date(item.lastModified).toLocaleString() : 'unknown';
  const hasANSI = /\x1b\[[0-9;]*m/.test(item.comment);
  const hasAnim = /\x1b\[[0-9;? ]*[HfABCDJKsuxytp]|\x9b/.test(item.comment);
  const isAmiga = item.ext === 'DMS' || item.ext === 'WRP';
  const parts = [
    `Format: ${item.ext}`,
    `Archive: ${formatBytes(item.size)}`,
    `Modified: ${mod}`,
    isAmiga
      ? `Comment: ${formatBytes(cmtBytes)}`
      : `Comment: ${formatBytes(cmtBytes)} (${lines} ${lines === 1 ? 'line' : 'lines'})`,
  ];
  if (hasANSI) parts.push('ANSI');
  previewMeta.textContent = parts.join('  |  ');
  previewMeta.hidden = false;

  previewBody.classList.toggle('amiga', isAmiga);
  showTextPreview();
  renderPreview(item.comment, isAmiga);
  animateBtn.hidden = !hasAnim;
  animateBtn.disabled = !hasAnim;
  copyBtn.disabled = false;
  saveBtn.disabled = false;
  saveRawBtn.disabled = false;
  document.querySelectorAll('.item').forEach((el, i) => {
    const isActive = i === idx;
    el.classList.toggle('active', isActive);
    if (isActive) el.scrollIntoView({ block: 'nearest' });
  });
}

function logoText() {
  const info = window.zipcmtVersion;
  if (!info || !info.version) return defaultLogo;
  const dateStr = info.date && info.date !== 'unset' ? info.date.slice(0, 10) : '';
  const parts = [`v${info.version}`];
  if (dateStr) parts.push(dateStr);
  const line = parts.join(' · ');
  const pad = ' '.repeat(Math.max(0, Math.floor((78 - line.length) / 2)));
  return `${defaultLogo}\n\n${pad}${line}`;
}

function clearPreview() {
  showTextPreview();
  animateBtn.hidden = true;
  animateBtn.disabled = true;
  previewTitle.textContent = 'No archive selected';
  previewMeta.textContent = '';
  previewMeta.hidden = true;
  previewBody.classList.remove('amiga');
  previewBody.textContent = logoText();
  copyBtn.disabled = true;
  saveBtn.disabled = true;
  saveRawBtn.disabled = true;
}

clearPreview();

// Standard and bright 16-color ANSI SGR palettes.
const ansiColors = [
  '#000',
  '#c23621',
  '#25bc24',
  '#adad27',
  '#492ee1',
  '#d338d3',
  '#33bbc8',
  '#cbcccd',
];
const ansiBright = [
  '#818383',
  '#fc391f',
  '#31e722',
  '#eaec23',
  '#5833ff',
  '#f935f8',
  '#14f0f0',
  '#e9ebeb',
];

function escapeHTML(s) {
  return s.replace(
    /[&<>]/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' })[c]
  );
}

// Render ANSI escape sequences (colors and cursor movement) onto an 80-column cell grid.
function ansiToHTML(text, isAmiga = false) {
  if (!text.includes('\x1b[') && !text.includes('\x9b')) return escapeHTML(text);

  const pal = window.zipcmtPalettes;
  const src = pal ? (isAmiga ? pal.amiga : pal.vga) : null;
  const colors = src ? src.slice(0, 8) : ansiColors;
  const bright = src ? src.slice(8, 16) : ansiBright;

  const cols = 80;
  const maxRows = 10000;
  const grid = [];
  let row = 0,
    col = 0,
    savedRow = 0,
    savedCol = 0,
    fg = '',
    bg = '',
    bold = false,
    invert = false;

  const ensureRow = (r) => {
    const clamped = Math.min(r, maxRows - 1);
    while (grid.length <= clamped) grid.push([]);
  };
  const putChar = (ch) => {
    if (ch === '\r') {
      col = 0;
      return;
    }
    if (ch === '\n') {
      row = Math.min(maxRows - 1, row + 1);
      col = 0;
      return;
    }
    if (ch === '\x0c') {
      grid.length = 0;
      row = 0;
      col = 0;
      return;
    }
    if (ch === '\t') {
      col = (Math.floor(col / 8) + 1) * 8;
      if (col >= cols) {
        row = Math.min(maxRows - 1, row + 1);
        col = 0;
      }
      return;
    }
    if (col >= cols) {
      row = Math.min(maxRows - 1, row + 1);
      col = 0;
    }
    ensureRow(row);
    const cellFg = invert ? bg || '#000' : fg;
    const cellBg = invert ? fg || '#cbcccd' : bg;
    grid[row][col] = { ch, fg: cellFg, bg: cellBg, bold };
    col++;
  };

  const re = /(?:\x1b\[|\x9b)([0-9;? ]*)([A-Za-z])/g;
  let last = 0,
    m;
  while ((m = re.exec(text)) !== null) {
    for (const ch of text.slice(last, m.index)) putChar(ch);
    last = re.lastIndex;
    const params = m[1].trim();
    const cmd = m[2];
    const nums = params ? params.split(';').map((s) => parseInt(s, 10) || 0) : [];
    const n1 = nums[0] || 1;

    if (cmd === 'm') {
      // Text color and style.
      const codes = params ? nums : [0];
      for (const c of codes) {
        if (c === 0) {
          // Reset style.
          fg = '';
          bg = '';
          bold = false;
          invert = false;
        } else if (c === 1) bold = true; // Bold / bright.
        else if (c === 7) invert = true; // Reverse video.
        else if (c === 27) invert = false; // Reverse video off.
        else if (c >= 30 && c <= 37) fg = (bold ? bright : colors)[c - 30]; // Text color.
        else if (c >= 90 && c <= 97) fg = bright[c - 90]; // Bright text color.
        else if (c >= 40 && c <= 47) bg = colors[c - 40]; // Background color.
        else if (c >= 100 && c <= 107) bg = bright[c - 100]; // Bright background.
      }
    } else if (cmd === 'A') {
      // Move cursor up.
      row = Math.max(0, row - n1);
    } else if (cmd === 'B') {
      // Move cursor down.
      row = Math.min(maxRows - 1, row + n1);
    } else if (cmd === 'C') {
      // Move cursor right.
      col = Math.min(cols - 1, col + n1);
    } else if (cmd === 'D') {
      // Move cursor left.
      col = Math.max(0, col - n1);
    } else if (cmd === 'H' || cmd === 'f') {
      // Jump to row and column.
      row = Math.min(maxRows - 1, Math.max(0, (nums[0] || 1) - 1));
      col = Math.min(cols - 1, Math.max(0, (nums[1] || 1) - 1));
    } else if (cmd === 'x') {
      // Amiga console pixel X offset (8px per column).
      col = Math.min(cols - 1, Math.floor((nums[0] || 0) / 8));
    } else if (cmd === 'y') {
      // Amiga console Y offset.
      row = Math.min(maxRows - 1, Math.max(0, (nums[0] || 1) - 1));
    } else if (cmd === 's') {
      // Remember cursor spot.
      savedRow = row;
      savedCol = col;
    } else if (cmd === 'u') {
      // Return to saved spot.
      row = savedRow;
      col = savedCol;
    } else if (cmd === 'J' && nums[0] === 2) {
      // Clear screen.
      grid.length = 0;
      row = 0;
      col = 0;
    } else if (cmd === 'K') {
      // Clear rest of line.
      if (grid[row]) grid[row].length = col;
    }
  }
  for (const ch of text.slice(last)) putChar(ch);

  while (grid.length > 0 && grid[0].length === 0) grid.shift();
  while (grid.length > 0 && grid[grid.length - 1].length === 0) grid.pop();

  return grid
    .map((line) => {
      let out = '',
        run = '',
        curStyle = '';
      const flush = () => {
        if (!run) return;
        const safe = escapeHTML(run);
        out += curStyle ? `<span style="${curStyle}">${safe}</span>` : safe;
        run = '';
      };
      for (let i = 0; i < line.length; i++) {
        const cell = line[i];
        const ch = cell ? cell.ch : ' ';
        const parts = [];
        if (cell && cell.fg) parts.push('color:' + cell.fg);
        if (cell && cell.bg) parts.push('background:' + cell.bg);
        if (cell && cell.bold) parts.push('font-weight:bold');
        const style = parts.join(';');
        if (style !== curStyle) {
          flush();
          curStyle = style;
        }
        run += ch;
      }
      flush();
      return out;
    })
    .join('\n');
}

// Recursively collect files from drag-and-drop directory entries.
async function collectEntry(entry, out) {
  if (entry.isFile) {
    const f = await new Promise((res, rej) => entry.file(res, rej));
    out.push(f);
  } else if (entry.isDirectory) {
    const reader = entry.createReader();
    while (true) {
      const entries = await new Promise((res, rej) =>
        reader.readEntries(res, rej)
      );
      if (entries.length === 0) break;
      for (const child of entries) await collectEntry(child, out);
    }
  }
}

// File/folder pickers, drag-and-drop, toolbar actions, and keyboard navigation.
pickFiles.addEventListener('click', () => fileInput.click());
pickFolder.addEventListener('click', () => folderInput.click());
fileInput.addEventListener('change', () => {
  if (fileInput.files.length) scanFiles(fileInput.files);
});
folderInput.addEventListener('change', () => {
  if (folderInput.files.length) scanFiles(folderInput.files);
});

dropZone.addEventListener('dragover', (e) => {
  e.preventDefault();
  dropZone.classList.add('dragover');
});
dropZone.addEventListener('dragleave', () =>
  dropZone.classList.remove('dragover')
);
dropZone.addEventListener('drop', async (e) => {
  e.preventDefault();
  dropZone.classList.remove('dragover');
  startSpinner('Reading dropped folder...');
  const files = [];
  for (const item of e.dataTransfer.items) {
    const entry = item.webkitGetAsEntry && item.webkitGetAsEntry();
    if (entry) await collectEntry(entry, files);
    else if (item.kind === 'file') files.push(item.getAsFile());
  }
  if (files.length) scanFiles(files);
  else stopSpinner('Ready');
});

copyBtn.addEventListener('click', async () => {
  if (selected < 0) return;
  if (showingAnimated && previewImgBlob && window.ClipboardItem) {
    try {
      await navigator.clipboard.write([
        new ClipboardItem({ [previewImgBlob.type]: previewImgBlob }),
      ]);
      return;
    } catch {
      statusEl.textContent = 'Copy image is not supported by this browser';
      return;
    }
  }
  navigator.clipboard.writeText(results[selected].comment);
});
function triggerDownload(blob, filename) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

saveBtn.addEventListener('click', () => {
  if (selected < 0) return;
  const item = results[selected];
  const base = item.path
    .split(/[\\/]/)
    .pop()
    .replace(/\.[^.]+$/, '');
  const suffix =
    item.bannerCount > 1
      ? `-zipcomment.${item.bannerIndex + 1}.txt`
      : '-zipcomment.txt';
  const blob = new Blob([item.comment], { type: 'text/plain;charset=utf-8' });
  triggerDownload(blob, base + suffix);
});
function showTextPreview() {
  showingAnimated = false;
  previewImg.hidden = true;
  previewBody.hidden = false;
  copyBtn.hidden = false;
  saveBtn.hidden = false;
  saveImgBtn.hidden = true;
  animateBtn.textContent = 'Topaz ANSI';
  if (previewImgURL) {
    URL.revokeObjectURL(previewImgURL);
    previewImgURL = null;
  }
  previewImgBlob = null;
  if (selected >= 0) {
    const item = results[selected];
    const mod = item.lastModified ? new Date(item.lastModified).toLocaleString() : 'unknown';
    const isAmiga = item.ext === 'DMS' || item.ext === 'WRP';
    const parts = [
      `Format: ${item.ext}`,
      `Archive: ${formatBytes(item.size)}`,
      `Modified: ${mod}`,
      isAmiga
        ? `Comment: ${formatBytes(item.cmtBytes)}`
        : `Comment: ${formatBytes(item.cmtBytes)} (${item.lines} ${item.lines === 1 ? 'line' : 'lines'})`,
    ];
    if (/\x1b\[[0-9;]*m/.test(item.comment)) parts.push('ANSI');
    previewMeta.textContent = parts.join('  |  ');
  }
}

saveImgBtn.addEventListener('click', () => {
  if (selected < 0 || !previewImgBlob) return;
  const item = results[selected];
  const base = item.path
    .split(/[\\/]/)
    .pop()
    .replace(/\.[^.]+$/, '');
  const suffix =
    item.bannerCount > 1
      ? `-zipcomment.${item.bannerIndex + 1}.${previewImgExt}`
      : `-zipcomment.${previewImgExt}`;
  triggerDownload(previewImgBlob, base + suffix);
});

previewImg.addEventListener('load', () => {
  if (!showingAnimated || selected < 0) return;
  const w = previewImg.naturalWidth;
  const h = previewImg.naturalHeight;
  if (!w || !h) return;
  const item = results[selected];
  const mod = item.lastModified ? new Date(item.lastModified).toLocaleString() : 'unknown';
  const parts = [
    `Format: ${item.ext}`,
    `Archive: ${formatBytes(item.size)}`,
    `Modified: ${mod}`,
    `Comment: ${formatBytes(item.cmtBytes)} (${w}×${h} px)`,
  ];
  if (/\x1b\[[0-9;]*m/.test(item.comment)) parts.push('ANSI');
  previewMeta.textContent = parts.join('  |  ');
});

animateBtn.addEventListener('click', async () => {
  if (selected < 0) return;
  if (showingAnimated) {
    showTextPreview();
    return;
  }
  const item = results[selected];
  animateBtn.disabled = true;
  animateBtn.textContent = 'Rendering...';
  await new Promise((r) => setTimeout(r, 0));
  try {
    let blob = item.renderedBlob;
    let ext = item.renderedExt;
    if (!blob) {
      const bytes = new Uint8Array(await item.file.arrayBuffer());
      const res = window.zipcmtRender(item.path, bytes, item.bannerIndex || 0);
      if (res.error || !res.image) {
        statusEl.textContent = `Render error: ${res.error || 'empty output'}`;
        showTextPreview();
        return;
      }
      const mime = res.mime || 'image/webp';
      blob = new Blob([res.image], { type: mime });
      ext = mime === 'image/png' ? 'png' : 'webp';
      item.renderedBlob = blob;
      item.renderedExt = ext;
    }
    if (previewImgURL) URL.revokeObjectURL(previewImgURL);
    previewImgBlob = blob;
    previewImgExt = ext;
    previewImgURL = URL.createObjectURL(blob);
    previewImg.src = previewImgURL;
    previewBody.hidden = true;
    previewImg.hidden = false;
    saveBtn.hidden = true;
    saveImgBtn.hidden = false;
    showingAnimated = true;
    animateBtn.textContent = 'PC ANSI';
  } finally {
    animateBtn.disabled = false;
  }
});

saveRawBtn.addEventListener('click', async () => {
  if (selected < 0) return;
  const item = results[selected];
  const bytes = new Uint8Array(await item.file.arrayBuffer());
  const res = window.zipcmtReadAll(item.path, bytes, true);
  if (res.error || !res.rawBytes || !res.rawBytes[item.bannerIndex]) return;
  const base = item.path
    .split(/[\\/]/)
    .pop()
    .replace(/\.[^.]+$/, '');
  const suffix =
    item.bannerCount > 1
      ? `-zipcomment.${item.bannerIndex + 1}.txt`
      : '-zipcomment.txt';
  const blob = new Blob([res.rawBytes[item.bannerIndex]], {
    type: 'application/octet-stream',
  });
  triggerDownload(blob, base + suffix);
});
document.getElementById('clearBtn').addEventListener('click', () => {
  lastFiles = [];
  results = [];
  selected = -1;
  fileInput.value = '';
  folderInput.value = '';
  renderList();
  clearPreview();
  statusEl.textContent = 'Ready';
});
document.querySelectorAll('#optDupes, .fmt').forEach((el) => {
  el.addEventListener('change', () => {
    if (lastFiles.length) scanFiles(lastFiles);
  });
});
document.getElementById('optWrap').addEventListener('change', (e) => {
  previewBody.classList.toggle('wrap80', e.target.checked);
  if (selected >= 0) {
    const item = results[selected];
    renderPreview(item.comment, item.ext === 'DMS' || item.ext === 'WRP');
  }
});
document.addEventListener('keydown', (e) => {
  if (results.length === 0) return;
  if (e.key === 'ArrowDown') {
    e.preventDefault();
    selectItem(Math.min(selected + 1, results.length - 1));
  } else if (e.key === 'ArrowUp') {
    e.preventDefault();
    selectItem(Math.max(selected - 1, 0));
  } else if (e.key === 'Home') {
    e.preventDefault();
    selectItem(0);
  } else if (e.key === 'End') {
    e.preventDefault();
    selectItem(results.length - 1);
  } else if (e.key === 'PageDown') {
    e.preventDefault();
    const step = Math.max(1, Math.floor(listEl.clientHeight / 34));
    selectItem(Math.min(selected + step, results.length - 1));
  } else if (e.key === 'PageUp') {
    e.preventDefault();
    const step = Math.max(1, Math.floor(listEl.clientHeight / 34));
    selectItem(Math.max(selected - step, 0));
  }
});
