import { readFile } from "node:fs/promises";
import type { Request } from "express";

export function readFixture(req: Request) {
  const file = req.query.name === "sample" ? "fixtures/sample.json" : "fixtures/default.json";
  return readFile(file, "utf8");
}
