export function readTitle() {
  return new URLSearchParams(location.search).get("title");
}
