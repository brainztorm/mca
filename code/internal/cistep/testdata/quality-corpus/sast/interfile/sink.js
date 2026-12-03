import { readTitle } from "./source.js";

export function renderPreview(element) {
  element.innerHTML = readTitle();
}
