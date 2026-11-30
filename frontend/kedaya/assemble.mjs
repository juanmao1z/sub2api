/** @file @brief Build Sub2API from the synchronized Kedaya review base. */
import fs from 'node:fs';
import path from 'node:path';
import { createHash } from 'node:crypto';
import { fileURLToPath } from 'node:url';

const root = path.dirname(fileURLToPath(import.meta.url));
const frontendRoot = path.resolve(root, '..');
const baseDir = path.join(root, 'base');
const publicDir = path.join(frontendRoot, 'public');
const sourceManifestPath = path.join(root, 'base-manifest.json');

function hash(file) {
  return createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

function readEntry(directory) {
  const html = fs.readFileSync(path.join(directory, 'index.html'), 'utf8');
  const script = html.match(/<script[^>]+type="module"[^>]+src="([^"]+)"/)?.[1];
  const styles = [...html.matchAll(/<link[^>]+rel="stylesheet"[^>]+href="([^"]+)"/g)].map(match => match[1]);
  if (!script || !styles.length) throw new Error(`Expected a compiled review base in ${directory}`);
  return { script, styles };
}

function copyTree(source, destination, copied = new Map()) {
  if (!fs.existsSync(source)) return copied;
  fs.mkdirSync(destination, { recursive: true });
  for (const entry of fs.readdirSync(source, { withFileTypes: true })) {
    const from = path.join(source, entry.name);
    const to = path.join(destination, entry.name);
    if (entry.isDirectory()) {
      copyTree(from, to, copied);
      continue;
    }
    const digest = hash(from);
    if (copied.has(to) && copied.get(to) !== digest) throw new Error(`Asset collision: ${to}`);
    fs.mkdirSync(path.dirname(to), { recursive: true });
    fs.copyFileSync(from, to);
    copied.set(to, digest);
  }
  return copied;
}

function patch(outputDir, changes, file, before, after, reason) {
  const target = path.join(outputDir, file);
  const source = fs.readFileSync(target, 'utf8');
  if (source.split(before).length !== 2) throw new Error(`Expected one patch anchor in ${file}`);
  const originalHash = hash(target);
  fs.writeFileSync(target, source.replace(before, after), 'utf8');
  changes.push({ file, reason, originalHash, adaptedHash: hash(target) });
}

function replaceAll(outputDir, changes, file, before, after, reason) {
  const target = path.join(outputDir, file);
  const source = fs.readFileSync(target, 'utf8');
  const count = source.split(before).length - 1;
  if (!count) throw new Error(`Expected captured-site text in ${file}: ${before}`);
  const originalHash = hash(target);
  fs.writeFileSync(target, source.split(before).join(after), 'utf8');
  changes.push({ file, reason: `${reason} (${count} replacements)`, originalHash, adaptedHash: hash(target) });
}

export function assemble({ outputDir = path.resolve(root, '../../backend/internal/web/dist') } = {}) {
  outputDir = path.resolve(outputDir);
  const sourceManifest = JSON.parse(fs.readFileSync(sourceManifestPath, 'utf8'));
  const baseEntry = readEntry(baseDir);
  const nativeDir = path.join(frontendRoot, 'public-pages/dist');
  if (!fs.existsSync(path.join(nativeDir, 'index.html'))) throw new Error('Build the public pages first: node frontend/build.mjs');
  const nativeEntry = readEntry(nativeDir);
  const nativeFiles = fs.readdirSync(nativeDir, { recursive: true }).filter(file => fs.statSync(path.join(nativeDir, file)).isFile()).sort();
  const nativeAssets = nativeFiles.map(file => ({ file: file.split(path.sep).join('/'), sha256: hash(path.join(nativeDir, file)) }));
  const compiledAssets = sourceManifest.assets.filter(item => item.path.startsWith('/assets/') || item.path.startsWith('/canvas/'));
  const copied = new Map();
  const changes = [];

  for (const asset of compiledAssets) {
    const file = path.join(baseDir, asset.path.slice(1));
    if (!fs.existsSync(file) || hash(file) !== asset.sha256) throw new Error(`Base checksum mismatch: ${asset.path}`);
  }

  fs.rmSync(outputDir, { recursive: true, force: true });
  fs.mkdirSync(outputDir, { recursive: true });
  copyTree(publicDir, outputDir, copied);
  copyTree(path.join(baseDir, 'assets'), path.join(outputDir, 'assets'), copied);
  if (fs.existsSync(path.join(baseDir, 'canvas'))) copyTree(path.join(baseDir, 'canvas'), path.join(outputDir, 'canvas'), copied);
  // Owned source supplements missing pages without changing the pinned base.
  const canvasFiles = ['index.html', 'canvas.js', 'canvas-core.mjs', 'canvas-store.mjs', 'canvas-api.mjs', 'canvas-md.mjs', 'canvas.css'];
  const canvasDigest = createHash('sha256')
    .update(canvasFiles.map(file => hash(path.join(root, 'canvas', file))).join(''))
    .digest('hex').slice(0, 12);
  fs.mkdirSync(path.join(outputDir, 'canvas'), { recursive: true });
  for (const file of canvasFiles) fs.copyFileSync(path.join(root, 'canvas', file), path.join(outputDir, 'canvas', file));
  const canvasHtmlPath = path.join(outputDir, 'canvas', 'index.html');
  fs.writeFileSync(
    canvasHtmlPath,
    fs.readFileSync(canvasHtmlPath, 'utf8')
      .replace('href="./canvas.css"', `href="./canvas.css?v=${canvasDigest}"`)
      .replace('src="./canvas.js"', `src="./canvas.js?v=${canvasDigest}"`),
    'utf8',
  );
  const canvasModuleFiles = new Set(canvasFiles.filter(file => file.endsWith('.js') || file.endsWith('.mjs')));
  for (const file of canvasModuleFiles) {
    const filePath = path.join(outputDir, 'canvas', file);
    const rewritten = fs.readFileSync(filePath, 'utf8').replace(
      /((?:from\s*|import\s*\()(["']))\.\/([^"'?]+\.(?:js|mjs))\2/g,
      (full, prefix, quote, target) => canvasModuleFiles.has(target) ? `${prefix}./${target}?v=${canvasDigest}${quote}` : full,
    );
    fs.writeFileSync(filePath, rewritten, 'utf8');
  }
  for (const file of ['usage-guide.js', 'usage-guide.css']) {
    const source = path.join(root, 'runtime', file);
    if (!fs.existsSync(source)) throw new Error(`Missing guide source: ${file}`);
    fs.copyFileSync(source, path.join(outputDir, 'assets', file));
  }
  fs.writeFileSync(path.join(outputDir, 'index.html'), fs.readFileSync(path.join(baseDir, 'index.html')));

  patch(outputDir, changes, 'assets/index-CHmaXGoD.js',
    'function Aa(E){const S=(E==null?void 0:E.trim())||"";return/^data:image\\//i.test(S)?"/site-logo":S}',
    'function Aa(E){return(E==null?void 0:E.trim())||"/logo.png?v=20260715"}',
    'Use the formal Sub2API logo fallback; the backend does not expose a /site-logo endpoint.');
  patch(outputDir, changes, 'assets/index-CHmaXGoD.js',
    'Fa=function(e){return"/"+e}',
    'Fa=function(e){return"/integration/__RELEASE_PREFIX__/"+e}',
    'Resolve lazy review chunks inside the immutable production release directory.');
  patch(outputDir, changes, 'assets/KeysView-C1R_JMh0.js',
    'async function Za(){const{data:y}=await Da.get("/user/custom-endpoints");return y}',
    'async function Za(){const{data:y}=await Da.get("/settings/public");return y.custom_endpoints||[]}',
    'Use the existing public-settings contract for custom endpoints.');
  patch(outputDir, changes, 'assets/AppLayout.vue_vue_type_script_setup_true_lang-C4ysyc_b.js',
    '{path:"/admin/subscriptions",label:s("nav.subscriptions"),icon:J,hideInSimpleMode:!0}',
    '{path:"/admin/subscriptions",label:s("nav.subscriptions"),icon:J,hideInSimpleMode:!0,featureFlag:()=>{var U;return((U=x.cachedPublicSettings)==null?void 0:U.subscription_enabled)!==false}}',
    'Keep administrator subscription navigation aligned with public feature settings.');
  patch(outputDir, changes, 'assets/providerConfig-wYxXJe_k.js',
    'defaultValue:"https://ep.kedaya.xyz"',
    'defaultValue:""',
    'Remove the captured-site payment gateway default; administrators must configure the real provider endpoint.');
  replaceAll(outputDir, changes, 'assets/catalog-D1qxTQrs.js', 'kedaya.ai', 'Sub2API', 'Replace captured-site domain in legal fallback content.');
  replaceAll(outputDir, changes, 'assets/AppLayout.vue_vue_type_script_setup_true_lang-C4ysyc_b.js', 'ghcr.io/kiss-kedaya/sub2api', 'ghcr.io/wei-shaw/sub2api', 'Use the formal Sub2API container repository in the version panel.');
  replaceAll(outputDir, changes, 'assets/AppLayout.vue_vue_type_script_setup_true_lang-C4ysyc_b.js', 'kiss-kedaya/sub2api', 'Wei-Shaw/sub2api', 'Use the formal Sub2API source repository in the version panel.');
  replaceAll(outputDir, changes, 'assets/ChannelsView-Df6rkLV3.js',
    'fast_multiplier:null,flex_multiplier:null,',
    'fast_multiplier:null,flex_multiplier:null,ultrafast_multiplier:null,',
    'Initialize optional Ultra Fast pricing without enabling an override.');
  patch(outputDir, changes, 'assets/ChannelsView-Df6rkLV3.js',
    'fast_multiplier:v.fast_multiplier,flex_multiplier:v.flex_multiplier,',
    'fast_multiplier:v.fast_multiplier,flex_multiplier:v.flex_multiplier,ultrafast_multiplier:v.ultrafast_multiplier??null,',
    'Retain API-configured Ultra Fast pricing in the pinned channel editor.');
  patch(outputDir, changes, 'assets/ChannelsView-Df6rkLV3.js',
    'fast_multiplier:h.fast_multiplier!=null&&h.fast_multiplier!==""?Number(h.fast_multiplier):null,',
    'ultrafast_multiplier:h.ultrafast_multiplier!=null&&h.ultrafast_multiplier!==""?Number(h.ultrafast_multiplier):null,fast_multiplier:h.fast_multiplier!=null&&h.fast_multiplier!==""?Number(h.fast_multiplier):null,',
    'Round-trip Ultra Fast pricing when the pinned editor replaces channel prices.');
  patch(outputDir, changes, 'assets/ChannelStatusView-DNoLdA9d.js',
    ',_=v(()=>{var h;return((h=f.value)==null?void 0:h.metrics)??a.row.metrics}),g=v(()=>{var h;return((h=f.value)==null?void 0:h.health)??a.row.health})',
    ',_=v(()=>a.row.metrics),g=v(()=>a.row.health)',
    'Use selected-window aggregate metrics and health for the primary channel status card; retain latest buckets for timeline details.');
  patch(outputDir, changes, 'assets/ChannelStatusView-DV2xhrMN.css',
    '.health-unknown[data-v-160eba47]{background:#9ca3af}',
    '.health-unknown[data-v-160eba47]{background:#9ca3af}.health-operational[data-v-160eba47],.health-score7[data-v-160eba47],.health-score8[data-v-160eba47],.health-score9[data-v-160eba47],.health-score10[data-v-160eba47]{background:#16a34a}.health-degraded[data-v-160eba47],.health-score4[data-v-160eba47],.health-score5[data-v-160eba47],.health-score6[data-v-160eba47]{background:#eab308}.health-failed[data-v-160eba47],.health-error[data-v-160eba47],.health-score0[data-v-160eba47],.health-score1[data-v-160eba47],.health-score2[data-v-160eba47],.health-score3[data-v-160eba47]{background:#dc2626}.health-operational[data-v-50760197],.health-score7[data-v-50760197],.health-score8[data-v-50760197],.health-score9[data-v-50760197],.health-score10[data-v-50760197]{background:#16a34a}.health-degraded[data-v-50760197],.health-score4[data-v-50760197],.health-score5[data-v-50760197],.health-score6[data-v-50760197]{background:#eab308}.health-failed[data-v-50760197],.health-error[data-v-50760197],.health-score0[data-v-50760197],.health-score1[data-v-50760197],.health-score2[data-v-50760197],.health-score3[data-v-50760197]{background:#dc2626}',
    'Match emitted channel health classes and keep status dots and matrix cells consistently green, yellow, red, or neutral.');
  patch(outputDir, changes, 'assets/ChannelStatusView-DNoLdA9d.js',
    'const C={healthy:{colorClass:"bg-emerald-500",heightPct:100},warning:{colorClass:"bg-amber-500",heightPct:65},critical:{colorClass:"bg-red-500",heightPct:35},unknown:{colorClass:"bg-gray-300 dark:bg-dark-600",heightPct:15}};',
    'const C={healthy:{colorClass:"is-healthy",heightPct:100},warning:{colorClass:"is-warning",heightPct:65},critical:{colorClass:"is-critical",heightPct:35},unknown:{colorClass:"is-unknown",heightPct:15}};',
    'Use stable semantic classes for the channel card timeline status colors.');
  patch(outputDir, changes, 'assets/ChannelStatusView-DNoLdA9d.js',
    'A=F==="unknown"?{...C.unknown}:{...C[F],colorClass:Pn(W)}',
    'A=F==="unknown"?{...C.unknown}:{...C[F]}',
    'Keep timeline colors tied to channel health instead of overriding them with availability thresholds.');
  patch(outputDir, changes, 'assets/ChannelStatusView-DV2xhrMN.css',
    '.v3-timeline-bars[data-v-fa54021f]{display:flex',
    '.v3-soft-glass-bar.is-healthy[data-v-fa54021f]{background:#22c55e}.v3-soft-glass-bar.is-warning[data-v-fa54021f]{background:#eab308}.v3-soft-glass-bar.is-critical[data-v-fa54021f]{background:#ef4444}.v3-soft-glass-bar.is-unknown[data-v-fa54021f]{background:#6b7280}.v3-timeline-bars[data-v-fa54021f]{display:flex',
    'Color card timeline bars by semantic health status: green, yellow, red, and neutral gray.');
  patch(outputDir, changes, 'assets/index-CHmaXGoD.js',
    '{path:"/batch-image",name:"BatchImageGuide",',
    '{path:"/usage-guide",alias:["/guide","/guides","/help","/docs","/usage-instructions","/custom/cc-switch-guide","/custom/cc-switch-codex"],name:"UsageGuide",component:()=>import("./usage-guide.js"),meta:{requiresAuth:!0,requiresAdmin:!1,title:"使用说明"}},{path:"/batch-image",name:"BatchImageGuide",',
    'Register a first-party usage guide with stable legacy aliases.');
  patch(outputDir, changes, 'assets/AppLayout.vue_vue_type_script_setup_true_lang-C4ysyc_b.js',
    'U.push({path:"/keys",label:s("nav.apiKeys"),icon:G},',
    'U.push({path:"/usage-guide",label:"使用说明",icon:q},{path:"/keys",label:s("nav.apiKeys"),icon:G},',
    'Expose the first-party usage guide in the existing console navigation.');
  patch(outputDir, changes, 'assets/AppLayout.vue_vue_type_script_setup_true_lang-C4ysyc_b.js',
    'V.visibility==="user"&&V.id!==vr',
    'V.visibility==="user"&&V.id!==vr&&V.id!=="cc-switch-guide"&&V.id!=="cc-switch-codex"',
    'Replace the obsolete md:cc-switch-codex custom-menu entry with the built-in guide.');
  patch(outputDir, changes, 'assets/StripePaymentView-BaTYfbsS.js',
    'const a=Number(m.query.order_id),t=String(m.query.client_secret||""),o=String(m.query.method||""),p=typeof m.query.resume_token=="string"?m.query.resume_token:void 0;',
    'const a=Number(m.query.order_id),o=String(m.query.method||""),p=typeof m.query.resume_token=="string"?m.query.resume_token:void 0,restored=ye(window.localStorage.getItem(fe),{resumeToken:p}),t=a&&restored?.orderId===a?restored.clientSecret:"";',
    'Port v0.2.17 Stripe secret/order binding from the local recovery snapshot.');
  for (const variable of ['M', '$']) {
    patch(outputDir, changes, 'assets/PaymentView-Bu7KA8D-.js',
      `client_secret:${variable}.client_secret,`, '',
      'Keep Stripe client secrets out of payment navigation URLs.');
  }

  const releaseDigest = createHash('sha256')
    .update(hash(fileURLToPath(import.meta.url)))
    .update(JSON.stringify(sourceManifest))
    .update(JSON.stringify(changes))
    .update(fs.readdirSync(path.join(root, 'runtime')).sort().map(file => hash(path.join(root, 'runtime', file))).join(''))
    .update(canvasFiles.map(file => hash(path.join(root, 'canvas', file))).join(''))
    .update(JSON.stringify(nativeAssets))
    .digest('hex').slice(0, 12);
  const releasePrefix = `/integration/${releaseDigest}`;
  const integration = path.join(outputDir, 'integration');
  const releaseDirectory = path.join(outputDir, releasePrefix);
  fs.mkdirSync(integration, { recursive: true });
  fs.mkdirSync(releaseDirectory, { recursive: true });
  copyTree(path.join(root, 'runtime'), integration, copied);
  copyTree(path.join(root, 'runtime'), releaseDirectory, copied);

  const entryFile = path.join(outputDir, baseEntry.script);
  const entryCode = fs.readFileSync(entryFile, 'utf8').replace('/integration/__RELEASE_PREFIX__/', `${releasePrefix}/`);
  fs.writeFileSync(entryFile, entryCode, 'utf8');

  const publishedAssets = [];
  // Guide modules are published under assets/ beside their console imports.
  for (const file of fs.readdirSync(path.join(root, 'runtime')).filter(file => !file.startsWith('usage-guide.')).sort()) {
    publishedAssets.push({ file: `${releasePrefix}/${file}`, sha256: hash(path.join(releaseDirectory, file)) });
  }
  copyTree(nativeDir, path.join(releaseDirectory, 'native'), copied);
  for (const asset of nativeAssets) publishedAssets.push({ file: `${releasePrefix}/native/${asset.file}`, sha256: asset.sha256 });
  for (const asset of compiledAssets) {
    const target = path.join(releaseDirectory, asset.path.slice(1));
    fs.mkdirSync(path.dirname(target), { recursive: true });
    fs.copyFileSync(path.join(outputDir, asset.path.slice(1)), target);
    publishedAssets.push({ file: releasePrefix + asset.path, sha256: hash(target) });
  }
  for (const file of ['usage-guide.js', 'usage-guide.css']) {
    const target = path.join(releaseDirectory, 'assets', file);
    fs.copyFileSync(path.join(outputDir, 'assets', file), target);
    publishedAssets.push({ file: `${releasePrefix}/assets/${file}`, sha256: hash(target) });
  }
  for (const file of canvasFiles) {
    publishedAssets.push({ file: `/canvas/${file}`, sha256: hash(path.join(outputDir, 'canvas', file)) });
  }

  const entries = {
    review: {
      script: releasePrefix + baseEntry.script,
      styles: baseEntry.styles.map(file => releasePrefix + file).concat(`${releasePrefix}/console.css`, `${releasePrefix}/assets/usage-guide.css`),
    },
    native: {
      script: `${releasePrefix}/native/${nativeEntry.script.replace(/^\.?\//, '')}`,
      styles: nativeEntry.styles.map(file => `${releasePrefix}/native/${file.replace(/^\.?\//, '')}`),
    },
  };
  fs.writeFileSync(path.join(integration, 'entries.js'), `/** @brief Generated production application entry descriptors. */\nexport const entries = ${JSON.stringify(entries, null, 2)};\n`);
  fs.copyFileSync(path.join(integration, 'entries.js'), path.join(releaseDirectory, 'entries.js'));
  publishedAssets.push({ file: `${releasePrefix}/entries.js`, sha256: hash(path.join(releaseDirectory, 'entries.js')) });

  fs.writeFileSync(path.join(outputDir, 'index.html'), `<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <link rel="icon" type="image/png" href="/logo.png?v=20260715" />
    <title>Sub2API - AI API Gateway</title>
    <style>
      html, body { min-height: 100%; margin: 0; background: var(--startup-bg); }
      :root { color-scheme: light; --startup-bg: #fafafa; --startup-text: #737379; --startup-line: #e3e3e6; --startup-accent: #52525b; }
      :root.dark { color-scheme: dark; --startup-bg: #0b0f14; --startup-text: #98a5b4; --startup-line: #27313d; --startup-accent: #82a7ff; }
      #startup-loading { position: fixed; inset: 0; z-index: 2147483647; display: grid; place-content: center; justify-items: center; gap: 12px; background: var(--startup-bg); color: var(--startup-text); font: 14px system-ui, sans-serif; }
      #startup-loading-brand { display: flex; align-items: center; gap: 8px; min-height: 32px; font-weight: 600; }
      #startup-loading-brand:empty { display: none; }
      #startup-loading-logo { width: 32px; height: 32px; object-fit: contain; }
      #startup-loading-indicator { width: 24px; height: 24px; border: 2px solid var(--startup-line); border-top-color: var(--startup-accent); border-radius: 50%; animation: startup-spin .8s linear infinite; }
      @keyframes startup-spin { to { transform: rotate(360deg); } }
      @media (prefers-reduced-motion: reduce) { #startup-loading-indicator { animation: none; } }
    </style>
    <script nonce="__CSP_NONCE_VALUE__">
      (() => {
        let theme = 'light'
        try { theme = localStorage.getItem('theme') === 'dark' ? 'dark' : 'light' } catch {}
        const root = document.documentElement
        root.classList.toggle('dark', theme === 'dark')
        root.dataset.theme = theme
        root.style.colorScheme = theme
      })()
    </script>
    <script type="module" src="${releasePrefix}/bootstrap.js"></script>
  </head>
  <body>
    <div id="app"></div>
    <div id="startup-loading" role="status" aria-live="polite">
      <div id="startup-loading-brand" aria-hidden="true"></div>
      <span id="startup-loading-indicator" aria-hidden="true"></span>
      <span id="startup-loading-label">正在加载页面</span>
    </div>
    <script nonce="__CSP_NONCE_VALUE__">
      (() => {
        const config = window.__APP_CONFIG__
        const name = typeof config?.site_name === 'string' ? config.site_name.trim() : ''
        const logo = typeof config?.site_logo === 'string' ? config.site_logo.trim() : ''
        const brand = document.getElementById('startup-loading-brand')
        const label = document.getElementById('startup-loading-label')
        if (name && brand) brand.textContent = name
        if (name && label) label.textContent = '正在加载 ' + name
        if (brand && /^(?:\\/(?!\\/)|data:image\\/|https?:\\/\\/)/i.test(logo)) {
          const image = document.createElement('img')
          image.id = 'startup-loading-logo'
          image.alt = ''
          image.src = logo
          brand.prepend(image)
        }
      })()
    </script>
  </body>
</html>
`, 'utf8');

  const manifest = {
    builtAt: new Date().toISOString(),
    source: 'kedaya-review/public',
    publicPages: { sourceCommit: '81025b8e210e3ddb33a8e78a8aa02aba0c3abc80', routes: ['/', '/home', '/login'] },
    releasePrefix,
    entries,
    homeAssets: ['logo.png', 'logo.svg'].filter(file => fs.existsSync(path.join(outputDir, file))).map(file => ({ file: '/' + file, sha256: hash(path.join(outputDir, file)) })),
    changes,
    publishedAssets,
  };
  fs.writeFileSync(path.join(integration, 'build-manifest.json'), JSON.stringify(manifest, null, 2));
  return manifest;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const result = assemble();
  console.log(`Kedaya review base: ${result.publishedAssets.length} compiled assets; ${result.changes.length} production patches; ${path.resolve(root, '../../backend/internal/web/dist')}`);
}
