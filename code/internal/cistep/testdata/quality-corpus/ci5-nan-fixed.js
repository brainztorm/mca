export function validateTitle(title) {
  if (typeof title !== "string" || title.trim() === "") {
    return { ok: false };
  }
  return { ok: true, title: title.trim() };
}

const result = validateTitle("NaN");
if (!result.ok || result.title !== "NaN") {
  throw new Error("The literal title 'NaN' must be accepted");
}
