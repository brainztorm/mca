export function renderPreview(element) {
  element.innerHTML = new URLSearchParams(location.search).get("title");
}
