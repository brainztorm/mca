const { randomUUID } = require('node:crypto');
const { test, expect } = require('@playwright/test');

test('les fixtures sont présentes', async ({ page }) => {
  await page.goto('/tasks');
  const fixtures = page.locator('#task-list li');
  await expect(fixtures.filter({ hasText: /^Premier exemple$/ })).toHaveCount(1);
  await expect(fixtures.filter({ hasText: /^Deuxième exemple$/ })).toHaveCount(1);
});

test('ajouter une tâche valide', async ({ page }) => {
  await page.goto('/tasks');
  const title = `tâche playwright ${randomUUID()}`;
  await page.fill('#title', title);
  await page.click('#add');
  const added = page.locator('#task-list').getByText(title, { exact: true });
  await expect(added).toHaveCount(1);
  await page.goto('/tasks');
  await expect(added).toHaveCount(1);
});

test('un titre vide est refusé avec un message', async ({ page }) => {
  await page.goto('/tasks');
  await page.click('#add');
  await expect(page.locator('#error')).toContainText('obligatoire');
});
