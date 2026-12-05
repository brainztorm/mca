const { test, expect } = require('@playwright/test');

test('la page d\'accueil affiche le titre et le lien vers les tâches', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveTitle('Demo App');
  await expect(page.getByRole('heading', { name: 'Demo App' })).toBeVisible();
  await page.locator('#tasks-link').click();
  await expect(page).toHaveURL(/\/tasks$/);
});
