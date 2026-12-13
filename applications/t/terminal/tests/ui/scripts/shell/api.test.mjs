import test from "node:test";
import assert from "node:assert/strict";
import {
  createShellApi,
  decodeOutput,
} from "../../../../ui/scripts/shell/api.js";

test("shell requests preserve project, session, generation and cancellation", async () => {
  const calls = [];
  const api = createShellApi(
    {
      backend: {
        async fetch(route, options) {
          calls.push([route, options]);
          return route === "resize"
            ? new Response(null, { status: 409 })
            : Response.json({ generation: 3 });
        },
      },
    },
    "project",
  );
  const size = { cols: 80, rows: 24 };
  const session = { session: "session", generation: 3 };
  const { signal } = new AbortController();
  assert.deepEqual(
    await api.attach({ ...session, ...size, cwd: "/workspace" }),
    { generation: 3 },
  );
  await api.read({ ...session, offset: 10 }, signal);
  await api.write(session, "data");
  await assert.rejects(api.resize({ ...session, ...size }), { status: 409 });
  assert.deepEqual(
    calls.map(([path]) => path),
    ["sessions", "output", "input", "resize"],
  );
  assert.ok(calls.every(([, options]) => options.projectId === "project"));
  assert.equal(calls[1][1].signal, signal);
  assert.deepEqual(calls[1][1].query, { ...session, offset: 10 });
  assert.equal(calls[2][1].body, "data");
  assert.deepEqual(calls[3][1].body, { ...session, ...size });
  assert.deepEqual(decodeOutput("AP8="), new Uint8Array([0, 255]));
  assert.equal(decodeOutput("").length, 0);
});
