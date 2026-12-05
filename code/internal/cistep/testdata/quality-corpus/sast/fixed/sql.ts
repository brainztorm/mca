import type { Request } from "express";
import type { Client } from "pg";

export function findTitle(req: Request, db: Client) {
  return db.query("SELECT title FROM fixtures WHERE title = $1", [req.query.title]);
}
