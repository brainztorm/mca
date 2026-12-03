import { readFile } from "node:fs/promises";
import type { Request } from "express";

export function readFixture(req: Request) {
  return readFile(`fixtures/${req.query.name}`, "utf8");
}
