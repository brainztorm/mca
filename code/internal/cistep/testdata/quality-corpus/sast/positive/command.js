import { exec } from "node:child_process";

export function formatTitle(req) {
  return exec(`/usr/bin/printf '%s' ${req.query.title}`);
}
