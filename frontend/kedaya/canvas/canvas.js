import {
  buildChatMessages,
  classifyModel,
  createEmptyBoard,
  MAX_DOCUMENT_BYTES,
  MAX_NODES,
  parseDocument,
  redactSecret,
  sameOriginBase,
  validateDocument,
  wouldCreateCycle,
  getUpstreamContext,
} from './canvas-core.mjs';
import { CanvasStore, exportBoardAsJSON } from './canvas-store.mjs';
import { CanvasAPI, readAuthState } from './canvas-api.mjs';
import { renderMarkdownSafe } from './canvas-md.mjs';

const $ = id => document.getElementById(id);

// Read and immediately remove sensitive query parameters from location bar.
const params = new URLSearchParams(location.search);
const initialApiKey = params.get('apiKey') || '';
const baseParam = params.get('baseUrl') || '';
const lang = params.get('lang')?.toLowerCase().startsWith('zh') ? 'zh' : 'en';
const themeParam = params.get('theme');
let cleanUrl = true;
try { history.replaceState(null, '', location.pathname); } catch { cleanUrl = false; }

function applyTheme(next) {
  const value = next === 'dark' || next === 'light'
    ? next
    : (localStorage.getItem('theme') === 'dark' ? 'dark' : 'light');
  document.documentElement.dataset.theme = value;
}
applyTheme(themeParam);
document.documentElement.lang = lang === 'zh' ? 'zh-CN' : 'en';

const i18n = {
  en: {
    title: 'Infinite Canvas', addNote: '+ Note', addText: '+ Text', addImage: '+ Image',
    select: 'Select', pan: 'Pan', fit: 'Fit', delete: 'Delete', export: 'Export', import: 'Import',
    newBoard: 'New Board', renameBoard: 'Rename Board', deleteBoard: 'Delete Board',
    generate: 'AI Studio', kindChat: 'Chat', kindImage: 'Image', kindVideo: 'Video',
    model: 'Model', loading: 'Loading models...', modelsFailed: 'Models unavailable',
    customModelPlaceholder: 'Or enter custom model ID (optional)',
    upstreamContext: 'Upstream Context', includeSelected: 'Include selected',
    prompt: 'Prompt', promptPlaceholder: 'Describe what to generate or ask...',
    advancedParams: 'Parameters', systemPrompt: 'System Prompt', temperature: 'Temperature',
    outputTarget: 'Output Target', targetNew: 'Create child node', targetReplace: 'Update selected node',
    streamOutput: 'Stream SSE output', imageSize: 'Size', imageQuality: 'Quality',
    aspectRatio: 'Aspect Ratio', imageCount: 'Count (n)', imageResolution: 'Resolution (Grok)',
    videoDuration: 'Duration', videoResolution: 'Resolution',
    generateButton: 'Generate', cancel: 'Stop', retry: 'Retry',
    editor: 'Inspector', empty: 'Select a node or wire to inspect, edit, or connect.',
    nodeTitle: 'Title', noteColor: 'Color', content: 'Content / Prompt',
    spawnChild: '+ Next Step', expand: 'Preview', duplicate: 'Duplicate', download: 'Download',
    alignLeft: 'Align Left', alignTop: 'Align Top', arrangeRow: 'Tidy Row',
    disconnect: 'Disconnect Wire', copy: 'Copy', copied: 'Copied',
    emptyHintTitle: 'Start Creating on Infinite Canvas',
    emptyHintDesc: 'Add notes, paste/drop images, connect nodes with wires, and generate Chat, Images, or Videos.',
    saved: 'Saved', saving: 'Saving...', noStorage: 'Storage unavailable',
    ready: 'Ready', working: 'Generating...', cancelled: 'Cancelled',
    imported: 'Canvas imported', exported: 'Canvas exported',
    noKey: 'Missing API key', invalidBase: 'API address must be this site origin',
    unsafeUrl: 'Could not remove API key from URL',
    noContextHint: 'None (direct prompt)',
    imageGroupWarn: 'Current key group does not allow image/video generation.',
    switchToGroup: 'Switch / Create Key',
    creatingKey: 'Creating key for group...',
    spawnedPrompt: 'Continue from connected context',
    videoPolling: 'Rendering video',
    multiSelected: 'nodes selected',
  },
  zh: {
    title: '无限画布', addNote: '+ 便笺', addText: '+ 文本', addImage: '+ 图片',
    select: '选择', pan: '平移', fit: '适配', delete: '删除', export: '导出', import: '导入',
    newBoard: '新建画板', renameBoard: '重命名画板', deleteBoard: '删除画板',
    generate: 'AI 创作', kindChat: '对话', kindImage: '图片', kindVideo: '视频',
    model: '模型', loading: '加载模型中...', modelsFailed: '模型加载失败',
    customModelPlaceholder: '或手动输入模型 ID（可选）',
    upstreamContext: '上下文来源', includeSelected: '含当前选中',
    prompt: '提示词', promptPlaceholder: '输入提示词或指令（可结合连线/选中节点上下文）...',
    advancedParams: '参数设置', systemPrompt: '系统提示词', temperature: '温度',
    outputTarget: '输出方式', targetNew: '新建下游节点', targetReplace: '更新选中节点',
    streamOutput: '开启流式输出 (SSE)', imageSize: '尺寸', imageQuality: '质量',
    aspectRatio: '比例 (Grok)', imageCount: '数量 (n)', imageResolution: '清晰度 (Grok)',
    videoDuration: '时长', videoResolution: '分辨率',
    generateButton: '生成', cancel: '停止', retry: '重试',
    editor: '属性与检查器', empty: '点击节点或连线以查看、编辑或派生下游任务。',
    nodeTitle: '标题', noteColor: '便笺配色', content: '内容 / 提示词',
    spawnChild: '+ 派生下游', expand: '大图 / 全文', duplicate: '复制节点', download: '下载',
    alignLeft: '左对齐', alignTop: '顶对齐', arrangeRow: '横向排列',
    disconnect: '断开连线', copy: '复制', copied: '已复制',
    emptyHintTitle: '无限画布创作空间',
    emptyHintDesc: '新建便笺、粘贴或拖入参考图，拖拽端口连线串联对话、生图与视频工作流。',
    saved: '已保存', saving: '保存中...', noStorage: '存储不可用',
    ready: '就绪', working: '生成中...', cancelled: '已停止',
    imported: '已导入画布', exported: '已导出画布',
    noKey: '缺少 API 密钥', invalidBase: 'API 地址必须为本站域名',
    unsafeUrl: '无法从地址栏清理密钥',
    noContextHint: '无（仅使用下方提示词）',
    imageGroupWarn: '当前密钥所在分组未开启生图/视频权限，可切换或新建支持分组的密钥。',
    switchToGroup: '切换 / 创建可用密钥',
    creatingKey: '正在为分组创建画布密钥...',
    spawnedPrompt: '基于上游节点继续创作',
    videoPolling: '视频生成中',
    multiSelected: '个节点已选中',
  },
};
const t = i18n[lang];

for (const el of document.querySelectorAll('[data-i18n]')) el.textContent = t[el.dataset.i18n];
for (const el of document.querySelectorAll('[data-i18n-title]')) el.title = t[el.dataset.i18nTitle];
for (const el of document.querySelectorAll('[data-i18n-placeholder]')) el.placeholder = t[el.dataset.i18nPlaceholder];
document.title = t.title;

const canvasEl = $('canvas');
const worldEl = $('world');
const edgeGroupEl = $('edges-group');
const wireDraftEl = $('wire-draft');
const nodeLayerEl = $('node-layer');
const selectionBoxEl = $('selection-box');
const minimapCanvas = $('minimap-canvas');

let apiOrigin = '';
let userId = null;
let store = null;
let api = null;
let doc = createEmptyBoard();
let boards = [];
let availableKeys = [];
let availableGroups = [];
let activeBilling = null;
let allModels = [];
let activeKind = 'chat';
let selectedIds = new Set();
let selectedEdgeId = null;
let mode = 'select';
let spacePanning = false;
let dragState = null;
let undoStack = [];
let redoStack = [];
let saveTimer = null;
let activeRequest = null;
let modelsController = null;
let nodeEls = new Map();
let modalState = null;

function setStatus(text, isError = false) {
  const el = $('request-status');
  el.textContent = redactSecret(text, api ? api.getSecrets() : [initialApiKey]).slice(0, 320);
  el.classList.toggle('error', isError);
}
function setSaveState(text) { $('save-state').textContent = text; }

function pushUndoSnapshot() {
  undoStack.push(JSON.stringify(doc));
  if (undoStack.length > 50) undoStack.shift();
  redoStack = [];
  updateUndoButtons();
}
function updateUndoButtons() {
  $('undo').disabled = undoStack.length === 0;
  $('redo').disabled = redoStack.length === 0;
}

function queueSave() {
  if (!store) return;
  setSaveState(t.saving);
  clearTimeout(saveTimer);
  saveTimer = setTimeout(async () => {
    try {
      await store.saveBoard(doc, api ? api.getSecrets() : []);
      setSaveState(t.saved);
      await refreshBoardsList();
    } catch (err) {
      setSaveState(`${t.noStorage}: ${err.message}`);
    }
  }, 350);
}

function mutate(recordUndo = true) {
  if (recordUndo) pushUndoSnapshot();
  renderAll();
  queueSave();
}

function getSelectedNodes() {
  return doc.nodes.filter(n => selectedIds.has(n.id));
}

function activeKeyObject() {
  return availableKeys.find(k => k.key === api?.activeApiKey) || null;
}

function activeGroupObject() {
  const keyObj = activeKeyObject();
  if (keyObj?.group) return keyObj.group;
  if (keyObj?.group_id) return availableGroups.find(g => g.id === keyObj.group_id) || null;
  if (activeBilling?.group_name) {
    return availableGroups.find(g => g.name === activeBilling.group_name) || { name: activeBilling.group_name, allow_image_generation: true };
  }
  return null;
}

function updateGroupCapabilityUI() {
  const badge = $('group-badge');
  const warnBox = $('capability-warning');
  const group = activeGroupObject();
  if (group) {
    const caps = [group.platform || 'api'];
    if (group.allow_image_generation) caps.push(group.platform === 'grok' ? 'IMG/VID' : 'IMG');
    badge.textContent = `${group.name} · ${caps.join(' · ')}`;
    badge.classList.toggle('warn', (activeKind === 'image' || activeKind === 'video') && group.allow_image_generation === false);
  } else {
    badge.textContent = api?.activeApiKey ? 'API Key' : '-';
    badge.classList.remove('warn');
  }

  const needsMedia = activeKind === 'image' || activeKind === 'video';
  if (needsMedia && group && group.allow_image_generation === false) {
    warnBox.replaceChildren();
    const msg = document.createElement('span');
    msg.textContent = t.imageGroupWarn;
    warnBox.append(msg);
    const candidateGroup = availableGroups.find(g => g.allow_image_generation && (activeKind !== 'video' || g.platform === 'grok'))
      || availableGroups.find(g => g.allow_image_generation);
    if (candidateGroup) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.textContent = `${t.switchToGroup}: ${candidateGroup.name}`;
      btn.addEventListener('click', () => activateGroup(candidateGroup.id));
      warnBox.append(btn);
    }
    warnBox.hidden = false;
  } else {
    warnBox.hidden = true;
  }
}

function renderCredentialSelectors() {
  const keySelect = $('key-select');
  keySelect.replaceChildren();
  if (availableKeys.length > 0) {
    for (const k of availableKeys) {
      const gName = k.group?.name || availableGroups.find(g => g.id === k.group_id)?.name || 'No Group';
      const opt = new Option(`${k.name} (${gName})`, k.key);
      keySelect.append(opt);
    }
    if (api?.activeApiKey && !availableKeys.some(k => k.key === api.activeApiKey)) {
      keySelect.append(new Option('Current Key', api.activeApiKey));
    }
    keySelect.value = api?.activeApiKey || '';
    keySelect.disabled = false;
  } else {
    keySelect.append(new Option(api?.activeApiKey ? 'Canvas API Key' : t.noKey, api?.activeApiKey || ''));
    keySelect.disabled = true;
  }

  const groupSelect = $('switch-group-select');
  groupSelect.replaceChildren(new Option(lang === 'zh' ? '切换/创建分组密钥…' : 'Switch / New Key…', ''));
  for (const g of availableGroups) {
    const tag = g.allow_image_generation ? (g.platform === 'grok' ? ' [Img/Vid]' : ' [Img]') : '';
    groupSelect.append(new Option(`${g.name} (${g.platform})${tag}`, String(g.id)));
  }
  groupSelect.disabled = availableGroups.length === 0;
  updateGroupCapabilityUI();
}

async function activateGroup(groupId) {
  if (!api || !groupId) return;
  const targetGroup = availableGroups.find(g => g.id === Number(groupId));
  if (!targetGroup) return;
  const existingKey = availableKeys.find(k => k.group_id === targetGroup.id);
  if (existingKey) {
    api.setActiveApiKey(existingKey.key);
    renderCredentialSelectors();
    await refreshModelsAndBilling();
    return;
  }
  setStatus(t.creatingKey);
  try {
    const created = await api.createGroupKey(targetGroup);
    if (!created?.key) throw new Error('Created key has no secret');
    availableKeys.unshift(created);
    api.setActiveApiKey(created.key);
    renderCredentialSelectors();
    await refreshModelsAndBilling();
  } catch (err) {
    setStatus(err.message, true);
  }
}

function populateModelSelect() {
  const select = $('model');
  const previous = select.value;
  const filtered = allModels.filter(id => classifyModel(id) === activeKind);
  const list = filtered.length > 0 ? filtered : allModels;
  if (list.length === 0) {
    select.replaceChildren(new Option(t.modelsFailed, ''));
    select.disabled = true;
    return;
  }
  select.replaceChildren(...list.map(id => new Option(id, id)));
  select.disabled = false;
  if (previous && list.includes(previous)) select.value = previous;
  else if (activeKind === 'image') {
    select.value = list.find(m => m === 'gpt-image-2' || m === 'grok-imagine-image') || list[0];
  } else if (activeKind === 'video') {
    select.value = list.find(m => m === 'grok-imagine-video') || list[0];
  }
}

function setKind(kind) {
  activeKind = kind;
  for (const btn of document.querySelectorAll('.kind-tab')) {
    btn.setAttribute('aria-selected', String(btn.dataset.kind === kind));
  }
  $('params-chat').hidden = kind !== 'chat';
  $('params-image').hidden = kind !== 'image';
  $('params-video').hidden = kind !== 'video';
  populateModelSelect();
  updateGroupCapabilityUI();
  renderContextChips();
}

function effectiveTargetContextIds() {
  const selected = [...selectedIds];
  if (selected.length === 0) return [];
  const includeSelected = $('use-selected-context').checked;
  return selected;
}

function getEffectiveContext() {
  const selected = [...selectedIds];
  if (selected.length === 0) return { ordered: [], textNodes: [], imageNodes: [], videoNodes: [], combinedPrompt: '' };
  return getUpstreamContext(doc, selected, { includeTargets: $('use-selected-context').checked });
}

function renderContextChips() {
  const wrap = $('context-chips');
  wrap.replaceChildren();
  const ctx = getEffectiveContext();
  if (ctx.ordered.length === 0) {
    const empty = document.createElement('span');
    empty.className = 'muted';
    empty.textContent = t.noContextHint;
    wrap.append(empty);
    return;
  }
  for (const node of ctx.ordered) {
    const chip = document.createElement('span');
    chip.className = 'chip';
    chip.textContent = `${node.type.toUpperCase()}: ${(node.title || node.text || node.id).slice(0, 22)}`;
    wrap.append(chip);
  }
}

function renderTransform() {
  worldEl.style.transform = `translate(${doc.view.x}px, ${doc.view.y}px) scale(${doc.view.scale})`;
  const gridStep = Math.max(8, 24 * doc.view.scale);
  canvasEl.style.backgroundSize = `${gridStep}px ${gridStep}px`;
  canvasEl.style.backgroundPosition = `${doc.view.x}px ${doc.view.y}px`;
  $('zoom-label').textContent = `${Math.round(doc.view.scale * 100)}%`;
}

function renderEdges() {
  edgeGroupEl.replaceChildren();
  const nodeMap = new Map(doc.nodes.map(n => [n.id, n]));
  for (const edge of doc.edges) {
    const from = nodeMap.get(edge.from);
    const to = nodeMap.get(edge.to);
    if (!from || !to) continue;
    const x1 = from.x + from.w;
    const y1 = from.y + from.h / 2;
    const x2 = to.x;
    const y2 = to.y + to.h / 2;
    const d = bezierPath(x1, y1, x2, y2);

    const hit = document.createElementNS('http://www.w3.org/2000/svg', 'path');
    hit.setAttribute('d', d);
    hit.setAttribute('class', 'edge-hit');
    hit.dataset.edgeId = edge.id;

    const path = document.createElementNS('http://www.w3.org/2000/svg', 'path');
    path.setAttribute('d', d);
    path.setAttribute('class', `edge-path${selectedEdgeId === edge.id ? ' selected' : ''}`);
    path.setAttribute('marker-end', selectedEdgeId === edge.id ? 'url(#arrow-active)' : 'url(#arrow)');
    path.dataset.edgeId = edge.id;

    edgeGroupEl.append(hit, path);
  }
}

function bezierPath(x1, y1, x2, y2) {
  const dx = Math.max(56, Math.abs(x2 - x1) * 0.45);
  return `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`;
}

async function syncNodeMediaElement(node, mediaEl) {
  const url = await store.resolveNodeURL(node);
  if (!url) return;
  if (mediaEl.getAttribute('src') !== url) {
    mediaEl.src = url;
  }
}

function renderNodes() {
  const keep = new Set();
  for (const node of doc.nodes) {
    keep.add(node.id);
    let el = nodeEls.get(node.id);
    if (!el || el.dataset.type !== node.type) {
      el?.remove();
      el = createNodeElement(node);
      nodeEls.set(node.id, el);
      nodeLayerEl.append(el);
    }
    updateNodeElement(el, node);
  }
  for (const [id, el] of nodeEls.entries()) {
    if (!keep.has(id)) {
      el.remove();
      nodeEls.delete(id);
    }
  }
  $('empty-hint').hidden = doc.nodes.length > 0;
}

function createNodeElement(node) {
  const el = document.createElement('div');
  el.className = `node ${node.type}`;
  el.dataset.id = node.id;
  el.dataset.type = node.type;

  const header = document.createElement('div');
  header.className = 'node-header';

  const left = document.createElement('div');
  left.className = 'node-header-left';
  const badge = document.createElement('span');
  badge.className = 'node-kind';
  badge.textContent = node.type;
  const titleEl = document.createElement('span');
  titleEl.className = 'node-title';
  left.append(badge, titleEl);

  const actions = document.createElement('div');
  actions.className = 'node-header-actions';
  const spawnBtn = document.createElement('button');
  spawnBtn.type = 'button';
  spawnBtn.className = 'node-mini-btn';
  spawnBtn.dataset.action = 'spawn';
  spawnBtn.textContent = '+';
  spawnBtn.title = t.spawnChild;
  const expandBtn = document.createElement('button');
  expandBtn.type = 'button';
  expandBtn.className = 'node-mini-btn';
  expandBtn.dataset.action = 'expand';
  expandBtn.textContent = '⤢';
  expandBtn.title = t.expand;
  actions.append(spawnBtn, expandBtn);

  header.append(left, actions);

  const body = document.createElement('div');
  body.className = 'node-body';

  const portIn = document.createElement('div');
  portIn.className = 'port port-in';
  portIn.dataset.port = 'in';
  portIn.dataset.nodeId = node.id;

  const portOut = document.createElement('div');
  portOut.className = 'port port-out';
  portOut.dataset.port = 'out';
  portOut.dataset.nodeId = node.id;

  const resizer = document.createElement('div');
  resizer.className = 'resize-handle';
  resizer.dataset.resize = 'true';

  el.append(header, body, portIn, portOut, resizer);
  return el;
}

function updateNodeElement(el, node) {
  el.style.left = `${node.x}px`;
  el.style.top = `${node.y}px`;
  el.style.width = `${node.w}px`;
  el.style.height = `${node.h}px`;
  el.classList.toggle('selected', selectedIds.has(node.id));
  if (node.type === 'note') el.dataset.color = node.color || 'amber';
  else delete el.dataset.color;

  const titleEl = el.querySelector('.node-title');
  titleEl.textContent = node.title || node.meta?.model || '';

  const body = el.querySelector('.node-body');
  const signature = `${node.status}|${node.mediaId || ''}|${node.src || ''}|${node.text}`;
  if (el.dataset.renderSig === signature) return;
  el.dataset.renderSig = signature;

  if (node.type === 'image') {
    body.replaceChildren();
    const wrap = document.createElement('div');
    wrap.className = 'node-media-wrap';
    if (node.status === 'error') {
      const pill = document.createElement('span');
      pill.className = 'node-status-pill error';
      pill.textContent = node.meta?.error || 'Error';
      wrap.append(pill);
    } else {
      const img = document.createElement('img');
      img.referrerPolicy = 'no-referrer';
      img.alt = node.text || node.title || 'Image';
      wrap.append(img);
      syncNodeMediaElement(node, img);
    }
    const cap = document.createElement('div');
    cap.className = 'node-caption';
    cap.textContent = node.text || node.meta?.model || '';
    wrap.append(cap);
    body.append(wrap);
    return;
  }

  if (node.type === 'video') {
    body.replaceChildren();
    const wrap = document.createElement('div');
    wrap.className = 'node-media-wrap';
    if (node.status === 'pending') {
      const pill = document.createElement('span');
      pill.className = 'node-status-pill';
      pill.textContent = `${t.videoPolling}...`;
      wrap.append(pill);
    } else if (node.status === 'error') {
      const pill = document.createElement('span');
      pill.className = 'node-status-pill error';
      pill.textContent = node.meta?.error || 'Video failed';
      wrap.append(pill);
    } else {
      const vid = document.createElement('video');
      vid.controls = true;
      vid.loop = true;
      vid.playsInline = true;
      wrap.append(vid);
      syncNodeMediaElement(node, vid);
    }
    const cap = document.createElement('div');
    cap.className = 'node-caption';
    cap.textContent = node.text || node.meta?.model || '';
    wrap.append(cap);
    body.append(wrap);
    return;
  }

  if (node.type === 'text') {
    if (node.status === 'streaming') {
      const plain = document.createElement('div');
      plain.className = 'node-plain';
      plain.textContent = node.text || '...';
      body.replaceChildren(plain);
      body.scrollTop = body.scrollHeight;
    } else {
      renderMarkdownSafe(body, node.text, { copyLabel: t.copy, copiedLabel: t.copied });
    }
    return;
  }

  // Note
  const plain = document.createElement('div');
  plain.className = 'node-plain';
  plain.textContent = node.text;
  body.replaceChildren(plain);
}

function renderInspector() {
  const nodes = getSelectedNodes();
  $('delete').disabled = nodes.length === 0 && !selectedEdgeId;
  $('selection-count').textContent = nodes.length > 1 ? `${nodes.length} ${t.multiSelected}` : '';

  $('editor').hidden = !(nodes.length === 1);
  $('multi-editor').hidden = !(nodes.length > 1);
  $('edge-editor').hidden = !(nodes.length === 0 && selectedEdgeId);
  $('selection-empty').hidden = nodes.length > 0 || !!selectedEdgeId;

  if (nodes.length === 1) {
    const node = nodes[0];
    if (document.activeElement !== $('node-title')) $('node-title').value = node.title || '';
    if (document.activeElement !== $('node-text')) $('node-text').value = node.text || '';
    $('color-row').hidden = node.type !== 'note';
    for (const dot of document.querySelectorAll('.color-dot')) {
      dot.classList.toggle('active', dot.dataset.color === (node.color || 'amber'));
    }
    $('node-download').hidden = !(node.type === 'image' || node.type === 'video');

    const connWrap = $('node-connections');
    connWrap.replaceChildren();
    const incoming = doc.edges.filter(e => e.to === node.id);
    for (const edge of incoming) {
      const src = doc.nodes.find(n => n.id === edge.from);
      if (!src) continue;
      const item = document.createElement('div');
      item.className = 'conn-item';
      const label = document.createElement('span');
      label.textContent = `← ${src.type}: ${(src.title || src.text || src.id).slice(0, 24)}`;
      const rm = document.createElement('button');
      rm.type = 'button';
      rm.className = 'node-mini-btn';
      rm.textContent = '✕';
      rm.addEventListener('click', () => {
        pushUndoSnapshot();
        doc.edges = doc.edges.filter(e => e.id !== edge.id);
        renderAll();
        queueSave();
      });
      item.append(label, rm);
      connWrap.append(item);
    }
  } else if (selectedEdgeId) {
    const edge = doc.edges.find(e => e.id === selectedEdgeId);
    const from = doc.nodes.find(n => n.id === edge?.from);
    const to = doc.nodes.find(n => n.id === edge?.to);
    $('edge-summary').textContent = edge
      ? `${from?.title || from?.type || edge.from} → ${to?.title || to?.type || edge.to}`
      : '';
  }

  renderContextChips();
}

function renderMinimap() {
  const ctx = minimapCanvas.getContext('2d');
  if (!ctx) return;
  const w = minimapCanvas.width;
  const h = minimapCanvas.height;
  ctx.clearRect(0, 0, w, h);

  const dark = document.documentElement.dataset.theme === 'dark';
  ctx.fillStyle = dark ? '#0f172a' : '#f8fafc';
  ctx.fillRect(0, 0, w, h);

  if (doc.nodes.length === 0) return;

  let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
  for (const n of doc.nodes) {
    minX = Math.min(minX, n.x);
    minY = Math.min(minY, n.y);
    maxX = Math.max(maxX, n.x + n.w);
    maxY = Math.max(maxY, n.y + n.h);
  }
  const pad = 120;
  minX -= pad; minY -= pad; maxX += pad; maxY += pad;
  const spanX = Math.max(400, maxX - minX);
  const spanY = Math.max(300, maxY - minY);
  const s = Math.min((w - 8) / spanX, (h - 8) / spanY);
  const ox = (w - spanX * s) / 2 - minX * s;
  const oy = (h - spanY * s) / 2 - minY * s;

  for (const n of doc.nodes) {
    ctx.fillStyle = selectedIds.has(n.id) ? '#38bdf8' : (n.type === 'image' ? '#10b981' : n.type === 'video' ? '#8b5cf6' : '#94a3b8');
    ctx.fillRect(n.x * s + ox, n.y * s + oy, Math.max(4, n.w * s), Math.max(3, n.h * s));
  }

  const vx = (-doc.view.x / doc.view.scale) * s + ox;
  const vy = (-doc.view.y / doc.view.scale) * s + oy;
  const vw = (canvasEl.clientWidth / doc.view.scale) * s;
  const vh = (canvasEl.clientHeight / doc.view.scale) * s;
  ctx.strokeStyle = '#0284c7';
  ctx.lineWidth = 1.5;
  ctx.strokeRect(vx, vy, vw, vh);
}

function renderAll() {
  renderTransform();
  renderEdges();
  renderNodes();
  renderInspector();
  renderMinimap();
}

function findFreePosition(prefX, prefY, w, h) {
  let x = Math.round(prefX);
  let y = Math.round(prefY);
  const pad = 28;
  for (let attempt = 0; attempt < 24; attempt++) {
    const overlaps = doc.nodes.some(n =>
      x < n.x + n.w + pad &&
      x + w + pad > n.x &&
      y < n.y + n.h + pad &&
      y + h + pad > n.y
    );
    if (!overlaps) return { x, y };
    y += Math.max(120, Math.round(h * 0.65) + pad);
  }
  return { x: x + 40, y };
}

function addNode({ type, x, y, w, h, title = '', text = '', color = 'amber', src, mediaId, mimeType, status = 'done', requestId, meta, connectFromIds = [] }) {
  if (doc.nodes.length >= MAX_NODES) throw new Error(`Maximum ${MAX_NODES} nodes`);
  const nodeW = w || (type === 'image' || type === 'video' ? 300 : 280);
  const nodeH = h || (type === 'image' || type === 'video' ? 280 : 160);
  const defaultX = Math.round((canvasEl.clientWidth / 2 - doc.view.x) / doc.view.scale - nodeW / 2);
  const defaultY = Math.round((canvasEl.clientHeight / 2 - doc.view.y) / doc.view.scale - nodeH / 2);
  const placed = findFreePosition(Number.isFinite(x) ? x : defaultX, Number.isFinite(y) ? y : defaultY, nodeW, nodeH);
  const node = {
    id: crypto.randomUUID(),
    type,
    x: placed.x,
    y: placed.y,
    w: nodeW,
    h: nodeH,
    title,
    text,
    color: type === 'note' ? color : 'default',
    ...(src ? { src } : {}),
    ...(mediaId ? { mediaId } : {}),
    ...(mimeType ? { mimeType } : {}),
    status,
    ...(requestId ? { requestId } : {}),
    ...(meta ? { meta } : {}),
    createdAt: Date.now(),
  };
  doc.nodes.push(node);
  for (const fromId of connectFromIds) {
    if (fromId && fromId !== node.id && !wouldCreateCycle(doc.edges, fromId, node.id)) {
      doc.edges.push({ id: crypto.randomUUID(), from: fromId, to: node.id });
    }
  }
  doc = validateDocument(doc, api ? api.getSecrets() : [], location.origin);
  selectedIds = new Set([node.id]);
  selectedEdgeId = null;
  return doc.nodes.find(n => n.id === node.id) || node;
}

function fitView() {
  if (doc.nodes.length === 0) {
    doc.view = { x: canvasEl.clientWidth / 2, y: canvasEl.clientHeight / 2, scale: 1 };
    renderAll();
    queueSave();
    return;
  }
  let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
  for (const n of doc.nodes) {
    minX = Math.min(minX, n.x);
    minY = Math.min(minY, n.y);
    maxX = Math.max(maxX, n.x + n.w);
    maxY = Math.max(maxY, n.y + n.h);
  }
  const pad = 60;
  const bw = Math.max(200, maxX - minX + pad * 2);
  const bh = Math.max(200, maxY - minY + pad * 2);
  const scale = Math.max(0.2, Math.min(1.5, Math.min(canvasEl.clientWidth / bw, canvasEl.clientHeight / bh)));
  const cx = (minX + maxX) / 2;
  const cy = (minY + maxY) / 2;
  doc.view = {
    x: Math.round(canvasEl.clientWidth / 2 - cx * scale),
    y: Math.round(canvasEl.clientHeight / 2 - cy * scale),
    scale: Math.round(scale * 1000) / 1000,
  };
  renderAll();
  queueSave();
}

function zoomAt(factor, px = canvasEl.clientWidth / 2, py = canvasEl.clientHeight / 2) {
  const old = doc.view.scale;
  const scale = Math.max(0.15, Math.min(3, Math.round(old * factor * 1000) / 1000));
  doc.view.x = Math.max(-200000, Math.min(200000, px - (px - doc.view.x) * scale / old));
  doc.view.y = Math.max(-200000, Math.min(200000, py - (py - doc.view.y) * scale / old));
  doc.view.scale = scale;
  renderTransform();
  renderMinimap();
  queueSave();
}

function setMode(next) {
  mode = next;
  $('mode-select').setAttribute('aria-pressed', String(next === 'select'));
  $('mode-pan').setAttribute('aria-pressed', String(next === 'pan'));
  canvasEl.classList.toggle('panning', next === 'pan' || spacePanning);
}

async function deleteSelected() {
  if (selectedEdgeId) {
    pushUndoSnapshot();
    doc.edges = doc.edges.filter(e => e.id !== selectedEdgeId);
    selectedEdgeId = null;
    renderAll();
    queueSave();
    return;
  }
  if (selectedIds.size === 0) return;
  pushUndoSnapshot();
  const removeSet = new Set(selectedIds);
  for (const node of doc.nodes) {
    if (removeSet.has(node.id) && node.mediaId) {
      store?.deleteMedia(node.mediaId);
    }
  }
  doc.nodes = doc.nodes.filter(n => !removeSet.has(n.id));
  doc.edges = doc.edges.filter(e => !removeSet.has(e.from) && !removeSet.has(e.to));
  selectedIds.clear();
  renderAll();
  queueSave();
}

function spawnConnectedChild(parentNode) {
  pushUndoSnapshot();
  const child = addNode({
    type: 'note',
    x: parentNode.x + parentNode.w + 80,
    y: parentNode.y,
    w: 280,
    h: 150,
    title: '',
    text: t.spawnedPrompt,
    color: 'sky',
    connectFromIds: [parentNode.id],
  });
  renderAll();
  queueSave();
  $('node-text').focus();
  $('node-text').select();
  return child;
}

async function openModalForNode(node) {
  const overlay = $('modal-overlay');
  const body = $('modal-body');
  const dlBtn = $('modal-download');
  const copyBtn = $('modal-copy');
  $('modal-title').textContent = node.title || node.meta?.model || node.type.toUpperCase();
  body.replaceChildren();
  modalState = { node };

  if (node.type === 'image') {
    const img = document.createElement('img');
    img.src = await store.resolveNodeURL(node);
    img.alt = node.text || 'Image';
    body.append(img);
    dlBtn.hidden = false;
    copyBtn.hidden = !node.text;
  } else if (node.type === 'video') {
    const vid = document.createElement('video');
    vid.src = await store.resolveNodeURL(node);
    vid.controls = true;
    vid.autoplay = true;
    vid.loop = true;
    body.append(vid);
    dlBtn.hidden = false;
    copyBtn.hidden = !node.text;
  } else {
    renderMarkdownSafe(body, node.text, { copyLabel: t.copy, copiedLabel: t.copied });
    dlBtn.hidden = true;
    copyBtn.hidden = false;
  }
  overlay.hidden = false;
}

async function downloadNodeMedia(node) {
  const url = await store.resolveNodeURL(node);
  if (!url) return;
  const ext = node.type === 'video' ? 'mp4' : (node.mimeType?.split('/')[1] || 'png');
  const a = document.createElement('a');
  a.href = url;
  a.download = `${(node.title || node.type || 'canvas').replace(/[^a-zA-Z0-9_-]+/g, '_')}.${ext}`;
  a.click();
}

function setRequestBusy(busy) {
  $('generate').disabled = busy || !api?.activeApiKey;
  $('cancel').hidden = !busy;
  $('retry').hidden = busy || !$('retry').dataset.available;
}

async function handleGenerate() {
  if (activeRequest || !api) return;
  const model = $('custom-model').value.trim() || $('model').value;
  const prompt = $('prompt').value.trim();
  const ctx = getEffectiveContext();
  if (!model) { setStatus('Choose or enter a model', true); return; }
  if (!prompt && ctx.ordered.length === 0) { setStatus('Enter a prompt or connect upstream nodes', true); return; }

  const controller = new AbortController();
  activeRequest = controller;
  $('retry').dataset.available = '';
  setRequestBusy(true);
  setStatus(t.working);

  const selected = getSelectedNodes();
  const anchor = selected[selected.length - 1];
  const targetX = anchor ? anchor.x + anchor.w + 90 : Math.round((canvasEl.clientWidth / 2 - doc.view.x) / doc.view.scale - 160);
  const targetY = anchor ? anchor.y : Math.round((canvasEl.clientHeight / 2 - doc.view.y) / doc.view.scale - 120);
  const connectFromIds = selected.map(n => n.id);

  try {
    if (activeKind === 'chat') {
      const upstreamImageURLs = [];
      for (const imgNode of ctx.imageNodes.slice(0, 4)) {
        const dataURL = await store.nodeAsDataURL(imgNode);
        if (dataURL) upstreamImageURLs.push(dataURL);
      }
      const messages = buildChatMessages({
        upstreamTextNodes: ctx.textNodes,
        upstreamImageURLs,
        prompt: prompt || (ctx.textNodes.length ? '' : 'Analyze the attached context.'),
        systemPrompt: $('system-prompt').value,
      });

      const replaceSelected = $('chat-target').value === 'replace' && selected.length === 1 && selected[0].type === 'text';
      pushUndoSnapshot();
      const targetNode = replaceSelected
        ? selected[0]
        : addNode({
          type: 'text',
          x: targetX,
          y: targetY,
          w: 360,
          h: 240,
          title: model,
          text: '',
          status: 'streaming',
          meta: { model, kind: 'chat' },
          connectFromIds,
        });
      if (replaceSelected) {
        targetNode.status = 'streaming';
        targetNode.text = '';
        targetNode.meta = { ...(targetNode.meta || {}), model, kind: 'chat' };
      }
      const targetNodeId = targetNode.id;
      const liveTargetNode = () => doc.nodes.find(n => n.id === targetNodeId);
      renderAll();

      let lastPaint = 0;
      const res = await api.streamChatCompletion({
        model,
        messages,
        temperature: Number($('temperature').value),
        stream: $('stream-toggle').checked,
        signal: controller.signal,
        onDelta: (text) => {
          const live = liveTargetNode();
          if (!live) return;
          live.text = text.slice(0, 50000);
          const now = performance.now();
          if (now - lastPaint > 60) {
            lastPaint = now;
            const el = nodeEls.get(live.id);
            if (el) updateNodeElement(el, live);
          }
        },
      });
      const finalNode = liveTargetNode();
      if (finalNode) {
        finalNode.text = res.text.slice(0, 50000);
        finalNode.status = 'done';
      }
      renderAll();
      queueSave();
      setStatus(t.ready);
      return;
    }

    if (activeKind === 'image') {
      const effectivePrompt = prompt || ctx.combinedPrompt;
      if (!effectivePrompt) throw new Error('Image prompt is required');
      const upstreamBlobs = [];
      for (const imgNode of ctx.imageNodes.slice(0, 5)) {
        const blob = await store.nodeAsBlob(imgNode);
        if (blob) upstreamBlobs.push(blob);
      }
      const blobs = await api.generateImages({
        model,
        prompt: effectivePrompt,
        upstreamBlobs,
        size: $('img-size').value,
        quality: $('img-quality').value,
        aspectRatio: $('img-aspect').value,
        resolution: $('img-resolution').value,
        n: Number($('img-n').value) || 1,
        signal: controller.signal,
      });
      pushUndoSnapshot();
      for (let idx = 0; idx < blobs.length; idx++) {
        const blob = blobs[idx];
        const mediaId = crypto.randomUUID();
        await store.saveMedia(mediaId, blob, blob.type || 'image/png');
        addNode({
          type: 'image',
          x: targetX + (idx % 2) * 330,
          y: targetY + Math.floor(idx / 2) * 310,
          w: 300,
          h: 290,
          title: model,
          text: effectivePrompt.slice(0, 400),
          mediaId,
          mimeType: blob.type || 'image/png',
          status: 'done',
          meta: { model, kind: upstreamBlobs.length ? 'image-edit' : 'image' },
          connectFromIds,
        });
      }
      renderAll();
      queueSave();
      setStatus(t.ready);
      return;
    }

    if (activeKind === 'video') {
      const effectivePrompt = prompt || ctx.combinedPrompt;
      if (!effectivePrompt) throw new Error('Video prompt is required');
      let upstreamImageDataURL = '';
      if (ctx.imageNodes.length > 0) {
        upstreamImageDataURL = await store.nodeAsDataURL(ctx.imageNodes[0]);
      }
      const requestId = await api.startVideoGeneration({
        model,
        prompt: effectivePrompt,
        upstreamImageDataURL,
        duration: Number($('vid-duration').value) || 5,
        resolution: $('vid-resolution').value,
        aspectRatio: $('vid-aspect').value,
        signal: controller.signal,
      });

      pushUndoSnapshot();
      const videoNode = addNode({
        type: 'video',
        x: targetX,
        y: targetY,
        w: 340,
        h: 270,
        title: model,
        text: effectivePrompt.slice(0, 400),
        status: 'pending',
        requestId,
        meta: { model, kind: 'video', duration: Number($('vid-duration').value) || 5, resolution: $('vid-resolution').value },
        connectFromIds,
      });
      const videoNodeId = videoNode.id;
      const liveVideoNode = () => doc.nodes.find(n => n.id === videoNodeId);
      renderAll();
      queueSave();

      try {
        const { blob, mimeType } = await api.pollAndDownloadVideo({
          requestId,
          signal: controller.signal,
          onStatus: status => setStatus(`${t.videoPolling}: ${status}`),
        });
        const mediaId = crypto.randomUUID();
        await store.saveMedia(mediaId, blob, mimeType);
        const live = liveVideoNode();
        if (live) {
          live.mediaId = mediaId;
          live.mimeType = mimeType;
          live.status = 'done';
        }
        renderAll();
        queueSave();
        setStatus(t.ready);
      } catch (pollErr) {
        const live = liveVideoNode();
        if (live) {
          live.status = 'error';
          live.meta = { ...(live.meta || {}), error: pollErr.message };
        }
        renderAll();
        queueSave();
        throw pollErr;
      }
    }
  } catch (err) {
    if (controller.signal.aborted) {
      setStatus(t.cancelled);
    } else {
      setStatus(err.message, true);
      $('retry').dataset.available = 'true';
    }
    // Ensure any streaming node settles cleanly.
    for (const node of doc.nodes) {
      if (node.status === 'streaming') {
        node.status = node.text ? 'done' : 'error';
      }
    }
    renderAll();
  } finally {
    if (activeRequest === controller) {
      activeRequest = null;
      setRequestBusy(false);
    }
  }
}

async function importLocalImageFiles(files, clientX, clientY) {
  const imageFiles = [...files].filter(f => /^image\/(png|jpeg|jpg|webp|gif)$/i.test(f.type));
  if (imageFiles.length === 0) return;
  pushUndoSnapshot();
  const rect = canvasEl.getBoundingClientRect();
  const baseX = clientX !== undefined ? (clientX - rect.left - doc.view.x) / doc.view.scale - 140 : undefined;
  const baseY = clientY !== undefined ? (clientY - rect.top - doc.view.y) / doc.view.scale - 140 : undefined;
  for (let i = 0; i < imageFiles.length; i++) {
    const file = imageFiles[i];
    const mediaId = crypto.randomUUID();
    await store.saveMedia(mediaId, file, file.type);
    addNode({
      type: 'image',
      x: baseX !== undefined ? baseX + i * 30 : undefined,
      y: baseY !== undefined ? baseY + i * 30 : undefined,
      w: 280,
      h: 260,
      title: file.name || 'Reference Image',
      text: '',
      mediaId,
      mimeType: file.type,
      status: 'done',
    });
  }
  renderAll();
  queueSave();
}

async function refreshBoardsList() {
  if (!store) return;
  boards = await store.listBoards();
  if (!boards.some(b => b.id === doc.id)) {
    boards.unshift({ id: doc.id, name: doc.name, updatedAt: Date.now(), nodeCount: doc.nodes.length });
  }
  const select = $('board-select');
  select.replaceChildren(...boards.map(b => new Option(`${b.name} (${b.nodeCount ?? 0})`, b.id)));
  select.value = doc.id;
  $('board-delete').disabled = boards.length <= 1;
}

async function switchBoard(boardId) {
  if (!store || boardId === doc.id) return;
  await store.saveBoard(doc, api ? api.getSecrets() : []);
  store.revokeAllURLs();
  nodeEls.clear();
  nodeLayerEl.replaceChildren();
  const next = await store.loadBoard(boardId, api ? api.getSecrets() : []);
  if (!next) return;
  doc = next;
  selectedIds.clear();
  selectedEdgeId = null;
  undoStack = [];
  redoStack = [];
  updateUndoButtons();
  await refreshBoardsList();
  renderAll();
}

async function refreshModelsAndBilling() {
  if (!api?.activeApiKey) return;
  modelsController?.abort();
  const controller = new AbortController();
  modelsController = controller;
  $('model').replaceChildren(new Option(t.loading, ''));
  $('model').disabled = true;
  try {
    const [models, billing] = await Promise.all([
      api.loadModels({ signal: controller.signal }),
      api.loadKeyBilling({ signal: controller.signal }),
    ]);
    if (modelsController !== controller) return;
    allModels = models;
    activeBilling = billing;
    populateModelSelect();
    updateGroupCapabilityUI();
    setStatus(t.ready);
  } catch (err) {
    if (modelsController !== controller || err.name === 'AbortError') return;
    allModels = [];
    populateModelSelect();
    setStatus(`${t.modelsFailed}: ${err.message}`, true);
  } finally {
    if (modelsController === controller) modelsController = null;
  }
}

// Pointer Interactions (Drag, Box Select, Wire Connect, Resize, Pan)
canvasEl.addEventListener('pointerdown', event => {
  if (event.button === 1 || (event.button === 0 && (mode === 'pan' || spacePanning))) {
    dragState = { kind: 'pan', lastX: event.clientX, lastY: event.clientY };
    canvasEl.setPointerCapture(event.pointerId);
    canvasEl.classList.add('dragging');
    return;
  }
  if (event.button !== 0) return;

  const portEl = event.target.closest('.port');
  if (portEl) {
    const nodeId = portEl.dataset.nodeId;
    const node = doc.nodes.find(n => n.id === nodeId);
    if (!node) return;
    const startX = portEl.dataset.port === 'out' ? node.x + node.w : node.x;
    const startY = node.y + node.h / 2;
    dragState = { kind: 'wire', fromId: nodeId, fromPort: portEl.dataset.port, startX, startY };
    wireDraftEl.hidden = false;
    wireDraftEl.setAttribute('d', bezierPath(startX, startY, startX, startY));
    canvasEl.setPointerCapture(event.pointerId);
    return;
  }

  const resizeEl = event.target.closest('[data-resize]');
  if (resizeEl) {
    const nodeEl = resizeEl.closest('.node');
    const node = doc.nodes.find(n => n.id === nodeEl?.dataset.id);
    if (!node) return;
    pushUndoSnapshot();
    dragState = { kind: 'resize', node, startX: event.clientX, startY: event.clientY, startW: node.w, startH: node.h };
    canvasEl.setPointerCapture(event.pointerId);
    return;
  }

  const miniBtn = event.target.closest('.node-mini-btn');
  if (miniBtn) {
    const nodeEl = miniBtn.closest('.node');
    const node = doc.nodes.find(n => n.id === nodeEl?.dataset.id);
    if (!node) return;
    if (miniBtn.dataset.action === 'spawn') spawnConnectedChild(node);
    else if (miniBtn.dataset.action === 'expand') openModalForNode(node);
    return;
  }

  const edgeTarget = event.target.closest('[data-edge-id]');
  if (edgeTarget) {
    selectedIds.clear();
    selectedEdgeId = edgeTarget.dataset.edgeId;
    renderAll();
    return;
  }

  const nodeEl = event.target.closest('.node');
  if (nodeEl) {
    const id = nodeEl.dataset.id;
    const onHeader = !!event.target.closest('.node-header');
    if (event.shiftKey) {
      if (selectedIds.has(id)) selectedIds.delete(id); else selectedIds.add(id);
    } else if (!selectedIds.has(id)) {
      selectedIds = new Set([id]);
    }
    selectedEdgeId = null;
    renderAll();

    // Drag only from header, or anywhere on non-scrollable media/note click-drag.
    if (onHeader || !event.target.closest('.node-body')) {
      pushUndoSnapshot();
      const origins = new Map(getSelectedNodes().map(n => [n.id, { x: n.x, y: n.y }]));
      dragState = { kind: 'move', startX: event.clientX, startY: event.clientY, origins, moved: false };
      canvasEl.setPointerCapture(event.pointerId);
    }
    return;
  }

  // Empty canvas: start marquee box selection
  if (!event.shiftKey) {
    selectedIds.clear();
    selectedEdgeId = null;
    renderAll();
  }
  const rect = canvasEl.getBoundingClientRect();
  dragState = { kind: 'box', startX: event.clientX - rect.left, startY: event.clientY - rect.top };
  selectionBoxEl.style.left = `${dragState.startX}px`;
  selectionBoxEl.style.top = `${dragState.startY}px`;
  selectionBoxEl.style.width = '0px';
  selectionBoxEl.style.height = '0px';
  selectionBoxEl.hidden = false;
  canvasEl.setPointerCapture(event.pointerId);
});

canvasEl.addEventListener('pointermove', event => {
  if (!dragState) return;
  if (dragState.kind === 'pan') {
    doc.view.x += event.clientX - dragState.lastX;
    doc.view.y += event.clientY - dragState.lastY;
    dragState.lastX = event.clientX;
    dragState.lastY = event.clientY;
    renderTransform();
    renderMinimap();
    return;
  }
  if (dragState.kind === 'move') {
    const dx = Math.round((event.clientX - dragState.startX) / doc.view.scale);
    const dy = Math.round((event.clientY - dragState.startY) / doc.view.scale);
    if (Math.abs(dx) > 1 || Math.abs(dy) > 1) dragState.moved = true;
    for (const [id, orig] of dragState.origins.entries()) {
      const node = doc.nodes.find(n => n.id === id);
      if (!node) continue;
      node.x = orig.x + dx;
      node.y = orig.y + dy;
      const el = nodeEls.get(id);
      if (el) { el.style.left = `${node.x}px`; el.style.top = `${node.y}px`; }
    }
    renderEdges();
    renderMinimap();
    return;
  }
  if (dragState.kind === 'resize') {
    const dx = Math.round((event.clientX - dragState.startX) / doc.view.scale);
    const dy = Math.round((event.clientY - dragState.startY) / doc.view.scale);
    dragState.node.w = Math.max(180, Math.min(1200, dragState.startW + dx));
    dragState.node.h = Math.max(100, Math.min(1600, dragState.startH + dy));
    const el = nodeEls.get(dragState.node.id);
    if (el) { el.style.width = `${dragState.node.w}px`; el.style.height = `${dragState.node.h}px`; }
    renderEdges();
    renderMinimap();
    return;
  }
  if (dragState.kind === 'wire') {
    const rect = canvasEl.getBoundingClientRect();
    const wx = (event.clientX - rect.left - doc.view.x) / doc.view.scale;
    const wy = (event.clientY - rect.top - doc.view.y) / doc.view.scale;
    wireDraftEl.setAttribute('d', dragState.fromPort === 'out'
      ? bezierPath(dragState.startX, dragState.startY, wx, wy)
      : bezierPath(wx, wy, dragState.startX, dragState.startY));
    return;
  }
  if (dragState.kind === 'box') {
    const rect = canvasEl.getBoundingClientRect();
    const cx = event.clientX - rect.left;
    const cy = event.clientY - rect.top;
    const left = Math.min(dragState.startX, cx);
    const top = Math.min(dragState.startY, cy);
    const width = Math.abs(cx - dragState.startX);
    const height = Math.abs(cy - dragState.startY);
    selectionBoxEl.style.left = `${left}px`;
    selectionBoxEl.style.top = `${top}px`;
    selectionBoxEl.style.width = `${width}px`;
    selectionBoxEl.style.height = `${height}px`;
    dragState.box = { left, top, width, height };
  }
});

function finishDrag(event) {
  if (!dragState) return;
  const state = dragState;
  dragState = null;
  canvasEl.classList.remove('dragging');
  selectionBoxEl.hidden = true;
  wireDraftEl.hidden = true;

  if (state.kind === 'move' && !state.moved) {
    undoStack.pop();
    updateUndoButtons();
  } else if (state.kind === 'move' || state.kind === 'resize' || state.kind === 'pan') {
    queueSave();
  } else if (state.kind === 'wire' && event) {
    const targetNodeEl = document.elementFromPoint(event.clientX, event.clientY)?.closest('.node');
    const targetId = targetNodeEl?.dataset.id;
    if (targetId && targetId !== state.fromId) {
      const fromId = state.fromPort === 'out' ? state.fromId : targetId;
      const toId = state.fromPort === 'out' ? targetId : state.fromId;
      if (!wouldCreateCycle(doc.edges, fromId, toId) && !doc.edges.some(e => e.from === fromId && e.to === toId)) {
        pushUndoSnapshot();
        doc.edges.push({ id: crypto.randomUUID(), from: fromId, to: toId });
        renderAll();
        queueSave();
      } else {
        setStatus('Cannot create duplicate or cyclic connection', true);
      }
    }
  } else if (state.kind === 'box' && state.box && state.box.width > 6 && state.box.height > 6) {
    const x1 = (state.box.left - doc.view.x) / doc.view.scale;
    const y1 = (state.box.top - doc.view.y) / doc.view.scale;
    const x2 = (state.box.left + state.box.width - doc.view.x) / doc.view.scale;
    const y2 = (state.box.top + state.box.height - doc.view.y) / doc.view.scale;
    for (const node of doc.nodes) {
      if (node.x < x2 && node.x + node.w > x1 && node.y < y2 && node.y + node.h > y1) {
        selectedIds.add(node.id);
      }
    }
    renderAll();
  }
}

canvasEl.addEventListener('pointerup', finishDrag);
canvasEl.addEventListener('pointercancel', finishDrag);
canvasEl.addEventListener('dblclick', event => {
  const nodeEl = event.target.closest('.node');
  if (!nodeEl) return;
  const node = doc.nodes.find(n => n.id === nodeEl.dataset.id);
  if (node) openModalForNode(node);
});

canvasEl.addEventListener('wheel', event => {
  event.preventDefault();
  const rect = canvasEl.getBoundingClientRect();
  if (event.ctrlKey || event.metaKey || !event.shiftKey) {
    zoomAt(event.deltaY < 0 ? 1.1 : 1 / 1.1, event.clientX - rect.left, event.clientY - rect.top);
  } else {
    doc.view.x -= event.deltaX;
    doc.view.y -= event.deltaY;
    renderTransform();
    renderMinimap();
  }
}, { passive: false });

canvasEl.addEventListener('dragover', event => { event.preventDefault(); });
canvasEl.addEventListener('drop', event => {
  event.preventDefault();
  if (event.dataTransfer?.files?.length) {
    importLocalImageFiles(event.dataTransfer.files, event.clientX, event.clientY);
  }
});

minimapCanvas.addEventListener('pointerdown', event => {
  if (doc.nodes.length === 0) return;
  const rect = minimapCanvas.getBoundingClientRect();
  const mx = event.clientX - rect.left;
  const my = event.clientY - rect.top;
  let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
  for (const n of doc.nodes) {
    minX = Math.min(minX, n.x); minY = Math.min(minY, n.y);
    maxX = Math.max(maxX, n.x + n.w); maxY = Math.max(maxY, n.y + n.h);
  }
  const pad = 120;
  minX -= pad; minY -= pad; maxX += pad; maxY += pad;
  const spanX = Math.max(400, maxX - minX);
  const spanY = Math.max(300, maxY - minY);
  const s = Math.min((minimapCanvas.width - 8) / spanX, (minimapCanvas.height - 8) / spanY);
  const ox = (minimapCanvas.width - spanX * s) / 2 - minX * s;
  const oy = (minimapCanvas.height - spanY * s) / 2 - minY * s;
  const worldX = (mx - ox) / s;
  const worldY = (my - oy) / s;
  doc.view.x = Math.round(canvasEl.clientWidth / 2 - worldX * doc.view.scale);
  doc.view.y = Math.round(canvasEl.clientHeight / 2 - worldY * doc.view.scale);
  renderTransform();
  renderMinimap();
});

document.addEventListener('paste', event => {
  if (event.target.closest('input, textarea, select')) return;
  const files = [...(event.clipboardData?.items || [])]
    .filter(item => item.kind === 'file' && item.type.startsWith('image/'))
    .map(item => item.getAsFile())
    .filter(Boolean);
  if (files.length > 0) importLocalImageFiles(files);
});

document.addEventListener('keydown', event => {
  if (event.key === 'Escape') {
    if (!$('modal-overlay').hidden) { $('modal-overlay').hidden = true; return; }
    selectedIds.clear();
    selectedEdgeId = null;
    renderAll();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault();
    handleGenerate();
    return;
  }
  if (event.target.closest('input, textarea, select')) return;

  if (event.code === 'Space') {
    spacePanning = true;
    canvasEl.classList.add('panning');
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'z') {
    event.preventDefault();
    if (event.shiftKey) $('redo').click(); else $('undo').click();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'y') {
    event.preventDefault();
    $('redo').click();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'd' && selectedIds.size === 1) {
    event.preventDefault();
    $('node-duplicate').click();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key === '0') {
    event.preventDefault();
    fitView();
    return;
  }
  if (event.key === 'Delete' || event.key === 'Backspace') {
    event.preventDefault();
    deleteSelected();
    return;
  }
  if (!event.ctrlKey && !event.metaKey && !event.altKey) {
    if (event.key.toLowerCase() === 'v') setMode('select');
    else if (event.key.toLowerCase() === 'h') setMode('pan');
  }
});

document.addEventListener('keyup', event => {
  if (event.code === 'Space') {
    spacePanning = false;
    canvasEl.classList.toggle('panning', mode === 'pan');
  }
});

// UI Wiring
$('add-note').onclick = () => {
  pushUndoSnapshot();
  addNode({ type: 'note', title: lang === 'zh' ? '便笺' : 'Note', text: lang === 'zh' ? '输入提示词或笔记...' : 'Write prompt or note...', color: 'amber' });
  renderAll();
  queueSave();
};
$('add-text').onclick = () => {
  pushUndoSnapshot();
  addNode({ type: 'text', title: lang === 'zh' ? '文本节点' : 'Text', text: '' });
  renderAll();
  queueSave();
};
$('add-image').onclick = () => $('image-file').click();
$('image-file').onchange = e => {
  if (e.target.files?.length) importLocalImageFiles(e.target.files);
  e.target.value = '';
};
$('mode-select').onclick = () => setMode('select');
$('mode-pan').onclick = () => setMode('pan');
$('fit-view').onclick = fitView;
$('home').onclick = () => { doc.view = { x: canvasEl.clientWidth / 2, y: canvasEl.clientHeight / 2, scale: 1 }; renderAll(); queueSave(); };
$('zoom-in').onclick = () => zoomAt(1.2);
$('zoom-out').onclick = () => zoomAt(1 / 1.2);
$('delete').onclick = deleteSelected;

$('undo').onclick = () => {
  if (undoStack.length === 0) return;
  redoStack.push(JSON.stringify(doc));
  doc = validateDocument(JSON.parse(undoStack.pop()), api ? api.getSecrets() : [], location.origin);
  selectedIds.clear();
  selectedEdgeId = null;
  updateUndoButtons();
  renderAll();
  queueSave();
};
$('redo').onclick = () => {
  if (redoStack.length === 0) return;
  undoStack.push(JSON.stringify(doc));
  doc = validateDocument(JSON.parse(redoStack.pop()), api ? api.getSecrets() : [], location.origin);
  selectedIds.clear();
  selectedEdgeId = null;
  updateUndoButtons();
  renderAll();
  queueSave();
};

$('node-title').oninput = () => {
  const nodes = getSelectedNodes();
  if (nodes.length !== 1) return;
  nodes[0].title = $('node-title').value.slice(0, 160);
  const el = nodeEls.get(nodes[0].id);
  if (el) updateNodeElement(el, nodes[0]);
  queueSave();
};
$('node-text').oninput = () => {
  const nodes = getSelectedNodes();
  if (nodes.length !== 1) return;
  const secrets = api ? api.getSecrets() : [];
  for (const s of secrets) {
    if (s && $('node-text').value.includes(s)) {
      $('node-text').value = nodes[0].text;
      setStatus('Sensitive content cannot be saved', true);
      return;
    }
  }
  nodes[0].text = $('node-text').value.slice(0, 50000);
  const el = nodeEls.get(nodes[0].id);
  if (el) updateNodeElement(el, nodes[0]);
  renderContextChips();
  queueSave();
};

for (const dot of document.querySelectorAll('.color-dot')) {
  dot.onclick = () => {
    const nodes = getSelectedNodes();
    if (nodes.length !== 1 || nodes[0].type !== 'note') return;
    pushUndoSnapshot();
    nodes[0].color = dot.dataset.color;
    renderAll();
    queueSave();
  };
}

$('node-spawn').onclick = () => {
  const nodes = getSelectedNodes();
  if (nodes.length === 1) spawnConnectedChild(nodes[0]);
};
$('node-expand').onclick = () => {
  const nodes = getSelectedNodes();
  if (nodes.length === 1) openModalForNode(nodes[0]);
};
$('node-duplicate').onclick = () => {
  const nodes = getSelectedNodes();
  if (nodes.length !== 1) return;
  const src = nodes[0];
  pushUndoSnapshot();
  addNode({
    type: src.type,
    x: src.x + 40,
    y: src.y + 40,
    w: src.w,
    h: src.h,
    title: src.title ? `${src.title} (Copy)` : '',
    text: src.text,
    color: src.color,
    src: src.src,
    mediaId: src.mediaId,
    mimeType: src.mimeType,
    status: src.status,
  });
  renderAll();
  queueSave();
};
$('node-download').onclick = () => {
  const nodes = getSelectedNodes();
  if (nodes.length === 1) downloadNodeMedia(nodes[0]);
};

$('align-left').onclick = () => {
  const nodes = getSelectedNodes();
  if (nodes.length < 2) return;
  pushUndoSnapshot();
  const minX = Math.min(...nodes.map(n => n.x));
  for (const n of nodes) n.x = minX;
  renderAll();
  queueSave();
};
$('align-top').onclick = () => {
  const nodes = getSelectedNodes();
  if (nodes.length < 2) return;
  pushUndoSnapshot();
  const minY = Math.min(...nodes.map(n => n.y));
  for (const n of nodes) n.y = minY;
  renderAll();
  queueSave();
};
$('arrange-row').onclick = () => {
  const nodes = getSelectedNodes().sort((a, b) => a.x - b.x);
  if (nodes.length < 2) return;
  pushUndoSnapshot();
  let cursorX = nodes[0].x;
  const baseY = nodes[0].y;
  for (const n of nodes) {
    n.x = cursorX;
    n.y = baseY;
    cursorX += n.w + 36;
  }
  renderAll();
  queueSave();
};
$('edge-delete').onclick = deleteSelected;

for (const tab of document.querySelectorAll('.kind-tab')) {
  tab.onclick = () => setKind(tab.dataset.kind);
}
$('use-selected-context').onchange = renderContextChips;
$('reload-models').onclick = refreshModelsAndBilling;
$('generate').onclick = handleGenerate;
$('retry').onclick = handleGenerate;
$('cancel').onclick = () => activeRequest?.abort();

$('key-select').onchange = async () => {
  const nextKey = $('key-select').value;
  if (!nextKey || !api) return;
  api.setActiveApiKey(nextKey);
  renderCredentialSelectors();
  await refreshModelsAndBilling();
};
$('switch-group-select').onchange = async () => {
  const gid = $('switch-group-select').value;
  $('switch-group-select').value = '';
  if (gid) await activateGroup(Number(gid));
};

$('board-select').onchange = () => switchBoard($('board-select').value);
$('board-new').onclick = async () => {
  const name = window.prompt(lang === 'zh' ? '新画板名称' : 'New board name', `Canvas ${boards.length + 1}`);
  if (!name || !name.trim()) return;
  await store.saveBoard(doc, api.getSecrets());
  store.revokeAllURLs();
  nodeEls.clear();
  nodeLayerEl.replaceChildren();
  doc = createEmptyBoard({ id: `board-${crypto.randomUUID().slice(0, 8)}`, name: name.trim(), view: { x: canvasEl.clientWidth / 2, y: canvasEl.clientHeight / 2, scale: 1 } });
  await store.saveBoard(doc, api.getSecrets());
  selectedIds.clear();
  selectedEdgeId = null;
  undoStack = [];
  redoStack = [];
  updateUndoButtons();
  await refreshBoardsList();
  renderAll();
};
$('board-rename').onclick = async () => {
  const name = window.prompt(lang === 'zh' ? '重命名画板' : 'Rename board', doc.name);
  if (!name || !name.trim()) return;
  doc.name = name.trim().slice(0, 80);
  await store.saveBoard(doc, api.getSecrets());
  await refreshBoardsList();
};
$('board-delete').onclick = async () => {
  if (boards.length <= 1) return;
  if (!window.confirm(lang === 'zh' ? `确定删除画板「${doc.name}」？` : `Delete board "${doc.name}"?`)) return;
  const oldId = doc.id;
  await store.deleteBoard(oldId);
  const remaining = await store.listBoards();
  const nextId = remaining[0]?.id;
  if (nextId) {
    doc = await store.loadBoard(nextId, api.getSecrets()) || createEmptyBoard();
  }
  store.revokeAllURLs();
  nodeEls.clear();
  nodeLayerEl.replaceChildren();
  selectedIds.clear();
  selectedEdgeId = null;
  await refreshBoardsList();
  renderAll();
};

$('export').onclick = async () => {
  try {
    const { json, skipped } = await exportBoardAsJSON(store, doc, api ? api.getSecrets() : []);
    const blob = new Blob([json], { type: 'application/json' });
    if (blob.size > MAX_DOCUMENT_BYTES) throw new Error('Export exceeds 25 MB');
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = `${doc.name.replace(/[^a-zA-Z0-9_-]+/g, '_') || 'canvas'}.canvas.json`;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 60000);
    setStatus(skipped.length ? `${t.exported} (skipped large media: ${skipped.join(', ')})` : t.exported);
  } catch (err) {
    setStatus(err.message, true);
  }
};
$('import').onclick = () => $('file').click();
$('file').onchange = async e => {
  const file = e.target.files?.[0];
  e.target.value = '';
  if (!file) return;
  try {
    const imported = parseDocument(await file.text(), api ? api.getSecrets() : [], location.origin);
    if (!window.confirm(lang === 'zh' ? '导入将替换当前画板内容，确认继续？' : 'Replace current board with imported canvas?')) return;
    pushUndoSnapshot();
    for (const node of imported.nodes) {
      if ((node.type === 'image' || node.type === 'video') && typeof node.src === 'string' && node.src.startsWith('data:')) {
        const res = await fetch(node.src);
        const blob = await res.blob();
        const mediaId = crypto.randomUUID();
        await store.saveMedia(mediaId, blob, blob.type);
        node.mediaId = mediaId;
        node.mimeType = blob.type;
        delete node.src;
      }
    }
    imported.id = doc.id;
    doc = imported;
    selectedIds.clear();
    selectedEdgeId = null;
    nodeEls.clear();
    nodeLayerEl.replaceChildren();
    renderAll();
    await store.saveBoard(doc, api ? api.getSecrets() : []);
    await refreshBoardsList();
    setStatus(t.imported);
  } catch (err) {
    setStatus(err.message, true);
  }
};

$('modal-close').onclick = () => { $('modal-overlay').hidden = true; };
$('modal-overlay').onclick = e => { if (e.target === $('modal-overlay')) $('modal-overlay').hidden = true; };
$('modal-copy').onclick = async () => {
  if (!modalState?.node?.text) return;
  try {
    await navigator.clipboard.writeText(modalState.node.text);
    $('modal-copy').textContent = t.copied;
    setTimeout(() => { $('modal-copy').textContent = t.copy; }, 1200);
  } catch { /* ignore */ }
};
$('modal-download').onclick = () => { if (modalState?.node) downloadNodeMedia(modalState.node); };

function checkSession() {
  const current = readAuthState();
  if (current.userId === userId) return;
  activeRequest?.abort();
  modelsController?.abort();
  clearTimeout(saveTimer);
  store?.revokeAllURLs();
  api?.setActiveApiKey('');
  doc = createEmptyBoard();
  selectedIds.clear();
  selectedEdgeId = null;
  nodeEls.clear();
  nodeLayerEl.replaceChildren();
  renderAll();
  setRequestBusy(false);
  setSaveState(t.noStorage);
  setStatus('User changed; reload the canvas', true);
}

window.addEventListener('storage', e => {
  if (e.key === 'theme') applyTheme(null);
  if (e.key === 'auth_user' || e.key === null) checkSession();
});
window.addEventListener('focus', checkSession);
window.addEventListener('pagehide', () => {
  activeRequest?.abort();
  modelsController?.abort();
  clearTimeout(saveTimer);
  store?.revokeAllURLs();
});

async function initialize() {
  if (!cleanUrl) { setStatus(t.unsafeUrl, true); setRequestBusy(false); return; }
  try { apiOrigin = sameOriginBase(baseParam, location.origin); }
  catch { setStatus(t.invalidBase, true); setRequestBusy(false); return; }

  const auth = readAuthState();
  userId = auth.userId;

  let userHash = 'anon';
  if (userId !== null && crypto?.subtle) {
    const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(`sub2api-canvas-v2\u0000${userId}`));
    userHash = Array.from(new Uint8Array(digest), b => b.toString(16).padStart(2, '0')).join('');
  }

  store = new CanvasStore({ userHash, origin: location.origin });
  api = new CanvasAPI({
    apiOrigin,
    initialApiKey,
    expectedUserId: userId,
    onSessionInvalid: checkSession,
  });

  if (!initialApiKey) {
    setStatus(t.noKey, true);
  }

  doc = await store.ensureInitialBoard(initialApiKey, userId, api.getSecrets());
  await refreshBoardsList();
  renderAll();
  setKind('chat');
  setRequestBusy(false);

  // Discover all user keys & groups (non-blocking fallback if token absent).
  try {
    const discovered = await api.discoverKeysAndGroups();
    availableKeys = discovered.keys;
    availableGroups = discovered.groups;
    if (!api.activeApiKey && availableKeys[0]?.key) {
      api.setActiveApiKey(availableKeys[0].key);
    }
  } catch { /* fallback to initialApiKey */ }

  renderCredentialSelectors();
  if (api.activeApiKey) {
    await refreshModelsAndBilling();
  }
}

initialize();
