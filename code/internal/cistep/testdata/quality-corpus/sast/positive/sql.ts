import type { Request } from "express";
import type { Client } from "pg";

export function findTitle(req: Request, db: Client) {
  const title = req.query.title;
  return db.query(`SELECT title FROM fixtures WHERE title = '${title}'`);
}
