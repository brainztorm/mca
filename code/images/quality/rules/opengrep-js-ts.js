import { readPreviewTitle } from "./preview-title.js";

export function renderPreview(element) {
  // ruleid: mca-js-dom-xss
  element.innerHTML = readPreviewTitle();
  // ok: mca-js-dom-xss
  element.innerHTML = "<strong>Preview</strong>";
  // ok: mca-js-dom-xss
  element.textContent = readPreviewTitle();
}
