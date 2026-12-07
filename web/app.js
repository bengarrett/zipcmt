const statusEl = document.getElementById('status');
const listEl = document.getElementById('list');
const previewTitle = document.getElementById('previewTitle');
const previewMeta = document.getElementById('previewMeta');
const previewBody = document.getElementById('previewBody');
const copyBtn = document.getElementById('copyBtn');
const saveBtn = document.getElementById('saveBtn');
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
let selected = -1;

const go = new Go();
WebAssembly.instantiateStreaming(fetch('zipcmt.wasm'), go.importObject)
  .then((res) => {
    go.run(res.instance);
    statusEl.textContent = 'Ready';
    pickFiles.disabled = false;
    pickFolder.disabled = false;
  })
  .catch((err) => {
    statusEl.textContent = 'WASM load failed: ' + err.message;
  });

function allowedExts() {
  const exts = new Set();
  document.querySelectorAll('.fmt:checked').forEach((cb) => {
    if (cb.value === 'lha') {
      exts.add('.lha');
      exts.add('.lzh');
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

async function sha256(text) {
  const buf = new TextEncoder().encode(text.trim());
  const hash = await crypto.subtle.digest('SHA-256', buf);
  return Array.from(new Uint8Array(hash))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

async function scanFiles(files) {
  lastFiles = Array.from(files);
  const exts = allowedExts();
  const showDupes = document.getElementById('optDupes').checked;
  const raw = document.getElementById('optRaw').checked;
  const seen = new Set();
  const t0 = performance.now();

  results = [];
  selected = -1;
  let scanned = 0;

  for (const file of files) {
    const path = file.webkitRelativePath || file.name;
    const ext = fileExt(path);
    if (!exts.has(ext)) continue;

    scanned++;
    if (scanned % 25 === 0) {
      statusEl.textContent = `Scanned ${scanned} archives...`;
      await new Promise((r) => setTimeout(r, 0));
    }

    const bytes = new Uint8Array(await file.arrayBuffer());
    const res = window.zipcmtRead(path, bytes, raw);
    if (res.error || !res.comment) continue;

    if (!showDupes) {
      const h = await sha256(res.comment);
      if (seen.has(h)) continue;
      seen.add(h);
    }
    results.push({
      path,
      ext: ext.slice(1).toUpperCase(),
      size: file.size,
      lastModified: file.lastModified,
      comment: res.comment,
    });
  }

  const ms = Math.round(performance.now() - t0);
  const label = showDupes ? 'comments' : 'unique comments';
  statusEl.textContent = `Scanned ${scanned} archives, found ${results.length} ${label} (${ms} ms)`;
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
    btn.innerHTML = `<span class="item-name"></span><span class="badge">${item.ext}</span>`;
    btn.querySelector('.item-name').textContent = item.path;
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

function selectItem(idx) {
  if (idx < 0 || idx >= results.length) return;
  selected = idx;
  const item = results[idx];
  previewTitle.textContent = item.path;

  const cmtBytes = new TextEncoder().encode(item.comment).length;
  const lines = item.comment.split(/\r?\n/).length;
  const mod = item.lastModified ? new Date(item.lastModified).toLocaleString() : 'unknown';
  const hasANSI = /\x1b\[[0-9;]*m/.test(item.comment);
  const parts = [
    `Format: ${item.ext}`,
    `Archive: ${formatBytes(item.size)}`,
    `Modified: ${mod}`,
    `Comment: ${formatBytes(cmtBytes)} (${lines} ${lines === 1 ? 'line' : 'lines'})`,
  ];
  if (hasANSI) parts.push('ANSI');
  previewMeta.textContent = parts.join('  |  ');
  previewMeta.hidden = false;

  previewBody.innerHTML = ansiToHTML(item.comment);
  copyBtn.disabled = false;
  saveBtn.disabled = false;
  document
    .querySelectorAll('.item')
    .forEach((el, i) => el.classList.toggle('active', i === idx));
}

function clearPreview() {
  previewTitle.textContent = 'No archive selected';
  previewMeta.textContent = '';
  previewMeta.hidden = true;
  previewBody.textContent = defaultLogo;
  copyBtn.disabled = true;
  saveBtn.disabled = true;
}

clearPreview();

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

function ansiToHTML(text) {
  const re = /\x1b\[([0-9;?]*)([A-Za-z])/g;
  let out = '',
    last = 0,
    fg = '',
    bg = '',
    bold = false,
    m;
  const span = (chunk) => {
    if (!chunk) return '';
    const styles = [];
    if (fg) styles.push('color:' + fg);
    if (bg) styles.push('background:' + bg);
    if (bold) styles.push('font-weight:bold');
    const safe = escapeHTML(chunk);
    return styles.length
      ? `<span style="${styles.join(';')}">${safe}</span>`
      : safe;
  };
  while ((m = re.exec(text)) !== null) {
    out += span(text.slice(last, m.index));
    last = re.lastIndex;
    const params = m[1];
    const cmd = m[2];
    if (cmd === 'C') {
      const n = parseInt(params, 10) || 1;
      out += span(' '.repeat(Math.min(n, 200)));
      continue;
    }
    if (cmd !== 'm') continue;
    const codes = params ? params.split(';').map(Number) : [0];
    for (const c of codes) {
      if (c === 0) {
        fg = '';
        bg = '';
        bold = false;
      } else if (c === 1) bold = true;
      else if (c >= 30 && c <= 37)
        fg = (bold ? ansiBright : ansiColors)[c - 30];
      else if (c >= 90 && c <= 97) fg = ansiBright[c - 90];
      else if (c >= 40 && c <= 47) bg = ansiColors[c - 40];
      else if (c >= 100 && c <= 107) bg = ansiBright[c - 100];
    }
  }
  return out + span(text.slice(last));
}

async function collectEntry(entry, out) {
  if (entry.isFile) {
    const f = await new Promise((res, rej) => entry.file(res, rej));
    out.push(f);
  } else if (entry.isDirectory) {
    const reader = entry.createReader();
    const entries = await new Promise((res, rej) =>
      reader.readEntries(res, rej)
    );
    for (const child of entries) await collectEntry(child, out);
  }
}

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
  const files = [];
  for (const item of e.dataTransfer.items) {
    const entry = item.webkitGetAsEntry && item.webkitGetAsEntry();
    if (entry) await collectEntry(entry, files);
    else if (item.kind === 'file') files.push(item.getAsFile());
  }
  if (files.length) scanFiles(files);
});

copyBtn.addEventListener('click', () => {
  if (selected < 0) return;
  navigator.clipboard.writeText(results[selected].comment);
});
saveBtn.addEventListener('click', () => {
  if (selected < 0) return;
  const item = results[selected];
  const base = item.path
    .split(/[\\/]/)
    .pop()
    .replace(/\.[^.]+$/, '');
  const blob = new Blob([item.comment], {
    type: 'text/plain;charset=utf-8',
  });
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = base + '-zipcomment.txt';
  a.click();
  URL.revokeObjectURL(a.href);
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
document.querySelectorAll('#optDupes, #optRaw, .fmt').forEach((el) => {
  el.addEventListener('change', () => {
    if (lastFiles.length) scanFiles(lastFiles);
  });
});
document.addEventListener('keydown', (e) => {
  if (results.length === 0) return;
  if (e.key === 'ArrowDown') {
    e.preventDefault();
    selectItem(Math.min(selected + 1, results.length - 1));
  } else if (e.key === 'ArrowUp') {
    e.preventDefault();
    selectItem(Math.max(selected - 1, 0));
  }
});
