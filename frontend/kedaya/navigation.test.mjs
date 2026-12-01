/** @file @brief Verify public/console document boundaries and browser navigation semantics. */
import test from 'node:test';
import assert from 'node:assert/strict';
import { installNavigation, runtimeForPath } from './runtime/navigation.js';

function browser(pathname, origin = 'https://api.zhouz.online') {
  let current = new URL(pathname, origin);
  const actions = [];
  const listeners = new Map();
  const win = {
    location: {
      get href() { return current.href; },
      get origin() { return current.origin; },
      get protocol() { return current.protocol; },
      get host() { return current.host; },
      get pathname() { return current.pathname; },
      assign(url) { actions.push(['assign', url]); },
      replace(url) { actions.push(['replace', url]); },
      reload() { actions.push(['reload']); },
    },
    history: Object.fromEntries(['pushState', 'replaceState'].map(method => [method, (state, unused, target) => {
      actions.push([method, state, target]);
      if (target !== undefined && target !== null) current = new URL(target, current);
    }])),
    addEventListener(type, listener) { listeners.set(type, listener); },
    document: { addEventListener(type, listener) { listeners.set(type, listener); } },
  };
  installNavigation(win);
  return {
    win,
    actions,
    pop(path) {
      current = new URL(path, current);
      const event = { stopped: false, stopImmediatePropagation() { this.stopped = true; } };
      listeners.get('popstate')(event);
      return event;
    },
    click(href, options = {}) {
      const anchor = { href: new URL(href, current).href, target: options.target || '', hasAttribute: name => name === 'download' && options.download };
      const event = {
        button: 0,
        defaultPrevented: false,
        target: { closest: () => anchor },
        preventDefault() { this.defaultPrevented = true; },
        stopImmediatePropagation() { this.stopped = true; },
        ...options,
      };
      listeners.get('click')(event);
      return event;
    },
  };
}

test('all public and console routes resolve to the unified review runtime', () => {
  for (const path of [
    '/',
    '/home',
    '/home/',
    '/login',
    '/login/',
    '/register',
    '/docs',
    '/model-plaza',
    '/dashboard',
    '/admin',
    '/payment/result',
    '/forgot-password',
    '/privacy',
    '/home-other',
    '/login/oauth',
  ]) {
    assert.equal(runtimeForPath(path), 'review', path);
  }
});

test('SPA navigation between public pages and console retains history without document reload', () => {
  const { win, actions } = browser('/login?redirect=%2Fkeys');
  const state = { position: 1 };
  win.history.pushState(state, '', '/keys?group=2#usage');
  assert.deepEqual(actions, [['pushState', state, 'https://api.zhouz.online/keys?group=2#usage']]);
  assert.equal(win.location.pathname, '/keys');
});

test('logout and auth guards preserve SPA replaceState semantics across unified routes', () => {
  const { win, actions } = browser('/dashboard');
  win.history.replaceState({}, '', '/login?redirect=%2Fdashboard');
  assert.deepEqual(actions, [['replaceState', {}, 'https://api.zhouz.online/login?redirect=%2Fdashboard']]);
  assert.equal(win.location.pathname, '/login');
});

test('navigation inside unified entry retains SPA state and ordinary links', () => {
  const { win, actions } = browser('/home');
  const state = { position: 2 };
  win.history.pushState(state, '', '/login?redirect=%2Fadmin');
  assert.deepEqual(actions, [['pushState', state, 'https://api.zhouz.online/login?redirect=%2Fadmin']]);
  assert.equal(win.location.pathname, '/login');
  assert.equal(browser('/home').click('/login').defaultPrevented, false);
});

test('back and forward popstate events stay inside the unified SPA without reloading', () => {
  const console = browser('/dashboard');
  assert.equal(console.pop('/keys').stopped, false);
  assert.deepEqual(console.actions, []);
  assert.equal(console.pop('/login?redirect=%2Fkeys').stopped, false);
  assert.deepEqual(console.actions, []);
  const publicPage = browser('/home');
  assert.equal(publicPage.pop('/docs').stopped, false);
  assert.deepEqual(publicPage.actions, []);
});

test('ordinary same-origin, external, and modified clicks are not intercepted', () => {
  const page = browser('/home');
  assert.equal(page.click('/dashboard').defaultPrevented, false);
  assert.deepEqual(page.actions, []);
  for (const options of [{ ctrlKey: true }, { metaKey: true }, { button: 1 }, { target: '_blank' }, { download: true }, { defaultPrevented: true }]) {
    const ignored = browser('/home');
    ignored.click('/dashboard', options);
    assert.deepEqual(ignored.actions, [], JSON.stringify(options));
  }
  const external = browser('/home');
  assert.equal(external.click('https://example.invalid/login').defaultPrevented, false);
  assert.deepEqual(external.actions, []);
});

test('captured absolute links remap original origin to local preview origin', () => {
  const page = browser('/home', 'http://127.0.0.1:3000');
  page.win.history.pushState({}, '', 'https://api.zhouz.online/login?redirect=%2Fkeys');
  assert.deepEqual(page.actions, [['pushState', {}, 'http://127.0.0.1:3000/login?redirect=%2Fkeys']]);
  assert.equal(page.click('https://api.zhouz.online/dashboard').defaultPrevented, true);
  assert.deepEqual(page.actions[1], ['assign', 'http://127.0.0.1:3000/dashboard']);
});
