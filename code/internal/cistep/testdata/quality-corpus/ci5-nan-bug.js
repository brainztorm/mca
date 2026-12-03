export function validateTitle(title) {
  if (title === NaN || typeof title !== "string" || title.trim() === "") {
    return { ok: false };
  }
  return { ok: true, title: title.trim() };
}
