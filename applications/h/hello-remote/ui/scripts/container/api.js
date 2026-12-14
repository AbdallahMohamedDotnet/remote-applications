export function createContainerApi(backend, target) {
  return { inspect: () => backend.call("container", target) };
}
