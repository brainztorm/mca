import { exec, execFile } from "node:child_process";
import { readFile } from "node:fs/promises";
import type { Request } from "express";
import type { Client } from "pg";

export function findTitle(req: Request, db: Client) {
  const title = req.query.title;
  // ruleid: mca-js-sql
  db.query(`SELECT title FROM fixtures WHERE title = '${title}'`);
  // ok: mca-js-sql
  db.query("SELECT title FROM fixtures WHERE title = $1", [title]);
}

export function printTitle(req: Request) {
  const title = String(req.query.title);
  // ruleid: mca-js-command
  exec(`/usr/bin/printf '%s' ${title}`);
  // ok: mca-js-command
  exec("/usr/bin/printf '%s' fixture");
  // ok: mca-js-command
  execFile("/usr/bin/printf", ["%s", title]);
}

export function readFixture(req: Request) {
  // ruleid: mca-js-path
  readFile(`fixtures/${req.query.name}`, "utf8");
  const file = req.query.name === "sample" ? "fixtures/sample.json" : "fixtures/default.json";
  // ok: mca-js-path
  readFile(file, "utf8");
}
