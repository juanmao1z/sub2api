export const MAX_DOCUMENT_BYTES = 25 * 1024 * 1024;
export const MAX_NODES = 200;
export const MAX_EDGES = 600;
export const MAX_TEXT_LENGTH = 50000;
export const MAX_TITLE_LENGTH = 160;
const MAX_MEDIA_DATA_LENGTH = 16 * 1024 * 1024;

const VALID_NODE_TYPES = new Set(['note', 'text', 'image', 'video']);
const VALID_COLORS = new Set(['default', 'amber', 'sky', 'emerald', 'violet', 'rose']);
const VALID_STATUSES = new Set(['idle', 'streaming', 'pending', 'done', 'error']);

const position = value => Number.isFinite(value) && Math.abs(value) <= 200000;
const dimension = (value, min, max) => Number.isFinite(value) && value >= min && value <= max;
const ownKeys = (value, expected) => Object.keys(value).every(key => expected.includes(key));

export function redactSecret(text, secrets = []) {
  let out = String(text ?? '');
  for (const secret of secrets) {
    if (typeof secret === 'string' && secret.length >= 6) {
      out = out.split(secret).join('[redacted]');
    }
  }
  return out;
}

export function sameOriginBase(value, origin) {
  if (!value) return origin;
  const url = new URL(value, origin);
  if (url.origin !== origin || !['http:', 'https:'].includes(url.protocol) ||
      url.username || url.password || url.search || url.hash || url.pathname !== '/') {
    throw new Error('API address must be this site origin');
  }
  return origin;
}

export function safeImageSource(value, secret = '', origin = '') {
  if (typeof value !== 'string' || !value || value.length > MAX_MEDIA_DATA_LENGTH) return false;
  if (secret && (value.includes(secret) || value.includes(encodeURIComponent(secret)))) return false;
  if (/^data:image\/(png|jpeg|jpg|webp|gif);base64,[a-z\d+/]+={0,2}$/i.test(value)) return true;
  if (value.startsWith('blob:')) {
    return origin ? value.startsWith(`blob:${origin}/`) : /^blob:https?:\/\/[^/]+\//.test(value);
  }
  try {
    const url = new URL(value, origin || undefined);
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) return false;
    if (secret && decodeURIComponent(url.href).includes(secret)) return false;
    return true;
  } catch { return false; }
}

export function safeVideoSource(value, secret = '', origin = '') {
  if (typeof value !== 'string' || !value || value.length > MAX_MEDIA_DATA_LENGTH) return false;
  if (secret && (value.includes(secret) || value.includes(encodeURIComponent(secret)))) return false;
  if (/^data:video\/(mp4|webm);base64,[a-z\d+/]+={0,2}$/i.test(value)) return true;
  if (value.startsWith('blob:')) {
    return origin ? value.startsWith(`blob:${origin}/`) : /^blob:https?:\/\/[^/]+\//.test(value);
  }
  try {
    const url = new URL(value, origin || undefined);
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) return false;
    if (secret && decodeURIComponent(url.href).includes(secret)) return false;
    return true;
  } catch { return false; }
}

export function createEmptyBoard({ id = 'board-default', name = 'Default Canvas', view = { x: 400, y: 260, scale: 1 } } = {}) {
  return {
    version: 2,
    id: String(id).slice(0, 64) || 'board-default',
    name: String(name).slice(0, 80) || 'Default Canvas',
    view: {
      x: position(view?.x) ? view.x : 400,
      y: position(view?.y) ? view.y : 260,
      scale: Number.isFinite(view?.scale) && view.scale >= 0.15 && view.scale <= 3 ? view.scale : 1,
    },
    nodes: [],
    edges: [],
  };
}

export function migrateV1Document(input, boardId = 'board-default', boardName = 'Migrated Canvas') {
  const nodes = Array.isArray(input?.nodes) ? input.nodes.map(node => ({
    id: node.id,
    type: node.type,
    x: node.x,
    y: node.y,
    w: node.type === 'image' ? 280 : 260,
    h: node.type === 'image' ? 280 : 140,
    title: '',
    text: node.text || '',
    color: node.type === 'note' ? 'amber' : 'default',
    ...(node.type === 'image' && node.src ? { src: node.src } : {}),
    status: 'done',
  })) : [];
  return {
    version: 2,
    id: boardId,
    name: boardName,
    view: input?.view || { x: 400, y: 260, scale: 1 },
    nodes,
    edges: [],
  };
}

function sanitizeMeta(meta, secrets = []) {
  if (!meta || typeof meta !== 'object' || Array.isArray(meta)) return undefined;
  const out = {};
  for (const key of ['model', 'kind', 'size', 'quality', 'aspectRatio', 'resolution', 'groupName', 'error']) {
    if (typeof meta[key] === 'string' && meta[key]) {
      const cleaned = redactSecret(meta[key], secrets).slice(0, 500);
      if (cleaned) out[key] = cleaned;
    }
  }
  for (const key of ['duration', 'durationMs', 'keyId', 'groupId']) {
    if (Number.isFinite(meta[key])) out[key] = meta[key];
  }
  return Object.keys(out).length ? out : undefined;
}

export function validateDocument(input, secret = '', origin = '') {
  if (!input || typeof input !== 'object' || Array.isArray(input)) {
    throw new Error('Invalid canvas document');
  }
  const secrets = Array.isArray(secret) ? secret : (secret ? [secret] : []);
  if (input.version === 1 && Array.isArray(input.nodes)) {
    input = migrateV1Document(input);
  }
  if (input.version !== 2 || !ownKeys(input, ['version', 'id', 'name', 'view', 'nodes', 'edges']) ||
      !Array.isArray(input.nodes) || input.nodes.length > MAX_NODES) {
    throw new Error('Invalid canvas document');
  }
  const edgesInput = input.edges ?? [];
  if (!Array.isArray(edgesInput) || edgesInput.length > MAX_EDGES) {
    throw new Error('Invalid canvas edges');
  }
  const view = input.view;
  if (!view || typeof view !== 'object' || Array.isArray(view) ||
      !ownKeys(view, ['x', 'y', 'scale']) || !position(view.x) || !position(view.y) ||
      !Number.isFinite(view.scale) || view.scale < 0.15 || view.scale > 3) {
    throw new Error('Invalid canvas view');
  }

  const ids = new Set();
  const nodes = input.nodes.map(raw => {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw) ||
        !ownKeys(raw, ['id', 'type', 'x', 'y', 'w', 'h', 'title', 'text', 'color', 'src', 'mediaId', 'mimeType', 'status', 'requestId', 'meta', 'createdAt']) ||
        typeof raw.id !== 'string' || !/^[a-zA-Z0-9_-]{1,64}$/.test(raw.id) ||
        ids.has(raw.id) || !VALID_NODE_TYPES.has(raw.type) ||
        !position(raw.x) || !position(raw.y)) {
      throw new Error('Invalid or sensitive canvas node');
    }
    const text = typeof raw.text === 'string' ? raw.text : '';
    const title = typeof raw.title === 'string' ? raw.title : '';
    if (text.length > MAX_TEXT_LENGTH || title.length > MAX_TITLE_LENGTH) {
      throw new Error('Node text exceeds limit');
    }
    for (const s of secrets) {
      if (s && (text.includes(s) || title.includes(s))) {
        throw new Error('Sensitive content cannot be stored');
      }
    }
    ids.add(raw.id);

    const defaultW = raw.type === 'image' || raw.type === 'video' ? 300 : 280;
    const defaultH = raw.type === 'image' || raw.type === 'video' ? 280 : 150;
    const w = raw.w === undefined ? defaultW : (dimension(raw.w, 160, 1200) ? Math.round(raw.w) : defaultW);
    const h = raw.h === undefined ? defaultH : (dimension(raw.h, 80, 1600) ? Math.round(raw.h) : defaultH);
    const color = VALID_COLORS.has(raw.color) ? raw.color : (raw.type === 'note' ? 'amber' : 'default');
    const status = VALID_STATUSES.has(raw.status) ? raw.status : 'done';

    const clean = {
      id: raw.id,
      type: raw.type,
      x: Math.round(raw.x),
      y: Math.round(raw.y),
      w,
      h,
      title,
      text,
      color,
      status,
    };

    if (raw.mediaId !== undefined) {
      if (typeof raw.mediaId !== 'string' || !/^[a-zA-Z0-9_-]{1,80}$/.test(raw.mediaId)) {
        throw new Error('Invalid media reference');
      }
      clean.mediaId = raw.mediaId;
    }
    if (typeof raw.mimeType === 'string' && /^[a-z]+\/[a-z0-9.+-]+$/i.test(raw.mimeType)) {
      clean.mimeType = raw.mimeType;
    }
    if (typeof raw.requestId === 'string' && raw.requestId.length <= 160) {
      clean.requestId = raw.requestId;
    }
    if (Number.isFinite(raw.createdAt)) {
      clean.createdAt = raw.createdAt;
    }
    const meta = sanitizeMeta(raw.meta, secrets);
    if (meta) clean.meta = meta;

    if (raw.type === 'image') {
      if (raw.src !== undefined && raw.src !== '') {
        for (const s of secrets) {
          if (!safeImageSource(raw.src, s, origin)) throw new Error('Unsafe image source');
        }
        if (secrets.length === 0 && !safeImageSource(raw.src, '', origin)) throw new Error('Unsafe image source');
        clean.src = raw.src;
      }
    } else if (raw.type === 'video') {
      if (raw.src !== undefined && raw.src !== '') {
        for (const s of secrets) {
          if (!safeVideoSource(raw.src, s, origin)) throw new Error('Unsafe video source');
        }
        if (secrets.length === 0 && !safeVideoSource(raw.src, '', origin)) throw new Error('Unsafe video source');
        clean.src = raw.src;
      }
    } else if (raw.src !== undefined) {
      throw new Error('Unexpected media source on text node');
    }

    return clean;
  });

  const edgeKeys = new Set();
  const edges = [];
  for (const raw of edgesInput) {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw) ||
        !ownKeys(raw, ['id', 'from', 'to', 'label']) ||
        typeof raw.id !== 'string' || !/^[a-zA-Z0-9_-]{1,64}$/.test(raw.id) ||
        typeof raw.from !== 'string' || typeof raw.to !== 'string' ||
        raw.from === raw.to || !ids.has(raw.from) || !ids.has(raw.to)) {
      throw new Error('Invalid canvas edge');
    }
    const pairKey = `${raw.from}->${raw.to}`;
    if (edgeKeys.has(pairKey)) continue;
    if (wouldCreateCycle(edges, raw.from, raw.to)) {
      throw new Error('Cycle detected in canvas edges');
    }
    edgeKeys.add(pairKey);
    edges.push({
      id: raw.id,
      from: raw.from,
      to: raw.to,
      ...(typeof raw.label === 'string' && raw.label ? { label: raw.label.slice(0, 80) } : {}),
    });
  }

  const cleanDoc = {
    version: 2,
    id: typeof input.id === 'string' && /^[a-zA-Z0-9_-]{1,64}$/.test(input.id) ? input.id : 'board-default',
    name: typeof input.name === 'string' && input.name.trim() ? input.name.trim().slice(0, 80) : 'Default Canvas',
    view: { x: view.x, y: view.y, scale: view.scale },
    nodes,
    edges,
  };
  if (new Blob([JSON.stringify(cleanDoc)]).size > MAX_DOCUMENT_BYTES) throw new Error('Canvas is too large');
  return cleanDoc;
}

export function parseDocument(text, secret = '', origin = '') {
  if (typeof text !== 'string' || new Blob([text]).size > MAX_DOCUMENT_BYTES) throw new Error('File exceeds 25 MB');
  return validateDocument(JSON.parse(text), secret, origin);
}

export function wouldCreateCycle(edges, fromId, toId) {
  if (fromId === toId) return true;
  const adj = new Map();
  for (const edge of edges) {
    if (!adj.has(edge.from)) adj.set(edge.from, []);
    adj.get(edge.from).push(edge.to);
  }
  const visited = new Set([toId]);
  const queue = [toId];
  while (queue.length > 0) {
    const current = queue.shift();
    if (current === fromId) return true;
    for (const next of adj.get(current) || []) {
      if (!visited.has(next)) {
        visited.add(next);
        queue.push(next);
      }
    }
  }
  return false;
}

/**
 * Collect upstream connected nodes in topological order (parents before children)
 * for one or more target node IDs.
 */
export function getUpstreamContext(doc, targetIds = [], { includeTargets = false } = {}) {
  const nodeMap = new Map((doc?.nodes || []).map(node => [node.id, node]));
  const incoming = new Map();
  for (const edge of doc?.edges || []) {
    if (!incoming.has(edge.to)) incoming.set(edge.to, []);
    incoming.get(edge.to).push(edge.from);
  }

  const collected = new Map();
  const visiting = new Set();
  function visit(id, depth = 0) {
    if (depth > 12 || !nodeMap.has(id) || visiting.has(id) || collected.has(id)) return;
    visiting.add(id);
    const parents = (incoming.get(id) || [])
      .map(pid => nodeMap.get(pid))
      .filter(Boolean)
      .sort((a, b) => (a.x - b.x) || (a.y - b.y));
    for (const parent of parents) visit(parent.id, depth + 1);
    visiting.delete(id);
    collected.set(id, nodeMap.get(id));
  }

  const targetSet = new Set(targetIds.filter(id => nodeMap.has(id)));
  for (const tid of targetSet) {
    if (includeTargets) {
      visit(tid, 0);
    } else {
      const parents = (incoming.get(tid) || [])
        .map(pid => nodeMap.get(pid))
        .filter(Boolean)
        .sort((a, b) => (a.x - b.x) || (a.y - b.y));
      for (const parent of parents) visit(parent.id, 0);
    }
  }

  const ordered = [...collected.values()];
  const textNodes = ordered.filter(n => (n.type === 'note' || n.type === 'text') && n.text.trim());
  const imageNodes = ordered.filter(n => n.type === 'image');
  const videoNodes = ordered.filter(n => n.type === 'video');
  const combinedPrompt = textNodes.map(n => n.title ? `[${n.title}]\n${n.text.trim()}` : n.text.trim()).join('\n\n');
  return { ordered, textNodes, imageNodes, videoNodes, combinedPrompt };
}

export function classifyModel(modelId = '') {
  const id = String(modelId).trim().toLowerCase();
  if (!id) return 'chat';
  if (id.includes('grok-imagine-video') || id.includes('video')) return 'video';
  if (id.startsWith('gpt-image-') || id === 'grok-imagine' || id === 'grok-imagine-edit' ||
      id.startsWith('grok-imagine-image') || (id.startsWith('gemini-') && (id.endsWith('-image') || id.includes('-image-'))) ||
      id.startsWith('dall-e')) {
    return 'image';
  }
  return 'chat';
}

export function buildChatMessages({ upstreamTextNodes = [], upstreamImageURLs = [], prompt = '', systemPrompt = '' } = {}) {
  const messages = [];
  if (typeof systemPrompt === 'string' && systemPrompt.trim()) {
    messages.push({ role: 'system', content: systemPrompt.trim() });
  }
  const contextParts = upstreamTextNodes
    .map(node => (node.title ? `${node.title}:\n${node.text.trim()}` : node.text.trim()))
    .filter(Boolean);
  const trimmedPrompt = String(prompt || '').trim();
  const fullText = [contextParts.join('\n\n'), trimmedPrompt].filter(Boolean).join('\n\n');
  if (!fullText && upstreamImageURLs.length === 0) {
    throw new Error('Prompt or connected context is required');
  }

  if (upstreamImageURLs.length > 0) {
    const content = [];
    if (fullText) content.push({ type: 'text', text: fullText });
    for (const url of upstreamImageURLs) {
      content.push({ type: 'image_url', image_url: { url } });
    }
    messages.push({ role: 'user', content });
  } else {
    messages.push({ role: 'user', content: fullText });
  }
  return messages;
}

export function buildImageRequestPlan({
  model = 'gpt-image-2',
  prompt = '',
  upstreamImages = [],
  size = 'auto',
  quality = 'auto',
  aspectRatio = '',
  resolution = '',
  n = 1,
} = {}) {
  const cleanModel = String(model || '').trim() || 'gpt-image-2';
  const cleanPrompt = String(prompt || '').trim();
  const count = Math.max(1, Math.min(4, Number(n) || 1));
  const isGrok = cleanModel.toLowerCase().startsWith('grok-imagine');
  const isGPTImage = cleanModel.toLowerCase().startsWith('gpt-image-');
  const isEdit = Array.isArray(upstreamImages) && upstreamImages.length > 0;

  if (isEdit) {
    return {
      endpoint: '/v1/images/edits',
      mode: 'multipart',
      fields: {
        model: cleanModel,
        prompt: cleanPrompt,
        n: String(count),
        ...(!isGrok && size && size !== 'auto' ? { size } : {}),
        ...(isGrok && aspectRatio ? { aspect_ratio: aspectRatio } : {}),
        ...(isGrok && resolution ? { resolution } : {}),
        ...(isGPTImage && quality && quality !== 'auto' ? { quality } : {}),
      },
      imageCount: upstreamImages.length,
    };
  }

  const payload = {
    model: cleanModel,
    prompt: cleanPrompt,
    n: count,
  };
  if (isGrok) {
    if (aspectRatio) payload.aspect_ratio = aspectRatio;
    else if (size && size !== 'auto') payload.size = size;
    if (resolution) payload.resolution = resolution;
  } else {
    if (size && size !== 'auto') payload.size = size;
    if (isGPTImage && quality && quality !== 'auto') payload.quality = quality;
  }
  return {
    endpoint: '/v1/images/generations',
    mode: 'json',
    payload,
    imageCount: 0,
  };
}

export function buildVideoRequestPayload({
  model = 'grok-imagine-video',
  prompt = '',
  upstreamImageDataURL = '',
  duration = 5,
  resolution = '480p',
  aspectRatio = '16:9',
} = {}) {
  const cleanPrompt = String(prompt || '').trim();
  if (!cleanPrompt) throw new Error('Video prompt is required');
  const payload = {
    model: String(model || 'grok-imagine-video').trim(),
    prompt: cleanPrompt,
    duration: Math.max(1, Math.min(15, Number(duration) || 5)),
    resolution: resolution || '480p',
    aspect_ratio: aspectRatio || '16:9',
  };
  if (upstreamImageDataURL) {
    payload.image = { url: upstreamImageDataURL, type: 'image_url' };
  }
  return payload;
}
