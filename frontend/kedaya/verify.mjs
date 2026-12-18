/** @file @brief Verify the synchronized Kedaya review base and assembled production output. */
import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { createHash } from 'node:crypto';
import { fileURLToPath } from 'node:url';
import { runtimeForPath } from './runtime/navigation.js';
import os from 'node:os';
import { assemble } from './assemble.mjs';
import { customOpenAIEndpoint, resetError, writeResetWindow } from './account-v029.mjs';

const root = path.dirname(fileURLToPath(import.meta.url));
const base = path.join(root, 'base');
const sourceManifest = JSON.parse(fs.readFileSync(path.join(root, 'base-manifest.json'), 'utf8'));
const output = process.env.SUB2API_VERIFY_DIST || path.resolve(root, '../../backend/internal/web/dist');
const manifestPath = path.join(output, 'integration/build-manifest.json');
const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
const review = manifest.entries.review;

function outputPath(file) {
  return path.join(output, file.replace(/^\/+/, ''));
}

function sha256(file) {
  return createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

test('base is sourced from the compiled review asset graph', () => {
  const pinned = sourceManifest.assets.filter(item => item.path.startsWith('/assets/'));
  assert.equal(pinned.length, 364);
  for (const asset of pinned) {
    const file = path.join(base, asset.path.slice(1));
    assert.ok(fs.existsSync(file), asset.path);
    assert.equal(sha256(file), asset.sha256, asset.path);
  }
});

test('restored public page layout and styles retain their verified historical source', () => {
  const directory = path.resolve(root, '../public-pages');
  const provenance = JSON.parse(fs.readFileSync(path.join(directory, 'sources.json'), 'utf8'));
  assert.equal(provenance.commit, manifest.publicPages.sourceCommit);
  const adapted = new Set(['src/views/HomeView.vue', 'src/views/auth/LoginView.vue', 'src/components/auth/TotpLoginModal.vue']);
  for (const source of provenance.files) {
    if (!adapted.has(source.file)) assert.equal(sha256(path.join(directory, source.file)), source.sha256, source.file);
  }
  for (const file of ['src/views/HomeView.vue', 'src/components/layout/AuthLayout.vue', 'src/styles/public-pages.css', 'src/style.css']) {
    assert.ok(provenance.files.some(source => source.file === file), file);
  }
});

test('production output unifies public and console pages on the v2.4.19 review entry', () => {
  assert.equal(manifest.source, 'kedaya-review/public');
  assert.deepEqual(Object.keys(manifest.entries).sort(), ['native', 'review']);
  assert.equal(manifest.publicPages.sourceCommit, '81025b8e210e3ddb33a8e78a8aa02aba0c3abc80');
  for (const route of ['/', '/home', '/login', '/register', '/docs', '/model-plaza', '/dashboard', '/keys', '/payment/result', '/admin', '/admin/settings', '/privacy', '/terms']) {
    assert.equal(runtimeForPath(route), 'review', route);
  }
  assert.match(manifest.releasePrefix, /^\/integration\/[a-f0-9]{12}$/);
  assert.ok(review.script.startsWith(`${manifest.releasePrefix}/assets/`));
  assert.ok(review.styles.every(style => style.startsWith(`${manifest.releasePrefix}/`)));
  assert.ok(manifest.entries.native.script.startsWith(`${manifest.releasePrefix}/native/`));
  assert.ok(manifest.entries.native.styles.every(style => style.startsWith(`${manifest.releasePrefix}/native/`)));
  for (const entry of Object.values(manifest.entries)) {
    for (const file of [entry.script, ...entry.styles]) {
      assert.ok(fs.existsSync(outputPath(file)), file);
      const asset = manifest.publishedAssets.find(asset => asset.file === file);
      assert.ok(asset, file);
      assert.equal(sha256(outputPath(file)), asset.sha256, file);
    }
  }
});

test('user dashboard and sidebar billing preserve navigation, privacy and motion states', () => {
  const shell = fs.readFileSync(outputPath('assets/index-gnmxfJ34.js'), 'utf8');
  assert.match(shell, /class: 'sidebar-billing-totals'/);
  assert.match(shell, /\/dashboard\/stats/);
  assert.match(shell, /\/purchase/);
  assert.match(shell, /\/usage/);
  const billing = shell.slice(shell.indexOf('const renderBilling='), shell.indexOf('function Ke(j)'));
  assert.match(billing, /watch\(\(\) => enabled\(\) && auth\.user\?\.id/);
  assert.doesNotMatch(billing, /watch\(\s*\[/);
  const usage = fs.readFileSync(outputPath('assets/usage-D4z2IyXd.js'), 'utf8');
  const dashboard = fs.readFileSync(outputPath('assets/DashboardView-UebZhrj8.js'), 'utf8');
  const css = fs.readFileSync(outputPath(`${manifest.releasePrefix}/console.css`), 'utf8');
  assert.match(usage, /sidebarSpend\.value=\{id,cost:t\.today_actual_cost\}/);
  assert.match(dashboard, /usage-summary/);
  assert.match(css, /@keyframes billing-sync/);
  assert.match(css, /@keyframes billing-live/);
  assert.match(css, /prefers-reduced-motion/);
});

test('generated shell is valid and has no review-only session bootstrap', () => {
  const html = fs.readFileSync(path.join(output, 'index.html'), 'utf8');
  assert.ok(html.includes(`${manifest.releasePrefix}/bootstrap.js`));
  assert.ok(html.includes("localStorage.getItem('theme')"));
  assert.ok(html.includes('window.__APP_CONFIG__'));
  assert.ok(!html.includes('/review/session'));
  assert.ok(!html.includes('LOCAL_DEMO'));
  assert.ok(!html.includes('demoUser'));
});

test('compiled lazy imports resolve inside the release directory', () => {
  for (const asset of manifest.publishedAssets.filter(item => item.file.startsWith(`${manifest.releasePrefix}/`) && item.file.endsWith('.js'))) {
    const sourcePath = outputPath(asset.file);
    const source = fs.readFileSync(sourcePath, 'utf8');
    for (const match of source.matchAll(/(?:from\s*|import\s*\()(["'])(\.[^"']+)\1/g)) {
      const targetRel = match[2].split('?')[0];
      assert.ok(fs.existsSync(path.resolve(path.dirname(sourcePath), targetRel)), `${asset.file} -> ${match[2]}`);
    }
  }
  assert.ok(fs.existsSync(outputPath(`${manifest.releasePrefix}/bootstrap.js`)));
  assert.ok(fs.existsSync(outputPath(`${manifest.releasePrefix}/entries.js`)));
});

test('production adaptations preserve real Sub2API contracts', () => {
  const entry = fs.readFileSync(outputPath('/assets/index-gnmxfJ34.js'), 'utf8');
  const vendorMisc = fs.readFileSync(outputPath('/assets/vendor-misc-CD2Bx3Yc.js'), 'utf8');
  const releaseVendorMisc = fs.readFileSync(outputPath(`${manifest.releasePrefix}/assets/vendor-misc-CD2Bx3Yc.js`), 'utf8');
  const keys = fs.readFileSync(outputPath('/assets/KeysView-BYQWTynE.js'), 'utf8');
  const docs = fs.readFileSync(outputPath('/assets/DocsView-DKRC5BqW.js'), 'utf8');
  const subsiteAdmin = fs.readFileSync(outputPath('/assets/SubsiteAdminView-D4W5rA8G.js'), 'utf8');
  const profile = fs.readFileSync(outputPath('/assets/ProfileView-XliTYqcf.js'), 'utf8');
  assert.ok(entry.includes('/logo.png?v=20260715'));
  assert.ok(entry.includes('He(O)||$t(O)'));
  assert.ok(entry.includes('kt(O,{allowRelative:!0,allowDataUrl:!1,forbidSvg:!0})'));
  assert.ok(!entry.includes('/site-logo'));
  assert.ok(vendorMisc.includes(`${manifest.releasePrefix}/`));
  assert.ok(!vendorMisc.includes('__RELEASE_PREFIX__'));
  assert.ok(releaseVendorMisc.includes(`${manifest.releasePrefix}/`));
  assert.ok(!releaseVendorMisc.includes('__RELEASE_PREFIX__'));
  assert.ok(keys.includes('yi.get("/settings/public")'));
  assert.ok(keys.includes('A.custom_endpoints||[]'));
  assert.ok(entry.includes('subscription_enabled'));
  assert.ok(entry.includes('Wei-Shaw/sub2api'));
  assert.ok(entry.includes('ghcr.io/wei-shaw/sub2api'));
  assert.ok(docs.includes('window.location.hostname'));
  assert.ok(subsiteAdmin.includes('_sub2api-verify'));
  assert.ok(!profile.includes('d(Yi)'));
  assert.ok(!profile.includes('d(St)'));
  for (const forbidden of ['nav.subsiteManagement', 'nav.openSubsite', 'nav.subsiteAdmin', '/user/subsite-application', '/subsite-admin/overview', 'nav.cryptoDeposit', 'nav.cryptoDeposits', './DepositView-CLYtqfl8.js', 'AdminCrypto', 'nav.github']) {
    assert.ok(!entry.includes(forbidden), `entry should not contain ${forbidden}`);
  }
  assert.ok(entry.includes('{path:"/admin/subsites",redirect:"/admin/dashboard"}'));
  assert.ok(entry.includes('{path:"/subsite-admin",redirect:"/dashboard"}'));
  assert.ok(entry.includes('{path:"/subsite-apply",redirect:"/dashboard"}'));
  assert.ok(entry.includes('{path:"/auth/subsite-callback",redirect:"/login"}'));
  assert.ok(entry.includes('{path:"/deposit",redirect:"/dashboard"}'));
  assert.ok(entry.includes('{path:"/admin/crypto",redirect:"/admin/dashboard"}'));
  const bootstrap = fs.readFileSync(outputPath(`${manifest.releasePrefix}/bootstrap.js`), 'utf8');
  assert.ok(!bootstrap.includes('ticket-admin'));
  assert.ok(!manifest.publishedAssets.some(asset => asset.file.includes('ticket-admin.js')));
  assert.ok(!fs.existsSync(outputPath(`${manifest.releasePrefix}/ticket-admin.js`)));
  assert.ok(!fs.existsSync(outputPath('integration/ticket-admin.js')));
  for (const customPagePath of ['/assets/CustomPageView-Cwy9O-Gm.js', `${manifest.releasePrefix}/assets/CustomPageView-Cwy9O-Gm.js`]) {
    const customPage = fs.readFileSync(outputPath(customPagePath), 'utf8');
    assert.ok(!customPage.includes('customPage.openInNewTab'), `${customPagePath} must not render openInNewTab`);
    assert.ok(!customPage.includes('custom-open-fab'), `${customPagePath} must not contain custom-open-fab`);
  }
  for (const homePath of ['/assets/HomeView-CFR1Cxis.js', `${manifest.releasePrefix}/assets/HomeView-CFR1Cxis.js`]) {
    const home = fs.readFileSync(outputPath(homePath), 'utf8');
    assert.ok(!home.includes('" GitHub "'), `${homePath} must not render GitHub footer link`);
    assert.ok(!home.includes('href:o(pe)'), `${homePath} must not bind GitHub URL`);
  }
});
test('v0.2.29 account controls preserve eligible API settings in the shipped console', () => {
  const asset = name => fs.readFileSync(outputPath(`${manifest.releasePrefix}/assets/${name}`), 'utf8');
  const edit = asset('EditAccountModal-UkMX8RL-.js');
  const create = asset('CreateAccountModal-DaWogXSz.js');
  const bulk = asset('BulkEditAccountModal-DyTd9cD_.js');
  const tier = 'openai_ignore_default_service_tier_downgrade';
  for (const [url, expected] of [
    [null, false], ['', false], ['/relay', false], ['ftp://proxy.local', false],
    ['https://API.OPENAI.COM.:443/v1', false], [' http://relay.local/v1 ', true],
  ]) assert.equal(customOpenAIEndpoint(url), expected);
  for (const form of [create, edit]) {
    assert.ok(form.includes(customOpenAIEndpoint.toString()));
    assert.ok(form.includes('()=>{tierOverride.value=false},{flush:"sync"}'));
    assert.ok(form.includes('openai-ignore-default-service-tier-downgrade-toggle'));
  }
  assert.ok(edit.includes(`customEndpoint.value&&l.extra?.${tier}===true`));
  assert.ok(edit.includes(`customEndpoint.value&&tierOverride.value?o.${tier}=true:delete o.${tier}`));
  assert.ok(create.includes(`customEndpoint.value&&tierOverride.value?e.${tier}=true:delete e.${tier}`));
  assert.ok(bulk.includes(`if(applyTier.value&&ce.value)I().${tier}=tierOverride.value`));
  assert.ok(edit.includes('delete e.extra.codex_auto_reset_credit_state'));
  assert.ok(edit.includes(resetError.toString()) && edit.includes(writeResetWindow.toString()));
  assert.equal(resetError(true, [[false, 100], [false, 100]]), 'conditionRequired');
  assert.equal(resetError(true, [[true, 100], [false, NaN]]), '');
  assert.equal(resetError(true, [[true, 0], [true, 100]]), 'thresholdInvalid');
  assert.equal(resetError(false, [[true, NaN], [false, NaN]]), '');
  const extra = { unrelated: 17, auto_reset_credit_7d_threshold: 0.8 };
  writeResetWindow(extra, '7d', false, NaN);
  writeResetWindow(extra, '5h', true, 35);
  assert.deepEqual(extra, { unrelated: 17, auto_reset_credit_7d_threshold: 0.8, auto_reset_credit_7d_disabled: true, auto_reset_credit_5h_threshold: 0.35, auto_reset_credit_5h_disabled: false });
  const models = asset('ModelWhitelistSelector.vue_vue_type_script_setup_true_lang-CHKSL9mn.js');
  assert.ok(models.includes('"gpt-6-astra","gpt-6.3-astra"'));
  assert.ok(models.includes('from:"gpt-6.3-astra",to:"gpt-6.3-astra"'));
  const useKey = asset('UseKeyModal.vue_vue_type_script_setup_true_lang-C-nxzmoV.js');
  assert.match(useKey, /"gpt-6\.3-astra":\{name:"GPT-6\.3 Astra",limit:\{context:105e4,output:128e3\},options:\{store:!1\},variants:\{low:\{\},medium:\{\},high:\{\},xhigh:\{\},max:\{\}\}/);
});


test('channel status card uses selected-window aggregate metrics and health', () => {
  const temporaryOutput = fs.mkdtempSync(path.join(os.tmpdir(), 'sub2api-channel-status-'));
  try {
    const assembled = assemble({ outputDir: temporaryOutput });
    const source = fs.readFileSync(path.join(temporaryOutput, 'assets/ChannelStatusView-C8glIXlV.js'), 'utf8');
    assert.ok(source.includes('V=f(()=>c.row.metrics)'));
    assert.doesNotMatch(source, /\(\(M=h\.value\).*?c\.row\.metrics\)/);
    assert.ok(assembled.changes.some(change => change.file === 'assets/ChannelStatusView-C8glIXlV.js'));
    const statusStyles = fs.readFileSync(path.join(temporaryOutput, 'assets/ChannelStatusView-BBV3hUvG.css'), 'utf8');
    assert.match(statusStyles, /\.health-healthy\[data-v-83060edb\]\{background:#22c55e\}/);
    assert.match(statusStyles, /\.health-warning\[data-v-83060edb\]\{background:#f59e0b\}/);
    assert.match(statusStyles, /\.health-critical\[data-v-83060edb\]\{background:#ef4444\}/);
    assert.match(statusStyles, /\.health-unknown\[data-v-83060edb\]\{background:#9ca3af\}/);
    assert.ok(source.includes('const V={healthy:{colorClass:"is-healthy",heightPct:100},warning:{colorClass:"is-warning",heightPct:65},critical:{colorClass:"is-critical",heightPct:35},unknown:{colorClass:"is-unknown",heightPct:15}};'));
    assert.ok(source.includes('F=K==="unknown"?{...V.unknown}:{...V[K]}'));
    assert.doesNotMatch(source, /colorClass:sa\(/);
    assert.match(statusStyles, /\.v3-soft-glass-bar\.is-healthy\[data-v-8d8eb044\]\{background:#22c55e\}/);
    assert.match(statusStyles, /\.v3-soft-glass-bar\.is-warning\[data-v-8d8eb044\]\{background:#eab308\}/);
    assert.match(statusStyles, /\.v3-soft-glass-bar\.is-critical\[data-v-8d8eb044\]\{background:#ef4444\}/);
    assert.match(statusStyles, /\.v3-soft-glass-bar\.is-unknown\[data-v-8d8eb044\]\{background:#6b7280\}/);
  } finally {
    fs.rmSync(temporaryOutput, { recursive: true, force: true });
  }
});

test('published assets contain no captured-site or review-only markers', () => {
  const files = [
    path.join(output, 'index.html'),
    ...manifest.publishedAssets.map(asset => outputPath(asset.file)),
    outputPath(`${manifest.releasePrefix}/bootstrap.js`),
    outputPath(`${manifest.releasePrefix}/entries.js`),
  ];
  for (const file of files) {
    const source = fs.readFileSync(file, 'utf8');
    for (const pattern of [/kedaya\.ai/i, /review\.local/i, /LOCAL_DEMO/i, /\/review\/session/i, /demoUser/i]) {
      assert.doesNotMatch(source, pattern, file);
    }
  }
});

test('legacy guide aliases redirect to docs and owned canvas application is published with matching digests', () => {
  const entry = fs.readFileSync(outputPath('/assets/index-gnmxfJ34.js'), 'utf8');
  const releaseEntry = fs.readFileSync(outputPath(review.script), 'utf8');
  for (const forbiddenAsset of [
    '/assets/usage-guide.js',
    '/assets/usage-guide.css',
    `${manifest.releasePrefix}/assets/usage-guide.js`,
    `${manifest.releasePrefix}/assets/usage-guide.css`,
  ]) {
    assert.ok(!fs.existsSync(outputPath(forbiddenAsset)), `${forbiddenAsset} must not exist`);
  }
  assert.ok(!manifest.publishedAssets.some(item => item.file.includes('usage-guide.')), 'publishedAssets must not include usage-guide');
  assert.ok(!review.styles.some(style => style.includes('usage-guide.')), 'review.styles must not include usage-guide.css');
  for (const bundle of [entry, releaseEntry]) {
    assert.ok(!bundle.includes('label:"使用说明"'));
    assert.ok(!bundle.includes('import("./usage-guide.js")'));
    assert.ok(bundle.includes('{path:"/usage-guide",alias:["/guide","/guides","/help","/usage-instructions","/custom/cc-switch-guide","/custom/cc-switch-codex"],redirect:"/docs?page=quick-start"}'));
    assert.ok(bundle.includes('path:"/docs"'));
    assert.ok(bundle.includes('nav.docs'));
  }
  const docsAsset = manifest.publishedAssets.find(item => item.file === `${manifest.releasePrefix}/assets/DocsView-DKRC5BqW.js`);
  assert.ok(docsAsset, 'DocsView-DKRC5BqW.js must be published');
  assert.equal(sha256(outputPath(docsAsset.file)), docsAsset.sha256, docsAsset.file);
  const canvasAssets = manifest.publishedAssets.filter(item => item.file.startsWith('/canvas/'));
  assert.ok(canvasAssets.length > 0, 'published /canvas/ assets must not be empty');
  for (const required of ['/canvas/index.html', '/canvas/config.js', '/canvas/theme-init.js']) {
    const asset = manifest.publishedAssets.find(item => item.file === required);
    assert.ok(asset, required);
    assert.equal(sha256(outputPath(required)), asset.sha256, required);
  }
  for (const asset of canvasAssets) {
    assert.ok(fs.existsSync(outputPath(asset.file)), asset.file);
    assert.equal(sha256(outputPath(asset.file)), asset.sha256, asset.file);
  }
  const canvas = fs.readFileSync(outputPath('/canvas/index.html'), 'utf8');
  assert.ok(canvas.includes('src="/canvas/config.js"'));
  assert.ok(canvas.includes('src="/canvas/theme-init.js"'));
  const moduleEntry = canvas.match(/src="(\/canvas\/assets\/[^"]+\.js)"/);
  assert.ok(moduleEntry, 'canvas module entry script missing');
  assert.ok(fs.existsSync(outputPath(moduleEntry[1])), moduleEntry[1]);
  assert.doesNotMatch(canvas, /<script(?![^>]*\bsrc=)[^>]*>/i);
  assert.ok(!canvas.includes('/bootstrap.js'));
});

test('Stripe payments bind secrets to the local order snapshot', () => {
  const stripe = fs.readFileSync(outputPath(`${manifest.releasePrefix}/assets/StripePaymentView-CCgvYgop.js`), 'utf8');
  const payment = fs.readFileSync(outputPath(`${manifest.releasePrefix}/assets/PaymentView-CxuozNU2.js`), 'utf8');
  assert.ok(stripe.includes('restored?.orderId===a?restored.clientSecret:""'));
  assert.ok(!stripe.includes('p.query.client_secret'));
  assert.doesNotMatch(payment, /client_secret:[Pf]\.client_secret,/);
});

test('public page scripts do not require CSP unsafe-eval', () => {
  const scripts = manifest.publishedAssets.filter(asset => asset.file.includes('/native/') && asset.file.endsWith('.js'));
  assert.ok(scripts.length > 0);
  for (const asset of scripts) {
    const source = fs.readFileSync(outputPath(asset.file), 'utf8');
    assert.doesNotMatch(source, /\bnew\s+Function\s*\(|\beval\s*\(/, asset.file);
  }
});

test('pinned channel editor preserves Ultra Fast pricing through a load/save round trip', () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'sub2api-channel-pricing-'));
  try {
    const assembled = assemble({ outputDir: directory });
    const source = fs.readFileSync(path.join(directory, 'assets/ChannelsView-CimbhZDr.js'), 'utf8');
    // Execute the actual compiled load and save functions, with only their surrounding store dependencies supplied.
    const loadCode = source.slice(source.indexOf('function jt(e)'), source.indexOf('async function O()'));
    const saveCode = source.slice(source.indexOf('function Ft()'), source.indexOf('function jt(e)'));
    assert.ok(loadCode.startsWith('function jt(e)'));
    assert.ok(saveCode.startsWith('function Ft()'));
    const identity = value => value;
    const load = new Function('K', 'ye', 'be', 'P', 'Je', 'Rn', `return (${loadCode});`)({ value: [] }, [], ['openai'], identity, identity, identity);
    for (const multiplier of [undefined, null, 1, 1.25, 3]) {
      const platforms = load({ model_pricing: [{ platform: 'openai', models: ['gpt-6-astra'], billing_mode: 'token', input_price: 2, fast_multiplier: 2.5, ultrafast_multiplier: multiplier }] });
      assert.equal(platforms[0].model_pricing[0].ultrafast_multiplier, multiplier ?? null);
      platforms[0].model_pricing[0].input_price = 4;
      const save = new Function('M', 's', 'V', 'Ze', 'Un', `return (${saveCode});`)({ value: null }, { platforms }, identity, identity, identity);
      const result = save().model_pricing[0];
      assert.equal(result.ultrafast_multiplier, multiplier ?? null);
      assert.equal(result.fast_multiplier, 2.5);
      assert.equal(result.input_price, 4);
    }
    const second = assemble({ outputDir: directory });
    assert.equal(second.releasePrefix, assembled.releasePrefix, 'reassembly must use the original base without stacking patches');
  } finally {
    fs.rmSync(directory, { recursive: true, force: true });
  }
});
