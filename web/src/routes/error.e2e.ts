import { expect, test } from '@playwright/test';

test('unknown route shows 404 page with a link home', async ({ page }) => {
	await page.goto('/does-not-exist');
	await expect(page.getByRole('heading', { name: '404' })).toBeVisible();
	await page.getByRole('link', { name: 'Back to the bulb' }).click();
	await expect(page).toHaveURL(/\/$/);
});
