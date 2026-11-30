import test from 'node:test';
import assert from 'node:assert/strict';
import {
  buildChatMessages,
  buildImageRequestPlan,
  buildVideoRequestPayload,
  classifyModel,
  createEmptyBoard,
  getUpstreamContext,
  MAX_DOCUMENT_BYTES,
  migrateV1Document,
  parseDocument,
  redactSecret,
  sameOriginBase,
  safeImageSource,
  safeVideoSource,
  validateDocument,
  wouldCreateCycle,
} from './canvas-core.mjs';

const origin = 'https://example.test';
const empty = createEmptyBoard();
const noteNode = {
  id: 'n-1',
  type: 'note',
  x: 0,
  y: 10,
  w: 280,
  h: 150,
  title: 'Idea',
  text: '<img src=x onerror=alert(1)>',
  color: 'amber',
  status: 'done',
};

test('API origin is restricted, including paths, credentials and protocol-relative hosts', () => {
  assert.equal(sameOriginBase(origin, origin), origin);
  assert.equal(sameOriginBase('', origin), origin);
  for (const url of ['https://other.test', '//other.test', 'https://example.test/v1', 'https://u:p@example.test', 'https://example.test/?token=x', 'javascript:alert(1)']) {
    assert.throws(() => sameOriginBase(url, origin));
  }
});

test('reject unsafe image/video schemes and credential-bearing or secret-bearing URLs', () => {
  assert.equal(safeImageSource('https://other.test/image.png', 'secret123', origin), true);
  assert.equal(safeImageSource(`blob:${origin}/abc-123`, 'secret123', origin), true);
  assert.equal(safeVideoSource(`blob:${origin}/vid-123`, 'secret123', origin), true);
  for (const url of ['javascript:alert(1)', 'data:image/svg+xml;base64,PHN2Zz4=', 'https://u:p@other.test/a', 'https://other.test/?token=secret123', 'https://other.test/%73ecret123']) {
    assert.equal(safeImageSource(url, 'secret123', origin), false, url);
    assert.equal(safeVideoSource(url, 'secret123', origin), false, url);
  }
  assert.equal(safeImageSource('data:image/png;base64,iVBORw0KGgo=', '', origin), true);
});

test('v1 legacy documents migrate cleanly to v2', () => {
  const v1 = { version: 1, view: { x: 10, y: 20, scale: 1.5 }, nodes: [{ id: 'a', type: 'note', x: 5, y: 6, text: 'hello' }] };
  const v2 = validateDocument(migrateV1Document(v1), 'secret123', origin);
  assert.equal(v2.version, 2);
  assert.equal(v2.nodes.length, 1);
  assert.equal(v2.nodes[0].text, 'hello');
  assert.deepEqual(v2.edges, []);
});

test('document round trip supports >4000 char text, video nodes, and edges while keeping text inert', () => {
  const longText = 'A'.repeat(12000);
  const textNode = { id: 'n-2', type: 'text', x: 320, y: 10, w: 340, h: 220, title: 'Output', text: longText, color: 'default', status: 'done' };
  const videoNode = { id: 'n-3', type: 'video', x: 680, y: 10, w: 300, h: 280, title: 'Clip', text: 'cinematic', color: 'default', mediaId: 'vid-1', mimeType: 'video/mp4', status: 'done' };
  const doc = { ...empty, nodes: [noteNode, textNode, videoNode], edges: [{ id: 'e-1', from: 'n-1', to: 'n-2' }] };
  const parsed = parseDocument(JSON.stringify(doc), 'secret123', origin);
  assert.equal(parsed.nodes[1].text.length, 12000);
  assert.equal(parsed.edges.length, 1);
});

test('cycle detection prevents cyclic graphs and resolves topological upstream context', () => {
  const n1 = { ...noteNode, id: 'n1', x: 0, y: 0, title: 'Prompt', text: 'A futuristic city' };
  const n2 = { id: 'n2', type: 'image', x: 300, y: 0, w: 280, h: 260, title: 'BaseImg', text: 'city', color: 'default', mediaId: 'img-1', status: 'done' };
  const n3 = { id: 'n3', type: 'text', x: 600, y: 0, w: 280, h: 150, title: 'Critique', text: 'Make it neon', color: 'default', status: 'done' };
  const edges = [{ id: 'e1', from: 'n1', to: 'n2' }, { id: 'e2', from: 'n2', to: 'n3' }];

  assert.equal(wouldCreateCycle(edges, 'n3', 'n1'), true);
  assert.equal(wouldCreateCycle(edges, 'n1', 'n3'), false);

  const ctx = getUpstreamContext({ nodes: [n1, n2, n3], edges }, ['n3'], { includeTargets: true });
  assert.deepEqual(ctx.ordered.map(n => n.id), ['n1', 'n2', 'n3']);
  assert.equal(ctx.imageNodes.length, 1);
  assert.equal(ctx.textNodes.length, 2);
});

test('model classification and payload builders cover chat multimodal, txt2img, img2img multipart, and video', () => {
  assert.equal(classifyModel('gpt-image-2'), 'image');
  assert.equal(classifyModel('grok-imagine-image'), 'image');
  assert.equal(classifyModel('gemini-3.1-flash-image'), 'image');
  assert.equal(classifyModel('grok-imagine-video'), 'video');
  assert.equal(classifyModel('claude-opus-4-6'), 'chat');

  const msgs = buildChatMessages({
    upstreamTextNodes: [{ title: 'Brief', text: 'Describe this' }],
    upstreamImageURLs: ['data:image/png;base64,AAAA'],
    prompt: 'Be concise',
    systemPrompt: 'You are helpful',
  });
  assert.equal(msgs[0].role, 'system');
  assert.equal(Array.isArray(msgs[1].content), true);
  assert.equal(msgs[1].content[1].type, 'image_url');

  const txt2img = buildImageRequestPlan({ model: 'gpt-image-2', prompt: 'sunset', size: '1536x1024', quality: 'high', n: 2 });
  assert.equal(txt2img.endpoint, '/v1/images/generations');
  assert.equal(txt2img.mode, 'json');
  assert.equal(txt2img.payload.n, 2);

  const img2img = buildImageRequestPlan({ model: 'grok-imagine-image', prompt: 'turn into watercolor', upstreamImages: [{}], aspectRatio: '16:9' });
  assert.equal(img2img.endpoint, '/v1/images/edits');
  assert.equal(img2img.mode, 'multipart');
  assert.equal(img2img.fields.aspect_ratio, '16:9');

  const vid = buildVideoRequestPayload({ model: 'grok-imagine-video-1.5', prompt: 'camera orbit', upstreamImageDataURL: 'data:image/png;base64,AAAA', duration: 8, resolution: '720p', aspectRatio: '16:9' });
  assert.equal(vid.duration, 8);
  assert.equal(vid.image.type, 'image_url');
});

test('malformed, oversized, duplicate, cyclic, and sensitive documents fail closed', () => {
  const sample = { ...empty, nodes: [noteNode], edges: [] };
  for (const document of [
    { ...sample, nodes: [noteNode, noteNode] },
    { ...sample, nodes: [{ ...noteNode, src: 'https://example.test/image' }] },
    { ...sample, nodes: [{ ...noteNode, text: 'secret123' }] },
    { ...sample, nodes: [{ ...noteNode, type: 'image', src: 'javascript:alert(1)' }] },
    { ...sample, nodes: [{ ...noteNode, id: 'n-2', type: 'note' }], edges: [{ id: 'e1', from: 'n-1', to: 'n-2' }, { id: 'e2', from: 'n-2', to: 'n-1' }] },
    { ...sample, view: { x: Infinity, y: 0, scale: 1 } },
    { ...sample, unexpected: true },
  ]) {
    assert.throws(() => validateDocument(document, 'secret123', origin));
  }
  assert.throws(() => parseDocument('x'.repeat(MAX_DOCUMENT_BYTES + 1), '', origin));
  assert.equal(redactSecret('err sk-123456789 failed', ['sk-123456789']), 'err [redacted] failed');
});
