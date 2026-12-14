export function createServiceApi(backend, target) {
  return { inspect: () => backend.call("service", target) };
}
