import assert from 'node:assert/strict';
import test from 'node:test';
import { InstructionsApi } from '../../../../ui/scripts/socket/api.js';

// service returns a WebSocket class that answers like Browser's /instructions:
// replies[0] on connecting, then one reply for each message sent.
const service = (replies, log) => class {
  constructor(url) {
    log.push(['open', url]);
    this.#reply();
  }
  send(data) {
    log.push(['send', JSON.parse(data)]);
    this.#reply();
  }
  close() {
    log.push(['close']);
    queueMicrotask(() => this.onclose?.());
  }
  #reply() {
    const reply = replies.shift();
    queueMicrotask(() => (reply ? this.onmessage({ data: JSON.stringify(reply) }) : this.onclose()));
  }
};

const url = async () => 'wss://remote.example/api/projects/p1/applications/b1/socket/instructions';

test('loading reads the rules and closes the connection', async () => {
  const log = [];
  const state = { text: 'Ask first.', custom: true, defaults: 'Defaults.' };
  const api = new InstructionsApi(url, service([state], log));
  assert.deepEqual(await api.exchange(), state);
  assert.deepEqual(log, [['open', await url()], ['close']]);
});

test('saving sends the text once the service has answered, and returns the saved state', async () => {
  const log = [];
  const saved = { text: 'Never buy.', custom: true, defaults: 'Defaults.', saved: true };
  const api = new InstructionsApi(url, service([{ text: 'Old.', custom: true, defaults: 'Defaults.' }, saved], log));
  assert.deepEqual(await api.exchange({ text: 'Never buy.' }), saved);
  assert.deepEqual(log.map(([kind]) => kind), ['open', 'send', 'close']);
  assert.deepEqual(log[1], ['send', { text: 'Never buy.' }]);
});

test('nothing is saved when the service cannot read the rules', async () => {
  const log = [];
  const api = new InstructionsApi(url, service([{ error: 'permission denied', defaults: 'Defaults.' }], log));
  assert.equal((await api.exchange({ text: 'Never buy.' })).error, 'permission denied');
  assert.ok(!log.some(([kind]) => kind === 'send'));
});

test('a closed connection or a Browser that is not running is an error', async () => {
  await assert.rejects(new InstructionsApi(url, service([], [])).exchange(), /Could not reach Browser/);
  const notRunning = async () => { throw new Error('Browser is not running in this project.'); };
  await assert.rejects(new InstructionsApi(notRunning, service([], [])).exchange(), /not running/);
});
