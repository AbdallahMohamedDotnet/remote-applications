import assert from 'node:assert/strict';
import test from 'node:test';
import activate from '../scripts/main.js';
import { LinkFactory } from '../scripts/connection/linkFactory.js';
import { WebAddress } from '../scripts/view/webAddress.js';

test('the drawer registers for projects with a running backend', () => {
  let registered;
  const remote = {
    ui: { registerDrawer: options => { registered = options; return () => 'disposed'; } },
    backend: { available: true },
  };
  const dispose = activate(remote);
  assert.equal(dispose(), 'disposed');
  assert.equal(registered.id, 'browser');
  assert.equal(registered.when({ projectId: 'p1' }), true);
  assert.equal(registered.when({}), false, 'chats outside a project have no Browser');
  remote.backend.available = false;
  assert.equal(registered.when({ projectId: 'p1' }), false);
});

test('hosts without drawers get nothing registered', () => {
  assert.equal(activate({ ui: {}, backend: { available: true } }), undefined);
});

test('tickets are minted for the device, and report the viewer ID', async t => {
  globalThis.window ??= { location: { origin: 'https://remote.example' } };
  t.after(() => { if (globalThis.window?.location?.origin === 'https://remote.example') delete globalThis.window; });
  const calls = [];
  const viewers = [];
  const backend = {
    call: async (path, options) => { calls.push([path, options]); return { ticket: 'T', viewerId: 'V' }; },
    url: (path, target) => `/api/projects/${target.projectId}/applications/a1/backend/${path}`,
  };
  const links = new LinkFactory(backend, 'p1', 'device-1', id => viewers.push(id));
  assert.equal(await links.ticket(), 'T');
  assert.deepEqual(calls, [['ticket', { projectId: 'p1', query: { device: 'device-1' } }]]);
  assert.deepEqual(viewers, ['V']);
  assert.equal(links.socketUrl(), 'wss://remote.example/api/projects/p1/applications/a1/socket/ws');

  backend.call = async () => ({ ticket: 'T2', context: 'legacy' });
  await links.ticket();
  assert.deepEqual(viewers, ['V', 'legacy'], 'older backends name the viewer `context`');
});

test('typed addresses become URLs or searches', () => {
  for (const [typed, url] of [
    ['https://example.test/a', 'https://example.test/a'],
    ['HTTP://example.test', 'HTTP://example.test'],
    ['example.test/path', 'https://example.test/path'],
    ['localhost:3000', 'https://localhost:3000'],
    ['[::1]:8080/', 'https://[::1]:8080/'],
    ['  what is go  ', 'https://www.google.com/search?q=what%20is%20go'],
  ]) assert.equal(WebAddress.resolve(typed), url, typed);
  assert.equal(WebAddress.resolve('   '), undefined);
  assert.equal(WebAddress.host('https://www.example.test:8443/x'), 'example.test:8443');
  assert.equal(WebAddress.host('not a url'), 'not a url');
});
