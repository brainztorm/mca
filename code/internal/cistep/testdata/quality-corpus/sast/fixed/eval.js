export function parseFixture(req) {
  return JSON.parse(req.body.fixture);
}
