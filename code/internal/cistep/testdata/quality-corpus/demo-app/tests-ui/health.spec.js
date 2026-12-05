const { test, expect } = require('@playwright/test');

test('/health répond ok', async ({ request }) => {
  const r = await request.get('/health');
  expect(r.status()).toBe(200);
  expect(await r.json()).toEqual({ status: 'ok' });
});
