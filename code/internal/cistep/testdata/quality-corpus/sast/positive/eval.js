export function parseFixture(req) {
  return eval(req.body.fixture);
}
