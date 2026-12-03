import { execFile } from "node:child_process";

export function formatTitle(req) {
  return execFile("/usr/bin/printf", ["%s", String(req.query.title)]);
}
