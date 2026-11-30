import {
  buildChatMessages,
  buildImageRequestPlan,
  buildVideoRequestPayload,
  MAX_DOCUMENT_BYTES,
  redactSecret,
  safeImageSource,
  safeVideoSource,
} from './canvas-core.mjs';
import { dataURLToBlob } from './canvas-store.mjs';

export function readAuthState() {
  try {
    const rawUser = localStorage.getItem('auth_user');
    const user = JSON.parse(rawUser || 'null');
    const userId = user?.id === undefined || user?.id === null ? null : String(user.id);
    const token = localStorage.getItem('auth_token') || '';
    return { userId, token };
  } catch {
    return { userId: null, token: '' };
  }
}

export class CanvasAPI {
  constructor({ apiOrigin, initialApiKey = '', expectedUserId = null, onSessionInvalid = null } = {}) {
    this.apiOrigin = apiOrigin;
    this.activeApiKey = initialApiKey;
    this.expectedUserId = expectedUserId;
    this.onSessionInvalid = onSessionInvalid;
  }

  getSecrets() {
    const { token } = readAuthState();
    return [this.activeApiKey, token].filter(Boolean);
  }

  ensureSession() {
    const { userId, token } = readAuthState();
    if (userId !== this.expectedUserId) {
      this.onSessionInvalid?.();
      throw new Error('Authenticated user changed; reload the canvas');
    }
    return { userId, token };
  }

  setActiveApiKey(key) {
    this.activeApiKey = String(key || '');
  }

  async callUserAPI(path, { method = 'GET', body = null, signal } = {}) {
    const { token } = this.ensureSession();
    if (!token) throw new Error('Web session token unavailable');
    const headers = { Authorization: `Bearer ${token}` };
    if (body !== null) headers['Content-Type'] = 'application/json';
    const resp = await fetch(`${this.apiOrigin}${path}`, {
      method,
      signal,
      redirect: 'error',
      credentials: 'omit',
      referrerPolicy: 'no-referrer',
      headers,
      ...(body !== null ? { body: JSON.stringify(body) } : {}),
    });
    const text = await resp.text();
    let json;
    try { json = JSON.parse(text); } catch { throw new Error(`HTTP ${resp.status}`); }
    if (!resp.ok || (json && json.code && json.code !== 0 && json.message && resp.status >= 400)) {
      throw new Error(redactSecret(json?.message || json?.detail || `HTTP ${resp.status}`, this.getSecrets()));
    }
    return json?.data !== undefined ? json.data : json;
  }

  async discoverKeysAndGroups({ signal } = {}) {
    const { token } = this.ensureSession();
    if (!token) return { keys: [], groups: [] };
    const [keysResp, groupsResp] = await Promise.all([
      this.callUserAPI('/api/v1/keys?page=1&page_size=100', { signal }),
      this.callUserAPI('/api/v1/groups/available', { signal }),
    ]);
    const rawKeys = Array.isArray(keysResp?.items) ? keysResp.items : [];
    const keys = rawKeys.filter(k =>
      k && k.status === 'active' && k.key &&
      (!k.expires_at || new Date(k.expires_at).getTime() > Date.now()) &&
      !(k.quota > 0 && k.quota_used >= k.quota)
    );
    const groups = (Array.isArray(groupsResp) ? groupsResp : []).filter(g => g && g.status === 'active');
    return { keys, groups };
  }

  async createGroupKey(group, { signal } = {}) {
    const payload = {
      name: `Canvas - ${group.name}`.slice(0, 80),
      group_id: group.id,
    };
    const { token } = this.ensureSession();
    if (!token) throw new Error('Web session token unavailable');
    const resp = await fetch(`${this.apiOrigin}/api/v1/keys`, {
      method: 'POST',
      signal,
      redirect: 'error',
      credentials: 'omit',
      referrerPolicy: 'no-referrer',
      headers: {
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json',
        'Idempotency-Key': crypto.randomUUID(),
      },
      body: JSON.stringify(payload),
    });
    const json = await resp.json();
    if (!resp.ok) {
      throw new Error(redactSecret(json?.message || json?.detail || `HTTP ${resp.status}`, this.getSecrets()));
    }
    return json?.data !== undefined ? json.data : json;
  }

  async fetchGatewayJSON(path, { method = 'GET', body = undefined, headers = {}, signal } = {}) {
    this.ensureSession();
    if (!this.activeApiKey) throw new Error('Missing API key');
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const finalHeaders = {
      Authorization: `Bearer ${this.activeApiKey}`,
      ...(!isFormData && body !== undefined ? { 'Content-Type': 'application/json' } : {}),
      ...headers,
    };
    const resp = await fetch(`${this.apiOrigin}${path}`, {
      method,
      signal,
      redirect: 'error',
      credentials: 'omit',
      referrerPolicy: 'no-referrer',
      headers: finalHeaders,
      body: isFormData ? body : (body !== undefined ? JSON.stringify(body) : undefined),
    });
    const text = await resp.text();
    if (text.length > MAX_DOCUMENT_BYTES) throw new Error('Response too large');
    let data;
    try { data = JSON.parse(text); } catch {
      throw new Error(redactSecret(`Invalid API response (${resp.status})`, this.getSecrets()));
    }
    if (!resp.ok) {
      const msg = data?.error?.message || data?.message || data?.detail || `HTTP ${resp.status}`;
      throw new Error(redactSecret(`HTTP ${resp.status}: ${msg}`, this.getSecrets()));
    }
    return data;
  }

  async loadModels({ signal } = {}) {
    const result = await this.fetchGatewayJSON('/v1/models', { signal });
    const list = result?.data;
    if (!Array.isArray(list)) throw new Error('Invalid model list');
    return [...new Set(list.map(item => item?.id).filter(id => typeof id === 'string' && id.length > 0 && id.length <= 200))];
  }

  async loadKeyBilling({ signal } = {}) {
    try {
      return await this.fetchGatewayJSON('/v1/sub2api/billing?include=group', { signal });
    } catch {
      return null;
    }
  }

  async streamChatCompletion({ model, messages, temperature = 0.7, stream = true, signal, onDelta }) {
    this.ensureSession();
    if (!this.activeApiKey) throw new Error('Missing API key');

    const payload = {
      model,
      messages,
      stream: Boolean(stream),
      ...(Number.isFinite(temperature) ? { temperature } : {}),
    };

    const resp = await fetch(`${this.apiOrigin}/v1/chat/completions`, {
      method: 'POST',
      signal,
      redirect: 'error',
      credentials: 'omit',
      referrerPolicy: 'no-referrer',
      headers: {
        Authorization: `Bearer ${this.activeApiKey}`,
        'Content-Type': 'application/json',
        Accept: stream ? 'text/event-stream, application/json' : 'application/json',
      },
      body: JSON.stringify(payload),
    });

    const contentType = (resp.headers.get('content-type') || '').toLowerCase();
    if (!resp.ok) {
      const errText = await resp.text();
      let errMsg = `HTTP ${resp.status}`;
      try {
        const parsed = JSON.parse(errText);
        errMsg = `HTTP ${resp.status}: ${parsed?.error?.message || parsed?.message || errMsg}`;
      } catch {
        if (errText) errMsg = `HTTP ${resp.status}: ${errText.slice(0, 240)}`;
      }
      throw new Error(redactSecret(errMsg, this.getSecrets()));
    }

    if (!stream || !contentType.includes('text/event-stream') || !resp.body) {
      const json = await resp.json();
      const text = extractMessageText(json?.choices?.[0]?.message) || json?.output_text || '';
      if (!text.trim()) throw new Error('No text returned');
      onDelta?.(text, '');
      return { text, usage: json?.usage || null };
    }

    const reader = resp.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    let fullText = '';
    let reasoning = '';
    let usage = null;

    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split(/\r?\n/);
      buffer = lines.pop() || '';
      for (const line of lines) {
        if (!line.startsWith('data:')) continue;
        const raw = line.slice(5).trim();
        if (!raw || raw === '[DONE]') continue;
        let evt;
        try { evt = JSON.parse(raw); } catch { continue; }
        if (evt?.error?.message) {
          throw new Error(redactSecret(evt.error.message, this.getSecrets()));
        }
        if (evt?.usage) usage = evt.usage;
        const choice = evt?.choices?.[0];
        const delta = choice?.delta;
        if (delta) {
          if (typeof delta.reasoning_content === 'string' && delta.reasoning_content) {
            reasoning += delta.reasoning_content;
          }
          const chunk = extractMessageText(delta);
          if (chunk) {
            fullText += chunk;
            onDelta?.(fullText, reasoning);
          }
        } else if (choice?.message) {
          const msg = extractMessageText(choice.message);
          if (msg) {
            fullText = msg;
            onDelta?.(fullText, reasoning);
          }
        }
      }
    }

    if (!fullText.trim()) {
      if (reasoning.trim()) {
        fullText = reasoning.trim();
        onDelta?.(fullText, '');
      } else {
        throw new Error('No text returned from stream');
      }
    }
    return { text: fullText, reasoning, usage };
  }

  async generateImages({ model, prompt, upstreamBlobs = [], size, quality, aspectRatio, resolution, n = 1, signal }) {
    const plan = buildImageRequestPlan({
      model,
      prompt,
      upstreamImages: upstreamBlobs,
      size,
      quality,
      aspectRatio,
      resolution,
      n,
    });

    let body;
    if (plan.mode === 'multipart') {
      const fd = new FormData();
      for (const [k, v] of Object.entries(plan.fields)) {
        fd.append(k, v);
      }
      upstreamBlobs.forEach((blob, idx) => {
        const ext = (blob.type || 'image/png').split('/')[1] || 'png';
        const fieldName = upstreamBlobs.length === 1 ? 'image' : 'image[]';
        fd.append(fieldName, blob, `ref-${idx + 1}.${ext}`);
      });
      body = fd;
    } else {
      body = plan.payload;
    }

    const result = await this.fetchGatewayJSON(plan.endpoint, { method: 'POST', body, signal });
    const items = Array.isArray(result?.data) ? result.data : [];
    if (items.length === 0) throw new Error('No image returned');

    const blobs = [];
    for (const item of items) {
      if (typeof item?.b64_json === 'string' && item.b64_json) {
        const dataURL = `data:image/png;base64,${item.b64_json}`;
        if (!safeImageSource(dataURL, this.activeApiKey, this.apiOrigin)) throw new Error('Unsafe image data');
        blobs.push(dataURLToBlob(dataURL));
      } else if (typeof item?.url === 'string' && item.url) {
        if (!safeImageSource(item.url, this.activeApiKey, this.apiOrigin)) throw new Error('Unsafe image URL');
        if (item.url.startsWith('data:')) {
          blobs.push(dataURLToBlob(item.url));
        } else {
          const imgResp = await fetch(item.url, { signal, credentials: 'omit', referrerPolicy: 'no-referrer' });
          if (!imgResp.ok) throw new Error(`Failed to fetch generated image (${imgResp.status})`);
          blobs.push(await imgResp.blob());
        }
      }
    }
    if (blobs.length === 0) throw new Error('No valid image output returned');
    return blobs;
  }

  async startVideoGeneration({ model, prompt, upstreamImageDataURL = '', duration, resolution, aspectRatio, signal }) {
    const payload = buildVideoRequestPayload({ model, prompt, upstreamImageDataURL, duration, resolution, aspectRatio });
    const created = await this.fetchGatewayJSON('/v1/videos/generations', { method: 'POST', body: payload, signal });
    const requestId = created?.request_id || created?.id || created?.data?.request_id || created?.data?.id || created?.task_id;
    if (!requestId) throw new Error('Video API did not return request_id');
    return String(requestId);
  }

  async pollAndDownloadVideo({ requestId, signal, onStatus }) {
    const maxPolls = 180;
    for (let i = 0; i < maxPolls; i++) {
      if (signal?.aborted) throw new DOMException('Cancelled', 'AbortError');
      const statusResp = await this.fetchGatewayJSON(`/v1/videos/generations/${encodeURIComponent(requestId)}`, { signal });
      const status = String(statusResp?.status || 'pending').toLowerCase();
      onStatus?.(status, statusResp);
      if (status === 'done' || status === 'completed' || status === 'succeeded') {
        this.ensureSession();
        const contentResp = await fetch(`${this.apiOrigin}/v1/videos/generations/${encodeURIComponent(requestId)}/content`, {
          signal,
          redirect: 'follow',
          credentials: 'omit',
          referrerPolicy: 'no-referrer',
          headers: { Authorization: `Bearer ${this.activeApiKey}` },
        });
        if (!contentResp.ok) throw new Error(`Failed to download video (${contentResp.status})`);
        const blob = await contentResp.blob();
        if (!blob.size) throw new Error('Downloaded video is empty');
        return { blob, mimeType: blob.type || 'video/mp4' };
      }
      if (status === 'failed' || status === 'expired' || status === 'error') {
        throw new Error(statusResp?.error?.message || `Video generation ${status}`);
      }
      await sleep(3000, signal);
    }
    throw new Error('Video generation timed out');
  }
}

function extractMessageText(msg) {
  if (!msg) return '';
  if (typeof msg.content === 'string') return msg.content;
  if (Array.isArray(msg.content)) {
    return msg.content.map(part => (typeof part === 'string' ? part : (part?.text || ''))).join('');
  }
  return '';
}

function sleep(ms, signal) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(resolve, ms);
    if (signal) {
      const abort = () => { clearTimeout(timer); reject(new DOMException('Cancelled', 'AbortError')); };
      if (signal.aborted) abort();
      else signal.addEventListener('abort', abort, { once: true });
    }
  });
}

export { buildChatMessages };
