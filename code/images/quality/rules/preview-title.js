export function readPreviewTitle() {
  return new URLSearchParams(location.search).get("title");
}
