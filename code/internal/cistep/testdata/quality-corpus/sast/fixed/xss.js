export function renderPreview(element) {
  element.textContent = new URLSearchParams(location.search).get("title");
}
