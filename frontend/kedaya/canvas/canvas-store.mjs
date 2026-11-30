import { createEmptyBoard, migrateV1Document, validateDocument } from './canvas-core.mjs';

const DB_NAME = 'sub2api-canvas-db';
const DB_VERSION = 1;
const STORE_BOARDS = 'boards';
const STORE_MEDIA = 'media';

const memoryBoards = new Map();
const memoryMedia = new Map();

function openDB() {
  if (typeof indexedDB === 'undefined') return Promise.resolve(null);
  return new Promise(resolve => {
    try {
      const request = indexedDB.open(DB_NAME, DB_VERSION);
      request.onupgradeneeded = () => {
        const db = request.result;
        if (!db.objectStoreNames.contains(STORE_BOARDS)) {
          const boards = db.createObjectStore(STORE_BOARDS, { keyPath: 'storageKey' });
          boards.createIndex('userHash', 'userHash', { unique: false });
        }
        if (!db.objectStoreNames.contains(STORE_MEDIA)) {
          const media = db.createObjectStore(STORE_MEDIA, { keyPath: 'storageKey' });
          media.createIndex('userHash', 'userHash', { unique: false });
        }
      };
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

function idbRequest(req) {
  return new Promise((resolve, reject) => {
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error || new Error('IndexedDB error'));
  });
}

export class CanvasStore {
  constructor({ userHash = 'anon', origin = location.origin } = {}) {
    this.userHash = userHash;
    this.origin = origin;
    this.dbPromise = openDB();
    this.objectURLs = new Map();
  }

  boardKey(boardId) {
    return `${this.userHash}:board:${boardId}`;
  }

  mediaKey(mediaId) {
    return `${this.userHash}:media:${mediaId}`;
  }

  metaKey() {
    return `sub2api-canvas-meta:${this.userHash}`;
  }

  getActiveBoardId() {
    try {
      return localStorage.getItem(this.metaKey()) || 'board-default';
    } catch {
      return 'board-default';
    }
  }

  setActiveBoardId(boardId) {
    try {
      localStorage.setItem(this.metaKey(), boardId);
    } catch { /* ignore */ }
  }

  async listBoards() {
    const db = await this.dbPromise;
    let records = [];
    if (db) {
      const tx = db.transaction(STORE_BOARDS, 'readonly');
      const index = tx.objectStore(STORE_BOARDS).index('userHash');
      records = await idbRequest(index.getAll(this.userHash));
    } else {
      records = [...memoryBoards.values()].filter(r => r.userHash === this.userHash);
    }
    return records
      .map(r => ({ id: r.boardId, name: r.doc?.name || r.boardId, updatedAt: r.updatedAt || 0, nodeCount: r.doc?.nodes?.length || 0 }))
      .sort((a, b) => b.updatedAt - a.updatedAt);
  }

  async loadBoard(boardId, secrets = []) {
    const key = this.boardKey(boardId);
    const db = await this.dbPromise;
    let record = null;
    if (db) {
      const tx = db.transaction(STORE_BOARDS, 'readonly');
      record = await idbRequest(tx.objectStore(STORE_BOARDS).get(key));
    } else {
      record = memoryBoards.get(key) || null;
    }
    if (record?.doc) {
      return validateDocument(record.doc, secrets, this.origin);
    }
    return null;
  }

  async saveBoard(doc, secrets = []) {
    const clean = validateDocument(doc, secrets, this.origin);
    // Strip transient blob: URLs when mediaId is stored in IndexedDB so saved doc stays clean.
    const persisted = {
      ...clean,
      nodes: clean.nodes.map(node => {
        if (node.mediaId && typeof node.src === 'string' && node.src.startsWith('blob:')) {
          const copy = { ...node };
          delete copy.src;
          return copy;
        }
        return node;
      }),
    };
    const record = {
      storageKey: this.boardKey(persisted.id),
      userHash: this.userHash,
      boardId: persisted.id,
      updatedAt: Date.now(),
      doc: persisted,
    };
    const db = await this.dbPromise;
    if (db) {
      const tx = db.transaction(STORE_BOARDS, 'readwrite');
      await idbRequest(tx.objectStore(STORE_BOARDS).put(record));
    } else {
      memoryBoards.set(record.storageKey, record);
    }
    this.setActiveBoardId(persisted.id);
    return persisted;
  }

  async deleteBoard(boardId) {
    const key = this.boardKey(boardId);
    const db = await this.dbPromise;
    if (db) {
      const tx = db.transaction(STORE_BOARDS, 'readwrite');
      await idbRequest(tx.objectStore(STORE_BOARDS).delete(key));
    } else {
      memoryBoards.delete(key);
    }
  }

  async saveMedia(mediaId, blob, mimeType = '') {
    const record = {
      storageKey: this.mediaKey(mediaId),
      userHash: this.userHash,
      mediaId,
      mimeType: mimeType || blob.type || 'application/octet-stream',
      blob,
      createdAt: Date.now(),
    };
    const db = await this.dbPromise;
    if (db) {
      const tx = db.transaction(STORE_MEDIA, 'readwrite');
      await idbRequest(tx.objectStore(STORE_MEDIA).put(record));
    } else {
      memoryMedia.set(record.storageKey, record);
    }
    return this.acquireMediaURL(mediaId, blob);
  }

  async loadMediaBlob(mediaId) {
    const key = this.mediaKey(mediaId);
    const db = await this.dbPromise;
    let record = null;
    if (db) {
      const tx = db.transaction(STORE_MEDIA, 'readonly');
      record = await idbRequest(tx.objectStore(STORE_MEDIA).get(key));
    } else {
      record = memoryMedia.get(key) || null;
    }
    return record?.blob || null;
  }

  async deleteMedia(mediaId) {
    this.revokeMediaURL(mediaId);
    const key = this.mediaKey(mediaId);
    const db = await this.dbPromise;
    if (db) {
      const tx = db.transaction(STORE_MEDIA, 'readwrite');
      await idbRequest(tx.objectStore(STORE_MEDIA).delete(key));
    } else {
      memoryMedia.delete(key);
    }
  }

  acquireMediaURL(mediaId, blob) {
    if (this.objectURLs.has(mediaId)) return this.objectURLs.get(mediaId);
    const url = URL.createObjectURL(blob);
    this.objectURLs.set(mediaId, url);
    return url;
  }

  revokeMediaURL(mediaId) {
    const existing = this.objectURLs.get(mediaId);
    if (existing) {
      URL.revokeObjectURL(existing);
      this.objectURLs.delete(mediaId);
    }
  }

  async resolveNodeURL(node) {
    if (!node) return '';
    if (node.mediaId) {
      if (this.objectURLs.has(node.mediaId)) return this.objectURLs.get(node.mediaId);
      const blob = await this.loadMediaBlob(node.mediaId);
      if (blob) return this.acquireMediaURL(node.mediaId, blob);
    }
    return node.src || '';
  }

  async nodeAsDataURL(node) {
    if (node.mediaId) {
      const blob = await this.loadMediaBlob(node.mediaId);
      if (blob) return blobToDataURL(blob);
    }
    if (typeof node.src === 'string' && node.src.startsWith('data:')) return node.src;
    if (typeof node.src === 'string' && node.src.startsWith('http')) {
      const resp = await fetch(node.src, { mode: 'cors', credentials: 'omit' });
      const blob = await resp.blob();
      return blobToDataURL(blob);
    }
    return '';
  }

  async nodeAsBlob(node) {
    if (node.mediaId) {
      const blob = await this.loadMediaBlob(node.mediaId);
      if (blob) return blob;
    }
    if (typeof node.src === 'string' && (node.src.startsWith('data:') || node.src.startsWith('blob:') || node.src.startsWith('http'))) {
      const resp = await fetch(node.src, { credentials: 'omit' });
      return resp.blob();
    }
    return null;
  }

  revokeAllURLs() {
    for (const url of this.objectURLs.values()) {
      URL.revokeObjectURL(url);
    }
    this.objectURLs.clear();
  }

  /**
   * One-time safe migration from legacy canvas-v1:* localStorage documents.
   */
  async migrateLegacyLocalStorage(legacyApiKey, userId, secrets = []) {
    if (userId === null || typeof crypto?.subtle === 'undefined' || !legacyApiKey) return null;
    try {
      const bytes = new TextEncoder().encode(`canvas-v1\u0000${userId}\u0000${legacyApiKey}`);
      const hash = await crypto.subtle.digest('SHA-256', bytes);
      const oldKey = `canvas-v1:${Array.from(new Uint8Array(hash), b => b.toString(16).padStart(2, '0')).join('')}`;
      const raw = localStorage.getItem(oldKey);
      if (!raw) return null;
      const parsed = JSON.parse(raw);
      const migrated = validateDocument(migrateV1Document(parsed, 'board-default', 'Default Canvas'), secrets, this.origin);
      // Persist any legacy data:image/* into IndexedDB blobs to free localStorage.
      for (const node of migrated.nodes) {
        if (node.type === 'image' && typeof node.src === 'string' && node.src.startsWith('data:image/')) {
          const blob = dataURLToBlob(node.src);
          const mediaId = crypto.randomUUID();
          await this.saveMedia(mediaId, blob, blob.type);
          node.mediaId = mediaId;
          node.mimeType = blob.type;
          delete node.src;
        }
      }
      await this.saveBoard(migrated, secrets);
      localStorage.removeItem(oldKey);
      return migrated;
    } catch {
      return null;
    }
  }

  async ensureInitialBoard(legacyApiKey, userId, secrets = []) {
    const activeId = this.getActiveBoardId();
    const existing = await this.loadBoard(activeId, secrets);
    if (existing) return existing;
    const boards = await this.listBoards();
    if (boards.length > 0) {
      const first = await this.loadBoard(boards[0].id, secrets);
      if (first) return first;
    }
    const migrated = await this.migrateLegacyLocalStorage(legacyApiKey, userId, secrets);
    if (migrated) return migrated;
    const fresh = createEmptyBoard({ id: 'board-default', name: 'Default Canvas' });
    await this.saveBoard(fresh, secrets);
    return fresh;
  }
}

export function dataURLToBlob(dataURL) {
  const [header, base64] = dataURL.split(',');
  const mime = header.match(/data:([^;]+)/i)?.[1] || 'image/png';
  const binary = atob(base64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
  return new Blob([bytes], { type: mime });
}

export function blobToDataURL(blob) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result || ''));
    reader.onerror = () => reject(reader.error || new Error('Failed to read media blob'));
    reader.readAsDataURL(blob);
  });
}

export async function exportBoardAsJSON(store, doc, secrets = []) {
  const copy = structuredClone(doc);
  const skipped = [];
  for (const node of copy.nodes) {
    if (node.mediaId) {
      const blob = await store.loadMediaBlob(node.mediaId);
      if (blob) {
        if (node.type === 'image' && blob.size <= 4 * 1024 * 1024) {
          node.src = await blobToDataURL(blob);
        } else if (node.type === 'video' && blob.size <= 8 * 1024 * 1024) {
          node.src = await blobToDataURL(blob);
        } else {
          skipped.push(node.title || node.id);
        }
      }
      delete node.mediaId;
    }
  }
  const clean = validateDocument(copy, secrets, store.origin);
  return { json: JSON.stringify(clean, null, 2), skipped };
}
