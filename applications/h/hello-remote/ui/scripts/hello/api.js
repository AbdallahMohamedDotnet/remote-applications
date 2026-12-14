// Hello Remote's greeting routes on one running install. The target is the
// slot context's project, which is what picks the install a call reaches.
export function createHelloApi(backend, target) {
  return {
    hello: () => backend.call("hello", target),
    permissions: () => backend.call("permissions", target),
    countVisit: () => backend.call("visits", { ...target, method: "POST" }),
  };
}
